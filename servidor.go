package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"unicode/utf8"
)

// Servidor 100% local: escuta só em 127.0.0.1:4820, sem rede externa,
// sem telemetria. A API responde JSON com 200/400/404/405.
const enderecoServidor = "127.0.0.1:4820"

const limiteCorpo = 3 << 20 // 3 MiB por requisição

type pedidoTexto struct {
	Texto          string `json:"texto"`
	Formato        string `json:"formato"`
	Nivel          *int   `json:"nivel"`
	ConteudoBase64 string `json:"conteudo_base64"`
}

func escreverJSON(w http.ResponseWriter, status int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(valor)
}

func erroJSON(w http.ResponseWriter, status int, msg string) {
	escreverJSON(w, status, map[string]string{"erro": msg})
}

func lerPedido(w http.ResponseWriter, r *http.Request) (pedidoTexto, bool) {
	var p pedidoTexto
	corpo, err := io.ReadAll(io.LimitReader(r.Body, limiteCorpo+1))
	if err != nil {
		erroJSON(w, http.StatusBadRequest, "não consegui ler o corpo da requisição")
		return p, false
	}
	if len(corpo) > limiteCorpo {
		erroJSON(w, http.StatusBadRequest, "corpo grande demais: limite de 3 MiB por requisição")
		return p, false
	}
	if err := json.Unmarshal(corpo, &p); err != nil {
		erroJSON(w, http.StatusBadRequest, "JSON inválido: "+err.Error())
		return p, false
	}
	return p, true
}

// formatoENivel aplica os padrões (gzip, nível 6) e valida o pedido.
func (p pedidoTexto) formatoENivel() (string, int, error) {
	formato := p.Formato
	if formato == "" {
		formato = FormatoGzip
	}
	if !formatoValido(formato) {
		return "", 0, fmt.Errorf("formato desconhecido: %q (use gzip, zlib ou flate)", formato)
	}
	nivel := 6
	if p.Nivel != nil {
		nivel = *p.Nivel
	}
	if !nivelValido(nivel) {
		return "", 0, fmt.Errorf("nível fora da faixa -2..9: %d", nivel)
	}
	return formato, nivel, nil
}

func novoManipulador() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rota := r.URL.Path
		metodos := map[string]string{
			"/":                 http.MethodGet,
			"/api/saude":        http.MethodGet,
			"/api/demo":         http.MethodGet,
			"/api/analisar":     http.MethodPost,
			"/api/estimar":      http.MethodPost,
			"/api/comprimir":    http.MethodPost,
			"/api/descomprimir": http.MethodPost,
		}
		metodoEsperado, existe := metodos[rota]
		if !existe {
			erroJSON(w, http.StatusNotFound, "rota não encontrada: "+rota)
			return
		}
		if r.Method != metodoEsperado {
			w.Header().Set("Allow", metodoEsperado)
			erroJSON(w, http.StatusMethodNotAllowed,
				fmt.Sprintf("método %s não permitido em %s; use %s", r.Method, rota, metodoEsperado))
			return
		}

		switch rota {
		case "/":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = io.WriteString(w, paginaHTML)

		case "/api/saude":
			escreverJSON(w, http.StatusOK, map[string]any{
				"ok": true, "agente": "ARA 482 Compressor", "endereco": enderecoServidor,
			})

		case "/api/demo":
			analise, err := Analisar(dadosDemo())
			if err != nil {
				erroJSON(w, http.StatusBadRequest, err.Error())
				return
			}
			escreverJSON(w, http.StatusOK, analise)

		case "/api/analisar":
			p, ok := lerPedido(w, r)
			if !ok {
				return
			}
			if p.Texto == "" {
				erroJSON(w, http.StatusBadRequest, "campo texto vazio: nada para analisar")
				return
			}
			analise, err := Analisar([]byte(p.Texto))
			if err != nil {
				erroJSON(w, http.StatusBadRequest, err.Error())
				return
			}
			escreverJSON(w, http.StatusOK, analise)

		case "/api/estimar":
			p, ok := lerPedido(w, r)
			if !ok {
				return
			}
			formato, nivel, err := p.formatoENivel()
			if err != nil {
				erroJSON(w, http.StatusBadRequest, err.Error())
				return
			}
			estimativa, err := Estimar([]byte(p.Texto), formato, nivel)
			if err != nil {
				erroJSON(w, http.StatusBadRequest, err.Error())
				return
			}
			escreverJSON(w, http.StatusOK, estimativa)

		case "/api/comprimir":
			p, ok := lerPedido(w, r)
			if !ok {
				return
			}
			if p.Texto == "" {
				erroJSON(w, http.StatusBadRequest, "campo texto vazio: nada para comprimir")
				return
			}
			formato, nivel, err := p.formatoENivel()
			if err != nil {
				erroJSON(w, http.StatusBadRequest, err.Error())
				return
			}
			resultado, saida, err := medir([]byte(p.Texto), formato, nivel)
			if err != nil {
				erroJSON(w, http.StatusBadRequest, err.Error())
				return
			}
			escreverJSON(w, http.StatusOK, map[string]any{
				"resultado":       resultado,
				"conteudo_base64": base64.StdEncoding.EncodeToString(saida),
				"nome_sugerido":   "arquivo.txt" + extensao(formato),
			})

		case "/api/descomprimir":
			p, ok := lerPedido(w, r)
			if !ok {
				return
			}
			dados, err := base64.StdEncoding.DecodeString(p.ConteudoBase64)
			if err != nil || len(dados) == 0 {
				erroJSON(w, http.StatusBadRequest, "conteudo_base64 inválido ou vazio")
				return
			}
			formato := p.Formato
			if formato == "" {
				formato = DetectarFormato(dados)
			}
			if !formatoValido(formato) {
				erroJSON(w, http.StatusBadRequest, "formato não detectado; informe gzip, zlib ou flate")
				return
			}
			saida, err := DescomprimirDados(dados, formato)
			if err != nil {
				erroJSON(w, http.StatusBadRequest, "não consegui descomprimir: "+err.Error())
				return
			}
			resposta := map[string]any{
				"formato": formato, "bytes": len(saida),
				"sha256": sha256Hex(saida), "utf8_valido": utf8.Valid(saida),
			}
			if utf8.Valid(saida) {
				resposta["texto"] = string(saida)
			} else {
				resposta["conteudo_base64"] = base64.StdEncoding.EncodeToString(saida)
			}
			escreverJSON(w, http.StatusOK, resposta)
		}
	})
}

func servir() error {
	fmt.Printf("ARA 482 Compressor — prensa aberta em http://%s (só local, Ctrl+C para fechar)\n", enderecoServidor)
	return http.ListenAndServe(enderecoServidor, novoManipulador())
}
