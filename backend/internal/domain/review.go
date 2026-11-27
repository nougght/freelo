package domain

import "github.com/google/uuid"

type Review struct {
	ID          uuid.UUID
	DealID      uuid.UUID
	ReviewerID  uuid.UUID
	RecipientID uuid.UUID
	Rating      int
	Comment     string
}

type Rating struct {
	Average float64
	Count   int
	Reviews []Review
}
