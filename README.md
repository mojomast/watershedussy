# Watershed

Hydrology for Hiking Trail Planning and Water Safety.

Watershed models water availability along hiking routes using four core hydrological instruments:

- **Degree-Day Snowmelt** — estimates snowpack melt from daily temperature.
- **Linear Reservoir Baseflow** — separates streamflow into slow (baseflow) and fast (quickflow) components.
- **Hargreaves Evapotranspiration** — estimates water loss from temperature and latitude.
- **Hydrograph-Based Water Carry** — calculates how much water a hiker must carry between reliable sources based on pace, sweat rate, and source reliability.

## Install

```bash
go build -o watershed ./cmd/watershed
```

Or install directly:

```bash
go install github.com/mojomast/watershedussy@latest
```

## Usage

### Hydrograph

Print an ASCII hydrograph for each water source along the route for a given date range:

```bash
./watershed hydrograph --route route.json --weather weather.json --dates 2026-07-01,2026-07-05
```

### Carry Recommendations

Calculate water carry requirements between reliable sources:

```bash
./watershed carry --route route.json --weather weather.json --pace 20
```

## Input Files

### Route JSON

```json
{
  "waypoints": [
    {"name": "Trailhead", "elevation_m": 1200, "distance_km": 0, "water_source": null},
    {"name": "Spring A", "elevation_m": 1400, "distance_km": 5.2, "water_source": {"type": "spring", "reliability": "baseflow"}},
    {"name": "Creek B", "elevation_m": 1350, "distance_km": 12.0, "water_source": {"type": "stream", "reliability": "quickflow"}}
  ]
}
```

### Weather JSON

```json
{
  "latitude": 40.5,
  "snowpack_mm": 150,
  "daily": [
    {"date": "2026-07-01", "t_min_c": 12, "t_max_c": 24, "precip_mm": 0},
    {"date": "2026-07-02", "t_min_c": 10, "t_max_c": 22, "precip_mm": 5}
  ]
}
```

## Test

```bash
go test ./...
```

## Models

- Snowmelt: `Melt = max(0, T_avg * 3.0)` mm/day
- Baseflow: `Baseflow_t = 0.9 * Baseflow_{t-1} + 0.1 * Input_t`
- ET: `ET0 = 0.0023 * (T_mean + 17.8) * sqrt(T_max - T_min) * Ra`
- Carry: `Liters = (distance_km / pace_km_day) * 24 * 0.5`
