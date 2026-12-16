package server

import (
	"context"
	"errors"
	"net"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/abjelosevic88/pocket-homelab-wishlist/internal/familygift"
	"github.com/abjelosevic88/pocket-homelab-wishlist/internal/product"
)

var familyGiftAmazonASIN = regexp.MustCompile(
	"(^|/)(dp|gp/product)/([A-Za-z0-9]{10})(/|$)",
)

var familyGiftDecimalPrice = regexp.MustCompile(
	"^[0-9]+([.,][0-9]{1,2})?$",
)

func familyGiftLookupURL(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))

	if err != nil ||
		u.Scheme != "https" ||
		u.User != nil ||
		u.Port() != "" {
		return ""
	}

	host := strings.ToLower(u.Host)

	if host != "amazon.com.be" &&
		host != "www.amazon.com.be" {
		return ""
	}

	match := familyGiftAmazonASIN.FindStringSubmatch(
		u.Path,
	)

	if len(match) != 5 {
		return ""
	}

	return "https://www.amazon.com.be/dp/" +
		strings.ToUpper(match[3])
}

func familyGiftMerchantLookupURL(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))

	if err != nil ||
		u.Scheme != "https" ||
		u.User != nil ||
		u.Port() != "" ||
		u.Opaque != "" {
		return ""
	}

	host := strings.ToLower(
		strings.TrimSuffix(u.Hostname(), "."),
	)

	if host == "" ||
		!strings.Contains(host, ".") ||
		net.ParseIP(host) != nil {
		return ""
	}

	for _, suffix := range []string{
		".localhost",
		".local",
		".internal",
		".lan",
		".home",
		".arpa",
		".test",
		".invalid",
		".onion",
		".corp",
	} {
		if strings.HasSuffix(host, suffix) {
			return ""
		}
	}

	labels := strings.Split(host, ".")
	last := labels[len(labels)-1]

	if strings.Trim(last, "0123456789") == "" {
		return ""
	}

	// Reject URLs containing obvious credentials.
	for key := range u.Query() {
		switch strings.ToLower(key) {
		case "token", "access_token", "refresh_token",
			"password", "session", "sessionid",
			"authorization", "signature",
			"api_key", "apikey":
			return ""
		}
	}

	if normalized := familyGiftLookupURL(raw); normalized != "" {
		return normalized
	}

	// Keep product variant and other useful parameters.
	u.Fragment = ""

	return u.String()
}

func familyGiftUsableProductTitle(value string) bool {
	title := strings.TrimSpace(value)

	if title == "" || len(title) > 300 {
		return false
	}

	lower := strings.ToLower(title)

	for _, placeholder := range []string{
		"access denied",
		"just a moment",
		"attention required",
		"robot check",
		"403 forbidden",
		"404 not found",
		"captcha",
		"service unavailable",
		"internal server error",
	} {
		if strings.Contains(lower, placeholder) {
			return false
		}
	}

	return true
}

func familyGiftMergeProduct(
	native *product.Product,
	fallback *product.Product,
) (*product.Product, bool) {
	if fallback == nil {
		return native, false
	}

	if native == nil {
		return fallback, true
	}

	merged := *native
	improved := false

	if !familyGiftUsableProductTitle(merged.Title) &&
		familyGiftUsableProductTitle(fallback.Title) {
		merged.Title = fallback.Title
		improved = true
	}

	if strings.TrimSpace(merged.Image) == "" &&
		fallback.Image != "" {
		merged.Image = fallback.Image
		improved = true
	}

	if strings.TrimSpace(merged.Price) == "" &&
		fallback.Price != "" &&
		(merged.Currency == "" ||
			strings.EqualFold(merged.Currency, fallback.Currency)) {
		merged.Price = fallback.Price
		merged.Currency = fallback.Currency
		improved = true
	}

	if strings.TrimSpace(merged.Store) == "" &&
		fallback.Store != "" {
		merged.Store = fallback.Store
		improved = true
	}

	if improved {
		merged.URL = fallback.URL
	}

	return &merged, improved
}

func familyGiftProductToPocket(
	rawURL string,
	result *familygift.Product,
) *product.Product {
	if result == nil ||
		result.IsEmpty ||
		familyGiftMerchantLookupURL(rawURL) == "" {
		return nil
	}

	title := strings.TrimSpace(result.Name)

	if title == "" || len(title) > 300 {
		return nil
	}

	price := strings.TrimSpace(result.Price)

	if familyGiftDecimalPrice.MatchString(price) {
		price = strings.ReplaceAll(price, ",", ".")

		value, err := strconv.ParseFloat(price, 64)

		if err != nil || value < 0 || value > 1e9 {
			price = ""
		}
	} else {
		price = ""
	}

	return &product.Product{
		URL:      strings.TrimSpace(rawURL),
		Title:    title,
		Image:    familyGiftSafeURL(result.ImageURL),
		Store:    product.StoreName(rawURL),
		Price:    price,
		Currency: "EUR",
	}
}

func (s *Server) fetchProductWithFamilyGift(
	ctx context.Context,
	rawURL string,
) (*product.Product, error) {
	uid := actorID(ctx)
	lookupURL := familyGiftMerchantLookupURL(rawURL)

	if s.familyGift == nil ||
		uid <= 0 ||
		ctx.Value(linkAppKey) != nil ||
		lookupURL == "" {
		return s.fetch.Fetch(ctx, rawURL)
	}

	account, err := s.store.GetFamilyGiftAccount(
		ctx, uid,
	)

	if err != nil ||
		!account.ProductLookupEnabled {
		return s.fetch.Fetch(ctx, rawURL)
	}

	nativeCtx, cancel := context.WithTimeout(
		ctx, 8*time.Second,
	)

	page, nativeErr := s.fetch.Fetch(
		nativeCtx, rawURL,
	)

	cancel()

	if nativeErr == nil &&
		page != nil &&
		familyGiftUsableProductTitle(page.Title) &&
		strings.TrimSpace(page.Price) != "" &&
		strings.TrimSpace(page.Image) != "" {
		return page, nil
	}

	if ctx.Err() != nil ||
		errors.Is(nativeErr, product.ErrBlocked) {
		return page, nativeErr
	}

	if _, err := product.CheckURL(lookupURL); err != nil {
		return page, nativeErr
	}

	s.log.Info(
		"Family Gift product lookup fallback",
		"user_id", uid,
	)

	fallbackCtx, fallbackCancel :=
		context.WithTimeout(ctx, 10*time.Second)

	defer fallbackCancel()

	result, err := s.familyGift.LookupProduct(
		fallbackCtx, uid, lookupURL,
	)

	if err != nil {
		s.log.Warn(
			"Family Gift product lookup failed",
			"user_id", uid,
		)

		return page, nativeErr
	}

	fallback := familyGiftProductToPocket(
		rawURL, result,
	)

	merged, improved := familyGiftMergeProduct(page, fallback)

	if !improved {
		return page, nativeErr
	}

	s.log.Info(
		"Family Gift product lookup succeeded",
		"user_id", uid,
		"has_price", merged.Price != "",
		"has_image", merged.Image != "",
	)

	return merged, nil
}
