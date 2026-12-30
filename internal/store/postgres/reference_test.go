package postgres

import (
	"errors"
	"testing"

	"github.com/RyanRedburn/flight-tracker/internal/model"
)

func TestIsReferenceJobType(t *testing.T) {
	if !isReferenceJobType(model.JobTypeImportCountries) || !isReferenceJobType(model.JobTypeImportAirportMCT) || !isReferenceJobType(model.JobTypeImportWeatherStations) {
		t.Fatal("reference job types should be recognized")
	}

	if isReferenceJobType(model.JobTypeImportFlightPerformance) || isReferenceJobType(model.JobTypeRebuildRouteTravelWindows) {
		t.Fatal("non-reference job types should be rejected")
	}
}

func TestReferenceTableInvalidDataset(t *testing.T) {
	_, err := referenceTable(model.ReferenceDataset("weather_stations"))
	if !errors.Is(err, model.ErrInvalidReferenceDataset) {
		t.Fatalf("referenceTable() error = %v, want %v", err, model.ErrInvalidReferenceDataset)
	}

	table, err := referenceTable(model.ReferenceAirportMCT)
	if err != nil {
		t.Fatalf("referenceTable(airport_mct) error = %v", err)
	}

	if table != "airport_mct" {
		t.Errorf("table = %q, want airport_mct", table)
	}
}
