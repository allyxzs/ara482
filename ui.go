package main

// paginaHTML é a prensa hidráulica de oficina: pórtico de aço com
// parafusos, cilindro e pistão que desce ao prensar, faixa zebrada de
// segurança, manômetro redondo cuja agulha marca a economia, plaqueta
// de identificação e etiquetas de papel. CSS e SVG desenhados à mão,
// fontes do sistema, nenhum recurso externo — funciona offline.
const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 482 Compressor — prensa hidráulica de arquivos</title>
<style>
  * { box-sizing: border-box; }
  body {
    margin: 0; padding: 18px 14px 30px;
    font-family: "Segoe UI", system-ui, -apple-system, Arial, sans-serif;
    color: #ece5d3;
    background:
      repeating-linear-gradient(0deg, rgba(255,255,255,.025) 0 2px, transparent 2px 46px),
      repeating-linear-gradient(90deg, rgba(0,0,0,.18) 0 2px, transparent 2px 46px),
      #2b2f33;
  }
  .oficina { max-width: 1080px; margin: 0 auto; }
  /* faixa zebrada de segurança */
  .zebra { height: 16px; border: 2px solid #14171a;
    background: repeating-linear-gradient(-45deg, #f2b705 0 18px, #1c1f23 18px 36px); }
  header.placa {
    background: linear-gradient(180deg, #4a5058, #3a3f46 55%, #31363d);
    border: 2px solid #14171a; border-top: none; padding: 14px 20px 12px;
    position: relative; box-shadow: inset 0 1px 0 rgba(255,255,255,.18);
  }
  header.placa h1 {
    margin: 0; font-size: 30px; letter-spacing: 3px; font-weight: 800;
    text-transform: uppercase; color: #f2e9d8;
    text-shadow: 0 2px 0 #14171a;
  }
  header.placa h1 .num { color: #f2b705; }
  header.placa p { margin: 3px 0 0; color: #c8cdd4; font-size: 14.5px; }
  .parafuso { position: absolute; width: 13px; height: 13px; border-radius: 50%;
    background: radial-gradient(circle at 35% 30%, #cfd6de, #6b727c 60%, #2c3036);
    box-shadow: inset 0 -1px 2px rgba(0,0,0,.7); }
  .parafuso::after { content: ""; position: absolute; left: 1.5px; right: 1.5px; top: 5.5px;
    height: 2px; background: #22262b; transform: rotate(38deg); }
  .p-tl { top: 8px; left: 8px; } .p-tr { top: 8px; right: 8px; }
  .p-bl { bottom: 8px; left: 8px; } .p-br { bottom: 8px; right: 8px; }

  .bancada { display: grid; grid-template-columns: 1.25fr 1fr; gap: 18px; margin-top: 18px; }
  @media (max-width: 820px) { .bancada { grid-template-columns: 1fr; } }

  /* ---- a prensa ---- */
  .prensa {
    background: linear-gradient(180deg, #3d434b, #2f343b);
    border: 2px solid #14171a; padding: 16px 18px 18px; position: relative;
    box-shadow: 0 10px 24px rgba(0,0,0,.45), inset 0 1px 0 rgba(255,255,255,.14);
  }
  .trave { height: 34px; border: 2px solid #14171a; position: relative;
    background: linear-gradient(180deg, #5a626d, #434a53 60%, #363c44);
    display: flex; align-items: center; justify-content: center;
    font-weight: 800; letter-spacing: 4px; font-size: 13px; color: #f2b705;
    text-transform: uppercase; text-shadow: 0 1px 0 #14171a; }
  .cilindro { width: 92px; height: 52px; margin: 0 auto; border: 2px solid #14171a; border-top: none;
    background: repeating-linear-gradient(90deg, #565e68 0 10px, #454c55 10px 20px);
    position: relative; }
  .cilindro::before, .cilindro::after { content: ""; position: absolute; top: 8px;
    width: 16px; height: 10px; background: #b3392e; border: 2px solid #14171a; }
  .cilindro::before { left: -20px; } .cilindro::after { right: -20px; }
  .vao { display: grid; grid-template-columns: 26px 1fr 26px; gap: 10px; }
  .coluna { border: 2px solid #14171a;
    background: repeating-linear-gradient(0deg, #4d545e 0 14px, #3d434c 14px 28px); }
  .miolo { padding-top: 0; }
  .pistao { transition: transform 1.1s cubic-bezier(.55,.06,.35,1); }
  .haste { width: 30px; height: 44px; margin: 0 auto; border: 2px solid #14171a; border-top: none;
    background: linear-gradient(90deg, #9aa3ae, #e6ebf0 45%, #7d858f); }
  .sapata { height: 30px; border: 2px solid #14171a;
    background: linear-gradient(180deg, #6a727d, #454c55);
    display: flex; align-items: center; justify-content: center;
    font-size: 11px; letter-spacing: 3px; font-weight: 700; color: #f2e9d8; text-transform: uppercase; }
  .prensa.prensando .pistao { transform: translateY(46px); }
  .material { margin-top: 52px; transition: margin-top 1.1s cubic-bezier(.55,.06,.35,1); }
  .prensa.prensando .material { margin-top: 6px; }
  textarea#texto {
    width: 100%; height: 150px; resize: vertical; padding: 10px 12px;
    font-family: ui-monospace, "Cascadia Mono", Consolas, monospace; font-size: 12.5px; line-height: 1.45;
    color: #2a2417; background:
      repeating-linear-gradient(0deg, transparent 0 17px, rgba(120,100,50,.16) 17px 18px),
      #e8e0c8;
    border: 2px solid #14171a; box-shadow: inset 0 2px 6px rgba(0,0,0,.25);
  }
  textarea#texto:focus { outline: 3px solid #f2b705; outline-offset: 1px; }
  .mesa { height: 26px; margin-top: 0; border: 2px solid #14171a;
    background: repeating-linear-gradient(-45deg, #f2b705 0 14px, #1c1f23 14px 28px); }
  .base { height: 18px; border: 2px solid #14171a; border-top: none;
    background: linear-gradient(180deg, #454c55, #2c3036); }
  .controles { margin-top: 16px; display: flex; flex-wrap: wrap; gap: 14px; align-items: end; }
  .campo label { display: block; font-size: 11px; letter-spacing: 2px; text-transform: uppercase;
    color: #c8cdd4; margin-bottom: 5px; font-weight: 700; }
  .formatos { display: flex; border: 2px solid #14171a; }
  .formatos button {
    font: inherit; font-weight: 700; letter-spacing: 1px; padding: 8px 14px; cursor: pointer;
    background: linear-gradient(180deg, #565e68, #3d434c); color: #e8e0c8; border: none;
    border-right: 2px solid #14171a;
  }
  .formatos button:last-child { border-right: none; }
  .formatos button.ativo { background: linear-gradient(180deg, #ffd23e, #f2b705); color: #231c05; }
  input[type=range] { width: 170px; accent-color: #f2b705; }
  .nivel-valor { font-family: ui-monospace, Consolas, monospace; font-size: 13px; color: #f2b705; }
  button#prensar {
    font: inherit; font-size: 17px; font-weight: 900; letter-spacing: 3px; text-transform: uppercase;
    padding: 13px 30px; cursor: pointer; color: #231c05;
    background: linear-gradient(180deg, #ffd23e, #f2b705 60%, #d99e04);
    border: 3px solid #14171a; box-shadow: 0 5px 0 #14171a;
  }
  button#prensar:active { transform: translateY(4px); box-shadow: 0 1px 0 #14171a; }
  button#prensar:disabled { opacity: .55; cursor: wait; }
  button.secundario {
    font: inherit; font-weight: 700; padding: 9px 14px; cursor: pointer; color: #ece5d3;
    background: linear-gradient(180deg, #565e68, #3d434c); border: 2px solid #14171a;
  }
  .aviso { margin-top: 12px; font-size: 13px; color: #c8cdd4; min-height: 18px; }
  .aviso.erro { color: #f0a49b; }

  /* ---- painel do manômetro ---- */
  .painel {
    background: linear-gradient(180deg, #3d434b, #2f343b);
    border: 2px solid #14171a; padding: 16px 18px 18px; position: relative;
    box-shadow: 0 10px 24px rgba(0,0,0,.45), inset 0 1px 0 rgba(255,255,255,.14);
  }
  .manometro { display: block; margin: 2px auto 4px; }
  #agulha { transition: transform 1.2s cubic-bezier(.34,1.3,.5,1); transform-origin: 110px 110px; }
  .leitura { display: grid; grid-template-columns: 1fr 1fr; gap: 10px; margin-top: 8px; }
  .etiqueta {
    background: #e8e0c8; color: #2a2417; border: 2px solid #14171a; padding: 8px 11px;
    box-shadow: 2px 3px 0 rgba(0,0,0,.35); transform: rotate(-.4deg);
  }
  .etiqueta:nth-child(2) { transform: rotate(.5deg); }
  .etiqueta .rotulo { font-size: 10.5px; letter-spacing: 2px; text-transform: uppercase; color: #6b5d35; font-weight: 700; }
  .etiqueta .valor { font-family: ui-monospace, Consolas, monospace; font-size: 19px; font-weight: 700; }
  table.grade { width: 100%; border-collapse: collapse; margin-top: 14px; font-size: 13px;
    font-family: ui-monospace, Consolas, monospace; }
  table.grade caption { text-align: left; font-family: inherit; font-size: 11px; letter-spacing: 2px;
    text-transform: uppercase; color: #c8cdd4; font-weight: 700; padding-bottom: 6px; }
  table.grade th, table.grade td { border: 1px solid #14171a; padding: 5px 8px; text-align: right; }
  table.grade th { background: #23272c; color: #f2b705; text-align: right; }
  table.grade td:first-child, table.grade th:first-child { text-align: left; }
  table.grade tr.melhor td { background: rgba(242,183,5,.16); color: #ffe9a8; font-weight: 700; }
  .plaqueta {
    margin-top: 16px; border: 2px solid #14171a; padding: 10px 13px; font-size: 12.5px;
    color: #c8cdd4; background: #262a2f;
    font-family: ui-monospace, Consolas, monospace; line-height: 1.55;
  }
  .plaqueta b { color: #f2b705; }
  footer { margin-top: 18px; font-size: 12.5px; color: #9aa3ae; text-align: center; }
  footer code { color: #f2b705; }
</style>
</head>
<body>
<div class="oficina">
  <div class="zebra"></div>
  <header class="placa">
    <span class="parafuso p-tl"></span><span class="parafuso p-tr"></span>
    <span class="parafuso p-bl"></span><span class="parafuso p-br"></span>
    <h1>ARA <span class="num">482</span> Compressor</h1>
    <p>Prensa hidráulica de arquivos: espreme gzip, zlib e flate até o último byte — sem apagar o original, sem sair da sua máquina.</p>
  </header>

  <div class="bancada">
    <section class="prensa" id="prensa" aria-label="Prensa de compressão">
      <div class="trave">Prensa hidráulica · 482</div>
      <div class="vao">
        <div class="coluna"></div>
        <div class="miolo">
          <div class="cilindro"></div>
          <div class="pistao">
            <div class="haste"></div>
            <div class="sapata">sapata de compressão</div>
          </div>
          <div class="material">
            <label for="texto" style="display:block;font-size:11px;letter-spacing:2px;text-transform:uppercase;color:#c8cdd4;font-weight:700;margin-bottom:5px">Material na mesa (cole um texto ou log)</label>
            <textarea id="texto" spellcheck="false"></textarea>
          </div>
          <div class="mesa"></div>
          <div class="base"></div>
        </div>
        <div class="coluna"></div>
      </div>

      <div class="controles">
        <div class="campo">
          <label>Formato</label>
          <div class="formatos" id="formatos" role="group" aria-label="Formato de compressão">
            <button type="button" data-formato="gzip" class="ativo">gzip</button>
            <button type="button" data-formato="zlib">zlib</button>
            <button type="button" data-formato="flate">flate</button>
          </div>
        </div>
        <div class="campo">
          <label for="nivel">Pressão (nível) <span class="nivel-valor" id="nivel-valor">6 · padrão</span></label>
          <input type="range" id="nivel" min="-2" max="9" step="1" value="6">
        </div>
        <button type="button" id="prensar">Prensar</button>
        <button type="button" class="secundario" id="amostra">Log de exemplo</button>
        <button type="button" class="secundario" id="baixar" disabled>Baixar comprimido</button>
      </div>
      <p class="aviso" id="aviso">A estimativa aparece antes de prensar; o original nunca é apagado nem sobrescrito.</p>
    </section>

    <section class="painel" aria-label="Manômetro e resultados">
      <svg class="manometro" width="220" height="220" viewBox="0 0 220 220" role="img" aria-label="Manômetro de economia">
        <circle cx="110" cy="110" r="104" fill="#1c1f23"/>
        <circle cx="110" cy="110" r="96" fill="#e8e0c8" stroke="#14171a" stroke-width="3"/>
        <g id="marcas"></g>
        <path d="M 38 152 A 84 84 0 0 1 72 46" fill="none" stroke="#b3392e" stroke-width="7"/>
        <path d="M 148 46 A 84 84 0 0 1 182 152" fill="none" stroke="#5d8a4a" stroke-width="7"/>
        <g id="agulha">
          <path d="M110 118 L104 110 L110 34 L116 110 Z" fill="#b3392e" stroke="#14171a" stroke-width="1.5"/>
        </g>
        <circle cx="110" cy="110" r="11" fill="#3a3f46" stroke="#14171a" stroke-width="2"/>
        <text x="110" y="152" text-anchor="middle" font-family="monospace" font-size="13" font-weight="bold" fill="#2a2417">ECONOMIA %</text>
        <text x="110" y="170" text-anchor="middle" font-family="monospace" font-size="11" fill="#6b5d35">ARA 482 · OFICINA LOCAL</text>
        <text id="leitura-manometro" x="110" y="196" text-anchor="middle" font-family="monospace" font-size="17" font-weight="bold" fill="#2a2417">—</text>
      </svg>

      <div class="leitura">
        <div class="etiqueta"><div class="rotulo">Estimativa (antes)</div><div class="valor" id="estimativa">—</div></div>
        <div class="etiqueta"><div class="rotulo">Prensado (depois)</div><div class="valor" id="resultado">—</div></div>
        <div class="etiqueta"><div class="rotulo">Entropia</div><div class="valor" id="entropia">—</div></div>
        <div class="etiqueta"><div class="rotulo">Melhor da grade</div><div class="valor" id="melhor">—</div></div>
      </div>

      <table class="grade">
        <caption>Grade formato × nível (bytes)</caption>
        <thead><tr><th>formato</th><th>-2</th><th>0</th><th>1</th><th>6</th><th>9</th></tr></thead>
        <tbody id="grade-corpo"><tr><td colspan="6">prense algo para ver a grade</td></tr></tbody>
      </table>

      <div class="plaqueta">
        <b>PLAQUETA DA MÁQUINA</b><br>
        motor: compress/gzip · zlib · flate (stdlib do Go)<br>
        níveis: -2 só Huffman · 0 armazenado · 1 rápido · 6 padrão · 9 máximo<br>
        rede: nenhuma — servidor só em 127.0.0.1:4820
      </div>
    </section>
  </div>

  <footer>CLI: <code>./ara482 demo</code> · <code>./ara482 estimar arquivo.log</code> · <code>./ara482 comprimir arquivo.log gzip 9</code> — o original fica intacto.</footer>
</div>

<script>
(function () {
  "use strict";
  var formato = "gzip";
  var ultimoComprimido = null; // {base64, nome}
  var $ = function (id) { return document.getElementById(id); };

  // marcas do manômetro: 0% à esquerda (-120°), 100% à direita (+120°)
  var marcas = "";
  for (var i = 0; i <= 10; i++) {
    var ang = (-120 + i * 24) * Math.PI / 180;
    var x1 = 110 + 78 * Math.sin(ang), y1 = 110 - 78 * Math.cos(ang);
    var x2 = 110 + 88 * Math.sin(ang), y2 = 110 - 88 * Math.cos(ang);
    var xt = 110 + 66 * Math.sin(ang), yt = 110 - 66 * Math.cos(ang);
    marcas += '<line x1="' + x1.toFixed(1) + '" y1="' + y1.toFixed(1) + '" x2="' + x2.toFixed(1) +
      '" y2="' + y2.toFixed(1) + '" stroke="#2a2417" stroke-width="2.5"/>' +
      '<text x="' + xt.toFixed(1) + '" y="' + (yt + 4).toFixed(1) +
      '" text-anchor="middle" font-family="monospace" font-size="11" fill="#2a2417">' + (i * 10) + '</text>';
  }
  $("marcas").innerHTML = marcas;

  function rotuloNivel(n) {
    return ({ "-2": "só Huffman", "-1": "padrão", "0": "sem compressão", "1": "mais rápido", "9": "máximo" })[String(n)] || ("nível " + n);
  }
  function fmtBytes(n) {
    if (n < 1024) return n + " B";
    if (n < 1048576) return (n / 1024).toFixed(1) + " KiB";
    return (n / 1048576).toFixed(2) + " MiB";
  }
  function aviso(msg, erro) {
    var a = $("aviso"); a.textContent = msg; a.className = "aviso" + (erro ? " erro" : "");
  }
  function moverAgulha(economiaPct) {
    var pct = Math.max(0, Math.min(100, economiaPct));
    $("agulha").style.transform = "rotate(" + (-120 + pct * 2.4) + "deg)";
    $("leitura-manometro").textContent = economiaPct.toFixed(1) + "%";
  }

  $("formatos").addEventListener("click", function (ev) {
    var btn = ev.target.closest("button[data-formato]");
    if (!btn) return;
    formato = btn.getAttribute("data-formato");
    Array.prototype.forEach.call(this.children, function (b) {
      b.classList.toggle("ativo", b === btn);
    });
    estimar();
  });
  $("nivel").addEventListener("input", function () {
    $("nivel-valor").textContent = this.value + " · " + rotuloNivel(Number(this.value));
    estimar();
  });

  var timerEstimativa = null;
  function estimar() {
    clearTimeout(timerEstimativa);
    timerEstimativa = setTimeout(function () {
      var texto = $("texto").value;
      if (!texto) { $("estimativa").textContent = "—"; return; }
      fetch("/api/estimar", {
        method: "POST", headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ texto: texto, formato: formato, nivel: Number($("nivel").value) })
      }).then(function (r) { return r.json(); }).then(function (d) {
        if (d.erro) { aviso(d.erro, true); return; }
        $("estimativa").textContent = "~" + fmtBytes(d.estimado_bytes) + " (" + d.economia_pct.toFixed(1) + "%)";
      }).catch(function () { aviso("servidor local não respondeu", true); });
    }, 250);
  }
  $("texto").addEventListener("input", estimar);

  $("amostra").addEventListener("click", function () {
    var linhas = [], servicos = ["oficina", "prensa", "manometro", "valvula", "pistao"];
    for (var i = 0; i < 220; i++) {
      linhas.push("2026-12-14T10:" + String(i % 60).padStart(2, "0") + ":00 INFO " +
        servicos[i % servicos.length] + " pressao=" + (140 + (i * 7) % 60) + " bar ciclo=" + i + " status=ok");
    }
    $("texto").value = linhas.join("\n") + "\n";
    estimar();
    aviso("Log de exemplo na mesa: " + fmtBytes(new Blob([$("texto").value]).size) + ". Aperte PRENSAR.");
  });

  $("prensar").addEventListener("click", function () {
    var texto = $("texto").value;
    if (!texto) { aviso("Coloque material na mesa primeiro: cole um texto ou use o log de exemplo.", true); return; }
    var botao = this;
    botao.disabled = true;
    $("prensa").classList.add("prensando");
    aviso("Prensando em " + formato + " nível " + $("nivel").value + "…");
    var corpo = JSON.stringify({ texto: texto, formato: formato, nivel: Number($("nivel").value) });
    Promise.all([
      fetch("/api/comprimir", { method: "POST", headers: { "Content-Type": "application/json" }, body: corpo }).then(function (r) { return r.json(); }),
      fetch("/api/analisar", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ texto: texto }) }).then(function (r) { return r.json(); })
    ]).then(function (res) {
      var comp = res[0], analise = res[1];
      if (comp.erro) throw new Error(comp.erro);
      if (analise.erro) throw new Error(analise.erro);
      var r = comp.resultado;
      $("resultado").textContent = fmtBytes(r.comprimido_bytes) + " (" + r.economia_pct.toFixed(1) + "%)";
      $("entropia").textContent = analise.entropia_bits_por_byte.toFixed(2) + " bits/B";
      $("melhor").textContent = analise.melhor.formato + " " + analise.melhor.nivel + " · " + fmtBytes(analise.melhor.comprimido_bytes);
      moverAgulha(r.economia_pct);
      ultimoComprimido = { base64: comp.conteudo_base64, nome: comp.nome_sugerido };
      $("baixar").disabled = false;
      // grade formato × nível
      var niveis = [-2, 0, 1, 6, 9], html = "";
      ["gzip", "zlib", "flate"].forEach(function (f) {
        html += "<tr" + (analise.melhor.formato === f ? ' class="melhor"' : "") + "><td>" + f + "</td>";
        niveis.forEach(function (n) {
          var item = analise.resultados.filter(function (x) { return x.formato === f && x.nivel === n; })[0];
          html += "<td>" + (item ? item.comprimido_bytes : "—") + "</td>";
        });
        html += "</tr>";
      });
      $("grade-corpo").innerHTML = html;
      aviso("Prensado: " + r.original_bytes + " → " + r.comprimido_bytes + " bytes em " + r.formato +
        " nível " + r.nivel + ". SHA-256 do original " + r.sha256_original.slice(0, 12) + "… — original intacto.");
    }).catch(function (e) {
      aviso(e.message || "falha ao prensar", true);
    }).finally(function () {
      setTimeout(function () { $("prensa").classList.remove("prensando"); }, 650);
      botao.disabled = false;
    });
  });

  $("baixar").addEventListener("click", function () {
    if (!ultimoComprimido) return;
    var bin = atob(ultimoComprimido.base64);
    var bytes = new Uint8Array(bin.length);
    for (var i = 0; i < bin.length; i++) bytes[i] = bin.charCodeAt(i);
    var url = URL.createObjectURL(new Blob([bytes], { type: "application/octet-stream" }));
    var a = document.createElement("a");
    a.href = url; a.download = ultimoComprimido.nome; a.click();
    URL.revokeObjectURL(url);
  });

  moverAgulha(0);
  $("amostra").click();
})();
</script>
</body>
</html>
`
