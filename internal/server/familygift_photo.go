package server

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/abjelosevic88/pocket-homelab-wishlist/internal/familygift"
	"github.com/abjelosevic88/pocket-homelab-wishlist/internal/store"
)

func familyGiftPhotoUploadEnabled() bool {
	return os.Getenv(
		"FAMILYGIFT_LOCAL_PHOTO_UPLOAD",
	) == "true"
}

func (s *Server) prepareFamilyGiftPhoto(
	ctx context.Context,
	uid, familyGiftID int64,
	wish *store.Wish,
) (*store.Wish, error) {
	if wish.PhotoPath == "" ||
		wish.ImageURL != "" {
		return wish, nil
	}

	if !familyGiftPhotoUploadEnabled() {
		return nil, errors.New(
			"familygift: local photo upload disabled",
		)
	}

	current, err := s.store.GetWish(
		ctx, uid, wish.ID,
	)

	if err != nil {
		return nil, err
	}

	if current.PhotoPath != wish.PhotoPath ||
		current.ImageURL != "" ||
		current.UpdatedAt != wish.UpdatedAt ||
		current.ListID != wish.ListID {
		return nil, store.ErrConflict
	}

	// Only read the application's own photo files.
	path := filepath.Clean(wish.PhotoPath)

	if path != wish.PhotoPath ||
		filepath.Dir(path) != "photos" {
		return nil, errors.New(
			"familygift: invalid photo path",
		)
	}

	info, err := os.Lstat(s.filePath(path))

	if err != nil ||
		!info.Mode().IsRegular() ||
		info.Size() > 8<<20 {
		return nil, errors.New(
			"familygift: invalid photo file",
		)
	}

	file, err := os.Open(s.filePath(path))
	if err != nil {
		return nil, err
	}

	defer file.Close()

	data, err := io.ReadAll(
		io.LimitReader(file, (8<<20)+1),
	)

	if err != nil || len(data) > 8<<20 {
		return nil, errors.New(
			"familygift: photo too large",
		)
	}

	config, format, err :=
		image.DecodeConfig(bytes.NewReader(data))

	if err != nil ||
		(format != "jpeg" && format != "png") ||
		config.Width <= 0 ||
		config.Height <= 0 ||
		int64(config.Width)*int64(config.Height) > 16000000 {
		return nil, errors.New(
			"familygift: unsupported photo",
		)
	}

	picture, _, err :=
		image.Decode(bytes.NewReader(data))

	if err != nil {
		return nil, err
	}

	// Re-encode as JPEG, stripping embedded metadata.
	bounds := picture.Bounds()

	rgb := image.NewRGBA(
		image.Rect(0, 0, bounds.Dx(), bounds.Dy()),
	)

	draw.Draw(
		rgb, rgb.Bounds(),
		image.NewUniform(color.White),
		image.Point{}, draw.Src,
	)

	draw.Draw(
		rgb, rgb.Bounds(),
		picture, bounds.Min, draw.Over,
	)

	var encoded bytes.Buffer

	err = jpeg.Encode(
		&encoded,
		rgb,
		&jpeg.Options{Quality: 88},
	)

	if err != nil || encoded.Len() > 8<<20 {
		return nil, errors.New(
			"familygift: could not encode photo",
		)
	}

	// Claim this specific file before the upload.
	// Recheck account, list and current image.
	res, err := s.store.DB.ExecContext(ctx, `
        INSERT INTO familygift_photo_uploads (
            wish_id, photo_path, attempted_at
        )
        SELECT w.id, w.photo_path, ?
        FROM wishes w
        JOIN lists l ON l.id = w.list_id
        JOIN familygift_accounts a
          ON a.user_id = w.user_id
        WHERE w.id = ?
          AND w.user_id = ?
          AND a.familygift_user_id = ?
          AND w.list_id = ?
          AND w.photo_path = ?
          AND w.image_url = ''
          AND w.updated_at = ?
          AND w.status = 'wanted'
          AND l.user_id = w.user_id
          AND l.kind = 'mine'
          AND l.archived = 0
          AND EXISTS (
              SELECT 1
              FROM familygift_list_links m
              WHERE m.user_id = w.user_id
                AND m.familygift_user_id = a.familygift_user_id
                AND m.list_id = w.list_id
          )
        ON CONFLICT(wish_id, photo_path) DO NOTHING
    `,
		store.Now(),
		wish.ID, uid, familyGiftID,
		wish.ListID, wish.PhotoPath,
		wish.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	n, err := res.RowsAffected()

	if err != nil || n != 1 {
		return nil, errors.New(
			"familygift: photo upload already attempted or photo changed",
		)
	}

	s.log.Info(
		"Family Gift local photo upload started",
		"wish_id", wish.ID,
	)

	remoteURL, err := familygift.UploadPhoto(
		ctx, encoded.Bytes(),
	)

	if err != nil {
		// Do not retry an uncertain upload automatically.
		return nil, err
	}

	if !strings.HasPrefix(
		remoteURL,
		"https://firebasestorage.googleapis.com/",
	) {
		return nil, errors.New(
			"familygift: invalid remote photo URL",
		)
	}

	// Keep the original file and attach the remote URL
	// only if the picture has not changed meanwhile.
	res, err = s.store.DB.ExecContext(ctx, `
        UPDATE wishes
        SET image_url = ?,
            updated_at = ?
        WHERE id = ?
          AND user_id = ?
          AND list_id = ?
          AND photo_path = ?
          AND image_url = ''
          AND updated_at = ?
          AND EXISTS (
              SELECT 1
              FROM familygift_accounts a
              WHERE a.user_id = wishes.user_id
                AND a.familygift_user_id = ?
          )
    `,
		remoteURL,
		store.Now(),
		wish.ID,
		uid,
		wish.ListID,
		wish.PhotoPath,
		wish.UpdatedAt,
		familyGiftID,
	)

	if err != nil {
		return nil, err
	}

	n, err = res.RowsAffected()

	if err != nil || n != 1 {
		return nil, store.ErrConflict
	}

	s.log.Info(
		"Family Gift local photo uploaded",
		"wish_id", wish.ID,
	)

	return s.store.GetWish(
		ctx, uid, wish.ID,
	)
}
