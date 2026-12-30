package ourairports

import (
	"errors"
	"testing"

	"github.com/RyanRedburn/flight-tracker/internal/model"
)

func TestCSVFilenameInvalidDataset(t *testing.T) {
	_, err := CSVFilename(model.ReferenceDataset("weather_stations"))
	if !errors.Is(err, model.ErrInvalidReferenceDataset) {
		t.Fatalf("CSVFilename() error = %v, want %v", err, model.ErrInvalidReferenceDataset)
	}
}
