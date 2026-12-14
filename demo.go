package main

import (
	"fmt"
	"strings"
)

// dadosDemo gera um log sintético e determinístico (semente fixa 482):
// a mesma entrada em qualquer máquina, clone ou checkout — nada de
// depender de relógio, mtime ou git blame.
func dadosDemo() []byte {
	servicos := []string{"oficina", "prensa", "manometro", "valvula", "pistao", "reservatorio"}
	niveis := []string{"INFO", "INFO", "INFO", "AVISO", "ERRO"}
	estado := uint32(482)
	proximo := func(n int) int {
		estado = estado*1664525 + 1013904223
		return int((estado >> 16) % uint32(n))
	}
	var b strings.Builder
	for i := 0; i < 900; i++ {
		fmt.Fprintf(&b, "2026-12-14T%02d:%02d:%02d %-5s %-13s pressao=%3d bar ciclo=%04d temperatura=%dC status=ok\n",
			i/3600%24, i/60%60, i%60,
			niveis[proximo(len(niveis))], servicos[proximo(len(servicos))],
			120+proximo(80), i, 40+proximo(35))
	}
	return []byte(b.String())
}

// dadosIncompressivel gera bytes pseudo-aleatórios determinísticos, o
// pior caso: entropia perto de 8 bits/byte e economia perto de zero.
func dadosIncompressivel() []byte {
	estado := uint32(482482)
	dados := make([]byte, 32768)
	for i := range dados {
		estado = estado*1664525 + 1013904223
		dados[i] = byte(estado >> 24)
	}
	return dados
}

func rodarDemo() error {
	dados := dadosDemo()
	analise, err := Analisar(dados)
	if err != nil {
		return err
	}
	fmt.Println("ARA 482 Compressor — demo determinística (log sintético, semente 482)")
	fmt.Printf("original: %d bytes (%s) · entropia %.2f bits/byte · %d bytes únicos\n",
		analise.Original, formatarBytes(analise.Original), analise.Entropia, analise.BytesUnicos)
	est := analise.Estimativa
	fmt.Printf("estimativa antes de comprimir (gzip nível 6, amostra de %d bytes): ~%d bytes (economia de %.1f%%)\n",
		est.AmostraBytes, est.EstimadoBytes, est.EconomiaPct)
	fmt.Println()
	fmt.Printf("%-8s %6s  %-15s %10s %9s\n", "formato", "nível", "rótulo", "bytes", "economia")
	for _, r := range analise.Resultados {
		marca := ""
		if r.Formato == analise.Melhor.Formato && r.Nivel == analise.Melhor.Nivel {
			marca = "  <- melhor"
		}
		fmt.Printf("%-8s %6d  %-15s %10d %8.1f%%%s\n",
			r.Formato, r.Nivel, r.RotuloNivel, r.Comprimido, r.EconomiaPct, marca)
	}
	melhor := analise.Melhor
	fmt.Printf("\nmelhor: %s nível %d — %d -> %d bytes (razão %.4f, economia de %.1f%%)\n",
		melhor.Formato, melhor.Nivel, melhor.Original, melhor.Comprimido, melhor.Razao, melhor.EconomiaPct)
	fmt.Printf("sha256 original:   %s\n", melhor.SHA256Original)
	fmt.Printf("sha256 comprimido: %s\n", melhor.SHA256Comprimido)

	ruido := dadosIncompressivel()
	analiseRuido, err := Analisar(ruido)
	if err != nil {
		return err
	}
	fmt.Printf("\ncontraste incompressível: %d bytes pseudo-aleatórios, entropia %.2f bits/byte, "+
		"melhor economia de %.2f%% (%s nível %d, %d bytes) — a prensa avisa antes de você perder tempo.\n",
		analiseRuido.Original, analiseRuido.Entropia, analiseRuido.Melhor.EconomiaPct,
		analiseRuido.Melhor.Formato, analiseRuido.Melhor.Nivel, analiseRuido.Melhor.Comprimido)
	fmt.Println("o original nunca é apagado nem sobrescrito; tudo roda local, sem rede.")
	return nil
}
