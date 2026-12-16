package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("health status %d", rec.Code)
	}
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["ok"] != true || corpo["agente"] != "ara832" || corpo["porta"] != float64(8320) {
		t.Fatalf("health inesperado: %v", corpo)
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("sem header seguro")
	}
}

func TestDemoAPI(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/demo", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("demo status %d", rec.Code)
	}
	var res Resultado
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	if res.Artista != "Maré Alta" || len(res.Variantes) != 3 || res.DuracaoTotalS != 1784 {
		t.Fatalf("demo inesperada: %+v", res.Artista)
	}
}

func TestPostCapa(t *testing.T) {
	corpo := `{"artista":"Trio Teste","album":"Noite Clara","genero":"jazz","clima":"noturno","faixas":[{"titulo":"Um","duracao_s":200},{"titulo":"Dois","duracao_s":210},{"titulo":"Três","duracao_s":190}]}`
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/capa", strings.NewReader(corpo))
	novoMux().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST status %d: %s", rec.Code, rec.Body.String())
	}
	var res Resultado
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	if res.Motivo != "ondas sonoras" || !strings.Contains(res.ContracapaSVG, "Três") {
		t.Fatalf("resultado inesperado: %q", res.Motivo)
	}
}

func TestPostErros(t *testing.T) {
	for _, corpo := range []string{
		`{"artista":"X","album":"Y","genero":"forró","clima":"noturno","faixas":[{"titulo":"Um","duracao_s":10}]}`,
		`{"artista":"X","album":"Y","genero":"rock","clima":"noturno","faixas":[]}`,
		`não é json`,
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/capa", strings.NewReader(corpo))
		novoMux().ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("esperava 400, veio %d (%s)", rec.Code, corpo)
		}
		var e map[string]string
		if err := json.Unmarshal(rec.Body.Bytes(), &e); err != nil || e["erro"] == "" {
			t.Fatalf("erro sem campo erro: %s", rec.Body.String())
		}
	}
	// método errado
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/capa", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET /api/capa devia ser 405, veio %d", rec.Code)
	}
}

func TestPagina(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("página status %d", rec.Code)
	}
	pagina := rec.Body.String()
	for _, trecho := range []string{"engradado", "virar o disco", "divisória", "/api/capa", "etiqueta"} {
		if !strings.Contains(pagina, trecho) {
			t.Errorf("página sem %q", trecho)
		}
	}
	if strings.Contains(pagina, "http://") && !strings.Contains(pagina, "127.0.0.1") {
		t.Error("página referencia recurso externo")
	}
}
