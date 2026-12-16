package server

import (
	"context"
	"time"

	"github.com/abjelosevic88/pocket-homelab-wishlist/internal/familygift"
)

const familyGiftCycleMaxAge = 3 * time.Second

type familyGiftCycleContextKey struct{}

type familyGiftCycleCache struct {
	scope     familyGiftScopeKey
	fetchedAt time.Time
	ownID     int64
	gifts     []familygift.Gift
}

type familyGiftGiftLoader func(
	context.Context,
	int64,
) (int64, []familygift.Gift, error)

func newFamilyGiftCycle(
	ctx context.Context,
	target familyGiftSyncView,
) context.Context {
	return context.WithValue(
		ctx,
		familyGiftCycleContextKey{},
		&familyGiftCycleCache{
			scope: target.key(),
		},
	)
}

// Only the sequential synchronization worker uses
// this cache. It never survives the current list cycle.
func (c *familyGiftCycleCache) read(
	ctx context.Context,
	target familyGiftSyncView,
	loader familyGiftGiftLoader,
) (int64, []familygift.Gift, error) {
	if err := ctx.Err(); err != nil {
		return 0, nil, err
	}

	if c == nil || c.scope != target.key() {
		return loader(ctx, target.OwnerID)
	}

	if c.gifts != nil &&
		c.ownID == target.FamilyGiftID &&
		time.Since(c.fetchedAt) < familyGiftCycleMaxAge {
		return c.ownID, c.gifts, nil
	}

	// Never keep a stale response if refresh fails.
	c.gifts = nil
	c.ownID = 0
	c.fetchedAt = time.Time{}

	ownID, gifts, err :=
		loader(ctx, target.OwnerID)

	if err != nil {
		return ownID, gifts, err
	}

	if gifts != nil &&
		ownID == target.FamilyGiftID &&
		ctx.Err() == nil {

		c.ownID = ownID
		c.gifts = gifts
		c.fetchedAt = time.Now()
	}

	return ownID, gifts, nil
}

func (s *Server) familyGiftCycleGifts(
	ctx context.Context,
	target familyGiftSyncView,
) (int64, []familygift.Gift, error) {
	cache, _ := ctx.Value(
		familyGiftCycleContextKey{},
	).(*familyGiftCycleCache)

	return cache.read(
		ctx,
		target,
		s.familyGift.GetOwnGifts,
	)
}
