package domain

import "github.com/google/uuid"

type Offer struct {
	ID           uuid.UUID
	OrderID      uuid.UUID
	FreelancerID uuid.UUID
	Message      string
	Amount       int64
	Status       string
}
