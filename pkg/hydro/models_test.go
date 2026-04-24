package hydro

import (
	"math"
	"testing"
)

func TestDegreeDayMelt(t *testing.T) {
	tests := []struct {
		name string
		tAvg float64
		want float64
	}{
		{"below threshold", -5.0, 0.0},
		{"at threshold", 0.0, 0.0},
		{"above threshold", 10.0, 30.0},
		{"slightly above", 2.0, 6.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DegreeDayMelt(tt.tAvg)
			if math.Abs(got-tt.want) > 1e-9 {
				t.Errorf("DegreeDayMelt(%v) = %v, want %v", tt.tAvg, got, tt.want)
			}
		})
	}
}

func TestExtraterrestrialRadiation(t *testing.T) {
	tests := []struct {
		lat  float64
		want float64
	}{
		{0.0, 38.0},
		{10.0, 38.0},
		{20.0, 40.0},
		{40.0, 40.0},
		{45.0, 35.0},
		{60.0, 30.0},
		{-20.0, 40.0},
		{-60.0, 30.0},
	}

	for _, tt := range tests {
		t.Run("lat", func(t *testing.T) {
			got := ExtraterrestrialRadiation(tt.lat)
			if got != tt.want {
				t.Errorf("ExtraterrestrialRadiation(%v) = %v, want %v", tt.lat, got, tt.want)
			}
		})
	}
}

func TestHargreavesET(t *testing.T) {
	// Manual calculation for 12,24,40:
	// tMean = 18, tMax-tMin = 12, sqrt(12) = 3.4641, Ra = 40
	// ET = 0.0023 * 35.8 * 3.4641 * 40 ≈ 11.41
	want := 0.0023 * 35.8 * math.Sqrt(12) * 40.0

	got := HargreavesET(12.0, 24.0, 40.0)
	if math.Abs(got-want) > 1e-6 {
		t.Errorf("HargreavesET() = %v, want %v", got, want)
	}
}

func TestComputeBaseflow(t *testing.T) {
	tests := []struct {
		name     string
		inputs   []float64
		initial  float64
		wantLast float64
	}{
		{
			name:     "constant input",
			inputs:   []float64{10.0, 10.0, 10.0},
			initial:  0,
			wantLast: 2.71, // b0=1, b1=1.9, b2=2.71
		},
		{
			name:     "zero input",
			inputs:   []float64{0.0, 0.0, 0.0},
			initial:  5.0,
			wantLast: 3.645, // 5 * 0.9^3
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ComputeBaseflow(tt.inputs, tt.initial)
			last := got[len(got)-1]
			if math.Abs(last-tt.wantLast) > 1e-9 {
				t.Errorf("ComputeBaseflow() last = %v, want %v", last, tt.wantLast)
			}
		})
	}
}

func TestBuildHydrograph(t *testing.T) {
	weather := Weather{
		Latitude:   40.0,
		SnowpackMM: 100.0,
		Daily: []DailyWeather{
			{Date: "2026-07-01", TMinC: 10.0, TMaxC: 20.0, PrecipMM: 0.0},
			{Date: "2026-07-02", TMinC: 12.0, TMaxC: 24.0, PrecipMM: 5.0},
		},
	}

	hydro := BuildHydrograph(weather, "2026-07-01", "2026-07-02")
	if len(hydro) != 2 {
		t.Fatalf("expected 2 days, got %d", len(hydro))
	}

	// Day 1: tMean=15, melt=45, ET≈9.54, input = 0 + 45 - 9.54 ≈ 35.46
	if hydro[0].MeltMM != 45.0 {
		t.Errorf("day 1 melt = %v, want 45", hydro[0].MeltMM)
	}
	wantInput := 0.0 + 45.0 - (0.0023 * 32.8 * math.Sqrt(10) * 40.0)
	if math.Abs(hydro[0].InputMM-wantInput) > 1e-6 {
		t.Errorf("day 1 input = %v, want %v", hydro[0].InputMM, wantInput)
	}

	// Day 2: tMean=18, melt=54 (snowpack left = 55)
	if hydro[1].MeltMM != 54.0 {
		t.Errorf("day 2 melt = %v, want 54", hydro[1].MeltMM)
	}
}

func TestBuildHydrographSnowpackDepletion(t *testing.T) {
	weather := Weather{
		Latitude:   40.0,
		SnowpackMM: 10.0,
		Daily: []DailyWeather{
			{Date: "2026-07-01", TMinC: 5.0, TMaxC: 15.0, PrecipMM: 0.0},
			{Date: "2026-07-02", TMinC: 5.0, TMaxC: 15.0, PrecipMM: 0.0},
		},
	}

	hydro := BuildHydrograph(weather, "2026-07-01", "2026-07-02")
	if len(hydro) != 2 {
		t.Fatalf("expected 2 days, got %d", len(hydro))
	}
	if hydro[0].MeltMM != 10.0 {
		t.Errorf("day 1 melt = %v, want 10", hydro[0].MeltMM)
	}
	if hydro[1].MeltMM != 0.0 {
		t.Errorf("day 2 melt = %v, want 0", hydro[1].MeltMM)
	}
}

