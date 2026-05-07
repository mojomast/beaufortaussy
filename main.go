package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/mojomast/beaufortaussy/internal/beauforta"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" || args[0] == "help" {
		printHelp(stdout)
		return 0
	}
	switch args[0] {
	case "beaufort":
		return runBeaufort(args[1:], stdout, stderr)
	case "assess", "card":
		return runAssess(args[0], args[1:], stdout, stderr)
	case "sample":
		return runSample(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "unknown command %q\n\n", args[0])
		printHelp(stderr)
		return 2
	}
}

func printHelp(w io.Writer) {
	fmt.Fprintln(w, `beauforta — Beaufort wind scale paddling/beach go-no-go CLI

Commands:
  assess    Assess an outing and print a decision card (or --json)
  card      Alias of assess with printable card output
  beaufort  Convert a wind speed to a Beaufort band
  sample    Print example assessments

Run "beauforta assess --help" or "beauforta beaufort --help" for flags.`)
}

func runBeaufort(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("beaufort", flag.ContinueOnError)
	fs.SetOutput(stderr)
	speed := fs.Float64("speed", 0, "wind speed")
	unit := fs.String("unit", "mph", "mph, knots, kmh, or mps")
	jsonOut := fs.Bool("json", false, "emit JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	force := beauforta.ForceForSpeed(*speed, *unit)
	band := beauforta.BandForForce(force)
	if *jsonOut {
		fmt.Fprintln(stdout, beauforta.JSON(band))
		return 0
	}
	fmt.Fprintf(stdout, "Beaufort %d — %s\n%.1f %s (%.1f mph)\nSea: %s\nLand: %s\nPaddling: %s\n", band.Force, band.Name, *speed, *unit, beauforta.ToMPH(*speed, *unit), band.Sea, band.Land, band.PaddleNote)
	return 0
}

func runAssess(cmd string, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(stderr)
	in := beauforta.Input{}
	var obs string
	jsonOut := fs.Bool("json", false, "emit JSON")
	fs.StringVar(&in.Activity, "activity", "kayak", "activity: kayak, paddleboard, canoe, beach, swim, cliff-walk, viewpoint")
	fs.StringVar(&in.Skill, "skill", "novice", "novice, intermediate, advanced")
	fs.Float64Var(&in.WindSpeed, "wind", 0, "steady wind speed")
	fs.Float64Var(&in.GustSpeed, "gust", 0, "gust speed in same unit")
	fs.StringVar(&in.Unit, "unit", "mph", "mph, knots, kmh, or mps")
	fs.StringVar(&in.WindDirection, "wind-dir", "", "direction wind comes FROM: N, SW, 270, etc.")
	fs.StringVar(&in.RouteOut, "route-out", "", "planned outbound direction: N, SW, 90, etc.")
	fs.StringVar(&in.ShoreToWater, "shore-to-water", "", "direction from shore toward open water; offshore if wind blows this way")
	fs.StringVar(&in.Fetch, "fetch", "short", "short, medium, long/open/exposed")
	fs.StringVar(&obs, "obs", "", "comma-separated observations: ripples,wavelets,whitecaps,blowing_sand,snapping_flags,bending_trees,spray")
	fs.BoolVar(&in.Children, "children", false, "children/pets or weak swimmers present")
	fs.BoolVar(&in.Flotation, "flotation", true, "proper PFD/flotation for water activity")
	fs.BoolVar(&in.Warnings, "warnings", false, "official warning, thunder, rescue flag, closure, or local restriction")
	fs.BoolVar(&in.ColdWater, "cold-water", false, "cold-water shock risk")
	fs.StringVar(&in.Trend, "trend", "", "steady, rising, falling")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if obs != "" {
		in.Observations = splitCSV(obs)
	}
	a := beauforta.Assess(in)
	if *jsonOut {
		fmt.Fprintln(stdout, beauforta.JSON(a))
		return 0
	}
	fmt.Fprint(stdout, beauforta.Card(a))
	return 0
}

func runSample(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("sample", flag.ContinueOnError)
	fs.SetOutput(stderr)
	jsonOut := fs.Bool("json", false, "emit JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	samples := []beauforta.Assessment{
		beauforta.Assess(beauforta.Input{Activity: "kayak", Skill: "novice", WindSpeed: 6, Unit: "mph", Fetch: "short", Flotation: true, WindDirection: "W", RouteOut: "W", ShoreToWater: "E"}),
		beauforta.Assess(beauforta.Input{Activity: "paddleboard", Skill: "novice", WindSpeed: 14, GustSpeed: 22, Unit: "mph", Fetch: "long", Observations: []string{"whitecaps"}, Flotation: true, WindDirection: "W", RouteOut: "E", ShoreToWater: "E"}),
		beauforta.Assess(beauforta.Input{Activity: "beach", Skill: "novice", WindSpeed: 18, Unit: "mph", Fetch: "open", Observations: []string{"blowing_sand", "snapping_flags"}, Children: true, Flotation: true}),
	}
	if *jsonOut {
		fmt.Fprintln(stdout, beauforta.JSON(samples))
		return 0
	}
	for i, s := range samples {
		fmt.Fprintf(stdout, "Sample %d\n%s\n", i+1, beauforta.Card(s))
	}
	return 0
}

func splitCSV(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
