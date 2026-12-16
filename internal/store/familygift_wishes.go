package store

import (
	"context"
	"database/sql"
	"errors"
)

type FamilyGiftImportItem struct {
	GiftID int64
	Wish   Wish
}

type FamilyGiftImportResult struct {
	Imported int `json:"imported"`
	Skipped  int `json:"skipped"`
	Invalid  int `json:"invalid"`
}

func (s *Store) ImportFamilyGiftWishes(
	ctx context.Context,
	uid int64,
	familyGiftUserID int64,
	listID int64,
	items []FamilyGiftImportItem,
) (FamilyGiftImportResult, error) {
	var result FamilyGiftImportResult

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return result, err
	}
	defer tx.Rollback()

	var accountID int64

	err = tx.QueryRowContext(ctx, `
SELECT familygift_user_id
FROM familygift_accounts
WHERE user_id = ?
`, uid).Scan(&accountID)

	if err != nil {
		return result, notFound(err)
	}

	if accountID != familyGiftUserID {
		return result, ErrConflict
	}

	var pending int

	err = tx.QueryRowContext(ctx, `
SELECT COUNT(*)
FROM familygift_pending_exports
WHERE user_id = ?
  AND familygift_user_id = ?
`, uid, familyGiftUserID).Scan(&pending)

	if err != nil {
		return result, err
	}

	if pending > 0 {
		return result, ErrConflict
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
		return result, notFound(err)
	}

	var next int

	err = tx.QueryRowContext(ctx, `
SELECT COALESCE(MAX(sort_order), 0) + 1
FROM wishes
WHERE list_id = ?
`, listID).Scan(&next)

	if err != nil {
		return result, err
	}

	for _, item := range items {
		var existingID int64

		err := tx.QueryRowContext(ctx, `
SELECT wish_id
FROM familygift_wish_links
WHERE user_id = ?
  AND familygift_user_id = ?
  AND familygift_gift_id = ?

UNION ALL

SELECT former_wish_id
FROM familygift_deleted_links
WHERE user_id = ?
  AND familygift_user_id = ?
  AND familygift_gift_id = ?

LIMIT 1
`, uid, familyGiftUserID, item.GiftID,
			uid, familyGiftUserID, item.GiftID).
			Scan(&existingID)

		if err == nil {
			result.Skipped++
			continue
		}

		if !errors.Is(err, sql.ErrNoRows) {
			return result, err
		}

		w := item.Wish
		now := Now()

		res, err := tx.ExecContext(ctx, `
INSERT INTO wishes (
user_id, list_id, title, url,
store, notes, image_url,
price, currency, lowest_price,
source, sort_order,
created_at, updated_at
)
VALUES (
?, ?, ?, ?, ?, ?, ?,
?, ?, ?, 'familygift', ?, ?, ?
)
`,
			uid, listID, w.Title, w.URL,
			w.Store, w.Notes, w.ImageURL,
			w.Price, w.Currency, w.Price,
			next, now, now,
		)

		if err != nil {
			return result, err
		}

		wishID, err := res.LastInsertId()
		if err != nil {
			return result, err
		}

		_, err = tx.ExecContext(ctx, `
INSERT INTO familygift_wish_links (
user_id,
familygift_user_id,
familygift_gift_id,
wish_id,
created_at
)
VALUES (?, ?, ?, ?, ?)
`, uid, familyGiftUserID,
			item.GiftID, wishID, now)

		if err != nil {
			return result, err
		}

		if w.Price > 0 {
			_, err = tx.ExecContext(ctx, `
INSERT INTO price_history (
wish_id, at, price,
currency, source
)
VALUES (?, ?, ?, ?, 'added')
`, wishID, now, w.Price, w.Currency)

			if err != nil {
				return result, err
			}
		}

		next++
		result.Imported++
	}

	if err := tx.Commit(); err != nil {
		return FamilyGiftImportResult{}, err
	}

	return result, nil
}