func TestBuildHydrographNegativeInput(t *testing.T) {
	weather := Weather{
		Latitude:   40.0,
		SnowpackMM: 0,
		Daily: []DailyWeather{
			{Date: "2026-07-01", TMinC: 20.0, TMaxC: 30.0, PrecipMM: 0.0},
		},
	}

	hydro := BuildHydrograph(weather, "2026-07-01", "2026-07-01")
	if len(hydro) != 1 {
		t.Fatalf("expected 1 day, got %d", len(hydro))
	}
	if hydro[0].InputMM != 0 {
		t.Errorf("input = %v, want 0 (clamped)", hydro[0].InputMM)
	}
}

func TestRenderBar(t *testing.T) {
	tests := []struct {
		value float64
		max   float64
		width int
		want  string
	}{
		{0, 10, 5, "░░░░░"},
		{10, 10, 5, "█████"},
		{5, 10, 4, "██░░"},
	}

	for _, tt := range tests {
		t.Run("bar", func(t *testing.T) {
			got := renderBar(tt.value, tt.max, tt.width)
			if got != tt.want {
				t.Errorf("renderBar(%v,%v,%v) = %q, want %q", tt.value, tt.max, tt.width, got, tt.want)
			}
		})
	}
}

func TestCalculateCarryLegs(t *testing.T) {
	route := Route{
		Waypoints: []Waypoint{
			{Name: "Trailhead", DistanceKM: 0, WaterSource: nil},
			{Name: "Spring A", DistanceKM: 5.0, WaterSource: &WaterSource{Type: "spring", Reliability: "baseflow"}},
			{Name: "Creek B", DistanceKM: 10.0, WaterSource: &WaterSource{Type: "stream", Reliability: "quickflow"}},
			{Name: "Spring C", DistanceKM: 15.0, WaterSource: &WaterSource{Type: "spring", Reliability: "baseflow"}},
		},
	}

	legs := CalculateCarryLegs(route, 20.0)
	if len(legs) != 2 {
		t.Fatalf("expected 2 legs, got %d", len(legs))
	}

	if legs[0].StartWaypoint != "Trailhead" || legs[0].EndWaypoint != "Spring A" {
		t.Errorf("first leg = %s -> %s, want Trailhead -> Spring A", legs[0].StartWaypoint, legs[0].EndWaypoint)
	}
	if math.Abs(legs[0].DistanceKM-5.0) > 1e-9 {
		t.Errorf("first leg distance = %v, want 5.0", legs[0].DistanceKM)
	}
	if math.Abs(legs[0].WaterNeededLiters-3.0) > 1e-9 {
		t.Errorf("first leg water = %v, want 3.0", legs[0].WaterNeededLiters)
	}

	if legs[1].StartWaypoint != "Spring A" || legs[1].EndWaypoint != "Spring C" {
		t.Errorf("second leg = %s -> %s, want Spring A -> Spring C", legs[1].StartWaypoint, legs[1].EndWaypoint)
	}
	if math.Abs(legs[1].DistanceKM-10.0) > 1e-9 {
		t.Errorf("second leg distance = %v, want 10.0", legs[1].DistanceKM)
	}
	if math.Abs(legs[1].WaterNeededLiters-6.0) > 1e-9 {
		t.Errorf("second leg water = %v, want 6.0", legs[1].WaterNeededLiters)
	}
}

func TestCalculateCarryLegsNoReliable(t *testing.T) {
	route := Route{
		Waypoints: []Waypoint{
			{Name: "Trailhead", DistanceKM: 0, WaterSource: nil},
			{Name: "Creek B", DistanceKM: 10.0, WaterSource: &WaterSource{Type: "stream", Reliability: "quickflow"}},
		},
	}

	legs := CalculateCarryLegs(route, 20.0)
	if len(legs) != 1 {
		t.Fatalf("expected 1 leg, got %d", len(legs))
	}
	if legs[0].StartWaypoint != "Trailhead" || legs[0].EndWaypoint != "Creek B" {
		t.Errorf("leg = %s -> %s", legs[0].StartWaypoint, legs[0].EndWaypoint)
	}
}

func TestCalculateCarryLegsZeroPace(t *testing.T) {
	route := Route{
		Waypoints: []Waypoint{
			{Name: "Trailhead", DistanceKM: 0, WaterSource: nil},
			{Name: "Spring A", DistanceKM: 5.0, WaterSource: &WaterSource{Type: "spring", Reliability: "baseflow"}},
		},
	}
	legs := CalculateCarryLegs(route, 0)
	if legs != nil {
		t.Error("expected nil legs for zero pace")
	}
}
