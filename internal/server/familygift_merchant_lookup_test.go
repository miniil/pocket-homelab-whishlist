package server

import (
	"testing"

	"github.com/abjelosevic88/pocket-homelab-wishlist/internal/product"
)

func TestFamilyGiftMerchantLookupURLs(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{
			"https://shop.xgorobot.com/products/rig-hover?variant=49249945780475",
			"https://shop.xgorobot.com/products/rig-hover?variant=49249945780475",
		},
		{
			"https://www.amazon.com.be/dp/B00MOIFXA8?tag=test",
			"https://www.amazon.com.be/dp/B00MOIFXA8",
		},
		{
			"https://www.amazon.de/dp/B00MOIFXA8",
			"https://www.amazon.de/dp/B00MOIFXA8",
		},
		{
			"https://shop.example.com/product#details",
			"https://shop.example.com/product",
		},
		{"http://shop.example.com/product", ""},
		{"https://localhost/product", ""},
		{"https://nas.local/product", ""},
		{"https://192.168.1.1/product", ""},
		{"https://127.0.0.1/product", ""},
		{"https://192.168.1/product", ""},
		{"https://user:pass@shop.example.com/product", ""},
		{"https://shop.example.com:8443/product", ""},
		{"https://shop.example.com/product?token=secret", ""},
	}

	for _, tc := range cases {
		got := familyGiftMerchantLookupURL(tc.input)
		if got != tc.want {
			t.Errorf(
				"lookupURL(%q) = %q; want %q",
				tc.input, got, tc.want,
			)
		}
	}
}

func TestFamilyGiftMergeMerchantProduct(t *testing.T) {
	native := &product.Product{
		Title:    "Native title",
		Price:    "99.95",
		Currency: "EUR",
	}

	fallback := &product.Product{
		Title:    "Family Gift title",
		Price:    "109.95",
		Currency: "EUR",
		Image:    "https://shop.example.com/image.jpg",
		Store:    "Example",
		URL:      "https://shop.example.com/product?variant=1",
	}

	merged, improved := familyGiftMergeProduct(native, fallback)

	if !improved {
		t.Fatal("Expected improved metadata")
	}

	if merged.Title != native.Title ||
		merged.Price != native.Price ||
		merged.Currency != native.Currency {
		t.Fatal("Native metadata was overwritten")
	}

	if merged.Image != fallback.Image ||
		merged.Store != fallback.Store ||
		merged.URL != fallback.URL {
		t.Fatal("Missing Family Gift metadata")
	}

	if native.Image != "" {
		t.Fatal("Native product was unexpectedly modified")
	}
}

func TestFamilyGiftMergeMerchantProductWithoutNative(t *testing.T) {
	fallback := &product.Product{
		Title:    "Family Gift title",
		Price:    "25.50",
		Currency: "EUR",
	}

	merged, improved :=
		familyGiftMergeProduct(nil, fallback)

	if !improved || merged != fallback {
		t.Fatal("Expected Family Gift product")
	}
}

func TestFamilyGiftMergeMerchantCurrencyProtection(t *testing.T) {
	native := &product.Product{
		Title:    "Product",
		Currency: "USD",
	}

	fallback := &product.Product{
		Title:    "Product",
		Currency: "EUR",
		Price:    "100",
	}

	merged, improved :=
		familyGiftMergeProduct(native, fallback)

	if improved ||
		merged.Price != "" ||
		merged.Currency != "USD" {
		t.Fatal("Mismatched currencies must not be merged")
	}
}

func TestFamilyGiftMerchantPlaceholderTitle(t *testing.T) {
	native := &product.Product{
		Title: "Just a moment...",
	}

	fallback := &product.Product{
		Title: "RIG Hover",
	}

	merged, improved :=
		familyGiftMergeProduct(native, fallback)

	if !improved || merged.Title != "RIG Hover" {
		t.Fatal("Placeholder title was not replaced")
	}
}
