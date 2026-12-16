package familygift

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
)

type GiftParticipation struct {
	Amount            float64 `json:"amount"`
	ParticipationType int     `json:"participationType"`
	User              User    `json:"user"`
}

// Private API response. Never sent directly to Pocket.
type reservationWireGift struct {
	Gift

	PriceLeft      *float64             `json:"priceLeft"`
	Participations *[]GiftParticipation `json:"participations"`
	Hidden         json.RawMessage      `json:"__THESE__ARENT__THE_GIFTS__YOU__ARE__LOOKING__FOR__"`
}

type ReservationStatus struct {
	State      string `json:"state"`
	PriceCents int64  `json:"price_cents"`
}

// Public response, without raw participation details.
type ReservationGift struct {
	Gift
	Reservation ReservationStatus `json:"reservation"`
}

var ErrReservationConflict = errors.New(
	"familygift: reservation conflict",
)

func reservationStatus(
	gift reservationWireGift,
	ownID int64,
) ReservationStatus {
	result := ReservationStatus{
		State: "unknown",
	}

	if ownID <= 0 ||
		gift.Owner.ID <= 0 ||
		gift.Owner.ID == ownID ||
		len(gift.Hidden) > 0 ||
		gift.Participations == nil {
		return result
	}

	mine := false
	other := false

	for _, participation := range *gift.Participations {
		if participation.ParticipationType == 0 {
			continue
		}

		if participation.User.ID <= 0 {
			return result
		}

		if participation.User.ID == ownID {
			if participation.ParticipationType != 2 || mine {
				result.State = "unsupported"
				return result
			}

			mine = true
		} else {
			other = true
		}
	}

	if mine {
		result.State = "mine"
		return result
	}

	if other {
		result.State = "taken"
		return result
	}

	if gift.CanBeTakenMultipleTime ||
		gift.Price <= 0 ||
		gift.Price > 1e9 ||
		math.IsNaN(gift.Price) ||
		math.IsInf(gift.Price, 0) {
		result.State = "unsupported"
		return result
	}

	if gift.PriceLeft == nil ||
		math.IsNaN(*gift.PriceLeft) ||
		math.IsInf(*gift.PriceLeft, 0) ||
		*gift.PriceLeft < 0 ||
		*gift.PriceLeft > 1e9 {
		return result
	}

	result.PriceCents = int64(
		math.Round(gift.Price * 100),
	)

	if result.PriceCents <= 0 ||
		int64(math.Round(*gift.PriceLeft*100)) !=
			result.PriceCents {
		result.State = "taken"
		return result
	}

	result.State = "available"
	return result
}

func (m *SessionManager) readReservationGifts(
	ctx context.Context,
	userID, targetID int64,
) (string, int64, []reservationWireGift, error) {
	token, err := m.AccessToken(ctx, userID)
	if err != nil {
		return "", 0, nil, err
	}

	claims, err := ParseJWT(token)
	if err != nil {
		return "", 0, nil, err
	}

	ownID, err := claims.UserID()
	if err != nil {
		return "", 0, nil, err
	}

	// Do not access reservation details for own gifts.
	if ownID == targetID || targetID <= 0 {
		return "", 0, nil, ErrMemberNotAllowed
	}

	houses, err := m.client.GetMyHouses(ctx, token)
	if err != nil {
		return "", 0, nil, err
	}

	sharedHouses := map[int64]bool{}

	for _, house := range houses {
		for _, member := range house.Users {
			if member.ID == targetID {
				sharedHouses[house.ID] = true
			}
		}
	}

	if len(sharedHouses) == 0 {
		return "", 0, nil, ErrMemberNotAllowed
	}

	gifts := []reservationWireGift{}

	err = m.client.request(
		ctx,
		http.MethodGet,
		fmt.Sprintf("/api/v2/users/%d/gifts", targetID),
		"token",
		token,
		nil,
		&gifts,
	)

	if err != nil {
		return "", 0, nil, err
	}

	allowed := []reservationWireGift{}

	for _, gift := range gifts {
		if gift.Owner.ID != targetID {
			continue
		}

		for _, house := range gift.ListHouseVisible {
			if sharedHouses[house.ID] {
				allowed = append(allowed, gift)
				break
			}
		}
	}

	return token, ownID, allowed, nil
}

func (m *SessionManager) ReservationGifts(
	ctx context.Context,
	userID, targetID int64,
) ([]ReservationGift, error) {
	_, ownID, gifts, err :=
		m.readReservationGifts(ctx, userID, targetID)

	if err != nil {
		return nil, err
	}

	result := []ReservationGift{}

	for _, gift := range gifts {
		result = append(result, ReservationGift{
			Gift:        gift.Gift,
			Reservation: reservationStatus(gift, ownID),
		})
	}

	return result, nil
}

func (m *SessionManager) ChangeReservation(
	ctx context.Context,
	userID, targetID, giftID int64,
	action string,
	expectedPrice int64,
) (ReservationStatus, error) {
	var empty ReservationStatus

	token, ownID, gifts, err :=
		m.readReservationGifts(ctx, userID, targetID)

	if err != nil {
		return empty, err
	}

	var gift *reservationWireGift

	for i := range gifts {
		if gifts[i].ID == giftID {
			gift = &gifts[i]
			break
		}
	}

	if gift == nil {
		return empty, ErrMemberNotAllowed
	}

	status := reservationStatus(*gift, ownID)

	kind := 0
	amount := 0.0

	switch action {
	case "reserve":
		if status.State != "available" ||
			status.PriceCents != expectedPrice {
			return status, ErrReservationConflict
		}

		kind = 2
		amount = float64(status.PriceCents) / 100

	case "cancel":
		if status.State != "mine" {
			return status, ErrReservationConflict
		}

	default:
		return empty, ErrReservationConflict
	}

	payload := map[string]any{
		"giftId":            giftID,
		"participationType": kind,
		"amount":            amount,
	}

	err = m.client.request(
		ctx,
		http.MethodPost,
		"/participateToAGift",
		"token",
		token,
		payload,
		nil,
	)

	if err != nil {
		return empty, err
	}

	// Confirm with a fresh remote read.
	updated, err := m.ReservationGifts(
		ctx, userID, targetID,
	)

	if err != nil {
		return empty, err
	}

	for _, item := range updated {
		if item.ID != giftID {
			continue
		}

		confirmed := item.Reservation

		if action == "reserve" &&
			confirmed.State != "mine" {
			return confirmed, ErrReservationConflict
		}

		if action == "cancel" &&
			confirmed.State != "available" &&
			confirmed.State != "taken" {
			return confirmed, ErrReservationConflict
		}

		return confirmed, nil
	}

	return empty, ErrReservationConflict
}
