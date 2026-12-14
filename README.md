<p align="center"><img src="assets/logo.svg" width="140" alt="Logo do ARA 482 Compressor: prensa hidráulica com manômetro"></p>

# ARA 482 Compressor

**A prensa que espreme seus arquivos até o último byte — sem tocar no original.**

![Demo do ARA 482 Compressor: o pistão desce, o material encolhe de 83700 para 8810 bytes e a agulha do manômetro sobe até 89,5% de economia](assets/demo.gif)

Ferramenta **100% local e privada**, em português, escrita em Go usando só a biblioteca padrão (`compress/gzip`, `compress/zlib` e `compress/flate`). Ela comprime arquivos nos três formatos DEFLATE, compara os níveis lado a lado, **estima o tamanho antes de comprimir** e nunca apaga nem sobrescreve o original. Nenhum dado sai da sua máquina: o único uso de rede é o servidor web escutando em `127.0.0.1:4820`, e só quando você pede.

![Print da prensa: pórtico de aço, sapata sobre o material prensado e manômetro marcando 89,5% de economia](assets/print.png)

## O que a prensa faz

- **Três formatos, um motor**: gzip (com cabeçalho e CRC), zlib (cabeçalho curto e Adler-32) e flate (DEFLATE cru, sem cabeçalho — o menor dos três, mas sem detecção automática ao descomprimir).
- **Níveis de -2 a 9**: `-2` só Huffman, `0` armazenado sem compressão, `1` mais rápido, `6` padrão, `9` compressão máxima.
- **Estimativa antes de prensar**: comprime uma amostra determinística de até 64 KiB (três janelas: começo, meio e fim do arquivo) e projeta o tamanho final. Em arquivos de até 64 KiB a "estimativa" é o valor exato.
- **Grade formato × nível**: 15 combinações medidas de verdade, com o melhor resultado destacado.
- **Entropia de Shannon** (bits por byte) e contagem de bytes únicos: perto de 8 bits/byte, quase nada comprime — a prensa avisa antes de você perder tempo.
- **Original intocável**: recusa destino igual à origem, recusa sobrescrever arquivo existente e, antes de gravar, descomprime em memória e confere o SHA-256 da ida e volta.
- **Saída determinística**: o cabeçalho gzip vai sem nome e sem data, então a mesma entrada gera sempre os mesmos bytes, em qualquer máquina ou clone.

## Números reais da demo

A demo gera um log sintético determinístico (900 linhas, semente 482) e prensa de verdade. Saída conferida de `./ara482 demo`:

```text
ARA 482 Compressor — demo determinística (log sintético, semente 482)
original: 83700 bytes (81.7 KiB) · entropia 4.79 bits/byte · 43 bytes únicos
estimativa antes de comprimir (gzip nível 6, amostra de 65535 bytes): ~9418 bytes (economia de 88.7%)

formato   nível  rótulo               bytes  economia
gzip         -2  só Huffman           50665     39.5%
gzip          0  sem compressão       83733     -0.0%
gzip          1  mais rápido          11613     86.1%
gzip          6  padrão                9285     88.9%
gzip          9  máximo                8828     89.5%
zlib         -2  só Huffman           50653     39.5%
zlib          0  sem compressão       83721     -0.0%
zlib          1  mais rápido          11601     86.1%
zlib          6  padrão                9273     88.9%
zlib          9  máximo                8816     89.5%
flate        -2  só Huffman           50647     39.5%
flate        0  sem compressão       83715     -0.0%
flate        1  mais rápido          11595     86.1%
flate        6  padrão                9267     88.9%
flate        9  máximo                8810     89.5%  <- melhor

melhor: flate nível 9 — 83700 -> 8810 bytes (razão 0.1053, economia de 89.5%)
```

Repare em três coisas que a tabela ensina:

1. **A estimativa acerta perto**: previu ~9.418 bytes para o gzip nível 6; o valor real foi 9.285 — erro de 1,4%, a partir de uma amostra de 65.535 bytes.
2. **O cabeçalho custa bytes**: no nível 9, flate (8.810) < zlib (8.816) < gzip (8.828). A diferença é exatamente o tamanho de cada cabeçalho/rodapé.
3. **Nível 0 não é grátis**: armazenar sem comprimir ainda adiciona o enquadramento DEFLATE — 83.700 viram 83.733 bytes em gzip.

E o contraste honesto, também da demo: 32.768 bytes pseudo-aleatórios têm entropia de 7,99 bits/byte e a melhor "economia" é de **-0,03%** (32.778 bytes). Arquivo já comprimido ou cifrado não encolhe — e a estimativa mostra isso antes.

![Gráfico de barras gerado pelo próprio código: tamanho comprimido por formato e nível](assets/grafico.svg)

## Como rodar

Requer Go 1.22 ou mais novo. Sem dependências externas.

```sh
./ara482 demo                                   # demo determinística acima
./ara482 serve                                  # prensa web em http://127.0.0.1:4820
./ara482 grafico                                # regenera assets/grafico.svg
./ara482 analisar registro.log                  # entropia, estimativa e grade completa
./ara482 estimar registro.log gzip 9            # prevê o tamanho antes de comprimir
./ara482 comprimir registro.log gzip 9          # grava registro.log.gz, original intacto
./ara482 comprimir registro.log zlib 6 saida.zlib
./ara482 descomprimir registro.log.gz           # formato detectado pelos bytes mágicos
./ara482 help
```

