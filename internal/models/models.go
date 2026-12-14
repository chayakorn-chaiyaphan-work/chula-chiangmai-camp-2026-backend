package models

import "github.com/google/uuid"

const (
	RoleParticipant = "participant"
	RoleStaff       = "staff"
	RoleAdmin       = "admin"

	BuddyScopeParticipant = "participant"
	BuddyScopeStaff       = "staff"
)

type Principal struct {
	ActorID        uuid.UUID
	UserID         uuid.UUID
	Role           string
	SessionVersion int32
}

type TokenClaims struct {
	ViewAs         *uuid.UUID
	UserID         uuid.UUID
	SessionVersion int32
}

type AuditContext struct {
	RequestID string
	IPAddress string
}
