package server

import "testing"

func TestFamilyGiftSyncOptions(t *testing.T) {
	for _, interval := range []int{
		15, 30, 60, 120, 300,
	} {
		options := familyGiftSyncOptions{
			Interval: interval,
		}

		if !options.valid() {
			t.Errorf("invalid interval %d", interval)
		}

		if options.enabled() {
			t.Fatal("default settings must be disabled")
		}
	}

	options := familyGiftSyncOptions{
		Interval: 1,
	}

	if options.valid() {
		t.Fatal("unsupported interval accepted")
	}

	options.Interval = 15
	options.Delete = true

	if options.valid() {
		t.Fatal("deletion requires update synchronization")
	}

	options.Update = true

	if !options.valid() || !options.enabled() {
		t.Fatal("valid settings rejected")
	}
}
