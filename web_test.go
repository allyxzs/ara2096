
package main

import (
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"porta":20960`) {
		t.Fatal(rec.Code, rec.Body.String())
	}
}
func TestExplainAPI(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/explain", strings.NewReader(`{"shape":"bridge","modules":140,"moduleMm":20,"energyWh":6,"control":"central"}`)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"score"`) {
		t.Fatal(rec.Code, rec.Body.String())
	}
}
func TestPageTrilingual(t *testing.T) {
	for _, s := range []string{`"en":`, `"pt":`, `"es":`, "localStorage", `data-lang="pt"`, "ara2096-lang", "id=\"tiles\""} {
		if !strings.Contains(paginaHTML, s) {
			t.Fatal("missing " + s)
		}
	}
	for _, k := range []string{`"run":`, `"recs":`, `"m_fill":`, `"r_more":`} {
		if strings.Count(paginaHTML, k) != 3 {
			t.Fatalf("key %s count %d", k, strings.Count(paginaHTML, k))
		}
	}
}
func TestReadmesLinked(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f)
		if err != nil || !strings.Contains(string(b), "README.pt-BR.md") || !strings.Contains(string(b), "README.es.md") {
			t.Fatal(f, err)
		}
	}
}
func TestDemoAPI(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Bridge over a gap") {
		t.Fatal(rec.Body.String())
	}
}
