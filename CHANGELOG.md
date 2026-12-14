# Changelog

## 1.0.0 — 2026-12-14

- Primeira versão do ARA 482 Compressor: prensa hidráulica de arquivos
  100% local, em português, só com a biblioteca padrão do Go.
- Compressão gzip, zlib e flate (DEFLATE cru) nos níveis -2 a 9, com
  grade comparativa formato × nível e melhor resultado destacado.
- Estimativa de tamanho antes de comprimir, a partir de amostra
  determinística de até 64 KiB (começo, meio e fim do arquivo).
- Entropia de Shannon e contagem de bytes únicos para prever se vale
  a pena comprimir.
- Nunca apaga nem sobrescreve o original: recusa destino existente e
  confere a ida e volta por SHA-256 antes de gravar.
- Interface web de oficina com manômetro de economia, só em
  127.0.0.1:4820, API JSON com 200/400/404/405.
- CLI com demo determinística, serve, grafico, analisar, estimar,
  comprimir, descomprimir e help.
