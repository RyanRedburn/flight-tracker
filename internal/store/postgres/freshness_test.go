package postgres

import (
	"database/sql"
	"testing"
	"time"

	"github.com/RyanRedburn/flight-tracker/internal/store"
)

func TestJobWatermarkToInput(t *testing.T) {
	started := time.Date(2026, 4, 1, 12, 0, 0, 0, time.UTC)
	ended := started.Add(time.Hour)

	got := jobWatermark{
		id:        sql.NullString{String: "job-fresh-1", Valid: true},
		startedAt: sql.NullTime{Time: started, Valid: true},
		endedAt:   sql.NullTime{Time: ended, Valid: true},
	}.toInput(store.FreshnessKindMonth, sql.NullInt64{Int64: 2026, Valid: true}, sql.NullInt64{Int64: 4, Valid: true}, 12, true)

	if got.JobID != "job-fresh-1" || got.Kind != store.FreshnessKindMonth || got.RowCount != 12 || !got.HasRows {
		t.Fatalf("input = %+v", got)
	}

	if got.StartedAt == nil || !got.StartedAt.Equal(started) || got.EndedAt == nil || !got.EndedAt.Equal(ended) {
		t.Fatalf("times = %+v", got)
	}

	if !got.HasMonth || got.Year != 2026 || got.Month != 4 {
		t.Fatalf("month = %+v", got)
	}

	partial := jobWatermark{}.toInput(store.FreshnessKindSnapshot, sql.NullInt64{Int64: 2026, Valid: true}, sql.NullInt64{}, 0, false)
	if partial.HasMonth || partial.JobID != "" || partial.StartedAt != nil {
		t.Fatalf("partial = %+v", partial)
	}
}
