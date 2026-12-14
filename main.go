package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const ajuda = `ARA 482 Compressor — prensa hidráulica de arquivos (100% local, em português)
Espreme gzip, zlib e flate (stdlib do Go) sem apagar nem sobrescrever o original.

Uso:
  ./ara482 demo                          demo determinística com a grade formato × nível
  ./ara482 serve                         prensa web em http://127.0.0.1:4820
  ./ara482 grafico [caminho.svg]         gera assets/grafico.svg (ou o caminho dado)
  ./ara482 analisar <arquivo>            entropia, estimativa e grade completa
  ./ara482 estimar <arquivo> [formato] [nível]
                                         prevê o tamanho antes de comprimir
  ./ara482 comprimir <arquivo> [formato] [nível] [destino]
                                         grava <arquivo>.gz (ou destino); recusa sobrescrever
  ./ara482 descomprimir <arquivo> [formato] [destino]
                                         formato detectado pelos bytes mágicos quando omitido
  ./ara482 help                          esta ajuda

Formatos: gzip (padrão), zlib, flate.
Níveis: -2 só Huffman, 0 sem compressão, 1 mais rápido, 6 padrão, 9 máximo.
Nenhum comando usa rede, exceto o serve escutando só em 127.0.0.1:4820.
`

func main() {
	if err := executar(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

func executar(args []string) error {
	if len(args) == 0 {
		fmt.Print(ajuda)
		return nil
	}
	switch args[0] {
	case "help", "-h", "--help", "ajuda":
		fmt.Print(ajuda)
		return nil
	case "demo":
		return rodarDemo()
	case "serve", "servir":
		return servir()
	case "grafico":
		caminho := "assets/grafico.svg"
		if len(args) > 1 {
			caminho = args[1]
		}
		if err := escreverGrafico(caminho); err != nil {
			return err
		}
		fmt.Println("gráfico gravado em", caminho)
		return nil
	case "analisar", "scan":
		if len(args) < 2 {
			return fmt.Errorf("uso: ./ara482 analisar <arquivo>")
		}
		dados, err := os.ReadFile(args[1])
		if err != nil {
			return err
		}
		analise, err := Analisar(dados)
		if err != nil {
			return err
		}
		fmt.Printf("%s: %d bytes (%s) · entropia %.2f bits/byte · %d bytes únicos\n",
			args[1], analise.Original, formatarBytes(analise.Original), analise.Entropia, analise.BytesUnicos)
		fmt.Printf("estimativa gzip nível 6: ~%d bytes (economia de %.1f%%, amostra de %d bytes)\n",
			analise.Estimativa.EstimadoBytes, analise.Estimativa.EconomiaPct, analise.Estimativa.AmostraBytes)
		for _, r := range analise.Resultados {
			fmt.Printf("%-8s nível %2d (%s): %d bytes, economia de %.1f%%\n",
				r.Formato, r.Nivel, r.RotuloNivel, r.Comprimido, r.EconomiaPct)
		}
		fmt.Printf("melhor: %s nível %d, %d bytes (economia de %.1f%%)\n",
			analise.Melhor.Formato, analise.Melhor.Nivel, analise.Melhor.Comprimido, analise.Melhor.EconomiaPct)
		return nil
	case "estimar":
		if len(args) < 2 {
			return fmt.Errorf("uso: ./ara482 estimar <arquivo> [formato] [nível]")
		}
		formato, nivel, err := formatoNivelArgs(args[2:])
		if err != nil {
			return err
		}
		dados, err := os.ReadFile(args[1])
		if err != nil {
			return err
		}
		est, err := Estimar(dados, formato, nivel)
		if err != nil {
			return err
		}
		exata := ""
		if est.Exata {
			exata = " (amostra = arquivo inteiro, valor exato)"
		}
		fmt.Printf("%s: %d bytes -> ~%d bytes em %s nível %d (economia estimada de %.1f%%, amostra de %d bytes)%s\n",
			args[1], est.Original, est.EstimadoBytes, est.Formato, est.Nivel, est.EconomiaPct, est.AmostraBytes, exata)
		return nil
	case "comprimir":
		if len(args) < 2 {
			return fmt.Errorf("uso: ./ara482 comprimir <arquivo> [formato] [nível] [destino]")
		}
		restantes := args[2:]
		formato, nivel, err := formatoNivelArgs(restantes)
		if err != nil {
			return err
		}
		destino := ""
		// destino é o argumento depois de formato/nível, quando presente
		consumidos := 0
		if len(restantes) > 0 && formatoValido(restantes[0]) {
			consumidos++
		}
		if len(restantes) > consumidos {
			if _, err := strconv.Atoi(restantes[consumidos]); err == nil {
				consumidos++
			}
		}
		if len(restantes) > consumidos {
			destino = restantes[consumidos]
		}
		if destino == "" {
			destino = args[1] + extensao(formato)
		}
		r, err := ComprimirArquivo(args[1], destino, formato, nivel)
		if err != nil {
			return err
		}
		fmt.Printf("%s -> %s: %d -> %d bytes (%s nível %d, economia de %.1f%%)\n",
			args[1], destino, r.Original, r.Comprimido, r.Formato, r.Nivel, r.EconomiaPct)
		fmt.Printf("ida e volta conferida por SHA-256; o original %s ficou intacto.\n", args[1])
		return nil
	case "descomprimir":
		if len(args) < 2 {
			return fmt.Errorf("uso: ./ara482 descomprimir <arquivo> [formato] [destino]")
		}
		formato, destino := "", ""
		if len(args) > 2 {
			if formatoValido(args[2]) {
				formato = args[2]
				if len(args) > 3 {
					destino = args[3]
				}
			} else {
				destino = args[2]
			}
		}
		n, err := DescomprimirArquivo(args[1], destino, formato)
		if err != nil {
			return err
		}
		fmt.Printf("%s descomprimido: %d bytes gravados sem sobrescrever nada.\n", args[1], n)
		return nil
	default:
		fmt.Print(ajuda)
		return fmt.Errorf("comando desconhecido: %q", args[0])
	}
}

// formatoNivelArgs lê [formato] [nível] opcionais, em qualquer combinação
// razoável: "gzip 9", "9", "zlib" ou nada (gzip nível 6).
func formatoNivelArgs(args []string) (string, int, error) {
	formato, nivel := FormatoGzip, 6
	for _, a := range args {
		if formatoValido(a) {
			formato = a
			continue
		}
		if n, err := strconv.Atoi(a); err == nil {
			if !nivelValido(n) {
				return "", 0, fmt.Errorf("nível fora da faixa -2..9: %d", n)
			}
			nivel = n
			continue
		}
		if !strings.ContainsAny(a, "./") {
			return "", 0, fmt.Errorf("formato desconhecido: %q (use gzip, zlib ou flate)", a)
		}
		break // argumento com cara de caminho é o destino; quem chamou decide
	}
	return formato, nivel, nil
}
