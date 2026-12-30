package operator

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/RyanRedburn/flight-tracker/internal/ingest"
	"github.com/RyanRedburn/flight-tracker/internal/ingest/ourairports"
	"github.com/RyanRedburn/flight-tracker/internal/model"
	"github.com/RyanRedburn/flight-tracker/internal/store/storetest"
)

func TestReferenceIngestHandlerType(t *testing.T) {
	svc := ourairports.NewService(&storetest.Stub{}, nil)

	tests := []struct {
		name string
		h    *ReferenceIngestHandler
		want model.JobType
	}{
		{name: "countries", h: NewCountriesHandler(svc), want: model.JobTypeImportCountries},
		{name: "regions", h: NewRegionsHandler(svc), want: model.JobTypeImportRegions},
		{name: "airports", h: NewAirportsHandler(svc), want: model.JobTypeImportAirports},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.h.Type(); got != tt.want {
				t.Fatalf("Type() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestReferenceIngestHandlerProcess(t *testing.T) {
	csvPath := writeCountriesCSV(t)
	replaced := 0
	svc := ourairports.NewService(&storetest.Stub{
		ReplaceCountriesFn: func(_ context.Context, _ []string, rows [][]string) error {
			replaced = len(rows)

			return nil
		},
	}, nil).WithCSVOpener(func(context.Context, model.ReferenceDataset) (string, func(), error) {
		return csvPath, func() {}, nil
	})

	raw, err := NewCountriesHandler(svc).Process(context.Background(), &model.Job{ID: testJobID})
	if err != nil {
		t.Fatalf("Process() error = %v", err)
	}

	var result ingest.DatasetImportResult
	if err := json.Unmarshal(raw, &result); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}

	if result.Dataset != model.ReferenceCountries || result.RowsImported != 1 {
		t.Fatalf("result = %+v", result)
	}

	if replaced != 1 {
		t.Fatalf("replaced rows = %d, want 1", replaced)
	}
}

func TestReferenceIngestHandlerImportError(t *testing.T) {
	h := NewCountriesHandler(ourairports.NewService(&storetest.Stub{}, nil))

	if _, err := h.Process(context.Background(), &model.Job{ID: testJobID}); err == nil {
		t.Fatal("expected import error")
	}
}

func writeCountriesCSV(t *testing.T) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "countries.csv")
	content := "id,code,name,continent,wikipedia_link,keywords\n1,US,United States,NA,,\n"

	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	return path
}
