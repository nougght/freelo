package domain

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID           uuid.UUID
	Email        string
	PasswordHash string
	Profile      UserProfile `db:"-"` // stored in user_profiles, filled by the service
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type UserProfile struct {
	UserID            uuid.UUID
	Username          string
	DisplayName       string
	ClientRatingAvg   *float64
	ClientRatingCount int64
}

type FreelanceProfile struct {
	UserID          uuid.UUID
	BioShort        *string
	Bio             *string
	RatingAvg       float64
	RatingCount     int64
	OrdersCompleted int64
	CreatedAt       time.Time
	UpdatedAt       time.Time
}
