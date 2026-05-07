package beauforta

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
)

type Band struct {
	Force      int     `json:"force"`
	Name       string  `json:"name"`
	MinMPH     float64 `json:"min_mph"`
	MaxMPH     float64 `json:"max_mph"`
	Sea        string  `json:"sea"`
	Land       string  `json:"land"`
	PaddleNote string  `json:"paddle_note"`
}

var Bands = []Band{
	{0, "Calm", 0, 0.9, "Mirror-smooth water", "Smoke rises vertically", "Easy conditions if other hazards are absent"},
	{1, "Light air", 1, 3, "Ripples without foam crests", "Smoke drifts", "Generally easy near shore"},
	{2, "Light breeze", 4, 7, "Small wavelets; crests do not break", "Wind felt on face; leaves rustle", "Good beginner practice in sheltered water"},
	{3, "Gentle breeze", 8, 12, "Large wavelets; a few white horses possible", "Flags extend; leaves in motion", "Manageable for capable beginners; watch return leg"},
	{4, "Moderate breeze", 13, 18, "Small waves; fairly frequent whitecaps", "Dust/sand lifts; small branches move", "Caution: many novice paddle plans should modify or cancel"},
	{5, "Fresh breeze", 19, 24, "Moderate waves; many whitecaps; some spray", "Small trees sway", "No-go for novice paddling and inflatables"},
	{6, "Strong breeze", 25, 31, "Large waves; foam crests; spray", "Large branches move; umbrellas unstable", "No-go except trained groups with local support"},
	{7, "Near gale", 32, 38, "Sea heaps up; streaks of foam", "Whole trees in motion", "No-go for casual beach/water plans"},
	{8, "Gale", 39, 46, "Moderately high waves; spindrift", "Twigs break; walking impeded", "Route away from exposed places"},
	{9, "Strong gale", 47, 54, "High waves; dense foam streaks", "Slight structural damage possible", "Route away"},
	{10, "Storm", 55, 63, "Very high waves", "Trees uprooted possible", "Route away"},
	{11, "Violent storm", 64, 72, "Exceptionally high waves", "Widespread damage", "Route away"},
	{12, "Hurricane force", 73, math.Inf(1), "Air filled with foam/spray", "Severe widespread damage", "Emergency conditions"},
}

type Input struct {
	Activity      string   `json:"activity"`
	Skill         string   `json:"skill"`
	WindSpeed     float64  `json:"wind_speed"`
	GustSpeed     float64  `json:"gust_speed,omitempty"`
	Unit          string   `json:"unit"`
	WindDirection string   `json:"wind_direction,omitempty"`
	RouteOut      string   `json:"route_out,omitempty"`
	ShoreToWater  string   `json:"shore_to_water,omitempty"`
	Fetch         string   `json:"fetch"`
	Observations  []string `json:"observations,omitempty"`
	Children      bool     `json:"children,omitempty"`
	Flotation     bool     `json:"flotation"`
	Warnings      bool     `json:"warnings,omitempty"`
	ColdWater     bool     `json:"cold_water,omitempty"`
	Trend         string   `json:"trend,omitempty"`
}

type LegRisk struct {
	RelationToShore string `json:"relation_to_shore"`
	RouteReturn     string `json:"route_return"`
	Message         string `json:"message"`
	Penalty         int    `json:"penalty"`
}

type Assessment struct {
	Input            Input    `json:"input"`
	ForecastBand     Band     `json:"forecast_band"`
	GustBand         *Band    `json:"gust_band,omitempty"`
	ObservedForce    int      `json:"observed_force"`
	ObservedEvidence []string `json:"observed_evidence,omitempty"`
	EffectiveForce   int      `json:"effective_force"`
	EffectiveBand    Band     `json:"effective_band"`
	Penalties        []string `json:"penalties,omitempty"`
	LegRisk          LegRisk  `json:"leg_risk"`
	Recommendation   string   `json:"recommendation"`
	Reasons          []string `json:"reasons"`
	Turnaround       string   `json:"turnaround"`
	Downgrades       []string `json:"downgrades"`
	SafetyDisclaimer string   `json:"safety_disclaimer"`
}

const Disclaimer = "Conservative educational aid only; obey lifeguards, local authorities, rental rules, warnings, rescue flags, and your own limits. When in doubt, do not launch."

