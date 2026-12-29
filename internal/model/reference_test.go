package model

import (
	"errors"
	"testing"
)

func TestReferenceDatasetJobType(t *testing.T) {
	tests := []struct {
		name    string
		dataset ReferenceDataset
		want    JobType
		wantErr bool
	}{
		{name: "countries", dataset: ReferenceCountries, want: JobTypeImportCountries},
		{name: "regions", dataset: ReferenceRegions, want: JobTypeImportRegions},
		{name: "airports", dataset: ReferenceAirports, want: JobTypeImportAirports},
		{name: "airport mct", dataset: ReferenceAirportMCT, wantErr: true},
		{name: "unknown", dataset: ReferenceDataset("cities"), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.dataset.JobType()
			if tt.wantErr {
				if !errors.Is(err, ErrInvalidReferenceDataset) {
					t.Fatalf("JobType() error = %v, want %v", err, ErrInvalidReferenceDataset)
				}

				return
			}

			if err != nil {
				t.Fatalf("JobType() error = %v", err)
			}

			if got != tt.want {
				t.Fatalf("JobType() = %q, want %q", got, tt.want)
			}
		})
	}
}
