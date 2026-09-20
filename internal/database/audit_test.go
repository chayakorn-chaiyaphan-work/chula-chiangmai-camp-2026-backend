package database

import (
	"encoding/json"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestMarshalOptional(t *testing.T) {
	t.Run("nil value remains SQL null compatible", func(t *testing.T) {
		got, err := marshalOptional(nil)
		if err != nil {
			t.Fatalf("marshalOptional(nil) error = %v", err)
		}
		if got != nil {
			t.Fatalf("marshalOptional(nil) = %q, want nil", got)
		}
	})

	t.Run("value becomes valid JSON", func(t *testing.T) {
		got, err := marshalOptional(map[string]any{"action": "create", "count": 1})
		if err != nil {
			t.Fatalf("marshalOptional(value) error = %v", err)
		}
		if !json.Valid(got) {
			t.Fatalf("marshalOptional(value) = %q, want valid JSON", got)
		}
	})
}

func TestAuditJSONUsesJSONDatabaseType(t *testing.T) {
	dataType, ok := pgtype.NewMap().TypeForValue(json.RawMessage(`{"action":"create"}`))
	if !ok {
		t.Fatal("json.RawMessage has no registered PostgreSQL type")
	}
	if dataType.Name != "json" {
		t.Fatalf("PostgreSQL type = %q, want json", dataType.Name)
	}
}
