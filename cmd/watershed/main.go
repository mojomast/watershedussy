package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/mojomast/watershedussy/pkg/hydro"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: watershed <command> [options]")
		fmt.Fprintln(os.Stderr, "Commands: hydrograph, carry")
		os.Exit(1)
	}

	command := os.Args[1]
	switch command {
	case "hydrograph":
		hydrographCmd(os.Args[2:])
	case "carry":
		carryCmd(os.Args[2:])
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", command)
		fmt.Fprintln(os.Stderr, "Commands: hydrograph, carry")
		os.Exit(1)
	}
}

func hydrographCmd(args []string) {
	fs := flag.NewFlagSet("hydrograph", flag.ExitOnError)
	routeFile := fs.String("route", "", "Route JSON file")
	weatherFile := fs.String("weather", "", "Weather JSON file")
	datesStr := fs.String("dates", "", "Date range start,end (YYYY-MM-DD,YYYY-MM-DD)")
	fs.Parse(args)

	if *routeFile == "" || *weatherFile == "" || *datesStr == "" {
		fs.Usage()
		os.Exit(1)
	}

	route := loadRoute(*routeFile)
	weather := loadWeather(*weatherFile)
	startDate, endDate := parseDates(*datesStr)

	hydro.PrintHydrograph(os.Stdout, route, weather, startDate, endDate)
}

func carryCmd(args []string) {
	fs := flag.NewFlagSet("carry", flag.ExitOnError)
	routeFile := fs.String("route", "", "Route JSON file")
	weatherFile := fs.String("weather", "", "Weather JSON file")
	pace := fs.Float64("pace", 20.0, "Hiking pace in km/day")
	fs.Parse(args)

	if *routeFile == "" || *weatherFile == "" {
		fs.Usage()
		os.Exit(1)
	}

	route := loadRoute(*routeFile)
	weather := loadWeather(*weatherFile)

	hydro.PrintCarryRecommendations(os.Stdout, route, weather, *pace)
}

func loadRoute(path string) hydro.Route {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading route file: %v\n", err)
		os.Exit(1)
	}
	var route hydro.Route
	if err := json.Unmarshal(data, &route); err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing route file: %v\n", err)
		os.Exit(1)
	}
	return route
}

func loadWeather(path string) hydro.Weather {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading weather file: %v\n", err)
		os.Exit(1)
	}
	var weather hydro.Weather
	if err := json.Unmarshal(data, &weather); err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing weather file: %v\n", err)
		os.Exit(1)
	}
	return weather
}

func parseDates(s string) (string, string) {
	parts := strings.Split(s, ",")
	if len(parts) != 2 {
		fmt.Fprintln(os.Stderr, "Dates must be start,end")
		os.Exit(1)
	}
	return strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
}
