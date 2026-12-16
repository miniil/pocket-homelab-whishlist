package server

import (
	"testing"
	"time"
)

func TestFamilyGiftConflictLimiter(t *testing.T) {
	var limiter familyGiftConflictLimiter

	now := time.Now()

	if !limiter.allow(1, "photo", now) {
		t.Fatal("first conflict must be logged")
	}

	if limiter.allow(
		1, "photo", now.Add(time.Second),
	) {
		t.Fatal("duplicate conflict must be suppressed")
	}

	if !limiter.allow(
		2, "photo", now.Add(time.Second),
	) {
		t.Fatal("different wish must be independent")
	}

	if !limiter.allow(
		1, "price", now.Add(2*time.Second),
	) {
		t.Fatal("changed conflict must be logged")
	}

	if limiter.allow(
		1, "price", now.Add(3*time.Second),
	) {
		t.Fatal("changed conflict must not repeat")
	}

	later := now.Add(6 * time.Minute)

	if !limiter.allow(1, "price", later) {
		t.Fatal("periodic reminder must be logged")
	}

	limiter.clear(1)

	if !limiter.allow(
		1, "price", later.Add(time.Second),
	) {
		t.Fatal("resolved conflict must reset limiter")
	}
}
