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

type CampAccess struct {
	Suspended, Closed, Linked bool
}

type Principal struct {
	CampAccess     `json:"-"`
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
