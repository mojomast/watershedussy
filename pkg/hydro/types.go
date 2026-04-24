package hydro

// WaterSource describes a water source along the trail.
type WaterSource struct {
	Type        string `json:"type"`
	Reliability string `json:"reliability"`
}

// Waypoint is a point on the hiking route.
type Waypoint struct {
	Name        string       `json:"name"`
	ElevationM  float64      `json:"elevation_m"`
	DistanceKM  float64      `json:"distance_km"`
	WaterSource *WaterSource `json:"water_source"`
}

// Route is a sequence of waypoints.
type Route struct {
	Waypoints []Waypoint `json:"waypoints"`
}

// DailyWeather holds a single day of observations.
type DailyWeather struct {
	Date     string  `json:"date"`
	TMinC    float64 `json:"t_min_c"`
	TMaxC    float64 `json:"t_max_c"`
	PrecipMM float64 `json:"precip_mm"`
}

// Weather holds the full weather record for the route area.
type Weather struct {
	Latitude   float64        `json:"latitude"`
	SnowpackMM float64        `json:"snowpack_mm"`
	Daily      []DailyWeather `json:"daily"`
}
