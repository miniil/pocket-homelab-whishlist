package familygift

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/jpeg"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestPhotoMultipartUpload(t *testing.T) {
	var encoded bytes.Buffer

	err := jpeg.Encode(
		&encoded,
		image.NewRGBA(image.Rect(0, 0, 2, 2)),
		nil,
	)

	if err != nil {
		t.Fatal(err)
	}

	server := httptest.NewServer(
		http.HandlerFunc(func(
			w http.ResponseWriter,
			r *http.Request,
		) {
			if r.Method != http.MethodPost ||
				r.Header.Get("X-Goog-Upload-Protocol") !=
					"multipart" {
				t.Error("unexpected upload request")
				w.WriteHeader(400)
				return
			}

			mediaType, params, err :=
				mime.ParseMediaType(
					r.Header.Get("Content-Type"),
				)

			if err != nil ||
				mediaType != "multipart/related" {
				t.Error("invalid multipart type")
				w.WriteHeader(400)
				return
			}

			reader := multipart.NewReader(
				r.Body, params["boundary"],
			)

			first, err := reader.NextPart()

			if err != nil {
				t.Error(err)
				w.WriteHeader(400)
				return
			}

			var metadata map[string]string

			err = json.NewDecoder(first).Decode(
				&metadata,
			)

			if err != nil ||
				metadata["name"] !=
					r.URL.Query().Get("name") ||
				metadata["contentType"] != "image/jpeg" {
				t.Error("invalid metadata")
				w.WriteHeader(400)
				return
			}

			second, err := reader.NextPart()

			if err != nil {
				t.Error(err)
				w.WriteHeader(400)
				return
			}

			data, err := io.ReadAll(second)

			if err != nil ||
				!bytes.Equal(data, encoded.Bytes()) {
				t.Error("invalid photo content")
				w.WriteHeader(400)
				return
			}

			json.NewEncoder(w).Encode(
				map[string]string{
					"name":           metadata["name"],
					"bucket":         "family-gift-174ff.appspot.com",
					"contentType":    "image/jpeg",
					"downloadTokens": "test-token",
				},
			)
		}),
	)

	defer server.Close()

	result, err := uploadPhoto(
		context.Background(),
		server.Client(),
		server.URL,
		encoded.Bytes(),
	)

	if err != nil {
		t.Fatal(err)
	}

	u, err := url.Parse(result)

	if err != nil ||
		u.Query().Get("alt") != "media" ||
		u.Query().Get("token") != "test-token" {
		t.Fatal("invalid download URL")
	}
}

func TestPhotoUploadDenied(t *testing.T) {
	var encoded bytes.Buffer

	err := jpeg.Encode(
		&encoded,
		image.NewRGBA(image.Rect(0, 0, 2, 2)),
		nil,
	)

	if err != nil {
		t.Fatal(err)
	}

	server := httptest.NewServer(
		http.HandlerFunc(func(
			w http.ResponseWriter,
			r *http.Request,
		) {
			w.WriteHeader(http.StatusForbidden)
		}),
	)

	defer server.Close()

	result, err := uploadPhoto(
		context.Background(),
		server.Client(),
		server.URL,
		encoded.Bytes(),
	)

	if err == nil || result != "" {
		t.Fatal("denied upload must not succeed")
	}
}
