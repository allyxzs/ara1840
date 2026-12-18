package main

import (
	"os"
	"strings"
	"testing"
)

func TestDemoTotals(t *testing.T) {
	a := demoAnalysis()
	if a.Summary["total_nights"] != "36" || a.Summary["lodging_total"] != "1851.00" {
		t.Fatalf("summary %+v", a.Summary)
	}
	if !strings.Contains(a.Headline, "saved") {
		t.Fatal(a.Headline)
	}
}
func TestEmissionsAndRoutine(t *testing.T) {
	a, err := analyze(Input{Stays: []Stay{{"X", 14, 10, "train", 100}, {"Y", 7, 10, "bike", 50}}})
	if err != nil {
		t.Fatal(err)
	}
	if a.Summary["co2_kg"] != "3.50" || a.Summary["slow_score"] != "75/100" {
		t.Fatalf("%+v", a.Summary)
	}
}
func TestRejects(t *testing.T) {
	if _, err := analyze(Input{}); err == nil {
		t.Fatal("empty")
	}
	if _, err := analyze(Input{Stays: []Stay{{"X", 1, 1, "rocket", 1}}}); err == nil {
		t.Fatal("mode")
	}
	if _, err := analyze(Input{Stays: []Stay{{"X", 0, 1, "bus", 1}}}); err == nil {
		t.Fatal("nights")
	}
}
func TestChartDeterministic(t *testing.T) {
	if chartSVG(demoAnalysis()) != chartSVG(demoAnalysis()) {
		t.Fatal("chart")
	}
}
func TestTrilingual(t *testing.T) {
	for _, l := range []string{`"en":`, `"pt":`, `"es":`} {
		if !strings.Contains(paginaHTML, l) {
			t.Fatalf("missing %s", l)
		}
	}
	for _, k := range []string{"title", "sub", "hero", "note", "demo", "analyze", "input", "result", "summary", "footer"} {
		if strings.Count(paginaHTML, `"`+k+`":`) < 3 {
			t.Fatalf("key %s not in 3 languages", k)
		}
	}
	if !strings.Contains(paginaHTML, "localStorage") {
		t.Fatal("localStorage")
	}
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f)
		if err != nil || !strings.Contains(string(b), "README.pt-BR.md") || !strings.Contains(string(b), "demo.gif") {
			t.Fatalf("%s links", f)
		}
	}
}
