package store

import "context"

type FamilyGiftDeleteJob struct {
	GiftID   int64
	Snapshot string
}

func (s *Store) FamilyGiftDeleteJobs(
	ctx context.Context,
	uid, familyGiftID, listID int64,
) ([]FamilyGiftDeleteJob, error) {
	rows, err := s.DB.QueryContext(ctx, `
SELECT familygift_gift_id, snapshot
FROM familygift_delete_queue
WHERE user_id = ?
  AND familygift_user_id = ?
  AND list_id = ?
ORDER BY created_at
`, uid, familyGiftID, listID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []FamilyGiftDeleteJob{}

	for rows.Next() {
		var job FamilyGiftDeleteJob

		if err := rows.Scan(
			&job.GiftID, &job.Snapshot,
		); err != nil {
			return nil, err
		}

		result = append(result, job)
	}

	return result, rows.Err()
}

func (s *Store) FinishFamilyGiftDelete(
	ctx context.Context,
	uid, familyGiftID, giftID int64,
) error {
	_, err := s.DB.ExecContext(ctx, `
DELETE FROM familygift_delete_queue
WHERE user_id = ?
  AND familygift_user_id = ?
  AND familygift_gift_id = ?
`, uid, familyGiftID, giftID)

	return err
}

func (s *Store) DeleteFamilyGiftWish(
	ctx context.Context,
	uid, familyGiftID, giftID int64,
	wish Wish,
	snapshot string,
	outbound bool,
) (string, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()

	var photo string

	err = tx.QueryRowContext(ctx, `
SELECT w.photo_path
FROM wishes w
JOIN familygift_wish_links f
  ON f.wish_id = w.id
JOIN familygift_accounts a
  ON a.user_id = f.user_id
 AND a.familygift_user_id = f.familygift_user_id
JOIN lists l
  ON l.id = w.list_id
 AND l.user_id = w.user_id
WHERE w.id = ?
  AND w.user_id = ?
  AND w.list_id = ?
  AND w.status = 'wanted'
  AND w.updated_at = ?
  AND w.title = ?
  AND w.notes = ?
  AND w.price = ?
  AND w.currency = 'EUR'
  AND f.user_id = ?
  AND f.familygift_user_id = ?
  AND f.familygift_gift_id = ?
  AND l.kind = 'mine'
  AND l.archived = 0
  AND EXISTS (
      SELECT 1
      FROM familygift_list_links
      WHERE user_id = w.user_id
        AND familygift_user_id = a.familygift_user_id
        AND list_id = w.list_id
  )
`, wish.ID, uid, wish.ListID,
		wish.UpdatedAt, wish.Title, wish.Notes,
		wish.Price, uid, familyGiftID, giftID).
		Scan(&photo)

	if err != nil {
		return "", notFound(err)
	}

	if outbound {
		_, err = tx.ExecContext(ctx, `
INSERT INTO familygift_delete_queue (
user_id, familygift_user_id,
familygift_gift_id, list_id,
snapshot, created_at
)
VALUES (?, ?, ?, ?, ?, ?)
`, uid, familyGiftID, giftID,
			wish.ListID, snapshot, Now())

		if err != nil {
			return "", err
		}
	} else {
		var base string

		err = tx.QueryRowContext(ctx, `
SELECT snapshot
FROM familygift_sync_state
WHERE wish_id = ?
`, wish.ID).Scan(&base)

		if err != nil || base != snapshot {
			return "", ErrConflict
		}
	}

	_, err = tx.ExecContext(ctx, `
DELETE FROM wishes
WHERE id = ? AND user_id = ?
`, wish.ID, uid)

	if err != nil {
		return "", err
	}

	if err := tx.Commit(); err != nil {
		return "", err
	}

	return photo, nil
}
