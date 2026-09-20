package database

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	store "github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/database/sqlc"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/models"
)

func RecordAudit(
	ctx context.Context,
	queries *store.Queries,
	actor uuid.UUID,
	action, entityType string,
	entityID *uuid.UUID,
	oldValue, newValue any,
	metadata models.AuditContext,
) error {
	oldJSON, err := marshalOptional(oldValue)
	if err != nil {
		return fmt.Errorf("marshal old audit value: %w", err)
	}
	newJSON, err := marshalOptional(newValue)
	if err != nil {
		return fmt.Errorf("marshal new audit value: %w", err)
	}
	_, err = queries.CreateAuditLog(ctx, store.CreateAuditLogParams{
		ActorUserID: &actor, Action: action, EntityType: entityType, EntityID: entityID,
		OldValues: oldJSON, NewValues: newJSON, RequestID: metadata.RequestID, IpAddress: metadata.IPAddress,
	})
	if err != nil {
		return fmt.Errorf("create audit log: %w", err)
	}
	return nil
}

func marshalOptional(value any) (json.RawMessage, error) {
	if value == nil {
		return nil, nil
	}
	return json.Marshal(value)
}
