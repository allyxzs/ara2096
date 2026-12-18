
package main

import "testing"

func TestBridgeFeasible(t *testing.T) {
	r := Explain(Scenario{"b", "bridge", 140, 20, 6, "central"})
	if r.Score < 90 || r.FillPct != 100 {
		t.Fatalf("score=%v fill=%v", r.Score, r.FillPct)
	}
}
func TestUnderfilled(t *testing.T) {
	r := Explain(Scenario{"s", "sphere", 40, 15, 4, "central"})
	found := false
	for _, c := range r.Recommendations {
		if c == "more" {
			found = true
		}
	}
	if !found || r.Score > 70 {
		t.Fatalf("%+v", r)
	}
}
func TestEnergyShort(t *testing.T) {
	r := Explain(Scenario{"t", "tower", 200, 20, 0.5, "central"})
	found := false
	for _, c := range r.Recommendations {
		if c == "energy" {
			found = true
		}
	}
	if !found {
		t.Fatal(r.Recommendations)
	}
}
func TestControlOrdering(t *testing.T) {
	c := Explain(Scenario{"x", "cube", 64, 20, 5, "central"}).Score
	s := Explain(Scenario{"x", "cube", 64, 20, 5, "swarm"}).Score
	if !(c > s) {
		t.Fatalf("%v %v", c, s)
	}
}
func TestMoreModulesFasterPerStep(t *testing.T) {
	a := Explain(Scenario{"x", "bridge", 120, 20, 50, "central"})
	b := Explain(Scenario{"x", "bridge", 480, 20, 50, "central"})
	if !(b.Minutes > a.Minutes && b.Minutes < a.Minutes*4) {
		t.Fatalf("%v %v", a.Minutes, b.Minutes)
	}
}
func TestGrades(t *testing.T) {
	if grade(90) != "A" || grade(10) != "E" {
		t.Fatal("grades")
	}
}
func TestDemoDeterministic(t *testing.T) {
	if GraficoSVG() != GraficoSVG() {
		t.Fatal("grafico not deterministic")
	}
}
func TestShapeSpecs(t *testing.T) {
	req, _, _ := shapeSpec("sphere")
	if req != 216 {
		t.Fatal(req)
	}
}
