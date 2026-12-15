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
	novoMux(6320).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("health status %d", rec.Code)
	}
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["ok"] != true || corpo["agente"] != "ara632" || corpo["porta"] != float64(6320) {
		t.Fatalf("health = %v", corpo)
	}
}

func TestDemoAPI(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux(6320).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/demo", nil))
	var res Resultado
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	if res.TotalRemessas != 5 || len(res.Rejeitados) != 1 {
		t.Fatalf("demo API = %+v", res)
	}
}

func TestPostRemessasJSONECSV(t *testing.T) {
	corpo := `{"pedidos":[{"id":"P1","destinatario":"Ana","cep":"20040-020","peso_kg":1.2,"altura_cm":10,"largura_cm":20,"comprimento_cm":30}]}`
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/remessas", strings.NewReader(corpo))
	req.Header.Set("Content-Type", "application/json")
	novoMux(6320).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST JSON status %d: %s", rec.Code, rec.Body.String())
	}
	var res Resultado
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil || res.TotalRemessas != 1 {
		t.Fatalf("POST JSON = %+v, %v", res, err)
	}

	csv := "id;destinatario;cep;peso_kg;altura_cm;largura_cm;comprimento_cm\nP1;Ana;20040-020;1,2;10;20;30\n"
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/remessas", strings.NewReader(csv))
	req.Header.Set("Content-Type", "text/csv")
	novoMux(6320).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST CSV status %d: %s", rec.Code, rec.Body.String())
	}
}

func TestPostInvalidoEMetodo(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux(6320).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/remessas", strings.NewReader("{quebrado")))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("JSON quebrado deveria dar 400, veio %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	novoMux(6320).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/remessas", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET em /api/remessas deveria dar 405, veio %d", rec.Code)
	}
}

func TestPagina(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux(6320).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("página status %d", rec.Code)
	}
	html := rec.Body.String()
	for _, trecho := range []string{"Ponte de Entregas", "balcão de expedição", "balanca", "/api/remessas"} {
		if !strings.Contains(html, trecho) {
			t.Fatalf("página sem %q", trecho)
		}
	}
	if strings.Contains(html, "http://cdn") || strings.Contains(html, "https://cdn") {
		t.Fatal("página não pode usar CDN")
	}
}
