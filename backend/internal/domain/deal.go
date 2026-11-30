package domain

import "github.com/google/uuid"

type Deal struct {
	ID           uuid.UUID
	CustomerID   uuid.UUID
	FreelancerID uuid.UUID
	OrderID      *uuid.UUID
	Title        string
	Amount       int64
	Status       string
	Source       string
	Reviewed     bool
}
