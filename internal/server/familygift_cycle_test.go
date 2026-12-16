package server

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/abjelosevic88/pocket-homelab-wishlist/internal/familygift"
)

func TestFamilyGiftCycleCache(t *testing.T) {
	target := familyGiftSyncView{
		OwnerID:      1,
		FamilyGiftID: 10,
		ListID:       100,
	}

	cache := &familyGiftCycleCache{
		scope: target.key(),
	}

	calls := 0

	loader := func(
		ctx context.Context,
		uid int64,
	) (int64, []familygift.Gift, error) {
		calls++

		if uid != 1 {
			t.Fatal("unexpected user")
		}

		return 10, []familygift.Gift{
			{ID: 500},
		}, nil
	}

	ctx := context.Background()

	for i := 0; i < 2; i++ {
		id, gifts, err :=
			cache.read(ctx, target, loader)

		if err != nil ||
			id != 10 ||
			len(gifts) != 1 ||
			gifts[0].ID != 500 {
			t.Fatal("unexpected cached result")
		}
	}

	if calls != 1 {
		t.Fatal("duplicate API call")
	}

	// Expired entries must be refreshed.
	cache.fetchedAt = time.Now().Add(
		-familyGiftCycleMaxAge - time.Second,
	)

	_, _, err := cache.read(ctx, target, loader)

	if err != nil || calls != 2 {
		t.Fatal("expired cache was not refreshed")
	}

	// A different list must not reuse the entry.
	otherList := target
	otherList.ListID = 200

	_, _, err = cache.read(ctx, otherList, loader)

	if err != nil || calls != 3 {
		t.Fatal("list isolation failed")
	}

	// A new cycle must start with an empty cache.
	newCtx := newFamilyGiftCycle(ctx, target)

	next, ok := newCtx.Value(
		familyGiftCycleContextKey{},
	).(*familyGiftCycleCache)

	if !ok || next == cache || next.gifts != nil {
		t.Fatal("new cycle must not reuse old cache")
	}
}

func TestFamilyGiftCycleAccountIsolation(t *testing.T) {
	target := familyGiftSyncView{
		OwnerID:      1,
		FamilyGiftID: 10,
		ListID:       100,
	}

	cache := &familyGiftCycleCache{
		scope: target.key(),
		ownID: 10,
		gifts: []familygift.Gift{
			{ID: 500},
		},
		fetchedAt: time.Now(),
	}

	other := familyGiftSyncView{
		OwnerID:      2,
		FamilyGiftID: 20,
		ListID:       200,
	}

	calls := 0

	loader := func(
		ctx context.Context,
		uid int64,
	) (int64, []familygift.Gift, error) {
		calls++

		if uid != 2 {
			t.Fatal("incorrect account")
		}

		return 20, []familygift.Gift{
			{ID: 600},
		}, nil
	}

	id, gifts, err := cache.read(
		context.Background(),
		other,
		loader,
	)

	if err != nil ||
		calls != 1 ||
		id != 20 ||
		len(gifts) != 1 ||
		gifts[0].ID != 600 {
		t.Fatal("account isolation failed")
	}

	if cache.ownID != 10 ||
		cache.gifts[0].ID != 500 {
		t.Fatal("other account modified cache")
	}
}

func TestFamilyGiftCycleFailedRead(t *testing.T) {
	target := familyGiftSyncView{
		OwnerID:      1,
		FamilyGiftID: 10,
		ListID:       100,
	}

	cache := &familyGiftCycleCache{
		scope: target.key(),
	}

	calls := 0

	loader := func(
		ctx context.Context,
		uid int64,
	) (int64, []familygift.Gift, error) {
		calls++

		return 0, nil, errors.New("test API failure")
	}

	for i := 0; i < 2; i++ {
		_, _, err := cache.read(
			context.Background(),
			target,
			loader,
		)

		if err == nil {
			t.Fatal("expected API error")
		}
	}

	if calls != 2 || cache.gifts != nil {
		t.Fatal("failed requests must not be cached")
	}
}

func TestFamilyGiftCycleCancelled(t *testing.T) {
	target := familyGiftSyncView{
		OwnerID:      1,
		FamilyGiftID: 10,
		ListID:       100,
	}

	cache := &familyGiftCycleCache{
		scope:     target.key(),
		ownID:     10,
		gifts:     []familygift.Gift{},
		fetchedAt: time.Now(),
	}

	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	cancel()

	loader := func(
		context.Context,
		int64,
	) (int64, []familygift.Gift, error) {
		t.Fatal("cancelled cycle must not call API")
		return 0, nil, nil
	}

	_, _, err := cache.read(
		ctx, target, loader,
	)

	if !errors.Is(err, context.Canceled) {
		t.Fatal("cancelled cache must not return data")
	}
}
