package store

import "context"

type FamilyGiftListLink struct {
	ListID            int64 `json:"list_id"`
	FamilyGiftHouseID int64 `json:"familygift_house_id"`
}

func (s *Store) GetFamilyGiftListLinks(
	ctx context.Context,
	uid int64,
) ([]FamilyGiftListLink, error) {
	rows, err := s.DB.QueryContext(ctx, `
SELECT f.list_id, f.familygift_house_id
FROM familygift_list_links f
JOIN familygift_accounts a
  ON a.user_id = f.user_id
 AND a.familygift_user_id = f.familygift_user_id
JOIN lists l
  ON l.id = f.list_id
 AND l.user_id = f.user_id
WHERE f.user_id = ?
ORDER BY f.list_id, f.familygift_house_id
`, uid)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []FamilyGiftListLink{}

	for rows.Next() {
		var link FamilyGiftListLink

		if err := rows.Scan(
			&link.ListID,
			&link.FamilyGiftHouseID,
		); err != nil {
			return nil, err
		}

		result = append(result, link)
	}

	return result, rows.Err()
}

func (s *Store) SaveFamilyGiftListLinks(
	ctx context.Context,
	uid int64,
	familyGiftUserID int64,
	listID int64,
	houseIDs []int64,
) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var accountID int64

	err = tx.QueryRowContext(ctx, `
SELECT familygift_user_id
FROM familygift_accounts
WHERE user_id = ?
`, uid).Scan(&accountID)

	if err != nil {
		return notFound(err)
	}

	if accountID != familyGiftUserID {
		return ErrConflict
	}

	var owner int64

	err = tx.QueryRowContext(ctx, `
SELECT user_id
FROM lists
WHERE id = ?
  AND user_id = ?
  AND kind = 'mine'
  AND archived = 0
`, listID, uid).Scan(&owner)

	if err != nil {
		return notFound(err)
	}

	_, err = tx.ExecContext(ctx, `
DELETE FROM familygift_list_links
WHERE user_id = ?
  AND familygift_user_id = ?
  AND list_id = ?
`, uid, familyGiftUserID, listID)

	if err != nil {
		return err
	}

	for _, houseID := range houseIDs {
		_, err := tx.ExecContext(ctx, `
INSERT INTO familygift_list_links (
user_id,
familygift_user_id,
familygift_house_id,
list_id,
created_at
)
VALUES (?, ?, ?, ?, ?)
`, uid, familyGiftUserID,
			houseID, listID, Now())

		if err != nil {
			return conflict(err)
		}
	}

	return tx.Commit()
}
