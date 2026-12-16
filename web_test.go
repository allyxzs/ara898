package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthEDemo(t *testing.T) {
	h := NovoHandler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara898"`) ||
		!strings.Contains(rec.Body.String(), `"porta":8980`) {
		t.Fatalf("health: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	var a Analise
	if err := json.Unmarshal(rec.Body.Bytes(), &a); err != nil || a.TotalObras != 12 {
		t.Fatalf("demo: %v %+v", err, a.TotalObras)
	}
}

func TestPaginaEPost(t *testing.T) {
	h := NovoHandler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Curadoria de Exposições") {
		t.Fatalf("página: %d", rec.Code)
	}
	corpo, _ := json.Marshal(DemoMostra())
	rec = httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/analisar", strings.NewReader(string(corpo)))
	h.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("POST analisar: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/analisar", strings.NewReader("{quebrado")))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("JSON quebrado devia dar 400, deu %d", rec.Code)
	}
}
