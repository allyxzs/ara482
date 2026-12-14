package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// gerarGraficoSVG desenha, com o próprio código, o gráfico de barras da
// demo: tamanho comprimido por formato × nível. Saída determinística,
// conferida byte a byte no CI contra assets/grafico.svg.
func gerarGraficoSVG() (string, error) {
	analise, err := Analisar(dadosDemo())
	if err != nil {
		return "", err
	}
	const largura, altura = 820, 460
	const margemEsq, margemTopo = 70, 78
	areaL := largura - margemEsq - 30
	areaA := altura - margemTopo - 92
	maximo := analise.Original

	cores := map[string]string{FormatoGzip: "#f2b705", FormatoZlib: "#7fb069", FormatoFlate: "#4d96ff"}

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", largura, altura, largura, altura)
	b.WriteString(`<rect width="820" height="460" fill="#23272c"/>` + "\n")
	// faixa zebrada de segurança no topo, como a da prensa
	for x := -20; x < largura; x += 36 {
		fmt.Fprintf(&b, `<path d="M%d 0 h18 l-12 14 h-18 z" fill="#f2b705"/>`+"\n", x)
	}
	b.WriteString(`<text x="70" y="44" font-family="monospace" font-size="21" font-weight="bold" fill="#f2e9d8">ARA 482 Compressor — formato × nível</text>` + "\n")
	fmt.Fprintf(&b, `<text x="70" y="66" font-family="monospace" font-size="13" fill="#b9c0c8">log sintético da demo: %d bytes, entropia %.2f bits/byte</text>`+"\n",
		analise.Original, analise.Entropia)

	// linha do tamanho original
	yOrig := margemTopo
	fmt.Fprintf(&b, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#b3392e" stroke-width="2" stroke-dasharray="6 4"/>`+"\n",
		margemEsq, yOrig, margemEsq+areaL, yOrig)
	fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="monospace" font-size="12" fill="#e08a80">original %d B</text>`+"\n",
		margemEsq+areaL-118, yOrig-6, analise.Original)

	n := len(analise.Resultados)
	slot := float64(areaL) / float64(n)
	larguraBarra := slot * 0.62
	for i, r := range analise.Resultados {
		alt := float64(r.Comprimido) / float64(maximo) * float64(areaA)
		if alt < 3 {
			alt = 3
		}
		x := float64(margemEsq) + float64(i)*slot + (slot-larguraBarra)/2
		y := float64(margemTopo+areaA) - alt
		fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s" stroke="#14171a" stroke-width="1.5"/>`+"\n",
			x, y, larguraBarra, alt, cores[r.Formato])
		fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" font-family="monospace" font-size="11" fill="#f2e9d8" text-anchor="middle">%d</text>`+"\n",
			x+larguraBarra/2, y-5, r.Comprimido)
		fmt.Fprintf(&b, `<text x="%.1f" y="%d" font-family="monospace" font-size="11" fill="#b9c0c8" text-anchor="middle">%d</text>`+"\n",
			x+larguraBarra/2, margemTopo+areaA+18, r.Nivel)
		if r.Nivel == NiveisComparados[0] {
			fmt.Fprintf(&b, `<text x="%.1f" y="%d" font-family="monospace" font-size="13" font-weight="bold" fill="%s">%s</text>`+"\n",
				x, margemTopo+areaA+40, cores[r.Formato], r.Formato)
		}
	}
	fmt.Fprintf(&b, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#8a929c" stroke-width="2"/>`+"\n",
		margemEsq, margemTopo+areaA, margemEsq+areaL, margemTopo+areaA)
	fmt.Fprintf(&b, `<text x="70" y="%d" font-family="monospace" font-size="12" fill="#b9c0c8">número sob a barra = nível (-2 só Huffman, 0 armazenado, 1 rápido, 6 padrão, 9 máximo) · melhor: %s nível %d, %d bytes, economia de %.1f%%</text>`+"\n",
		altura-18, analise.Melhor.Formato, analise.Melhor.Nivel, analise.Melhor.Comprimido, analise.Melhor.EconomiaPct)
	b.WriteString("</svg>\n")
	return b.String(), nil
}

func escreverGrafico(caminho string) error {
	svg, err := gerarGraficoSVG()
	if err != nil {
		return err
	}
	if dir := filepath.Dir(caminho); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return os.WriteFile(caminho, []byte(svg), 0o644)
}
