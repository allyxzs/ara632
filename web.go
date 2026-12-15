package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// Servidor local: só 127.0.0.1, sem rede externa, sem CDN.
func novoMux(porta int) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, paginaHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, map[string]any{"ok": true, "agente": "ara632", "porta": porta})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, resultadoDemo())
	})
	mux.HandleFunc("/api/remessas", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			escreverErro(w, http.StatusMethodNotAllowed, "use POST com o JSON (ou CSV) de pedidos")
			return
		}
		dados, err := io.ReadAll(io.LimitReader(r.Body, 2<<20))
		if err != nil {
			escreverErro(w, http.StatusBadRequest, err.Error())
			return
		}
		var res Resultado
		if strings.Contains(r.Header.Get("Content-Type"), "csv") {
			res, err = analisarCSV(dados)
		} else {
			res, err = analisarJSON(dados)
		}
		if err != nil {
			escreverErro(w, http.StatusBadRequest, err.Error())
			return
		}
		escreverJSON(w, res)
	})
	return mux
}

func escreverJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.Encode(v)
}

func escreverErro(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]any{"ok": false, "erro": msg})
}

func servir(porta int) error {
	fmt.Printf("ARA 632 · Ponte de Entregas — balcão de expedição em http://127.0.0.1:%d (Ctrl+C para parar)\n", porta)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), novoMux(porta))
}
