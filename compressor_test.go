package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIdaEVoltaTodosFormatosENiveis(t *testing.T) {
	dados := dadosDemo()
	for _, formato := range FormatosComparados {
		for _, nivel := range []int{-2, -1, 0, 1, 6, 9} {
			comprimido, err := ComprimirDados(dados, formato, nivel)
			if err != nil {
				t.Fatalf("%s nível %d: %v", formato, nivel, err)
			}
			volta, err := DescomprimirDados(comprimido, formato)
			if err != nil {
				t.Fatalf("descomprimir %s nível %d: %v", formato, nivel, err)
			}
			if !bytes.Equal(volta, dados) {
				t.Fatalf("%s nível %d: ida e volta alterou os dados", formato, nivel)
			}
		}
	}
}

func TestCompressaoDeterministicaSemDataNoCabecalho(t *testing.T) {
	dados := dadosDemo()
	a, err := ComprimirDados(dados, FormatoGzip, 9)
	if err != nil {
		t.Fatal(err)
	}
	b, err := ComprimirDados(dados, FormatoGzip, 9)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, b) {
		t.Fatal("mesma entrada gerou bytes diferentes")
	}
	if !bytes.Equal(a[4:8], []byte{0, 0, 0, 0}) {
		t.Fatal("cabeçalho gzip carrega data (MTIME diferente de zero)")
	}
}

func TestValoresAncoraDaDemo(t *testing.T) {
	analise, err := Analisar(dadosDemo())
	if err != nil {
		t.Fatal(err)
	}
	if analise.Original != 83700 {
		t.Errorf("original da demo = %d, esperado 83700", analise.Original)
	}
	if math.Abs(analise.Entropia-4.79) > 0.01 {
		t.Errorf("entropia = %.4f, esperado ~4.79", analise.Entropia)
	}
	if analise.BytesUnicos != 43 {
		t.Errorf("bytes únicos = %d, esperado 43", analise.BytesUnicos)
	}
	if analise.Melhor.Formato != FormatoFlate || analise.Melhor.Nivel != 9 || analise.Melhor.Comprimido != 8810 {
		t.Errorf("melhor = %s nível %d com %d bytes, esperado flate nível 9 com 8810",
			analise.Melhor.Formato, analise.Melhor.Nivel, analise.Melhor.Comprimido)
	}
	if math.Abs(analise.Melhor.EconomiaPct-89.5) > 0.05 {
		t.Errorf("economia do melhor = %.2f%%, esperado ~89.5%%", analise.Melhor.EconomiaPct)
	}
	if len(analise.Resultados) != 15 {
		t.Errorf("grade com %d resultados, esperado 15 (3 formatos × 5 níveis)", len(analise.Resultados))
	}
	esperados := map[string]int{
		"gzip/-2": 50665, "gzip/0": 83733, "gzip/1": 11613, "gzip/6": 9285, "gzip/9": 8828,
		"zlib/9": 8816, "flate/6": 9267,
	}
	for _, r := range analise.Resultados {
		chave := r.Formato + "/" + itoa(r.Nivel)
		if esperado, ok := esperados[chave]; ok && r.Comprimido != esperado {
			t.Errorf("%s = %d bytes, esperado %d", chave, r.Comprimido, esperado)
		}
	}
	if analise.Melhor.SHA256Original != "596575921be696606096f5f7f78d84770f6837680be3aabca2555443a291a94b" {
		t.Errorf("sha256 do original da demo mudou: %s", analise.Melhor.SHA256Original)
	}
}

func itoa(n int) string {
	if n < 0 {
		return "-" + itoa(-n)
	}
	if n < 10 {
		return string(rune('0' + n))
	}
	return itoa(n/10) + string(rune('0'+n%10))
}

