package postgres

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/RyanRedburn/flight-tracker/internal/model"
)

type fakeScanner struct {
	values []any
}

func (f fakeScanner) Scan(dest ...any) error {
	if len(dest) != len(f.values) {
		return fmt.Errorf("scan dest %d, values %d", len(dest), len(f.values))
	}

	for i, d := range dest {
		dv := reflect.ValueOf(d)
		if dv.Kind() != reflect.Pointer || dv.IsNil() {
			return fmt.Errorf("dest %d is not a pointer", i)
		}

		src := f.values[i]
		if src == nil {
			dv.Elem().Set(reflect.Zero(dv.Elem().Type()))
			continue
		}

		sv := reflect.ValueOf(src)
		if !sv.Type().AssignableTo(dv.Elem().Type()) {
			return fmt.Errorf("dest %d: cannot assign %T to %s", i, src, dv.Elem().Type())
		}

		dv.Elem().Set(sv)
	}

	return nil
}

func TestScanJob(t *testing.T) {
	created := time.Date(2026, 4, 1, 12, 0, 0, 0, time.FixedZone("offset", 2*3600))
	started := created.Add(time.Minute)
	ended := created.Add(2 * time.Minute)

	job, err := scanJob(fakeScanner{values: []any{
		"job-scan-1",
		model.JobTypeImportFlightPerformance,
		string(model.JobStatusFailed),
		[]byte(`{"rows_imported":0}`),
		sql.NullString{String: "download failed", Valid: true},
		created,
		created,
		sql.NullTime{Time: started, Valid: true},
		sql.NullTime{Time: ended, Valid: true},
	}})
	if err != nil {
		t.Fatalf("scanJob() error = %v", err)
	}

	if job.ID != "job-scan-1" || job.Status != model.JobStatusFailed || job.Error != "download failed" {
		t.Fatalf("job = %+v", job)
	}

	if string(job.Result) != `{"rows_imported":0}` {
		t.Errorf("result = %s", job.Result)
	}

	if !job.CreatedAt.Equal(created.UTC()) {
		t.Errorf("created_at = %v, want %v", job.CreatedAt, created.UTC())
	}

	if job.StartedAt == nil || !job.StartedAt.Equal(started.UTC()) {
		t.Errorf("started_at = %v, want %v", job.StartedAt, started.UTC())
	}

	if job.EndedAt == nil || !job.EndedAt.Equal(ended.UTC()) {
		t.Errorf("ended_at = %v, want %v", job.EndedAt, ended.UTC())
	}

	_, err = scanJob(fakeScanner{values: []any{"too-few"}})
	if err == nil {
		t.Fatal("scanJob() error = nil, want scan error")
	}
}

func TestScanListedJob(t *testing.T) {
	now := time.Date(2024, 6, 1, 15, 0, 0, 0, time.UTC)
	started := now.Add(time.Minute)
	stations := []string{testAirportORD, "JFK"}

	stationsJSON, err := json.Marshal(stations)
	if err != nil {
		t.Fatalf("marshal stations: %v", err)
	}

	job, err := scanListedJob(fakeScanner{values: []any{
		"job-weather",
		model.JobTypeImportWeatherObservations,
		string(model.JobStatusRunning),
		[]byte(`{"rows_imported":3}`),
		sql.NullString{},
		now,
		now,
		sql.NullTime{Time: started, Valid: true},
		sql.NullTime{},
		sql.NullInt64{Int64: 2024, Valid: true},
		sql.NullInt64{Int64: 6, Valid: true},
		stationsJSON,
	}})
	if err != nil {
		t.Fatalf("scanListedJob() error = %v", err)
	}

	if job.ListIngest == nil || job.ListIngest.Year == nil || *job.ListIngest.Year != 2024 {
		t.Fatalf("year = %#v", job.ListIngest)
	}

	if job.ListIngest.Month == nil || *job.ListIngest.Month != 6 {
		t.Errorf("month = %v, want 6", job.ListIngest.Month)
	}

	if !reflect.DeepEqual(job.ListIngest.Stations, stations) {
		t.Errorf("stations = %v, want %v", job.ListIngest.Stations, stations)
	}

	if job.StartedAt == nil || !job.StartedAt.Equal(started) {
		t.Errorf("started_at = %v, want %v", job.StartedAt, started)
	}

	if string(job.Result) != `{"rows_imported":3}` {
		t.Errorf("result = %s", job.Result)
	}
}

func TestScanListedJobWithoutDetail(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	job, err := scanListedJob(fakeScanner{values: []any{
		"job-rebuild",
		model.JobTypeRebuildRouteTravelWindows,
		string(model.JobStatusPending),
		[]byte(nil),
		sql.NullString{},
		now,
		now,
		sql.NullTime{},
		sql.NullTime{},
		sql.NullInt64{},
		sql.NullInt64{},
		[]byte(nil),
	}})
	if err != nil {
		t.Fatalf("scanListedJob() error = %v", err)
	}

	if job.ListIngest == nil {
		t.Fatal("ListIngest is nil")
	}

	if job.ListIngest.Year != nil || job.ListIngest.Month != nil || job.ListIngest.Stations != nil {
		t.Errorf("detail = %#v, want empty", job.ListIngest)
	}
}

func TestScanListedJobBadStations(t *testing.T) {
	now := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

	_, err := scanListedJob(fakeScanner{values: []any{
		"job-weather",
		model.JobTypeImportWeatherObservations,
		string(model.JobStatusPending),
		[]byte(nil),
		sql.NullString{},
		now,
		now,
		sql.NullTime{},
		sql.NullTime{},
		sql.NullInt64{Int64: 2024, Valid: true},
		sql.NullInt64{Int64: 1, Valid: true},
		[]byte(`not-json`),
	}})
	if err == nil {
		t.Fatal("scanListedJob() error = nil, want unmarshal error")
	}
}
