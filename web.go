package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func escreveJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// NovoHandler monta as rotas locais do agente.
func NovoHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			escreveJSON(w, http.StatusNotFound, map[string]string{"erro": "rota não encontrada"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, Pagina)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		escreveJSON(w, http.StatusOK, map[string]any{"ok": true, "agente": "ara898", "porta": 8980})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		a, err := Analisar(DemoMostra())
		if err != nil {
			escreveJSON(w, http.StatusInternalServerError, map[string]string{"erro": err.Error()})
			return
		}
		escreveJSON(w, http.StatusOK, a)
	})
	mux.HandleFunc("/api/analisar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			escreveJSON(w, http.StatusMethodNotAllowed, map[string]string{"erro": "use POST"})
			return
		}
		var m Mostra
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&m); err != nil {
			escreveJSON(w, http.StatusBadRequest, map[string]string{"erro": "JSON inválido: " + err.Error()})
			return
		}
		a, err := Analisar(m)
		if err != nil {
			escreveJSON(w, http.StatusBadRequest, map[string]string{"erro": err.Error()})
			return
		}
		escreveJSON(w, http.StatusOK, a)
	})
	return mux
}

// Servir sobe o servidor só em 127.0.0.1:8980.
func Servir() error {
	fmt.Println("ARA 898 — Curadoria de Exposições em http://127.0.0.1:8980 (Ctrl+C para sair)")
	return http.ListenAndServe("127.0.0.1:8980", NovoHandler())
}
