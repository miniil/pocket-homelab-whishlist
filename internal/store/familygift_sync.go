package store

import "context"

func (s *Store) GetFamilyGiftSyncBase(
	ctx context.Context,
	wishID int64,
) (string, error) {
	var snapshot string

	err := s.DB.QueryRowContext(ctx, `
SELECT COALESCE((
SELECT snapshot
FROM familygift_sync_state
WHERE wish_id = ?
), '')
`, wishID).Scan(&snapshot)

	return snapshot, err
}

func (s *Store) SaveFamilyGiftSyncBase(
	ctx context.Context,
	uid, familyGiftID, wishID, giftID int64,
	snapshot string,
) error {
	res, err := s.DB.ExecContext(ctx, `
INSERT INTO familygift_sync_state (
wish_id, snapshot, synced_at
)
SELECT wish_id, ?, ?
FROM familygift_wish_links
WHERE wish_id = ?
  AND user_id = ?
  AND familygift_user_id = ?
  AND familygift_gift_id = ?
ON CONFLICT(wish_id) DO UPDATE SET
snapshot = excluded.snapshot,
synced_at = excluded.synced_at
`, snapshot, Now(), wishID, uid,
		familyGiftID, giftID)

	if err != nil {
		return err
	}

	n, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if n != 1 {
		return ErrNotFound
	}

	return nil
}

func (s *Store) ApplyFamilyGiftRemoteEdit(
	ctx context.Context,
	uid, familyGiftID, giftID int64,
	old Wish,
	title, notes string,
	productURL, storeName, imageURL, photoPath string,
	price int64,
	priority int,
) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	now := Now()

	res, err := tx.ExecContext(ctx, `
UPDATE wishes
SET title = ?,
    notes = ?,
    url = ?,
    store = ?,
    image_url = ?,
    photo_path = ?,

    price = ?,
    priority = ?,
    lowest_price = CASE
        WHEN ? > 0 AND
             (lowest_price = 0 OR ? < lowest_price)
        THEN ?
        ELSE lowest_price
    END,
    updated_at = ?
WHERE id = ?
  AND user_id = ?
  AND list_id = ?
  AND status = 'wanted'
  AND updated_at = ?
  AND title = ?
  AND notes = ?
    AND url = ?
    AND image_url = ?
    AND photo_path = ?
  AND price = ?
    AND priority = ?
  AND currency = 'EUR'
  AND EXISTS (
      SELECT 1
      FROM familygift_wish_links f
      JOIN familygift_accounts a
        ON a.user_id = f.user_id
       AND a.familygift_user_id = f.familygift_user_id
      WHERE f.wish_id = wishes.id
        AND f.user_id = ?
        AND f.familygift_user_id = ?
        AND f.familygift_gift_id = ?
  )
`, title, notes,
		productURL, storeName, imageURL, photoPath,
		price, priority,
		price, price, price, now,
		old.ID, uid, old.ListID,
		old.UpdatedAt, old.Title, old.Notes,
		old.URL, old.ImageURL, old.PhotoPath,
		old.Price, old.Priority,
		uid, familyGiftID, giftID)

	if err != nil {
		return err
	}

	n, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if n != 1 {
		return ErrConflict
	}

	if price != old.Price && price > 0 {
		_, err = tx.ExecContext(ctx, `
INSERT INTO price_history (
wish_id, at, price,
currency, source
)
VALUES (?, ?, ?, 'EUR', 'manual')
`, old.ID, now, price)

		if err != nil {
			return err
		}
	}

	return tx.Commit()
}
