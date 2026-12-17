package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestHealthDemoAndAssess(t *testing.T) {
	h := Handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1008"`) ||
		!strings.Contains(rec.Body.String(), `"porta":10080`) {
		t.Fatalf("health: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Serra Alta") {
		t.Fatalf("demo: %d", rec.Code)
	}
	body := `{"fragments":[{"name":"X","areaHa":10,"soilMoisturePct":10,"daysWithoutRain":50,"tempC":35,"windKmh":20,"heatSpots":2,"canopyPct":60,"pestPct":5,"deforestPressure":30}]}`
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/assess", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"level"`) {
		t.Fatalf("assess: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/assess", strings.NewReader("{}")))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("empty assess should be 400, got %d", rec.Code)
	}
}

func TestTrilingualPageAndReadmes(t *testing.T) {
	keyRe := regexp.MustCompile(`"([a-zA-Z]+)":`)
	sets := map[string]map[string]bool{}
	for _, lang := range []string{"en", "pt", "es"} {
		start := strings.Index(PaginaHTML, `"`+lang+`":{`)
		if start < 0 {
			t.Fatalf("missing %s dictionary", lang)
		}
		rest := PaginaHTML[start:]
		end := strings.Index(rest, "}")
		sets[lang] = map[string]bool{}
		for _, m := range keyRe.FindAllStringSubmatch(rest[:end], -1) {
			sets[lang][m[1]] = true
		}
		delete(sets[lang], lang)
	}
	for k := range sets["en"] {
		if !sets["pt"][k] || !sets["es"][k] {
			t.Fatalf("key %s missing in pt/es", k)
		}
	}
	if len(sets["en"]) != len(sets["pt"]) || len(sets["en"]) != len(sets["es"]) {
		t.Fatalf("dictionary sizes differ: %d %d %d", len(sets["en"]), len(sets["pt"]), len(sets["es"]))
	}
	for _, want := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage", "ara1008-lang"} {
		if !strings.Contains(PaginaHTML, want) {
			t.Fatalf("page missing %s", want)
		}
	}
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("missing %s", f)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
			if !strings.Contains(string(b), link) {
				t.Fatalf("%s missing link %s", f, link)
			}
		}
	}
}
