package model

import "time"

type PaymentStatus string

const (
	Pending    PaymentStatus = "PENDING"
	Processing PaymentStatus = "PROCESSING"
	Succeeded  PaymentStatus = "SUCCEEDED"
	Failed     PaymentStatus = "FAILED"
)

type Payment struct {
	ID        string
	Amount    int64
	Currency  string
	Status    PaymentStatus
	CreatedAt time.Time
}

func CanTransition(from, to PaymentStatus) bool {
	switch from {
	case Pending:
		return to == Processing ||
			to == Failed

	case Processing:
		return to == Succeeded ||
			to == Failed

	default:
		return false
	}
}
