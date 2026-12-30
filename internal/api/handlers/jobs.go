package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/RyanRedburn/flight-tracker/internal/api/query"
	"github.com/RyanRedburn/flight-tracker/internal/api/respond"
	"github.com/RyanRedburn/flight-tracker/internal/model"
	"github.com/RyanRedburn/flight-tracker/internal/store"

	"github.com/go-chi/chi/v5"
)

type JobsHandler struct {
	store store.Store
}

func NewJobsHandler(s store.Store) *JobsHandler {
	return &JobsHandler{store: s}
}

// JobResponse is a background job as returned by the jobs API.
type JobResponse struct {
	ID        string          `json:"id"`
	Type      model.JobType   `json:"type"`
	Status    model.JobStatus `json:"status"`
	Result    json.RawMessage `json:"result,omitempty"`
	Error     string          `json:"error,omitempty"`
	Year      *int            `json:"year,omitempty"`
	Month     *int            `json:"month,omitempty"`
	Stations  []string        `json:"stations,omitempty"`
	CreatedAt string          `json:"created_at"`
	UpdatedAt string          `json:"updated_at"`
	StartedAt *string         `json:"started_at,omitempty"`
	EndedAt   *string         `json:"ended_at,omitempty"`
}

// Get returns a single job by ID.
//
//	@Summary		Get job by ID
//	@Description	Returns status and details for a background job. Flight-performance jobs include year and month. Weather jobs include year, month, and stations.
//	@Tags			jobs,internal
//	@Produce		json
//	@Param			id	path		string	true	"Job ID"
//	@Success		200	{object}	JobResponse
//	@Failure		400	{object}	respond.ErrorResponse
//	@Failure		401	{object}	respond.ErrorResponse
//	@Failure		403	{object}	respond.ErrorResponse
//	@Failure		404	{object}	respond.ErrorResponse
//	@Failure		429	{object}	respond.ErrorResponse
//	@Failure		500	{object}	respond.ErrorResponse
//	@Security		ApiKeyAuth
//	@Router			/api/internal/jobs/{id} [get]
func (h *JobsHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := query.Validate(query.JobIDParam{ID: id}); err != nil {
		respond.WriteJSON(w, http.StatusBadRequest, respond.ErrorResponse{Error: err.Error()})
		return
	}

	job, err := h.store.GetJob(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			respond.WriteJSON(w, http.StatusNotFound, respond.ErrorResponse{Error: "job not found"})
			return
		}

		respond.WriteJSON(w, http.StatusInternalServerError, respond.ErrorResponse{Error: "failed to get job"})

		return
	}

	resp, err := h.toJobResponse(r.Context(), job)
	if err != nil {
		respond.WriteJSON(w, http.StatusInternalServerError, respond.ErrorResponse{Error: "failed to load job details"})
		return
	}

	respond.WriteJSON(w, http.StatusOK, resp)
}

// List returns recent jobs.
//
//	@Summary		List jobs
//	@Description	Returns the most recent background jobs, newest first. open_jobs_only=true keeps only pending and running jobs in that page.
//	@Tags			jobs,internal
//	@Produce		json
//	@Param			limit			query		int		false	"Max jobs to return (1-500, default 50)"
//	@Param			open_jobs_only	query		bool	false	"When true, return only pending and running jobs"
//	@Success		200		{array}		JobResponse
//	@Failure		400		{object}	respond.ErrorResponse
//	@Failure		401		{object}	respond.ErrorResponse
//	@Failure		403		{object}	respond.ErrorResponse
//	@Failure		429		{object}	respond.ErrorResponse
//	@Failure		500		{object}	respond.ErrorResponse
//	@Security		ApiKeyAuth
//	@Router			/api/internal/jobs [get]
func (h *JobsHandler) List(w http.ResponseWriter, r *http.Request) {
	params, err := query.ParseJobsList(r)
	if err != nil {
		respond.WriteJSON(w, http.StatusBadRequest, respond.ErrorResponse{Error: err.Error()})
		return
	}

	jobs, err := h.store.ListJobs(r.Context(), store.JobListFilter{
		Limit:        params.Limit,
		OpenJobsOnly: params.OpenJobsOnly,
	})
	if err != nil {
		respond.WriteJSON(w, http.StatusInternalServerError, respond.ErrorResponse{Error: "failed to list jobs"})
		return
	}

	if jobs == nil {
		respond.WriteJSON(w, http.StatusOK, []JobResponse{})
		return
	}

	responses := make([]JobResponse, 0, len(jobs))
	for _, job := range jobs {
		resp, err := h.toJobResponse(r.Context(), job)
		if err != nil {
			respond.WriteJSON(w, http.StatusInternalServerError, respond.ErrorResponse{Error: "failed to load job details"})
			return
		}

		responses = append(responses, resp)
	}

	respond.WriteJSON(w, http.StatusOK, responses)
}

func (h *JobsHandler) toJobResponse(ctx context.Context, job *model.Job) (JobResponse, error) {
	resp := JobResponse{
		ID:        job.ID,
		Type:      job.Type,
		Status:    job.Status,
		Result:    job.Result,
		Error:     job.Error,
		CreatedAt: job.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt: job.UpdatedAt.UTC().Format(time.RFC3339),
	}

	if job.StartedAt != nil {
		started := job.StartedAt.UTC().Format(time.RFC3339)
		resp.StartedAt = &started
	}

	if job.EndedAt != nil {
		ended := job.EndedAt.UTC().Format(time.RFC3339)
		resp.EndedAt = &ended
	}

	switch job.Type {
	case model.JobTypeImportFlightPerformance:
		if job.ListIngest != nil {
			resp.Year = job.ListIngest.Year
			resp.Month = job.ListIngest.Month

			return resp, nil
		}

		detail, err := h.store.GetFlightPerformanceIngestJob(ctx, job.ID)
		if err != nil {
			return JobResponse{}, err
		}

		year := detail.Year
		month := detail.Month
		resp.Year = &year
		resp.Month = &month

		return resp, nil
	case model.JobTypeImportWeatherObservations:
		if job.ListIngest != nil {
			resp.Year = job.ListIngest.Year
			resp.Month = job.ListIngest.Month
			resp.Stations = job.ListIngest.Stations

			return resp, nil
		}

		detail, err := h.store.GetWeatherIngestJob(ctx, job.ID)
		if err != nil {
			return JobResponse{}, err
		}

		year := detail.Year
		month := detail.Month
		resp.Year = &year
		resp.Month = &month
		resp.Stations = detail.Stations

		return resp, nil
	case model.JobTypeImportCountries,
		model.JobTypeImportRegions,
		model.JobTypeImportAirports,
		model.JobTypeImportAirportMCT,
		model.JobTypeImportWeatherStations,
		model.JobTypeRebuildRouteTravelWindows,
		model.JobTypeRebuildRouteWeatherStats:
		return resp, nil
	default:
		return JobResponse{}, fmt.Errorf("unknown job type %q", job.Type)
	}
}
