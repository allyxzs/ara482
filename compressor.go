package main

import (
	"bytes"
	"compress/flate"
	"compress/gzip"
	"compress/zlib"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
)

// Formatos suportados, todos da biblioteca padrão do Go (compress/*).
// Nenhum dado sai da máquina: comprimir e descomprimir são operações locais.
const (
	FormatoGzip  = "gzip"
	FormatoZlib  = "zlib"
	FormatoFlate = "flate"
)

// NiveisComparados são os níveis testados na comparação lado a lado.
// -2 = só Huffman, 0 = sem compressão (armazenado), 1 = mais rápido,
// 6 = padrão do DEFLATE, 9 = compressão máxima.
var NiveisComparados = []int{-2, 0, 1, 6, 9}

var FormatosComparados = []string{FormatoGzip, FormatoZlib, FormatoFlate}

func formatoValido(f string) bool {
	for _, v := range FormatosComparados {
		if f == v {
			return true
		}
	}
	return false
}

func nivelValido(n int) bool { return n >= -2 && n <= 9 }

func rotuloNivel(n int) string {
	switch n {
	case -2:
		return "só Huffman"
	case -1, 6:
		return "padrão"
	case 0:
		return "sem compressão"
	case 1:
		return "mais rápido"
	case 9:
		return "máximo"
	default:
		return fmt.Sprintf("nível %d", n)
	}
}

func extensao(formato string) string {
	switch formato {
	case FormatoGzip:
		return ".gz"
	case FormatoZlib:
		return ".zlib"
	default:
		return ".deflate"
	}
}

func sha256Hex(dados []byte) string {
	s := sha256.Sum256(dados)
	return hex.EncodeToString(s[:])
}

