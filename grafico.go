
package main

import "fmt"

func formatFloat(v float64, prec int) string { return fmt.Sprintf("%.*f", prec, v) }
func GraficoSVG() string {
	s := `<svg xmlns="http://www.w3.org/2000/svg" width="900" height="460" viewBox="0 0 900 460"><rect width="900" height="460" fill="#0b1220"/><text x="40" y="52" fill="#e8f2fb" font-family="sans-serif" font-size="28" font-weight="bold">ARA 2096 · Feasibility by morph scenario</text>`
	for i, sc := range DemoScenarios() {
		r := Explain(sc)
		y := 100 + i*84
		s += fmt.Sprintf(`<text x="40" y="%d" fill="#a9c2d8" font-family="sans-serif" font-size="19">%s (%s)</text><rect x="40" y="%d" width="560" height="26" rx="13" fill="#ffffff22"/><rect x="40" y="%d" width="%d" height="26" rx="13" fill="#fb923c"/><text x="620" y="%d" fill="#fb923c" font-family="sans-serif" font-size="24" font-weight="bold">%.1f (%s)</text>`, y, sc.Name, sc.Shape, y+10, y+10, int(r.Score*5.6), y+32, r.Score, r.Grade)
	}
	s += `<text x="40" y="440" fill="#7d97ad" font-family="sans-serif" font-size="15">Deterministic demo · reference 2026-12-18 · teaching estimates, not engineering guarantees</text></svg>` + "\n"
	return s
}
