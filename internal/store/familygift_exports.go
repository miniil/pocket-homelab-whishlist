package store

import "context"

func (s *Store) ClaimFamilyGiftExport(
	ctx context.Context,
	uid, familyGiftID, wishID, listID int64,
) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var count int

	err = tx.QueryRowContext(ctx, `
SELECT COUNT(*)
FROM wishes w
JOIN lists l ON l.id = w.list_id
JOIN familygift_accounts a
  ON a.user_id = w.user_id
WHERE w.id = ?
  AND w.user_id = ?
  AND w.list_id = ?
  AND l.user_id = ?
  AND l.kind = 'mine'
  AND l.archived = 0
  AND w.status = 'wanted'
  AND a.familygift_user_id = ?
`, wishID, uid, listID, uid,
		familyGiftID).Scan(&count)

	if err != nil {
		return err
	}

	if count != 1 {
		return ErrNotFound
	}

	err = tx.QueryRowContext(ctx, `
SELECT COUNT(*)
FROM familygift_wish_links
WHERE wish_id = ?
`, wishID).Scan(&count)

	if err != nil {
		return err
	}

	if count > 0 {
		return ErrConflict
	}

	_, err = tx.ExecContext(ctx, `
INSERT INTO familygift_pending_exports (
wish_id, user_id,
familygift_user_id, created_at
)
VALUES (?, ?, ?, ?)
`, wishID, uid, familyGiftID, Now())

	if err != nil {
		return conflict(err)
	}

	return tx.Commit()
}

func (s *Store) FinishFamilyGiftExport(
	ctx context.Context,
	uid, familyGiftID, wishID, giftID int64,
) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, `
INSERT INTO familygift_wish_links (
user_id, familygift_user_id,
familygift_gift_id, wish_id, created_at
)
SELECT user_id, familygift_user_id,
       ?, wish_id, ?
FROM familygift_pending_exports
WHERE wish_id = ?
  AND user_id = ?
  AND familygift_user_id = ?
`, giftID, Now(), wishID, uid, familyGiftID)

	if err != nil {
		return conflict(err)
	}

	n, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if n != 1 {
		return ErrNotFound
	}

	_, err = tx.ExecContext(ctx, `
DELETE FROM familygift_pending_exports
WHERE wish_id = ?
  AND user_id = ?
`, wishID, uid)

	if err != nil {
		return err
	}

	return tx.Commit()
}

type FamilyGiftExportState struct {
	GiftID  int64 `json:"familygift_gift_id"`
	Pending bool  `json:"pending"`
	Linked  bool  `json:"linked"`
}

func (s *Store) GetFamilyGiftExportState(
	ctx context.Context,
	uid, familyGiftID, wishID int64,
) (FamilyGiftExportState, error) {
	var state FamilyGiftExportState

	err := s.DB.QueryRowContext(ctx, `
SELECT
COALESCE((
SELECT familygift_gift_id
FROM familygift_wish_links
WHERE wish_id = ?
  AND user_id = ?
  AND familygift_user_id = ?
), 0),
EXISTS(
SELECT 1
FROM familygift_pending_exports
WHERE wish_id = ?
  AND user_id = ?
),
EXISTS(
SELECT 1
FROM familygift_wish_links
WHERE wish_id = ?
  AND user_id = ?
)
`, wishID, uid, familyGiftID,
		wishID, uid,
		wishID, uid).Scan(
		&state.GiftID,
		&state.Pending,
		&state.Linked,
	)

	return state, err
}
