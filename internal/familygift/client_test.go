package familygift

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func testClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	return &Client{
		baseURL:    server.URL,
		httpClient: server.Client(),
	}
}

func TestRefreshTokens(t *testing.T) {
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" ||
			r.URL.Path != "/auth/refreshAuthToken" ||
			r.Header.Get("refreshToken") != "test-refresh" {
			t.Error("Invalid refresh request")
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		fmt.Fprint(w, `{
"token":"new-access",
"refreshToken":"new-refresh"
}`)
	})

	tokens, err := client.RefreshTokens(
		context.Background(),
		"test-refresh",
	)

	if err != nil {
		t.Fatal(err)
	}

	if tokens.Token != "new-access" ||
		tokens.RefreshToken != "new-refresh" {
		t.Fatal("Unexpected tokens")
	}
}

func TestGetMyGifts(t *testing.T) {
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" ||
			r.URL.Path != "/api/v2/me/gifts" ||
			r.Header.Get("token") != "test-access" {
			t.Error("Invalid gifts request")
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		fmt.Fprint(w, `[
{"id":123,"name":"Test gift","price":31.04}
]`)
	})

	gifts, err := client.GetMyGifts(
		context.Background(),
		"test-access",
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(gifts) != 1 ||
		gifts[0].ID != 123 ||
		gifts[0].Price != 31.04 {
		t.Fatal("Unexpected gifts")
	}
}

func TestGetHouse(t *testing.T) {
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" ||
			r.URL.Path != "/house/getById" ||
			r.URL.Query().Get("houseId") != "123" ||
			r.Header.Get("token") != "test-access" {
			t.Error("Invalid house request")
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		fmt.Fprint(w, `{
"id":123,
"name":"Test house",
"users":[{"id":456,"username":"Test user"}]
}`)
	})

	house, err := client.GetHouse(
		context.Background(),
		"test-access",
		123,
	)

	if err != nil {
		t.Fatal(err)
	}

	if house.ID != 123 || len(house.Users) != 1 {
		t.Fatal("Unexpected house")
	}
}

func TestGetGiftInfosFromURL(t *testing.T) {
	productURL := "https://example.com/product"

	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" ||
			r.URL.Path != "/getGiftInfosFromUrl" ||
			r.Header.Get("token") != "test-access" {
			t.Error("Invalid product request")
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		var payload map[string]string

		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil ||
			payload["url"] != productURL {
			t.Error("Invalid payload")
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		fmt.Fprint(w, `{
"name":"Test product",
"price":"11.90",
"imageUrl":"https://example.com/image.jpg",
"isEmpty":false
}`)
	})

	product, err := client.GetGiftInfosFromURL(
		context.Background(),
		"test-access",
		productURL,
	)

	if err != nil {
		t.Fatal(err)
	}

	if product.Name != "Test product" ||
		product.Price != "11.90" ||
		product.IsEmpty {
		t.Fatal("Unexpected product")
	}
}

func TestUnauthorized(t *testing.T) {
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	})

	_, err := client.GetMyGifts(
		context.Background(),
		"expired-token",
	)

	if err == nil || err.Error() != "familygift: HTTP 401" {
		t.Fatalf("Expected HTTP 401, got %v", err)
	}
}