func TestEstimativaAntesDeComprimir(t *testing.T) {
	dados := dadosDemo()
	est, err := Estimar(dados, FormatoGzip, 6)
	if err != nil {
		t.Fatal(err)
	}
	if est.Exata {
		t.Error("demo tem 83700 bytes: a estimativa deveria vir de amostra, não ser exata")
	}
	if est.AmostraBytes != 65535 {
		t.Errorf("amostra = %d bytes, esperado 65535", est.AmostraBytes)
	}
	if est.EstimadoBytes != 9418 {
		t.Errorf("estimado = %d, esperado 9418", est.EstimadoBytes)
	}
	// o real gzip nível 6 é 9285: erro da estimativa abaixo de 2%
	erroPct := math.Abs(float64(est.EstimadoBytes-9285)) / 9285 * 100
	if erroPct > 2 {
		t.Errorf("erro da estimativa = %.2f%%, esperado abaixo de 2%%", erroPct)
	}
}

func TestEstimativaExataEmArquivoPequeno(t *testing.T) {
	dados := []byte(strings.Repeat("prensa hidraulica ", 40))
	est, err := Estimar(dados, FormatoGzip, 6)
	if err != nil {
		t.Fatal(err)
	}
	real, err := ComprimirDados(dados, FormatoGzip, 6)
	if err != nil {
		t.Fatal(err)
	}
	if !est.Exata || est.EstimadoBytes != len(real) {
		t.Errorf("estimativa pequena deveria ser exata: %+v, real %d", est, len(real))
	}
}

func TestIncompressivelNaoEconomiza(t *testing.T) {
	analise, err := Analisar(dadosIncompressivel())
	if err != nil {
		t.Fatal(err)
	}
	if analise.Entropia < 7.9 {
		t.Errorf("entropia do ruído = %.2f, esperado perto de 8", analise.Entropia)
	}
	if analise.Melhor.EconomiaPct > 0.1 {
		t.Errorf("ruído economizou %.2f%%, esperado ~0%%", analise.Melhor.EconomiaPct)
	}
}

func TestEntropiaExtremos(t *testing.T) {
	e, unicos := Entropia([]byte(strings.Repeat("a", 1000)))
	if e != 0 || unicos != 1 {
		t.Errorf("um byte só: entropia %.2f, únicos %d; esperado 0 e 1", e, unicos)
	}
	todos := make([]byte, 256)
	for i := range todos {
		todos[i] = byte(i)
	}
	e, unicos = Entropia(todos)
	if math.Abs(e-8) > 0.001 || unicos != 256 {
		t.Errorf("todos os bytes: entropia %.4f, únicos %d; esperado 8 e 256", e, unicos)
	}
}

func TestErrosDeValidacao(t *testing.T) {
	if _, err := ComprimirDados([]byte("x"), "zip", 6); err == nil {
		t.Error("formato zip deveria ser recusado")
	}
	if _, err := ComprimirDados([]byte("x"), FormatoGzip, 10); err == nil {
		t.Error("nível 10 deveria ser recusado")
	}
	if _, err := ComprimirDados([]byte("x"), FormatoGzip, -3); err == nil {
		t.Error("nível -3 deveria ser recusado")
	}
	if _, err := Analisar(nil); err == nil {
		t.Error("analisar vazio deveria falhar")
	}
	if _, err := Estimar(nil, FormatoGzip, 6); err == nil {
		t.Error("estimar vazio deveria falhar")
	}
	if _, err := DescomprimirDados([]byte("não é gzip"), FormatoGzip); err == nil {
		t.Error("descomprimir lixo como gzip deveria falhar")
	}
}

func TestDetectarFormato(t *testing.T) {
	dados := []byte(strings.Repeat("oficina ", 100))
	for formato, esperado := range map[string]string{
		FormatoGzip: FormatoGzip, FormatoZlib: FormatoZlib, FormatoFlate: "",
	} {
		comprimido, err := ComprimirDados(dados, formato, 6)
		if err != nil {
			t.Fatal(err)
		}
		if got := DetectarFormato(comprimido); got != esperado {
			t.Errorf("detectar %s = %q, esperado %q", formato, got, esperado)
		}
	}
}

