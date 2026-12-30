package postgres

import (
	"database/sql"
	"testing"

	"github.com/RyanRedburn/flight-tracker/internal/model"
)

func TestApplyDelayStatsRatesAndNulls(t *testing.T) {
	row := delayStatsScan{
		flights:   0,
		onTime:    0,
		delayed:   0,
		cancelled: 0,
		diverted:  0,
	}

	var stats model.RouteStats
	applyDelayStats(row, routeDelayFields(&stats))

	if stats.Flights != 0 || stats.OnTimeRate != 0 || stats.DelayRate != 0 {
		t.Fatalf("zero flights stats = %+v", stats)
	}

	if stats.AvgArrivalDelayMinutes != 0 || stats.MedianDepartureDelayMinutes != 0 {
		t.Fatalf("null delay minutes = avgArr %v medianDep %v, want 0", stats.AvgArrivalDelayMinutes, stats.MedianDepartureDelayMinutes)
	}
}

func TestApplyDelayStatsOmitsCausesWhenNoneDelayed(t *testing.T) {
	row := delayStatsScan{
		flights:      10,
		onTime:       8,
		delayed:      0,
		cancelled:    1,
		diverted:     1,
		avgArr:       sql.NullFloat64{Float64: 4.5, Valid: true},
		causeCarrier: sql.NullFloat64{Float64: 12, Valid: true},
		shareCarrier: 3,
	}

	stats := model.RouteStats{
		DelayCausesAvgMinutes: model.DelayCausesAvgMinutes{Carrier: 99},
		DelayCausesShare:      model.DelayCausesShare{Carrier: 0.5},
	}
	applyDelayStats(row, routeDelayFields(&stats))

	if stats.OnTimeRate != 0.8 || stats.CancellationRate != 0.1 || stats.DiversionRate != 0.1 {
		t.Fatalf("rates = onTime %v cancel %v divert %v", stats.OnTimeRate, stats.CancellationRate, stats.DiversionRate)
	}

	if stats.AvgArrivalDelayMinutes != 4.5 {
		t.Fatalf("avg arrival delay = %v, want 4.5", stats.AvgArrivalDelayMinutes)
	}

	if stats.DelayCausesAvgMinutes.Carrier != 99 || stats.DelayCausesShare.Carrier != 0.5 {
		t.Fatalf("causes overwritten with no delayed flights: avg=%+v share=%+v", stats.DelayCausesAvgMinutes, stats.DelayCausesShare)
	}
}

func TestApplyDelayStatsFillsCausesWhenDelayed(t *testing.T) {
	row := delayStatsScan{
		flights:           10,
		onTime:            6,
		delayed:           4,
		cancelled:         0,
		diverted:          0,
		avgArrDelayed:     sql.NullFloat64{Float64: 22, Valid: true},
		causeCarrier:      sql.NullFloat64{Float64: 5, Valid: true},
		causeWeather:      sql.NullFloat64{Float64: 7, Valid: true},
		shareCarrier:      1,
		shareWeather:      1,
		shareLate:         1,
		shareUnattributed: 1,
	}

	var stats model.CarrierStats
	applyDelayStats(row, carrierDelayFields(&stats))

	if stats.Delayed != 4 || stats.DelayRate != 0.4 {
		t.Fatalf("delayed = %d rate = %v", stats.Delayed, stats.DelayRate)
	}

	if stats.AvgArrivalDelayWhenDelayed != 22 {
		t.Fatalf("avg arrival delay when delayed = %v, want 22", stats.AvgArrivalDelayWhenDelayed)
	}

	if stats.DelayCausesAvgMinutes.Carrier != 5 || stats.DelayCausesAvgMinutes.Weather != 7 || stats.DelayCausesAvgMinutes.NAS != 0 {
		t.Fatalf("causes = %+v", stats.DelayCausesAvgMinutes)
	}

	if stats.DelayCausesShare.Carrier != 0.25 || stats.DelayCausesShare.Weather != 0.25 || stats.DelayCausesShare.LateAircraft != 0.25 || stats.DelayCausesShare.Unattributed != 0.25 {
		t.Fatalf("share = %+v", stats.DelayCausesShare)
	}
}

func TestDelayStatsScanArgs(t *testing.T) {
	var row delayStatsScan

	err := fakeScanner{values: []any{
		10, 6, 4, 0, 0,
		sql.NullFloat64{Float64: 1.5, Valid: true},
		sql.NullFloat64{Float64: 2.5, Valid: true},
		sql.NullFloat64{Float64: 3.5, Valid: true},
		sql.NullFloat64{Float64: 4.5, Valid: true},
		sql.NullFloat64{Float64: 5.5, Valid: true},
		sql.NullFloat64{Float64: 6.5, Valid: true},
		sql.NullFloat64{Float64: 7.5, Valid: true},
		sql.NullFloat64{Float64: 8.5, Valid: true},
		sql.NullFloat64{Float64: 9, Valid: true},
		sql.NullFloat64{Float64: 8, Valid: true},
		sql.NullFloat64{Float64: 7, Valid: true},
		sql.NullFloat64{Float64: 6, Valid: true},
		sql.NullFloat64{Float64: 5, Valid: true},
		1, 1, 1, 0, 1, 0,
	}}.Scan(row.args()...)
	if err != nil {
		t.Fatalf("Scan() error = %v", err)
	}

	if row.flights != 10 || row.delayed != 4 || row.avgArr.Float64 != 1.5 || row.causeLate.Float64 != 5 || row.shareLate != 1 {
		t.Fatalf("scanned row = %+v", row)
	}
}
