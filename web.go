package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"net/http"
)

//go:embed pagina.html
var paginaHTML string

const porta = 14520

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" { http.NotFound(w, r); return }
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, paginaHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"ok":true,"agente":"ara1452","porta":%d}`, porta)
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(Demo())
	})
	mux.HandleFunc("/api/rings", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost { http.Error(w, "POST only", 405); return }
		var in struct {
			Date       string  `json:"date"`
			DistanceAU float64 `json:"distance_au"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			http.Error(w, `{"error":"bad json"}`, 400); return
		}
		res, err := Rings(in.Date, in.DistanceAU)
		if err != nil { http.Error(w, fmt.Sprintf(`{"error":%q}`, err.Error()), 400); return }
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(res)
	})
	return mux
}

func serve() {
	fmt.Printf("ARA 1452 at http://127.0.0.1:%d\n", porta)
	http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), handler())
}
