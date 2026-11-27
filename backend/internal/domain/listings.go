package domain

import "github.com/google/uuid"

type Listing struct {
	ID          uuid.UUID
	OwnerID     uuid.UUID
	Title       string
	Description string
	Amount      int64
	Status      string
}
