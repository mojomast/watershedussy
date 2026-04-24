package hydro

import (
	"fmt"
	"io"
	"math"
	"strings"
	"time"
)

// DailyHydro holds the computed hydrological values for a single day.
type DailyHydro struct {
	Date        string
	MeltMM      float64
	ETMM        float64
	PrecipMM    float64
	InputMM     float64
	BaseflowMM  float64
	QuickflowMM float64
	TotalFlowMM float64
}

// BuildHydrograph computes daily hydrograph values for the given date range.
func BuildHydrograph(weather Weather, startDate, endDate string) []DailyHydro {
	start, _ := time.Parse("2006-01-02", startDate)
	end, _ := time.Parse("2006-01-02", endDate)

	var result []DailyHydro
	prevBaseflow := 0.0
	snowpack := weather.SnowpackMM

	for _, d := range weather.Daily {
		t, _ := time.Parse("2006-01-02", d.Date)
		if t.Before(start) || t.After(end) {
			continue
		}

		tMean := (d.TMinC + d.TMaxC) / 2.0
		melt := DegreeDayMelt(tMean)
		et := HargreavesET(d.TMinC, d.TMaxC, weather.Latitude)

		if melt > snowpack {
			melt = snowpack
		}
		snowpack -= melt

		input := d.PrecipMM + melt - et
		if input < 0 {
			input = 0
		}

		baseflow := Alpha*prevBaseflow + (1-Alpha)*input
		if baseflow < 0 {
			baseflow = 0
		}
		quickflow := Alpha * input
		if quickflow < 0 {
			quickflow = 0
		}
		total := baseflow + quickflow

		result = append(result, DailyHydro{
			Date:        d.Date,
			MeltMM:      melt,
			ETMM:        et,
			PrecipMM:    d.PrecipMM,
			InputMM:     input,
			BaseflowMM:  baseflow,
			QuickflowMM: quickflow,
			TotalFlowMM: total,
		})
		prevBaseflow = baseflow
	}

	return result
}

// PrintHydrograph writes an ASCII hydrograph for every water source in the route.
func PrintHydrograph(w io.Writer, route Route, weather Weather, startDate, endDate string) {
	hydro := BuildHydrograph(weather, startDate, endDate)
	if len(hydro) == 0 {
		fmt.Fprintln(w, "No weather data for the specified date range.")
		return
	}

	maxFlow := 0.0
	for _, d := range hydro {
		if d.TotalFlowMM > maxFlow {
			maxFlow = d.TotalFlowMM
		}
	}
	if maxFlow == 0 {
		maxFlow = 1
	}

	for _, wp := range route.Waypoints {
		if wp.WaterSource == nil {
			continue
		}

		fmt.Fprintf(w, "\nWater Source: %s (%s, reliability: %s)\n", wp.Name, wp.WaterSource.Type, wp.WaterSource.Reliability)
		fmt.Fprintln(w, strings.Repeat("-", 70))
		for _, d := range hydro {
			bar := renderBar(d.TotalFlowMM, maxFlow, 30)
			fmt.Fprintf(w, "%s |%s| Base:%6.2f Quick:%6.2f Tot:%6.2f mm\n",
				d.Date, bar, d.BaseflowMM, d.QuickflowMM, d.TotalFlowMM)
		}
	}
}

func renderBar(value, max float64, width int) string {
	if max <= 0 {
		return strings.Repeat("░", width)
	}
	filled := int(math.Round((value / max) * float64(width)))
	if filled > width {
		filled = width
	}
	if filled < 0 {
		filled = 0
	}
	return strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
}
