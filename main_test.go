package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunHelp(t *testing.T) {
	var out, err bytes.Buffer
	code := run([]string{"--help"}, &out, &err)
	if code != 0 {
		t.Fatalf("code=%d err=%s", code, err.String())
	}
	if !strings.Contains(out.String(), "Commands:") {
		t.Fatalf("help missing commands: %s", out.String())
	}
}

func TestRunBeaufortText(t *testing.T) {
	var out, err bytes.Buffer
	code := run([]string{"beaufort", "--speed", "14", "--unit", "mph"}, &out, &err)
	if code != 0 {
		t.Fatalf("code=%d err=%s", code, err.String())
	}
	if !strings.Contains(out.String(), "Beaufort 4") {
		t.Fatalf("unexpected output: %s", out.String())
	}
}

func TestRunAssessJSON(t *testing.T) {
	var out, err bytes.Buffer
	code := run([]string{"assess", "--activity", "kayak", "--wind", "5", "--json"}, &out, &err)
	if code != 0 {
		t.Fatalf("code=%d err=%s", code, err.String())
	}
	if !strings.Contains(out.String(), "\"recommendation\": \"GO\"") {
		t.Fatalf("unexpected json: %s", out.String())
	}
}

func TestRunAssessCardNoGo(t *testing.T) {
	var out, err bytes.Buffer
	code := run([]string{"assess", "--activity", "paddleboard", "--wind", "14", "--gust", "22", "--fetch", "long", "--obs", "whitecaps", "--wind-dir", "W", "--route-out", "E", "--shore-to-water", "E"}, &out, &err)
	if code != 0 {
		t.Fatalf("code=%d err=%s", code, err.String())
	}
	got := out.String()
	if !strings.Contains(got, "Recommendation: NO-GO") || !strings.Contains(got, "BEAUFORTA DECISION CARD") {
		t.Fatalf("unexpected card: %s", got)
	}
}

func TestRunUnknownCommand(t *testing.T) {
	var out, err bytes.Buffer
	code := run([]string{"bogus"}, &out, &err)
	if code != 2 {
		t.Fatalf("code=%d", code)
	}
	if !strings.Contains(err.String(), "unknown command") {
		t.Fatalf("err=%s", err.String())
	}
}
