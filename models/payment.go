package models

import "time"

// PaymentStatus represents the status of a payment
type PaymentStatus string

const (
	StatusPending    PaymentStatus = "pending"
	StatusAuthorized PaymentStatus = "authorized"
	StatusCaptured   PaymentStatus = "captured"
	StatusRefunded   PaymentStatus = "refunded"
	StatusFailed     PaymentStatus = "failed"
)

// Payment represents a payment transaction
type Payment struct {
	ID        string        `json:"id"`
	Amount    int64         `json:"amount"`    // Amount in cents
	Currency  string        `json:"currency"`
	Status    PaymentStatus `json:"status"`
	CreatedAt time.Time     `json:"created_at"`
}