package familygift

import "testing"

func TestPriorityFromRate(t *testing.T) {
	expected := []int{1, 1, 1, 2, 2, 3}

	for rate, want := range expected {
		if got := PriorityFromRate(&rate); got != want {
			t.Errorf(
				"rate %d: got %d, want %d",
				rate, got, want,
			)
		}
	}

	if PriorityFromRate(nil) != 1 {
		t.Error("nil rate must map to low priority")
	}

	invalid := 6

	if PriorityFromRate(&invalid) != 0 {
		t.Error("invalid rate must not be synchronized")
	}
}

func TestRateForPriority(t *testing.T) {
	expected := map[int]int{
		1: 1,
		2: 3,
		3: 5,
	}

	for priority, want := range expected {
		rate := RateForPriority(priority)

		if rate == nil || *rate != want {
			t.Errorf("invalid rate for priority %d", priority)
		}

		if PriorityFromRate(rate) != priority {
			t.Errorf("round trip failed for priority %d", priority)
		}
	}
}