func ForceForSpeed(speed float64, unit string) int {
	mph := ToMPH(speed, unit)
	// Use continuous upper-bound thresholds so converted values do not fall
	// through small gaps between integer Beaufort table ranges.
	thresholds := []float64{1, 4, 8, 13, 19, 25, 32, 39, 47, 55, 64, 73}
	for force, upper := range thresholds {
		if mph < upper {
			return force
		}
	}
	return 12
}

func BandForForce(force int) Band {
	if force < 0 {
		force = 0
	}
	if force > 12 {
		force = 12
	}
	return Bands[force]
}

func ToMPH(speed float64, unit string) float64 {
	switch strings.ToLower(strings.TrimSpace(unit)) {
	case "", "mph":
		return speed
	case "kt", "kts", "knot", "knots":
		return speed * 1.15078
	case "kmh", "kph", "km/h":
		return speed * 0.621371
	case "mps", "m/s":
		return speed * 2.23694
	default:
		return speed
	}
}

var observationForce = map[string]int{
	"smooth": 0, "calm": 0, "glass": 0,
	"ripples": 1, "small_ripples": 1,
	"wavelets": 2, "large_wavelets": 3,
	"few_whitecaps": 3, "scattered_whitecaps": 3,
	"whitecaps": 4, "frequent_whitecaps": 4,
	"spray": 5, "many_whitecaps": 5,
	"foam_streaks": 6, "blowing_sand": 4,
	"snapping_flags": 4, "bending_trees": 5,
	"unstable_umbrellas": 5, "large_branches": 6,
}

func ObservationForce(obs []string) (int, []string) {
	max := 0
	var evidence []string
	for _, raw := range obs {
		key := normalizeKey(raw)
		if f, ok := observationForce[key]; ok {
			if f > max {
				max = f
			}
			evidence = append(evidence, fmt.Sprintf("%s suggests Beaufort %d", key, f))
		}
	}
	return max, evidence
}

func normalizeKey(s string) string {
	return strings.Trim(strings.ToLower(strings.NewReplacer(" ", "_", "-", "_").Replace(s)), "_,")
}

func Assess(in Input) Assessment {
	in.Activity = defaultString(in.Activity, "kayak")
	in.Skill = defaultString(in.Skill, "novice")
	in.Unit = defaultString(in.Unit, "mph")
	in.Fetch = defaultString(in.Fetch, "short")
	forecastForce := ForceForSpeed(in.WindSpeed, in.Unit)
	observedForce, obsEvidence := ObservationForce(in.Observations)
	effective := max(forecastForce, observedForce)
	var penalties, reasons []string
	var gustBand *Band
	if in.GustSpeed > 0 {
		gf := ForceForSpeed(in.GustSpeed, in.Unit)
		b := BandForForce(gf)
		gustBand = &b
		if gf >= forecastForce+3 {
			effective += 2
			penalties = append(penalties, "gusts are three or more Beaufort forces above steady wind (+2)")
		} else if gf >= forecastForce+2 {
			effective++
			penalties = append(penalties, "gusts are two Beaufort forces above steady wind (+1)")
		}
	}
	if strings.Contains(strings.ToLower(in.Trend), "ris") || strings.Contains(strings.ToLower(in.Trend), "increas") {
		effective++
		penalties = append(penalties, "rising wind trend (+1)")
	}
	fetchPenalty := FetchPenalty(in.Fetch, effective)
	if fetchPenalty > 0 {
		effective += fetchPenalty
		penalties = append(penalties, fmt.Sprintf("%s fetch increases chop and effort (+%d)", in.Fetch, fetchPenalty))
	}
	leg := DirectionRisk(in.WindDirection, in.RouteOut, in.ShoreToWater, in.Activity)
	if leg.Penalty > 0 {
		effective += leg.Penalty
		penalties = append(penalties, leg.Message)
	}
	if in.Children {
		effective++
		penalties = append(penalties, "children/pets reduce margin (+1)")
	}
	if !in.Flotation && isWaterActivity(in.Activity) {
		effective += 3
		penalties = append(penalties, "missing flotation/PFD for water activity (+3)")
	}
	if in.ColdWater {
		effective += 2
		penalties = append(penalties, "cold-water shock risk (+2)")
	}
	if effective > 12 {
		effective = 12
	}

	rec := recommendation(in, effective)
	if in.Warnings || in.ColdWater || (!in.Flotation && isWaterActivity(in.Activity)) {
		rec = "NO-GO"
	}
	if in.Warnings {
		reasons = append(reasons, "official warning/rescue flag/thunder rule: route away from self-management")
	}
	if observedForce > forecastForce {
		reasons = append(reasons, "observations are worse than forecast")
	}
	if leg.RelationToShore == "offshore" {
		reasons = append(reasons, "offshore wind can push swimmers, inflatables, and tired paddlers away from shore")
	}
	if leg.RouteReturn == "headwind_return" {
		reasons = append(reasons, "easy downwind outbound becomes hard headwind return")
	}
	if len(reasons) == 0 {
		reasons = append(reasons, fmt.Sprintf("effective Beaufort %d compared with %s/%s threshold", effective, normalizeKey(in.Skill), normalizeKey(in.Activity)))
	}

	return Assessment{Input: in, ForecastBand: BandForForce(forecastForce), GustBand: gustBand, ObservedForce: observedForce, ObservedEvidence: obsEvidence, EffectiveForce: effective, EffectiveBand: BandForForce(effective), Penalties: penalties, LegRisk: leg, Recommendation: rec, Reasons: reasons, Turnaround: Turnaround(in.Activity, in.Skill), Downgrades: Downgrades(rec), SafetyDisclaimer: Disclaimer}
}

