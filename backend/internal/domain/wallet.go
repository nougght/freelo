package domain

import (
	"time"

	"github.com/google/uuid"
)

type Wallet struct {
	Available int64
	Reserved  int64
}

type WalletEntry struct {
	ID        uuid.UUID
	DealID    *uuid.UUID
	Kind      string
	Amount    int64
	CreatedAt time.Time
}

type Notification struct {
	ID        uuid.UUID
	ActorID   uuid.UUID
	Kind      string
	Subject   string
	TargetID  uuid.UUID
	CreatedAt time.Time
	ReadAt    *time.Time
}