Também dá para usar o `make`: `make test`, `make demo`, `make serve`, `make grafico`, `make assets`, `make check` (testes + demo + conferência do gráfico byte a byte).

Se `registro.log.gz` já existir, o comando **recusa** e não sobrescreve nada — apague ou escolha outro destino você mesmo. O mesmo vale para descomprimir por cima de um arquivo existente.

## A prensa web e a API

`./ara482 serve` abre a oficina em `http://127.0.0.1:4820` (só local, nunca na rede): pórtico de aço com parafusos, cilindro e pistão que desce ao prensar, faixa zebrada de segurança, etiquetas de papel com os resultados e um **manômetro cuja agulha marca a economia**. Cole um texto ou log na mesa, escolha formato e pressão (nível), veja a estimativa aparecer antes e aperte **PRENSAR**; dá para baixar o comprimido gerado. Sem fontes, CDN ou qualquer recurso externo — funciona offline.

API JSON (respostas com `200`, `400`, `404` e `405`, sempre com `{"erro": "..."}` nos erros):

| Método e rota | O que faz |
|---|---|
| `GET /` | a página da prensa |
| `GET /api/saude` | `{"ok": true, "agente": "ARA 482 Compressor", "endereco": "127.0.0.1:4820"}` |
| `GET /api/demo` | análise completa do log sintético da demo |
| `POST /api/analisar` | `{"texto": "..."}` → entropia, estimativa, grade de 15 resultados e o melhor |
| `POST /api/estimar` | `{"texto": "...", "formato": "gzip", "nivel": 9}` → tamanho estimado antes de comprimir |
| `POST /api/comprimir` | `{"texto": "...", "formato": "gzip", "nivel": 9}` → resultado + `conteudo_base64` + `nome_sugerido` |
| `POST /api/descomprimir` | `{"conteudo_base64": "..."}` → texto de volta (formato detectado; flate exige informar `"formato": "flate"`) |

Exemplo:

```sh
curl -s -X POST http://127.0.0.1:4820/api/estimar \
  -H 'Content-Type: application/json' \
  -d '{"texto":"linha de log repetida\nlinha de log repetida\n","formato":"gzip","nivel":9}'
```

Limites da API: corpo de até 3 MiB por requisição, texto vazio, formato desconhecido ou nível fora de -2..9 respondem `400`; rota inexistente responde `404`; método errado responde `405` com o cabeçalho `Allow`.

## Testes

```sh
go test ./... -v
```

São **16 testes** reais, incluindo: ida e volta em todos os formatos e níveis (-2, -1, 0, 1, 6, 9); determinismo byte a byte e cabeçalho gzip sem data; os valores-âncora da demo (83.700 → 8.810 bytes, entropia 4,79, estimativa 9.418 com erro < 2%); o caso incompressível; entropia nos extremos (0 e 8 bits/byte); detecção de formato por bytes mágicos; a garantia de nunca apagar/sobrescrever o original; o gráfico idêntico byte a byte ao `assets/grafico.svg`; e o servidor inteiro via `httptest` (200/400/404/405, página sem recursos externos, endereço só local). O CI (`.github/workflows/ci.yml`, ubuntu-24.04) roda `go vet`, os testes, a demo e confere o gráfico com `diff`.

Os assets visuais são gerados da saída real da demo: `python3 tools/gerar_assets.py` executa `./ara482 demo`, lê os números e desenha `assets/demo.gif` e `assets/print.png` (820×460) com Pillow. O `assets/grafico.svg` é desenhado pelo próprio código Go (`./ara482 grafico`).

## Estrutura

```text
ara482/
├── ara482                  lançador (go run .)
├── main.go                 CLI: demo, serve, grafico, analisar, estimar, comprimir, descomprimir, help
├── compressor.go           motor: comprimir/descomprimir, estimativa, entropia, arquivos
├── demo.go                 log sintético determinístico e a demo
├── grafico.go              gráfico SVG gerado pelo próprio código
├── servidor.go             API JSON só em 127.0.0.1:4820 (200/400/404/405)
├── ui.go                   a prensa hidráulica (HTML/CSS/SVG à mão, offline)
├── compressor_test.go      16 testes
├── go.mod                  módulo ara482, Go 1.22, zero dependências
├── assets/                 logo.svg, demo.gif, print.png, grafico.svg
├── tools/gerar_assets.py   gera demo.gif e print.png a partir da demo real
├── Makefile · CHANGELOG.md · LICENSE (MIT)
└── .github/workflows/ci.yml
```

## Limitações honestas

- **Só DEFLATE**: gzip, zlib e flate são o mesmo algoritmo com enquadramentos diferentes. Não há zstd, brotli, xz nem arquivos `.zip`/`.tar` com vários arquivos — para isso, a ferramenta certa é outra.
- **Tudo em memória**: comprimir e analisar leem o arquivo inteiro para a RAM (e a API aceita até 3 MiB por requisição). Arquivos de vários GB pedem uma ferramenta com streaming.
- **A estimativa é uma projeção**: em arquivos heterogêneos (começo repetitivo, fim aleatório), a amostra de três janelas pode errar mais que os 1,4% da demo. Ela serve para decidir se vale prensar, não como promessa de tamanho.
- **Flate não se anuncia**: sem cabeçalho, não há como detectar o formato ao descomprimir — informe `flate` explicitamente.
- **Nível 9 nem sempre compensa**: na demo, ir do nível 6 ao 9 economizou 457 bytes a mais (9.285 → 8.828 em gzip) ao custo de mais CPU. A grade existe para você ver esse retorno antes de escolher.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
