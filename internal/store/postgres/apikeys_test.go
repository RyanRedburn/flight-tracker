package postgres

import (
	"database/sql"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/RyanRedburn/flight-tracker/internal/model"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestScanAPIKey(t *testing.T) {
	created := time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("offset", -5*3600))
	revoked := created.Add(time.Hour)

	key, err := scanAPIKey(fakeScanner{values: []any{
		"key-1",
		"aabbccdd",
		[]byte("hash"),
		string(model.APIKeyRoleAdmin),
		"ops",
		created,
		sql.NullTime{Time: revoked, Valid: true},
	}})
	if err != nil {
		t.Fatalf("scanAPIKey() error = %v", err)
	}

	if key.ID != "key-1" || key.Prefix != "aabbccdd" || key.Role != model.APIKeyRoleAdmin || key.Name != "ops" {
		t.Fatalf("key = %+v", key)
	}

	if !key.CreatedAt.Equal(created.UTC()) || key.CreatedAt.Location() != time.UTC {
		t.Errorf("created_at = %v, want UTC %v", key.CreatedAt, created.UTC())
	}

	if key.RevokedAt == nil || !key.RevokedAt.Equal(revoked.UTC()) {
		t.Errorf("revoked_at = %v, want %v", key.RevokedAt, revoked.UTC())
	}

	active, err := scanAPIKey(fakeScanner{values: []any{
		"key-2",
		"11223344",
		[]byte("hash"),
		string(model.APIKeyRoleConsumer),
		"docs",
		created,
		sql.NullTime{},
	}})
	if err != nil {
		t.Fatalf("scanAPIKey(active) error = %v", err)
	}

	if active.RevokedAt != nil {
		t.Errorf("revoked_at = %v, want nil", active.RevokedAt)
	}
}

func TestIsUniqueViolation(t *testing.T) {
	unique := &pgconn.PgError{Code: pgUniqueViolation}
	if !isUniqueViolation(unique) {
		t.Fatal("unique violation was not detected")
	}

	if !isUniqueViolation(fmt.Errorf("insert api key: %w", unique)) {
		t.Fatal("wrapped unique violation was not detected")
	}

	if isUniqueViolation(&pgconn.PgError{Code: "23503"}) {
		t.Fatal("foreign key error treated as unique violation")
	}

	if isUniqueViolation(errors.New("other")) {
		t.Fatal("plain error treated as unique violation")
	}
}