func FetchPenalty(fetch string, force int) int {
	s := normalizeKey(fetch)
	switch s {
	case "medium", "moderate":
		if force >= 3 {
			return 1
		}
	case "long", "open", "exposed":
		if force >= 4 {
			return 2
		}
		if force >= 2 {
			return 1
		}
	}
	return 0
}

func DirectionRisk(windFrom, routeOut, shoreToWater, activity string) LegRisk {
	lr := LegRisk{RelationToShore: "unknown", RouteReturn: "unknown", Message: "direction not supplied; verify hardest leg before launching"}
	wind, okW := ParseDirection(windFrom)
	route, okR := ParseDirection(routeOut)
	shore, okS := ParseDirection(shoreToWater)
	if okW && okS {
		travel := norm(wind + 180)
		diff := angleDiff(travel, shore)
		if diff <= 45 {
			lr.RelationToShore = "offshore"
			if isWaterActivity(activity) {
				lr.Penalty += 1
			}
			lr.Message = "offshore wind direction adds drift risk (+1)"
		}
		if diff >= 135 {
			lr.RelationToShore = "onshore"
		}
		if diff > 45 && diff < 135 {
			lr.RelationToShore = "cross-shore"
		}
	}
	if okW && okR {
		travel := norm(wind + 180)
		if angleDiff(travel, route) <= 45 {
			lr.RouteReturn = "headwind_return"
			lr.Penalty += 1
			lr.Message = "downwind outbound means headwind return (+1)"
		}
		if angleDiff(travel, route) >= 135 {
			lr.RouteReturn = "headwind_outbound"
		}
		if d := angleDiff(travel, route); d > 45 && d < 135 {
			lr.RouteReturn = "crosswind_route"
			lr.Penalty += 1
			lr.Message = "crosswind route raises steering and drift effort (+1)"
		}
	}
	if lr.Message == "" {
		lr.Message = "direction supplied; no extra route penalty"
	}
	return lr
}

func ParseDirection(s string) (float64, bool) {
	s = strings.ToUpper(strings.TrimSpace(s))
	if s == "" {
		return 0, false
	}
	var v float64
	if _, err := fmt.Sscanf(s, "%f", &v); err == nil {
		return norm(v), true
	}
	m := map[string]float64{"N": 0, "NNE": 22.5, "NE": 45, "ENE": 67.5, "E": 90, "ESE": 112.5, "SE": 135, "SSE": 157.5, "S": 180, "SSW": 202.5, "SW": 225, "WSW": 247.5, "W": 270, "WNW": 292.5, "NW": 315, "NNW": 337.5}
	v, ok := m[s]
	return v, ok
}

func recommendation(in Input, force int) string {
	goMax, modMax := Thresholds(in.Activity, in.Skill)
	if force <= goMax {
		return "GO"
	}
	if force <= modMax {
		return "MODIFY"
	}
	return "NO-GO"
}

