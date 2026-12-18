
package main

import (
	_ "embed"
	"encoding/json"
	"net/http"
)

//go:embed pagina.html
var paginaHTML string

const Port = 20960

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(paginaHTML))
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"ok": true, "agente": "ara2096", "porta": Port})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, demoPayload()) })
	mux.HandleFunc("/api/explain", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", 405)
			return
		}
		var s Scenario
		if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
			http.Error(w, "invalid json", 400)
			return
		}
		if s.Name == "" {
			s.Name = "Scenario"
		}
		writeJSON(w, Explain(s))
	})
	return mux
}
func demoPayload() map[string]any {
	items := []Result{}
	for _, s := range DemoScenarios() {
		items = append(items, Explain(s))
	}
	return map[string]any{"agente": "ara2096", "referenceDate": "2026-12-18", "items": items}
}
