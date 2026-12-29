package model

import "testing"

func TestWeatherCategoryLabel(t *testing.T) {
	tests := []struct {
		category string
		want     string
	}{
		{WeatherCategoryThunder, WeatherLabelThunder},
		{WeatherCategoryLIFR, WeatherLabelLIFR},
		{WeatherCategoryIFR, WeatherLabelIFR},
		{WeatherCategoryMVFR, WeatherLabelMVFR},
		{WeatherCategoryWindy, WeatherLabelWindy},
		{WeatherCategoryPrecip, WeatherLabelPrecip},
		{WeatherCategoryVFRFair, WeatherLabelFair},
		{WeatherCategoryUnknown, WeatherLabelUnknown},
		{"CUSTOM", "CUSTOM"},
	}

	for _, tt := range tests {
		if got := WeatherCategoryLabel(tt.category); got != tt.want {
			t.Errorf("WeatherCategoryLabel(%q) = %q, want %q", tt.category, got, tt.want)
		}
	}
}

func TestWeatherCategoryOrder(t *testing.T) {
	got := WeatherCategoryOrder()
	want := []string{
		WeatherCategoryThunder,
		WeatherCategoryLIFR,
		WeatherCategoryIFR,
		WeatherCategoryMVFR,
		WeatherCategoryWindy,
		WeatherCategoryPrecip,
		WeatherCategoryVFRFair,
		WeatherCategoryUnknown,
	}

	if len(got) != len(want) {
		t.Fatalf("order = %v, want %v", got, want)
	}

	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("order = %v, want %v", got, want)
		}
	}
}

func TestRouteWeatherStatsRoundForResponse(t *testing.T) {
	stats := RouteWeatherStats{
		OriginWeather: WeatherSideStats{
			Categories: []WeatherCategoryStat{{OnTimeRate: 1.0 / 3.0}},
		},
		DestWeather: WeatherSideStats{
			Categories: []WeatherCategoryStat{{OnTimeRate: 0.125}},
		},
	}

	stats.RoundForResponse()

	if stats.OriginWeather.Categories[0].OnTimeRate != 0.33 {
		t.Errorf("origin on_time_rate = %v, want 0.33", stats.OriginWeather.Categories[0].OnTimeRate)
	}

	if stats.DestWeather.Categories[0].OnTimeRate != 0.13 {
		t.Errorf("dest on_time_rate = %v, want 0.13", stats.DestWeather.Categories[0].OnTimeRate)
	}
}

func TestRouteOutlookWeatherRoundForResponse(t *testing.T) {
	weather := RouteOutlookWeather{
		Origin: RouteOutlookWeatherSide{
			FairOnTimeRate:    floatPtr(1.0 / 3.0),
			AdverseOnTimeRate: floatPtr(0.125),
			AdverseDelta:      floatPtr(-0.5),
		},
		Dest: RouteOutlookWeatherSide{
			FairOnTimeRate: floatPtr(0.8),
			AdverseDelta:   floatPtr(-0.1),
		},
	}

	weather.RoundForResponse()

	assertFloatPtr(t, "origin.fair_on_time_rate", weather.Origin.FairOnTimeRate, 0.33)
	assertFloatPtr(t, "origin.adverse_on_time_rate", weather.Origin.AdverseOnTimeRate, 0.13)
	assertFloatPtr(t, "origin.adverse_delta", weather.Origin.AdverseDelta, -0.2)

	if weather.Dest.AdverseOnTimeRate != nil || weather.Dest.AdverseDelta != nil {
		t.Fatal("adverse_delta should be null unless both rates exist")
	}

	assertFloatPtr(t, "dest.fair_on_time_rate", weather.Dest.FairOnTimeRate, 0.8)
}
