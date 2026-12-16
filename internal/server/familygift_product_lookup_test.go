package server

import (
	"testing"

	"github.com/abjelosevic88/pocket-homelab-wishlist/internal/familygift"
)

func TestFamilyGiftLookupURL(t *testing.T) {
	cases := []struct {
		input    string
		expected string
	}{
		{
			"https://www.amazon.com.be/dp/B07QRG29D7?tag=test",
			"https://www.amazon.com.be/dp/B07QRG29D7",
		},
		{
			"https://amazon.com.be/product-name/dp/B07QRG29D7/ref=test",
			"https://www.amazon.com.be/dp/B07QRG29D7",
		},
		{
			"https://www.amazon.com.be/gp/product/B07QRG29D7",
			"https://www.amazon.com.be/dp/B07QRG29D7",
		},
		{
			"https://www.amazon.fr/dp/B07QRG29D7",
			"",
		},
		{
			"https://amazon.com.be.example.org/dp/B07QRG29D7",
			"",
		},
		{
			"https://127.0.0.1/dp/B07QRG29D7",
			"",
		},
		{
			"https://user:password@amazon.com.be/dp/B07QRG29D7",
			"",
		},
		{
			"https://amazon.com.be:8080/dp/B07QRG29D7",
			"",
		},
		{
			"https://www.amazon.com.be/",
			"",
		},
	}

	for _, tc := range cases {
		got := familyGiftLookupURL(tc.input)

		if got != tc.expected {
			t.Errorf(
				"lookup URL = %q; expected %q",
				got, tc.expected,
			)
		}
	}
}

func TestFamilyGiftProductMapping(t *testing.T) {
	original :=
		"https://www.amazon.com.be/dp/B07QRG29D7"

	p := familyGiftProductToPocket(
		original,
		&familygift.Product{
			Name:          "Test product",
			Price:         "11,90",
			ImageURL:      "https://example.com/image.jpg",
			URL:           "https://example.com/affiliate",
			AffiliatedURL: "https://example.com/affiliate",
		},
	)

	if p == nil {
		t.Fatal("missing mapped product")
	}

	if p.Title != "Test product" ||
		p.Price != "11.90" ||
		p.Currency != "EUR" ||
		p.URL != original ||
		p.Image != "https://example.com/image.jpg" {
		t.Fatal("invalid mapped product")
	}
}

func TestFamilyGiftEmptyProduct(t *testing.T) {
	original :=
		"https://www.amazon.com.be/dp/B07QRG29D7"

	for _, result := range []*familygift.Product{
		nil,
		&familygift.Product{IsEmpty: true},
		&familygift.Product{Name: ""},
	} {
		if familyGiftProductToPocket(
			original, result,
		) != nil {
			t.Fatal("empty product must be ignored")
		}
	}
}

func TestFamilyGiftInvalidPrice(t *testing.T) {
	p := familyGiftProductToPocket(
		"https://www.amazon.com.be/dp/B07QRG29D7",
		&familygift.Product{
			Name:  "Test product",
			Price: "-20",
		},
	)

	if p == nil || p.Price != "" {
		t.Fatal("invalid price must be ignored")
	}
}
