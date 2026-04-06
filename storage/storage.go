package storage

import (
	"payment-gateway/models"
	"strconv"
)

// Store holds a slice of payments and a counter for IDs
type Store struct {
	payments []models.Payment
	nextID   int
}

// NewStore creates and returns an empty Store
func NewStore() *Store {
	return &Store{
		payments: []models.Payment{},
		nextID:   1,
	}
}

// AddPayment adds a payment to the store, assigning a new ID and returns the updated payment
func (s *Store) AddPayment(p models.Payment) models.Payment {
	p.ID = strconv.Itoa(s.nextID)
	s.nextID++
	s.payments = append(s.payments, p)
	return p
}

// GetPayment finds a payment by ID
func (s *Store) GetPayment(id string) (models.Payment, bool) {
	for _, payment := range s.payments {
		if payment.ID == id {
			return payment, true
		}
	}
	return models.Payment{}, false
}

// ListPayments returns all payments
func (s *Store) ListPayments() []models.Payment {
	return s.payments
}

// UpdatePayment updates an existing payment by ID
func (s *Store) UpdatePayment(id string, updatedPayment models.Payment) bool {
	for i, payment := range s.payments {
		if payment.ID == id {
			s.payments[i] = updatedPayment
			return true
		}
	}
	return false
}
