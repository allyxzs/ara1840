package main

import (
	"fmt"
	"math"
	"sort"
)

type Stay struct {
	Place   string  `json:"place"`
	Nights  float64 `json:"nights"`
	Nightly float64 `json:"nightly"`
	Mode    string  `json:"mode"`
	Km      float64 `json:"km"`
}
type Input struct {
	Stays []Stay `json:"stays"`
}
type Item struct {
	Name   string  `json:"name"`
	Value  float64 `json:"value"`
	Detail string  `json:"detail"`
}
type Analysis struct {
	Agent    string            `json:"agent"`
	Summary  map[string]string `json:"summary"`
	Items    []Item            `json:"items"`
	Headline string            `json:"-"`
}

var factors = map[string]float64{"train": 0.035, "bus": 0.06, "bike": 0, "walk": 0, "ferry": 0.12}

const flightFactor = 0.18 // kg CO2e per km, rough planning estimate

func analyze(in Input) (Analysis, error) {
	if len(in.Stays) == 0 {
		return Analysis{}, fmt.Errorf("stays must not be empty")
	}
	var items []Item
	var nights, lodging, co2, flightCo2, routineSum float64
	for _, s := range in.Stays {
		if s.Place == "" || s.Nights <= 0 || s.Nightly < 0 || s.Km < 0 {
			return Analysis{}, fmt.Errorf("%s: nights > 0, nightly/km >= 0", s.Place)
		}
		f, ok := factors[s.Mode]
		if !ok {
			return Analysis{}, fmt.Errorf("%s: unknown mode %q (train|bus|bike|walk|ferry)", s.Place, s.Mode)
		}
		cost := s.Nights * s.Nightly
		e := s.Km * f
		routine := math.Min(s.Nights, 14) / 14 * 100
		nights += s.Nights
		lodging += cost
		co2 += e
		flightCo2 += s.Km * flightFactor
		routineSum += routine
		items = append(items, Item{s.Place, s.Nights, fmt.Sprintf("%.0f nights · lodging %.2f · %s %.0f km · %.2f kg CO2e · routine %.0f/100", s.Nights, cost, s.Mode, s.Km, e, routine)})
	}
	avg := nights / float64(len(in.Stays))
	slow := routineSum / float64(len(in.Stays))
	saved := flightCo2 - co2
	summary := map[string]string{
		"total_nights": fmt.Sprintf("%.0f", nights), "lodging_total": fmt.Sprintf("%.2f", lodging),
		"avg_stay_nights": fmt.Sprintf("%.2f", avg), "co2_kg": fmt.Sprintf("%.2f", co2),
		"saved_vs_flight_kg": fmt.Sprintf("%.2f", saved), "slow_score": fmt.Sprintf("%.0f/100", slow),
	}
	headline := fmt.Sprintf("%.0f nights · lodging %.2f · avg stay %.2f nights · %.2f kg CO2e (saved %.2f vs flying) · slow score %.0f/100", nights, lodging, avg, co2, saved, slow)
	return Analysis{"ara1840", summary, items, headline}, nil
}

func demoInput() Input {
	return Input{Stays: []Stay{
		{"Porto", 14, 55, "train", 310}, {"Coimbra", 10, 42, "train", 120},
		{"Évora", 7, 48, "bus", 210}, {"Sintra", 5, 65, "bike", 45},
	}}
}
func demoAnalysis() Analysis { a, _ := analyze(demoInput()); return a }
func demoText() string {
	a := demoAnalysis()
	out := "ARA 1840 — Slow Travel Planner (demo, 2026-12-18)\n"
	for _, i := range a.Items {
		out += fmt.Sprintf("- %-22s %s\n", i.Name, i.Detail)
	}
	return out + a.Headline + "\n"
}
func chartSVG(a Analysis) string {
	mx := 1.0
	for _, i := range a.Items {
		mx = math.Max(mx, i.Value)
	}
	h := 70 + len(a.Items)*46
	rows := ""
	for idx, i := range a.Items {
		y := 56 + idx*46
		bw := math.Max(4, 460*i.Value/mx)
		rows += fmt.Sprintf("<text x=\"24\" y=\"%d\" fill=\"#dbeafe\" font-size=\"15\">%s</text><rect x=\"230\" y=\"%d\" width=\"%.1f\" height=\"34\" rx=\"9\" fill=\"#a3e635\"/><text x=\"%.1f\" y=\"%d\" fill=\"#e8eef7\" font-size=\"15\">%.2f</text>\n", y+22, i.Name, y, bw, 238+bw, y+22, i.Value)
	}
	_ = sort.StringSlice{}
	return fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"760\" height=\"%d\" viewBox=\"0 0 760 %d\"><rect width=\"760\" height=\"%d\" fill=\"#070b14\"/><text x=\"24\" y=\"34\" fill=\"#a3e635\" font-size=\"20\" font-weight=\"bold\">Nights per stay (demo)</text>\n%s</svg>\n", h, h, h, rows)
}
