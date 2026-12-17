package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

const Porta = 10080

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(PaginaHTML))
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"ok": true, "agente": "ara1008", "porta": Porta})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"referenceDate": "2026-12-17", "assessments": AssessAll(DemoFragments())})
	})
	assess := func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		var in struct {
			Fragments []Fragment `json:"fragments"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil || len(in.Fragments) == 0 {
			http.Error(w, `{"error":"expected {\"fragments\":[...]}"}`, http.StatusBadRequest)
			return
		}
		writeJSON(w, map[string]any{"assessments": AssessAll(in.Fragments)})
	}
	mux.HandleFunc("/api/assess", assess)
	mux.HandleFunc("/api/avaliar", assess)
	return mux
}

func Serve() error {
	fmt.Printf("ARA 1008 Forest Guardian at http://127.0.0.1:%d (local only)\n", Porta)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", Porta), Handler())
}
