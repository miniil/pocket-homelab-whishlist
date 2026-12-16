package familygift

// PriorityFromRate maps Family Gift stars to Pocket priority.
// Zero indicates an unsupported remote value.
func PriorityFromRate(rate *int) int {
	if rate == nil {
		return 1
	}

	switch *rate {
	case 0, 1, 2:
		return 1
	case 3, 4:
		return 2
	case 5:
		return 3
	default:
		return 0
	}
}

// RateForPriority maps Pocket priority to Family Gift stars.
func RateForPriority(priority int) *int {
	var rate int

	switch priority {
	case 1:
		rate = 1
	case 2:
		rate = 3
	case 3:
		rate = 5
	default:
		return nil
	}

	return &rate
}
