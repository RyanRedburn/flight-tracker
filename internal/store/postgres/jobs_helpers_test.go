package postgres

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/RyanRedburn/flight-tracker/internal/store"
)

type fakeResult struct {
	affected int64
	err      error
}

func (f fakeResult) LastInsertId() (int64, error) { return 0, nil }

func (f fakeResult) RowsAffected() (int64, error) { return f.affected, f.err }

func TestExpectOneRowAffected(t *testing.T) {
	if err := expectOneRowAffected(fakeResult{affected: 1}, store.ErrNotFound); err != nil {
		t.Fatalf("expectOneRowAffected(1) = %v", err)
	}

	if err := expectOneRowAffected(fakeResult{affected: 0}, store.ErrNotFound); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("expectOneRowAffected(0) = %v, want %v", err, store.ErrNotFound)
	}

	want := errors.New("rows affected unavailable")
	if err := expectOneRowAffected(fakeResult{err: want}, store.ErrNotFound); !errors.Is(err, want) {
		t.Fatalf("expectOneRowAffected(error) = %v, want %v", err, want)
	}
}

func TestNullJSONAndTime(t *testing.T) {
	if got := nullJSON(nil); got != nil {
		t.Errorf("nullJSON(nil) = %#v, want nil", got)
	}

	raw := json.RawMessage(`{"ok":true}`)

	got, ok := nullJSON(raw).([]byte)
	if !ok || string(got) != `{"ok":true}` {
		t.Errorf("nullJSON() = %#v", nullJSON(raw))
	}

	if got := nullTime(nil); got.Valid {
		t.Errorf("nullTime(nil) = %+v, want invalid", got)
	}

	local := time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("offset", -5*3600))

	gotTime := nullTime(&local)
	if !gotTime.Valid || !gotTime.Time.Equal(local.UTC()) || gotTime.Time.Location() != time.UTC {
		t.Errorf("nullTime() = %+v, want UTC %v", gotTime, local.UTC())
	}
}

func TestToFileURL(t *testing.T) {
	abs := filepath.Join(string(filepath.Separator), "tmp", "migrations")

	got := toFileURL(abs)
	if !strings.HasPrefix(got, "file://") || !strings.HasSuffix(got, "/tmp/migrations") {
		t.Errorf("toFileURL(%q) = %q", abs, got)
	}

	rel := toFileURL("migrations/postgres")
	if !strings.HasPrefix(rel, "file://") || !strings.HasSuffix(rel, "/migrations/postgres") {
		t.Errorf("toFileURL(relative) = %q", rel)
	}
}
