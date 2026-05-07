package beauforta

import "testing"

func TestForceForSpeedMPH(t *testing.T) {
	tests := []struct {
		speed float64
		want  int
	}{{0, 0}, {2, 1}, {5, 2}, {10, 3}, {14, 4}, {22, 5}, {30, 6}, {35, 7}, {45, 8}, {50, 9}, {60, 10}, {70, 11}, {80, 12}}
	for _, tt := range tests {
		if got := ForceForSpeed(tt.speed, "mph"); got != tt.want {
			t.Fatalf("ForceForSpeed(%v)= %d want %d", tt.speed, got, tt.want)
		}
	}
}

func TestUnitConversions(t *testing.T) {
	if got := ForceForSpeed(10, "knots"); got != 3 {
		t.Fatalf("10 knots force=%d want 3", got)
	}
	if got := ForceForSpeed(20, "kmh"); got != 3 {
		t.Fatalf("20 kmh force=%d want 3", got)
	}
	if got := ForceForSpeed(6, "mps"); got != 4 {
		t.Fatalf("6 mps force=%d want 4", got)
	}
}

func TestObservationForce(t *testing.T) {
	f, ev := ObservationForce([]string{"ripples", "whitecaps", "bending trees"})
	if f != 5 {
		t.Fatalf("observed force=%d want 5", f)
	}
	if len(ev) != 3 {
		t.Fatalf("evidence count=%d want 3", len(ev))
	}
}

func TestFetchPenalty(t *testing.T) {
	tests := []struct {
		fetch       string
		force, want int
	}{{"short", 4, 0}, {"medium", 3, 1}, {"long", 2, 1}, {"long", 4, 2}}
	for _, tt := range tests {
		if got := FetchPenalty(tt.fetch, tt.force); got != tt.want {
			t.Fatalf("FetchPenalty(%s,%d)=%d want %d", tt.fetch, tt.force, got, tt.want)
		}
	}
}

func TestDirectionRiskOffshore(t *testing.T) {
	lr := DirectionRisk("W", "N", "E", "kayak")
	if lr.RelationToShore != "offshore" || lr.Penalty == 0 {
		t.Fatalf("offshore risk=%+v", lr)
	}
}

func TestDirectionRiskHeadwindReturn(t *testing.T) {
	lr := DirectionRisk("W", "E", "", "kayak")
	if lr.RouteReturn != "headwind_return" || lr.Penalty == 0 {
		t.Fatalf("return risk=%+v", lr)
	}
}

func TestAssessNoviceSUPWhitecapsNoGo(t *testing.T) {
	a := Assess(Input{Activity: "paddleboard", Skill: "novice", WindSpeed: 12, GustSpeed: 22, Unit: "mph", Fetch: "long", Observations: []string{"whitecaps"}, Flotation: true, WindDirection: "W", RouteOut: "E", ShoreToWater: "E"})
	if a.Recommendation != "NO-GO" {
		t.Fatalf("rec=%s force=%d penalties=%v", a.Recommendation, a.EffectiveForce, a.Penalties)
	}
	if a.EffectiveForce < 6 {
		t.Fatalf("effective too low: %d", a.EffectiveForce)
	}
}

func TestAssessCalmKayakGo(t *testing.T) {
	a := Assess(Input{Activity: "kayak", Skill: "novice", WindSpeed: 5, Unit: "mph", Fetch: "short", Flotation: true})
	if a.Recommendation != "GO" {
		t.Fatalf("rec=%s", a.Recommendation)
	}
}

func TestAssessOfficialWarningsNoGo(t *testing.T) {
	a := Assess(Input{Activity: "beach", Skill: "novice", WindSpeed: 2, Unit: "mph", Fetch: "short", Flotation: true, Warnings: true})
	if a.Recommendation != "NO-GO" {
		t.Fatalf("warning rec=%s", a.Recommendation)
	}
}

func TestMissingFlotationNoGo(t *testing.T) {
	a := Assess(Input{Activity: "kayak", Skill: "advanced", WindSpeed: 2, Unit: "mph", Fetch: "short", Flotation: false})
	if a.Recommendation != "NO-GO" {
		t.Fatalf("missing flotation rec=%s", a.Recommendation)
	}
}

func TestBeachThresholdModify(t *testing.T) {
	a := Assess(Input{Activity: "beach", Skill: "novice", WindSpeed: 18, Unit: "mph", Fetch: "short", Flotation: true})
	if a.Recommendation != "MODIFY" {
		t.Fatalf("beach rec=%s force=%d", a.Recommendation, a.EffectiveForce)
	}
}

func TestJSONContainsRecommendation(t *testing.T) {
	a := Assess(Input{Activity: "kayak", Skill: "novice", WindSpeed: 5, Unit: "mph", Fetch: "short", Flotation: true})
	j := JSON(a)
	if !(len(j) > 0) || !contains(j, "recommendation") || !contains(j, "GO") {
		t.Fatalf("bad json: %s", j)
	}
}

func TestParseDirectionNumericAndCompass(t *testing.T) {
	if d, ok := ParseDirection("SW"); !ok || d != 225 {
		t.Fatalf("SW=%v %v", d, ok)
	}
	if d, ok := ParseDirection("450"); !ok || d != 90 {
		t.Fatalf("450=%v %v", d, ok)
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
