package server

import (
	"context"
	"net/http"

	"github.com/abjelosevic88/pocket-homelab-wishlist/internal/store"
)

type familyGiftSyncOptions struct {
	Export   bool `json:"auto_export"`
	Import   bool `json:"auto_import"`
	Update   bool `json:"auto_update"`
	Delete   bool `json:"auto_delete"`
	Interval int  `json:"interval_seconds"`
}

func (o familyGiftSyncOptions) valid() bool {
	switch o.Interval {
	case 15, 30, 60, 120, 300:
	default:
		return false
	}

	return !o.Delete || o.Update
}

func (o familyGiftSyncOptions) enabled() bool {
	return o.Export || o.Import ||
		o.Update || o.Delete
}

type familyGiftScopeKey struct {
	OwnerID      int64
	FamilyGiftID int64
	ListID       int64
}

type familyGiftSyncView struct {
	Available    bool                  `json:"available"`
	OwnerID      int64                 `json:"-"`
	FamilyGiftID int64                 `json:"-"`
	ListID       int64                 `json:"list_id"`
	ListName     string                `json:"list_name"`
	AfterID      int64                 `json:"after_id"`
	Options      familyGiftSyncOptions `json:"options"`
}

func (v familyGiftSyncView) key() familyGiftScopeKey {
	return familyGiftScopeKey{
		OwnerID:      v.OwnerID,
		FamilyGiftID: v.FamilyGiftID,
		ListID:       v.ListID,
	}
}

// uid == 0 is reserved for the internal scheduler.
func (s *Server) readFamilyGiftSyncTargets(
	ctx context.Context,
	uid int64,
) ([]familyGiftSyncView, error) {
	result := []familyGiftSyncView{}

	if s.familyGift == nil {
		return result, nil
	}

	rows, err := s.store.DB.QueryContext(ctx, `
        SELECT
            l.user_id,
            a.familygift_user_id,
            l.id,
            l.name,
            COALESCE(f.auto_export, 0),
            COALESCE(f.auto_import, 0),
            COALESCE(f.auto_update, 0),
            COALESCE(f.auto_delete, 0),
            COALESCE(f.interval_seconds, 15),
            COALESCE(f.after_id, (
                SELECT COALESCE(MAX(w.id), 0)
                FROM wishes w
                WHERE w.list_id = l.id
                  AND w.user_id = l.user_id
            ))
        FROM lists l
        JOIN familygift_accounts a
          ON a.user_id = l.user_id
        LEFT JOIN familygift_sync_settings f
          ON f.user_id = l.user_id
         AND f.familygift_user_id = a.familygift_user_id
         AND f.list_id = l.id
        WHERE l.kind = 'mine'
          AND l.archived = 0
          AND (? = 0 OR l.user_id = ?)
          AND EXISTS (
              SELECT 1
              FROM familygift_list_links m
              WHERE m.user_id = l.user_id
                AND m.familygift_user_id = a.familygift_user_id
                AND m.list_id = l.id
          )
        ORDER BY l.user_id, l.id
    `, uid, uid)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {
		var view familyGiftSyncView

		err = rows.Scan(
			&view.OwnerID,
			&view.FamilyGiftID,
			&view.ListID,
			&view.ListName,
			&view.Options.Export,
			&view.Options.Import,
			&view.Options.Update,
			&view.Options.Delete,
			&view.Options.Interval,
			&view.AfterID,
		)

		if err != nil {
			return nil, err
		}

		view.Available = true
		result = append(result, view)
	}

	return result, rows.Err()
}

func (s *Server) readFamilyGiftSyncTarget(
	ctx context.Context,
	uid, listID int64,
) (familyGiftSyncView, error) {
	var empty familyGiftSyncView

	if uid <= 0 || listID <= 0 {
		return empty, nil
	}

	targets, err := s.readFamilyGiftSyncTargets(
		ctx, uid,
	)

	if err != nil {
		return empty, err
	}

	for _, target := range targets {
		if target.ListID == listID {
			return target, nil
		}
	}

	return empty, nil
}

