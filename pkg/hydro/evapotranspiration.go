package hydro

import "math"

// HargreavesET estimates reference evapotranspiration (mm/day) from temperature and latitude.
// ET0 = 0.0023 * (T_mean + 17.8) * (T_max - T_min)^0.5 * Ra
func HargreavesET(tMinC, tMaxC, latitude float64) float64 {
	tMean := (tMinC + tMaxC) / 2.0
	ra := ExtraterrestrialRadiation(latitude)
	et := 0.0023 * (tMean + 17.8) * math.Pow(tMaxC-tMinC, 0.5) * ra
	if et < 0 {
		return 0
	}
	return et
}

// ExtraterrestrialRadiation returns a simplified Ra (MJ/m²/day) based on latitude band.
func ExtraterrestrialRadiation(latitude float64) float64 {
	absLat := math.Abs(latitude)
	switch {
	case absLat < 20:
		return 38.0
	case absLat <= 40:
		return 40.0
	case absLat < 60:
		return 35.0
	default:
		return 30.0
	}
}