func TestArquivoNuncaApagaNemSobrescreveOriginal(t *testing.T) {
	dir := t.TempDir()
	origem := filepath.Join(dir, "registro.log")
	conteudo := dadosDemo()
	if err := os.WriteFile(origem, conteudo, 0o644); err != nil {
		t.Fatal(err)
	}
	destino := origem + ".gz"
	r, err := ComprimirArquivo(origem, destino, FormatoGzip, 9)
	if err != nil {
		t.Fatal(err)
	}
	if r.Comprimido != 8828 {
		t.Errorf("arquivo comprimido = %d bytes, esperado 8828", r.Comprimido)
	}
	depois, err := os.ReadFile(origem)
	if err != nil || !bytes.Equal(depois, conteudo) {
		t.Fatal("o original foi alterado ao comprimir")
	}
	// segunda vez: destino existe, recusa sem tocar em nada
	if _, err := ComprimirArquivo(origem, destino, FormatoGzip, 9); err == nil {
		t.Error("sobrescrever destino existente deveria ser recusado")
	}
	// destino igual ao original: recusa
	if _, err := ComprimirArquivo(origem, origem, FormatoGzip, 9); err == nil {
		t.Error("comprimir por cima do original deveria ser recusado")
	}
	// descomprimir de volta para nome novo e conferir
	volta := filepath.Join(dir, "volta.log")
	n, err := DescomprimirArquivo(destino, volta, "")
	if err != nil {
		t.Fatal(err)
	}
	if n != len(conteudo) {
		t.Errorf("descomprimido = %d bytes, esperado %d", n, len(conteudo))
	}
	voltaDados, _ := os.ReadFile(volta)
	if !bytes.Equal(voltaDados, conteudo) {
		t.Error("arquivo descomprimido difere do original")
	}
	if _, err := DescomprimirArquivo(destino, volta, ""); err == nil {
		t.Error("descomprimir por cima de arquivo existente deveria ser recusado")
	}
}

func TestGraficoDeterministicoEIgualAoAsset(t *testing.T) {
	a, err := gerarGraficoSVG()
	if err != nil {
		t.Fatal(err)
	}
	b, err := gerarGraficoSVG()
	if err != nil {
		t.Fatal(err)
	}
	if a != b {
		t.Fatal("gráfico não é determinístico")
	}
	for _, trecho := range []string{"ARA 482 Compressor", "83700", "8810", "89.5%"} {
		if !strings.Contains(a, trecho) {
			t.Errorf("gráfico sem %q", trecho)
		}
	}
	asset, err := os.ReadFile(filepath.Join("assets", "grafico.svg"))
	if err != nil {
		t.Fatalf("assets/grafico.svg ausente: %v", err)
	}
	if string(asset) != a {
		t.Error("assets/grafico.svg difere do gráfico gerado pelo código (rode ./ara482 grafico)")
	}
}

// ---- servidor ----

func requisitar(t *testing.T, metodo, rota, corpo string) (int, map[string]any, string) {
	t.Helper()
	var leitor *strings.Reader
	if corpo == "" {
		leitor = strings.NewReader("")
	} else {
		leitor = strings.NewReader(corpo)
	}
	req := httptest.NewRequest(metodo, rota, leitor)
	rec := httptest.NewRecorder()
	novoManipulador().ServeHTTP(rec, req)
	texto := rec.Body.String()
	var mapa map[string]any
	_ = json.Unmarshal([]byte(texto), &mapa)
	return rec.Code, mapa, texto
}

func TestServidorSaudeEDemo(t *testing.T) {
	codigo, corpo, _ := requisitar(t, http.MethodGet, "/api/saude", "")
	if codigo != 200 || corpo["ok"] != true || corpo["endereco"] != "127.0.0.1:4820" {
		t.Errorf("saúde = %d %v", codigo, corpo)
	}
	codigo, corpo, _ = requisitar(t, http.MethodGet, "/api/demo", "")
	if codigo != 200 || corpo["original_bytes"] != float64(83700) {
		t.Errorf("demo via API = %d, original %v", codigo, corpo["original_bytes"])
	}
}