// ComprimirDados comprime em memória. O cabeçalho gzip vai sem nome e sem
// data (ModTime zero), então a mesma entrada gera sempre os mesmos bytes.
func ComprimirDados(dados []byte, formato string, nivel int) ([]byte, error) {
	if !formatoValido(formato) {
		return nil, fmt.Errorf("formato desconhecido: %q (use gzip, zlib ou flate)", formato)
	}
	if !nivelValido(nivel) {
		return nil, fmt.Errorf("nível fora da faixa -2..9: %d", nivel)
	}
	var buf bytes.Buffer
	var w io.WriteCloser
	var err error
	switch formato {
	case FormatoGzip:
		w, err = gzip.NewWriterLevel(&buf, nivel)
	case FormatoZlib:
		w, err = zlib.NewWriterLevel(&buf, nivel)
	case FormatoFlate:
		w, err = flate.NewWriter(&buf, nivel)
	}
	if err != nil {
		return nil, err
	}
	if _, err := w.Write(dados); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func DescomprimirDados(dados []byte, formato string) ([]byte, error) {
	if !formatoValido(formato) {
		return nil, fmt.Errorf("formato desconhecido: %q (use gzip, zlib ou flate)", formato)
	}
	var r io.ReadCloser
	var err error
	br := bytes.NewReader(dados)
	switch formato {
	case FormatoGzip:
		r, err = gzip.NewReader(br)
	case FormatoZlib:
		r, err = zlib.NewReader(br)
	case FormatoFlate:
		r = flate.NewReader(br)
	}
	if err != nil {
		return nil, err
	}
	defer r.Close()
	return io.ReadAll(r)
}

// DetectarFormato reconhece gzip e zlib pelos bytes mágicos. O flate puro
// (DEFLATE cru) não tem cabeçalho, então não é detectável — devolve "".
func DetectarFormato(dados []byte) string {
	if len(dados) >= 2 && dados[0] == 0x1f && dados[1] == 0x8b {
		return FormatoGzip
	}
	if len(dados) >= 2 && dados[0]&0x0f == 8 && (int(dados[0])<<8|int(dados[1]))%31 == 0 {
		return FormatoZlib
	}
	return ""
}

// Resultado de uma compressão concreta.
type Resultado struct {
	Formato          string  `json:"formato"`
	Nivel            int     `json:"nivel"`
	RotuloNivel      string  `json:"rotulo_nivel"`
	Original         int     `json:"original_bytes"`
	Comprimido       int     `json:"comprimido_bytes"`
	Razao            float64 `json:"razao"` // comprimido / original
	EconomiaPct      float64 `json:"economia_pct"`
	SHA256Original   string  `json:"sha256_original"`
	SHA256Comprimido string  `json:"sha256_comprimido"`
}

func medir(dados []byte, formato string, nivel int) (Resultado, []byte, error) {
	saida, err := ComprimirDados(dados, formato, nivel)
	if err != nil {
		return Resultado{}, nil, err
	}
	r := Resultado{
		Formato: formato, Nivel: nivel, RotuloNivel: rotuloNivel(nivel),
		Original: len(dados), Comprimido: len(saida),
		SHA256Original: sha256Hex(dados), SHA256Comprimido: sha256Hex(saida),
	}
	if len(dados) > 0 {
		r.Razao = float64(len(saida)) / float64(len(dados))
		r.EconomiaPct = (1 - r.Razao) * 100
	}
	return r, saida, nil
}

// Estimativa é a previsão de tamanho feita a partir de uma amostra, antes
// de comprimir o arquivo inteiro.
type Estimativa struct {
	Formato       string  `json:"formato"`
	Nivel         int     `json:"nivel"`
	Original      int     `json:"original_bytes"`
	AmostraBytes  int     `json:"amostra_bytes"`
	Exata         bool    `json:"exata"` // true quando a amostra é o arquivo todo
	RazaoAmostra  float64 `json:"razao_amostra"`
	EstimadoBytes int     `json:"estimado_bytes"`
	EconomiaPct   float64 `json:"economia_pct"`
}

const tamanhoAmostra = 65536

// amostrar pega três janelas determinísticas (começo, meio e fim) somando
// até 64 KiB, para a estimativa não depender só do cabeçalho do arquivo.
func amostrar(dados []byte) []byte {
	if len(dados) <= tamanhoAmostra {
		return dados
	}
	terco := tamanhoAmostra / 3
	meio := len(dados)/2 - terco/2
	amostra := make([]byte, 0, tamanhoAmostra)
	amostra = append(amostra, dados[:terco]...)
	amostra = append(amostra, dados[meio:meio+terco]...)
	amostra = append(amostra, dados[len(dados)-terco:]...)
	return amostra
}

func Estimar(dados []byte, formato string, nivel int) (Estimativa, error) {
	if len(dados) == 0 {
		return Estimativa{}, errors.New("nada para estimar: entrada vazia")
	}
	amostra := amostrar(dados)
	comprimida, err := ComprimirDados(amostra, formato, nivel)
	if err != nil {
		return Estimativa{}, err
	}
	razao := float64(len(comprimida)) / float64(len(amostra))
	estimado := int(math.Round(razao * float64(len(dados))))
	if len(amostra) == len(dados) {
		estimado = len(comprimida)
	}
	return Estimativa{
		Formato: formato, Nivel: nivel, Original: len(dados),
		AmostraBytes: len(amostra), Exata: len(amostra) == len(dados),
		RazaoAmostra: razao, EstimadoBytes: estimado,
		EconomiaPct: (1 - razao) * 100,
	}, nil
}

// Analise é o retrato completo: entropia, estimativa e a grade
// formato × nível com o melhor resultado destacado.
type Analise struct {
	Original    int         `json:"original_bytes"`
	Entropia    float64     `json:"entropia_bits_por_byte"`
	BytesUnicos int         `json:"bytes_unicos"`
	Estimativa  Estimativa  `json:"estimativa_gzip_nivel6"`
	Resultados  []Resultado `json:"resultados"`
	Melhor      Resultado   `json:"melhor"`
}

// Entropia de Shannon em bits por byte: perto de 8, quase nada comprime;
// perto de 0, o arquivo é muito repetitivo.
func Entropia(dados []byte) (float64, int) {
	if len(dados) == 0 {
		return 0, 0
	}
	var contagem [256]int
	for _, b := range dados {
		contagem[b]++
	}
	entropia := 0.0
	unicos := 0
	for _, c := range contagem {
		if c == 0 {
			continue
		}
		unicos++
		p := float64(c) / float64(len(dados))
		entropia -= p * math.Log2(p)
	}
	return entropia, unicos
}

func Analisar(dados []byte) (Analise, error) {
	if len(dados) == 0 {
		return Analise{}, errors.New("nada para analisar: entrada vazia")
	}
	entropia, unicos := Entropia(dados)
	estimativa, err := Estimar(dados, FormatoGzip, 6)
	if err != nil {
		return Analise{}, err
	}
	a := Analise{
		Original: len(dados), Entropia: entropia, BytesUnicos: unicos,
		Estimativa: estimativa,
	}
	for _, formato := range FormatosComparados {
		for _, nivel := range NiveisComparados {
			r, _, err := medir(dados, formato, nivel)
			if err != nil {
				return Analise{}, err
			}
			a.Resultados = append(a.Resultados, r)
			if a.Melhor.Comprimido == 0 || r.Comprimido < a.Melhor.Comprimido {
				a.Melhor = r
			}
		}
	}
	return a, nil
}

// ComprimirArquivo grava o comprimido em destino SEM tocar no original:
// recusa destino igual à origem e recusa sobrescrever arquivo existente.
// Antes de gravar, descomprime em memória e confere o SHA-256.
func ComprimirArquivo(origem, destino, formato string, nivel int) (Resultado, error) {
	dados, err := os.ReadFile(origem)
	if err != nil {
		return Resultado{}, err
	}
	if destino == "" {
		destino = origem + extensao(formato)
	}
	if err := recusarSobrescrita(origem, destino); err != nil {
		return Resultado{}, err
	}
	r, saida, err := medir(dados, formato, nivel)
	if err != nil {
		return Resultado{}, err
	}
	volta, err := DescomprimirDados(saida, formato)
	if err != nil {
		return Resultado{}, fmt.Errorf("verificação de ida e volta falhou: %w", err)
	}
	if sha256Hex(volta) != r.SHA256Original {
		return Resultado{}, errors.New("verificação de ida e volta falhou: SHA-256 diferente")
	}
	if err := gravarNovo(destino, saida); err != nil {
		return Resultado{}, err
	}
	return r, nil
}

func DescomprimirArquivo(origem, destino, formato string) (int, error) {
	dados, err := os.ReadFile(origem)
	if err != nil {
		return 0, err
	}
	if formato == "" {
		formato = DetectarFormato(dados)
		if formato == "" {
			return 0, errors.New("formato não detectado pelos bytes mágicos; informe gzip, zlib ou flate")
		}
	}
	if destino == "" {
		destino = strings.TrimSuffix(origem, extensao(formato))
		if destino == origem {
			destino = origem + ".descomprimido"
		}
	}
	if err := recusarSobrescrita(origem, destino); err != nil {
		return 0, err
	}
	saida, err := DescomprimirDados(dados, formato)
	if err != nil {
		return 0, err
	}
	if err := gravarNovo(destino, saida); err != nil {
		return 0, err
	}
	return len(saida), nil
}

func recusarSobrescrita(origem, destino string) error {
	absOrigem, err1 := filepath.Abs(origem)
	absDestino, err2 := filepath.Abs(destino)
	if err1 == nil && err2 == nil && absOrigem == absDestino {
		return errors.New("destino é o próprio original: o Compressor nunca apaga nem sobrescreve o original")
	}
	if _, err := os.Stat(destino); err == nil {
		return fmt.Errorf("destino já existe e não será sobrescrito: %s", destino)
	}
	return nil
}

func gravarNovo(destino string, dados []byte) error {
	f, err := os.OpenFile(destino, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.Write(dados); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func formatarBytes(n int) string {
	switch {
	case n < 1024:
		return fmt.Sprintf("%d B", n)
	case n < 1024*1024:
		return fmt.Sprintf("%.1f KiB", float64(n)/1024)
	default:
		return fmt.Sprintf("%.2f MiB", float64(n)/(1024*1024))
	}
}
