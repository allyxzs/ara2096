
package main

import "math"

// Programmable-matter teaching model: fixed per-shape complexity.
type Scenario struct {
	Name     string  `json:"name"`
	Shape    string  `json:"shape"`
	Modules  float64 `json:"modules"`
	ModuleMm float64 `json:"moduleMm"`
	EnergyWh float64 `json:"energyWh"`
	Control  string  `json:"control"`
}
type Metric struct {
	K string `json:"k"`
	V string `json:"v"`
}
type Result struct {
	Name            string   `json:"name"`
	Score           float64  `json:"score"`
	Grade           string   `json:"grade"`
	Metrics         []Metric `json:"metrics"`
	Recommendations []string `json:"recommendations"`
	Required        float64  `json:"-"`
	FillPct         float64  `json:"-"`
	Minutes         float64  `json:"-"`
	EnergyNeeded    float64  `json:"-"`
}

func shapeSpec(shape string) (required, complexity, spanModules float64) {
	switch shape {
	case "cube":
		return 64, 1.0, 4
	case "sphere":
		return 216, 1.8, 6
	case "gripper":
		return 48, 1.4, 6
	case "tower":
		return 180, 1.5, 12
	default: // bridge
		return 120, 1.6, 14
	}
}
func controlFactor(control string) float64 {
	switch control {
	case "swarm":
		return 0.72
	case "hybrid":
		return 0.88
	default:
		return 1.0
	}
}
func clamp(x, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, x)) }
func grade(score float64) string {
	switch {
	case score >= 80:
		return "A"
	case score >= 65:
		return "B"
	case score >= 50:
		return "C"
	case score >= 35:
		return "D"
	default:
		return "E"
	}
}
func Explain(s Scenario) Result {
	required, complexity, spanModules := shapeSpec(s.Shape)
	modules := clamp(s.Modules, 1, 100000)
	fill := clamp(modules/required, 0, 1)
	steps := modules * complexity
	parallel := math.Sqrt(modules) * controlFactor(s.Control)
	minutes := steps / math.Max(1, parallel) / 6.0 // ~6 moves/min per active front
	energyNeeded := modules * 0.02 * complexity
	energyRatio := clamp(s.EnergyWh/math.Max(0.001, energyNeeded), 0, 1)
	score := math.Round((100*(0.45*fill+0.30*energyRatio+0.25*controlFactor(s.Control)))*10) / 10
	recs := []string{}
	if fill < 0.85 {
		recs = append(recs, "more")
	}
	if energyRatio < 0.8 {
		recs = append(recs, "energy")
	}
	if s.Control == "swarm" {
		recs = append(recs, "swarm")
	}
	if modules > 2000 {
		recs = append(recs, "big")
	}
	if len(recs) == 0 {
		recs = append(recs, "good")
	}
	f := func(v float64, prec int) string { return formatFloat(v, prec) }
	return Result{Name: s.Name, Score: score, Grade: grade(score), Required: required, FillPct: fill * 100, Minutes: minutes, EnergyNeeded: energyNeeded,
		Metrics: []Metric{{"required", f(required, 0)}, {"fill", f(fill*100, 1)}, {"steps", f(steps, 0)}, {"minutes", f(minutes, 1)}, {"energy", f(energyNeeded, 2)}, {"span", f(spanModules*clamp(s.ModuleMm, 1, 500), 0)}},
		Recommendations: recs}
}
func DemoScenarios() []Scenario {
	return []Scenario{
		{"Bridge over a gap", "bridge", 140, 20, 6, "central"},
		{"Cube that rolls", "cube", 64, 25, 2, "hybrid"},
		{"Sphere shell", "sphere", 150, 15, 4, "swarm"},
		{"Gripper hand", "gripper", 60, 10, 2.5, "central"},
	}
}
