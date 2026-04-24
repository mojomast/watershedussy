package hydro

// DegreeDayMelt computes snowmelt using the degree-day method.
// Melt = (T_avg - T_threshold) * DD_factor.
// T_threshold = 0 °C, DD_factor = 3.0 mm/°C/day.
// Negative melt is clamped to 0.
func DegreeDayMelt(tAvgC float64) float64 {
	melt := (tAvgC - 0.0) * 3.0
	if melt < 0 {
		return 0
	}
	return melt
}