func TestServidorPaginaDaPrensaSemRecursosExternos(t *testing.T) {
	codigo, _, texto := requisitar(t, http.MethodGet, "/", "")
	if codigo != 200 {
		t.Fatalf("página = %d", codigo)
	}
	for _, trecho := range []string{"Prensa hidráulica", "manômetro", "ECONOMIA %", "PRENSAR", "127.0.0.1:4820"} {
		// a página usa "Prensar" no botão; aceita qualquer caixa
		if !strings.Contains(strings.ToLower(texto), strings.ToLower(trecho)) {
			t.Errorf("página sem %q", trecho)
		}
	}
	for _, proibido := range []string{"http://cdn", "https://cdn", "fonts.googleapis", "<script src", "<link"} {
		if strings.Contains(texto, proibido) {
			t.Errorf("página referencia recurso externo: %q", proibido)
		}
	}
}

func TestServidorAnalisarEstimarComprimirDescomprimir(t *testing.T) {
	texto := strings.Repeat("linha de log da oficina com pressao estavel\n", 60)
	pedido, _ := json.Marshal(map[string]any{"texto": texto, "formato": "gzip", "nivel": 9})

	codigo, corpo, _ := requisitar(t, http.MethodPost, "/api/analisar", string(pedido))
	if codigo != 200 || corpo["original_bytes"] != float64(len(texto)) {
		t.Fatalf("analisar = %d %v", codigo, corpo)
	}
	codigo, corpo, _ = requisitar(t, http.MethodPost, "/api/estimar", string(pedido))
	if codigo != 200 || corpo["exata"] != true {
		t.Fatalf("estimar = %d %v", codigo, corpo)
	}
	codigo, corpo, _ = requisitar(t, http.MethodPost, "/api/comprimir", string(pedido))
	if codigo != 200 || corpo["nome_sugerido"] != "arquivo.txt.gz" {
		t.Fatalf("comprimir = %d %v", codigo, corpo)
	}
	base64Texto, _ := corpo["conteudo_base64"].(string)
	if _, err := base64.StdEncoding.DecodeString(base64Texto); err != nil {
		t.Fatalf("base64 inválido na resposta: %v", err)
	}
	volta, _ := json.Marshal(map[string]any{"conteudo_base64": base64Texto})
	codigo, corpo, _ = requisitar(t, http.MethodPost, "/api/descomprimir", string(volta))
	if codigo != 200 || corpo["texto"] != texto || corpo["formato"] != "gzip" {
		t.Fatalf("descomprimir = %d, formato %v", codigo, corpo["formato"])
	}
}

func TestServidorErros400404405(t *testing.T) {
	casos := []struct {
		metodo, rota, corpo string
		esperado            int
	}{
		{http.MethodPost, "/api/analisar", `{"texto":""}`, 400},
		{http.MethodPost, "/api/comprimir", `{"texto":"abc","formato":"zip"}`, 400},
		{http.MethodPost, "/api/comprimir", `{"texto":"abc","nivel":42}`, 400},
		{http.MethodPost, "/api/estimar", `{"texto":""}`, 400},
		{http.MethodPost, "/api/descomprimir", `{"conteudo_base64":"!!!"}`, 400},
		{http.MethodPost, "/api/analisar", `{json quebrado`, 400},
		{http.MethodGet, "/api/inexistente", "", 404},
		{http.MethodGet, "/api/comprimir", "", 405},
		{http.MethodPost, "/api/saude", `{}`, 405},
		{http.MethodDelete, "/", "", 405},
	}
	for _, c := range casos {
		codigo, corpo, _ := requisitar(t, c.metodo, c.rota, c.corpo)
		if codigo != c.esperado {
			t.Errorf("%s %s = %d, esperado %d", c.metodo, c.rota, codigo, c.esperado)
		}
		if corpo["erro"] == nil || corpo["erro"] == "" {
			t.Errorf("%s %s sem mensagem de erro em JSON", c.metodo, c.rota)
		}
	}
}

func TestEnderecoSoLocal(t *testing.T) {
	if enderecoServidor != "127.0.0.1:4820" {
		t.Fatalf("servidor escutaria em %q, esperado 127.0.0.1:4820", enderecoServidor)
	}
}