func Thresholds(activity, skill string) (int, int) {
	a, sk := normalizeKey(activity), normalizeKey(skill)
	baseGo, baseMod := 3, 4
	if strings.Contains(a, "paddleboard") || strings.Contains(a, "sup") || strings.Contains(a, "inflatable") || strings.Contains(a, "swim") {
		baseGo, baseMod = 2, 3
	}
	if strings.Contains(a, "kayak") || strings.Contains(a, "canoe") {
		baseGo, baseMod = 3, 4
	}
	if strings.Contains(a, "beach") || strings.Contains(a, "picnic") {
		baseGo, baseMod = 3, 5
	}
	if strings.Contains(a, "cliff") || strings.Contains(a, "viewpoint") || strings.Contains(a, "walk") {
		baseGo, baseMod = 5, 6
	}
	if sk == "intermediate" {
		baseGo++
		baseMod++
	}
	if sk == "advanced" || sk == "expert" {
		baseGo += 2
		baseMod += 2
	}
	return min(baseGo, 8), min(baseMod, 9)
}

func Turnaround(activity, skill string) string {
	goMax, modMax := Thresholds(activity, skill)
	return fmt.Sprintf("Turn around or downgrade if steady/observed wind reaches Beaufort %d; do not start at Beaufort %d+ for this profile.", goMax+1, modMax+1)
}

func Downgrades(rec string) []string {
	if rec == "GO" {
		return []string{"start into the wind first", "stay close to shore", "set a short check-in/turnaround time"}
	}
	if rec == "MODIFY" {
		return []string{"sheltered cove practice only", "shore walk or harbor viewing", "shorten route and start upwind", "rent with instructor/lifeguard support"}
	}
	return []string{"postpone", "indoor fallback", "protected shore walk well back from surf", "harbor cafe/viewpoint from shelter"}
}

func Card(a Assessment) string {
	var b strings.Builder
	fmt.Fprintf(&b, "BEAUFORTA DECISION CARD\nRecommendation: %s\nEffective: Beaufort %d (%s)\nForecast: Beaufort %d from %.1f %s\n", a.Recommendation, a.EffectiveForce, a.EffectiveBand.Name, a.ForecastBand.Force, a.Input.WindSpeed, a.Input.Unit)
	if a.ObservedForce > 0 {
		fmt.Fprintf(&b, "Observed: Beaufort %d (%s)\n", a.ObservedForce, strings.Join(a.ObservedEvidence, "; "))
	}
	fmt.Fprintf(&b, "Sea/Land clues: %s / %s\nHardest leg: %s, %s\nTurnaround: %s\nReasons:\n", a.EffectiveBand.Sea, a.EffectiveBand.Land, a.LegRisk.RelationToShore, a.LegRisk.RouteReturn, a.Turnaround)
	for _, r := range a.Reasons {
		fmt.Fprintf(&b, "- %s\n", r)
	}
	if len(a.Penalties) > 0 {
		fmt.Fprintf(&b, "Penalties:\n")
		for _, p := range a.Penalties {
			fmt.Fprintf(&b, "- %s\n", p)
		}
	}
	fmt.Fprintf(&b, "Safer options:\n")
	for _, d := range a.Downgrades {
		fmt.Fprintf(&b, "- %s\n", d)
	}
	fmt.Fprintf(&b, "Disclaimer: %s\n", a.SafetyDisclaimer)
	return b.String()
}

func JSON(v any) string { out, _ := json.MarshalIndent(v, "", "  "); return string(out) }

func ObservationNames() []string {
	keys := make([]string, 0, len(observationForce))
	for k := range observationForce {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func isWaterActivity(a string) bool {
	a = normalizeKey(a)
	return strings.Contains(a, "kayak") || strings.Contains(a, "canoe") || strings.Contains(a, "paddle") || strings.Contains(a, "sup") || strings.Contains(a, "swim") || strings.Contains(a, "float") || strings.Contains(a, "inflatable") || strings.Contains(a, "boat")
}
func norm(v float64) float64 {
	for v < 0 {
		v += 360
	}
	for v >= 360 {
		v -= 360
	}
	return v
}
func angleDiff(a, b float64) float64 {
	d := math.Abs(norm(a) - norm(b))
	if d > 180 {
		return 360 - d
	}
	return d
}
func defaultString(v, d string) string {
	if strings.TrimSpace(v) == "" {
		return d
	}
	return v
}
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