func (s *Server) handleFamilyGiftSyncSettings(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Cache-Control", "no-store")

	ctx := r.Context()
	uid := actorID(ctx)

	if uid <= 0 || ctx.Value(linkAppKey) != nil {
		writeErr(w, http.StatusForbidden,
			"Personal account required")
		return
	}

	if r.Method == http.MethodGet {
		targets, err :=
			s.readFamilyGiftSyncTargets(ctx, uid)

		if err != nil {
			writeErr(w, http.StatusInternalServerError,
				"Could not read synchronization settings")
			return
		}

		writeJSON(w, http.StatusOK, targets)
		return
	}

	var in struct {
		ListID          int64                 `json:"list_id"`
		Options         familyGiftSyncOptions `json:"options"`
		IncludeExisting bool                  `json:"include_existing"`
	}

	if decode(r, &in) != nil || in.ListID <= 0 {
		writeErr(w, http.StatusBadRequest,
			"Invalid synchronization request")
		return
	}

	s.familyGiftSyncMu.Lock()
	defer s.familyGiftSyncMu.Unlock()

	view, err := s.readFamilyGiftSyncTarget(
		ctx, uid, in.ListID,
	)

	if err != nil {
		writeErr(w, http.StatusInternalServerError,
			"Could not read wishlist settings")
		return
	}

	if !view.Available {
		writeErr(w, http.StatusForbidden,
			"Synchronization not available for this wishlist")
		return
	}

	switch r.Method {
	case http.MethodPut:
		options := in.Options

		if !options.valid() {
			writeErr(w, http.StatusBadRequest,
				"Invalid synchronization options")
			return
		}

		afterID := view.AfterID

		if options.Export && in.IncludeExisting {
			afterID = 0
		} else if options.Export &&
			!view.Options.Export {
			err = s.store.DB.QueryRowContext(ctx, `
                SELECT COALESCE(MAX(id), 0)
                FROM wishes
                WHERE list_id = ?
                  AND user_id = ?
            `, view.ListID, uid).Scan(&afterID)

			if err != nil {
				writeErr(w, http.StatusInternalServerError,
					"Could not establish export starting point")
				return
			}
		}

		_, err = s.store.DB.ExecContext(ctx, `
            INSERT INTO familygift_sync_settings (
                user_id, familygift_user_id,
                list_id, auto_export, auto_import,
                auto_update, auto_delete,
                interval_seconds, after_id,
                updated_at
            )
            VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
            ON CONFLICT (
                user_id, familygift_user_id, list_id
            )
            DO UPDATE SET
                auto_export = excluded.auto_export,
                auto_import = excluded.auto_import,
                auto_update = excluded.auto_update,
                auto_delete = excluded.auto_delete,
                interval_seconds = excluded.interval_seconds,
                after_id = excluded.after_id,
                updated_at = excluded.updated_at
        `,
			uid,
			view.FamilyGiftID,
			view.ListID,
			options.Export,
			options.Import,
			options.Update,
			options.Delete,
			options.Interval,
			afterID,
			store.Now(),
		)

		if err != nil {
			writeErr(w, http.StatusInternalServerError,
				"Could not save synchronization settings")
			return
		}

		view.Options = options
		view.AfterID = afterID

		s.wakeFamilyGift(view.ListID)

		writeJSON(w, http.StatusOK, view)

	case http.MethodPost:
		if !view.Options.enabled() {
			writeErr(w, http.StatusConflict,
				"Enable synchronization first")
			return
		}

		s.wakeFamilyGift(view.ListID)

		writeJSON(w, http.StatusOK, map[string]any{
			"queued": true,
		})

	default:
		writeErr(w, http.StatusMethodNotAllowed,
			"Method not allowed")
	}
}
