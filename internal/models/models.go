package models

import (
	"github.com/google/uuid"
	"time"
)

const (
	RoleParticipant = "participant"
	RoleStaff       = "staff"
	RoleAdmin       = "admin"
)

type Principal struct {
	ActorID        uuid.UUID
	UserID         uuid.UUID
	Role           string
	SessionVersion int32
}

type TokenClaims struct {
	ExpiresAt      time.Time
	ViewAs         *uuid.UUID
	UserID         uuid.UUID
	SessionVersion int32
}

type AuditContext struct {
	RequestID string
	IPAddress string
}
