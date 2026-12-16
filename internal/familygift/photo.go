package familygift

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"strings"
	"time"
)

const photoStorageURL = "https://firebasestorage.googleapis.com/v0/b/family-gift-174ff.appspot.com/o"

func UploadPhoto(
	ctx context.Context,
	data []byte,
) (string, error) {
	client := &http.Client{
		Timeout: 20 * time.Second,
		CheckRedirect: func(
			req *http.Request,
			via []*http.Request,
		) error {
			return http.ErrUseLastResponse
		},
	}

	return uploadPhoto(
		ctx, client, photoStorageURL, data,
	)
}

func uploadPhoto(
	ctx context.Context,
	client *http.Client,
	endpoint string,
	data []byte,
) (string, error) {
	if len(data) == 0 ||
		len(data) > 8<<20 ||
		http.DetectContentType(data) != "image/jpeg" {
		return "", errors.New(
			"familygift: invalid image",
		)
	}

	var random [16]byte

	if _, err := rand.Read(random[:]); err != nil {
		return "", err
	}

	name := fmt.Sprintf(
		"uploads/img_%d_%s.jpg",
		time.Now().UnixMilli(),
		hex.EncodeToString(random[:]),
	)

	var body bytes.Buffer

	writer := multipart.NewWriter(&body)

	metadataHeader := make(textproto.MIMEHeader)
	metadataHeader.Set(
		"Content-Type",
		"application/json; charset=utf-8",
	)

	part, err := writer.CreatePart(metadataHeader)
	if err != nil {
		return "", err
	}

	err = json.NewEncoder(part).Encode(
		map[string]string{
			"name":        name,
			"contentType": "image/jpeg",
		},
	)

	if err != nil {
		return "", err
	}

	imageHeader := make(textproto.MIMEHeader)
	imageHeader.Set("Content-Type", "image/jpeg")

	part, err = writer.CreatePart(imageHeader)
	if err != nil {
		return "", err
	}

	if _, err = part.Write(data); err != nil {
		return "", err
	}

	if err = writer.Close(); err != nil {
		return "", err
	}

	query := url.Values{}
	query.Set("name", name)

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		endpoint+"?"+query.Encode(),
		&body,
	)

	if err != nil {
		return "", err
	}

	req.Header.Set(
		"Content-Type",
		mime.FormatMediaType(
			"multipart/related",
			map[string]string{
				"boundary": writer.Boundary(),
			},
		),
	)

	req.Header.Set(
		"X-Goog-Upload-Protocol",
		"multipart",
	)

	req.Header.Set(
		"Accept",
		"application/json",
	)

	resp, err := client.Do(req)
	if err != nil {
		return "", errors.New(
			"familygift: image upload not confirmed",
		)
	}

	defer resp.Body.Close()

	if resp.StatusCode < 200 ||
		resp.StatusCode >= 300 {
		return "", fmt.Errorf(
			"familygift: image upload HTTP %d",
			resp.StatusCode,
		)
	}

	var result struct {
		Name           string `json:"name"`
		Bucket         string `json:"bucket"`
		ContentType    string `json:"contentType"`
		DownloadTokens string `json:"downloadTokens"`
	}

	err = json.NewDecoder(
		io.LimitReader(resp.Body, 64<<10),
	).Decode(&result)

	if err != nil {
		return "", err
	}

	if result.Name != name ||
		result.Bucket != "family-gift-174ff.appspot.com" ||
		result.ContentType != "image/jpeg" {
		return "", errors.New(
			"familygift: unexpected upload response",
		)
	}

	token := strings.TrimSpace(
		strings.Split(result.DownloadTokens, ",")[0],
	)

	if token == "" {
		return "", errors.New(
			"familygift: missing download token",
		)
	}

	download := url.Values{}
	download.Set("alt", "media")
	download.Set("token", token)

	return endpoint + "/" +
		url.PathEscape(name) + "?" +
		download.Encode(), nil
}
