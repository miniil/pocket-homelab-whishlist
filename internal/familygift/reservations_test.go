package familygift

import "testing"

func TestReservationStatus(t *testing.T) {
	remaining := 25.0
	participations := []GiftParticipation{}

	gift := reservationWireGift{
		Gift: Gift{
			Owner: User{ID: 2},
			Price: 25,
		},
		PriceLeft:      &remaining,
		Participations: &participations,
	}

	if s := reservationStatus(gift, 1); s.State != "available" ||
		s.PriceCents != 2500 {
		t.Fatalf("unexpected status: %+v", s)
	}

	participations = []GiftParticipation{
		{
			User:              User{ID: 1},
			ParticipationType: 2,
			Amount:            25,
		},
	}

	if reservationStatus(gift, 1).State != "mine" {
		t.Fatal("own reservation not detected")
	}

	participations[0].User.ID = 3

	if reservationStatus(gift, 1).State != "taken" {
		t.Fatal("other reservation not detected")
	}

	if reservationStatus(gift, 2).State != "unknown" {
		t.Fatal("owner reservation information exposed")
	}

	gift.Participations = nil

	if reservationStatus(gift, 1).State != "unknown" {
		t.Fatal("missing data must not imply availability")
	}
}

func TestHiddenReservation(t *testing.T) {
	remaining := 25.0
	participations := []GiftParticipation{}

	gift := reservationWireGift{
		Gift: Gift{
			Owner: User{ID: 2},
			Price: 25,
		},
		PriceLeft:      &remaining,
		Participations: &participations,
		Hidden:         []byte(`"hidden"`),
	}

	if reservationStatus(gift, 1).State != "unknown" {
		t.Fatal("hidden gift incorrectly marked available")
	}
}
