package main

import (
	"strings"
	"testing"
)

func TestAssessBoundsAndLevels(t *testing.T) {
	for _, f := range DemoFragments() {
		a := Assess(f)
		for _, v := range []float64{a.Risks.Fire, a.Risks.Drought, a.Risks.Pests, a.Risks.Deforestation, a.Overall} {
			if v < 0 || v > 100 {
				t.Fatalf("%s score out of bounds: %v", f.Name, v)
			}
		}
		if a.Level != Level(a.Overall) || len(a.Plan) == 0 {
			t.Fatalf("%s inconsistent level/plan: %+v", f.Name, a)
		}
	}
}

func TestDryWindyFragmentIsRedder(t *testing.T) {
	wet := Assess(Fragment{Name: "wet", SoilMoisturePct: 80, CanopyPct: 95})
	dry := Assess(Fragment{Name: "dry", SoilMoisturePct: 5, DaysWithoutRain: 60, TempC: 38, WindKmh: 40, HeatSpots: 4, CanopyPct: 40, DeforestPressure: 90})
	if dry.Risks.Fire <= wet.Risks.Fire || dry.Level != "red" {
		t.Fatalf("dry fragment should be red: %+v vs %+v", dry, wet)
	}
	found := false
	for _, c := range dry.Plan {
		if c == "patrol24h" {
			found = true
		}
	}
	if !found {
		t.Fatalf("red fire risk must plan 24h patrol: %v", dry.Plan)
	}
}

func TestDemoDeterministicAndGrafico(t *testing.T) {
	a, b := AssessAll(DemoFragments()), AssessAll(DemoFragments())
	if a[0].Overall != b[0].Overall || len(a) != 4 {
		t.Fatal("demo not deterministic")
	}
	svg := GraficoSVG()
	if !strings.HasPrefix(svg, "<svg") || svg != GraficoSVG() || !strings.Contains(svg, "Serra Alta") {
		t.Fatal("grafico not deterministic svg")
	}
}
