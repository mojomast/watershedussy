package hydro

import (
	"fmt"
	"io"
	"strings"
)

// CarryLeg describes one segment of the hike between reliable water sources.
type CarryLeg struct {
	StartWaypoint     string
	EndWaypoint       string
	DistanceKM        float64
	HikingHours       float64
	WaterNeededLiters float64
	Notes             string
}

// CalculateCarryLegs splits a route into legs between reliable (baseflow) sources.
func CalculateCarryLegs(route Route, paceKMDay float64) []CarryLeg {
	if paceKMDay <= 0 {
		return nil
	}
	if len(route.Waypoints) == 0 {
		return nil
	}

	var legs []CarryLeg
	currentStart := route.Waypoints[0]
	currentDist := 0.0
	currentHours := 0.0

	for i := 1; i < len(route.Waypoints); i++ {
		wp := route.Waypoints[i]
		prev := route.Waypoints[i-1]
		segDist := wp.DistanceKM - prev.DistanceKM
		if segDist < 0 {
			segDist = 0
		}
		segHours := (segDist / paceKMDay) * 24.0

		currentDist += segDist
		currentHours += segHours

		if wp.WaterSource != nil && wp.WaterSource.Reliability == "baseflow" {
			legs = append(legs, CarryLeg{
				StartWaypoint:     currentStart.Name,
				EndWaypoint:       wp.Name,
				DistanceKM:        currentDist,
				HikingHours:       currentHours,
				WaterNeededLiters: currentHours * 0.5,
				Notes:             "Reliable source (baseflow)",
			})
			currentStart = wp
			currentDist = 0
			currentHours = 0
		}
	}

	if currentDist > 0 {
		endWP := route.Waypoints[len(route.Waypoints)-1]
		legs = append(legs, CarryLeg{
			StartWaypoint:     currentStart.Name,
			EndWaypoint:       endWP.Name,
			DistanceKM:        currentDist,
			HikingHours:       currentHours,
			WaterNeededLiters: currentHours * 0.5,
			Notes:             "No reliable source at end — carry extra",
		})
	}

	return legs
}

// PrintCarryRecommendations writes carry recommendations and a source availability summary.
func PrintCarryRecommendations(w io.Writer, route Route, weather Weather, paceKMDay float64) {
	if paceKMDay <= 0 {
		fmt.Fprintln(w, "Pace must be greater than 0.")
		return
	}
	if len(weather.Daily) == 0 {
		fmt.Fprintln(w, "No weather data available.")
		return
	}
	if len(route.Waypoints) == 0 {
		fmt.Fprintln(w, "No waypoints in route.")
		return
	}

	startDate := weather.Daily[0].Date
	endDate := weather.Daily[len(weather.Daily)-1].Date
	hydro := BuildHydrograph(weather, startDate, endDate)

	legs := CalculateCarryLegs(route, paceKMDay)

	fmt.Fprintln(w, "Water Carry Recommendations")
	fmt.Fprintln(w, strings.Repeat("=", 60))
	for _, leg := range legs {
		fmt.Fprintf(w, "\nLeg: %s → %s\n", leg.StartWaypoint, leg.EndWaypoint)
		fmt.Fprintf(w, "  Distance:    %.1f km\n", leg.DistanceKM)
		fmt.Fprintf(w, "  Hiking time: %.1f hours\n", leg.HikingHours)
		fmt.Fprintf(w, "  Water carry: %.1f liters\n", leg.WaterNeededLiters)
		fmt.Fprintf(w, "  Note:        %s\n", leg.Notes)
	}

	fmt.Fprintln(w, "\nSource Availability Summary")
	fmt.Fprintln(w, strings.Repeat("=", 60))
	for _, wp := range route.Waypoints {
		if wp.WaterSource == nil {
			continue
		}
		available := 0
		for _, d := range hydro {
			switch wp.WaterSource.Reliability {
			case "baseflow":
				if d.BaseflowMM > 0 {
					available++
				}
			case "quickflow":
				if d.QuickflowMM > 0 {
					available++
				}
			case "snowmelt":
				if d.MeltMM > 0 {
					available++
				}
			}
		}
		totalDays := len(hydro)
		pct := 0.0
		if totalDays > 0 {
			pct = float64(available) / float64(totalDays) * 100
		}
		fmt.Fprintf(w, "  %s (%s): %.0f%% of days (available %d/%d days)\n",
			wp.Name, wp.WaterSource.Reliability, pct, available, totalDays)
	}
}
