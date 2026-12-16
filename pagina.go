package main

// paginaHTML — engradado de feira de discos: caixa de madeira com ripas,
// LPs inclinados um atrás do outro, etiquetas de preço redondas e a
// divisória de papelão com os controles escritos à mão. Sem CDN.
const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 832 — Capas de Álbuns · engradado de feira</title>
<style>
  * { box-sizing: border-box; }
  body { margin:0; font-family: Georgia, "Times New Roman", serif; color:#2b1d12;
    background:#3a2a1a repeating-linear-gradient(90deg,#3a2a1a 0 90px,#332416 90px 180px); }
  header { text-align:center; padding:26px 16px 4px; color:#f7e8c9; }
  header h1 { margin:0; font-size:34px; letter-spacing:1px; }
  header p { margin:6px 0 0; font-style:italic; color:#d9c39a; }
  .banca { max-width:1180px; margin:18px auto 40px; padding:0 16px;
    display:grid; grid-template-columns: 1.25fr .9fr; gap:26px; align-items:start; }
  @media (max-width:880px){ .banca{ grid-template-columns:1fr; } }
  /* o engradado */
  .engradado { position:relative; background:#8a5a33; border-radius:6px; padding:34px 30px 0;
    box-shadow: inset 0 0 0 4px #6e4525, 0 18px 34px rgba(0,0,0,.5); }
  .engradado::before, .engradado::after { content:""; position:absolute; left:0; right:0; height:26px;
    background:repeating-linear-gradient(90deg,#a06a3c 0 120px,#96622f 120px 240px);
    border-top:3px solid #6e4525; border-bottom:3px solid #6e4525; }
  .engradado::before { top:0; } .engradado::after { bottom:64px; }
  .pilha { position:relative; height:520px; margin:6px 10px 0; }
  .lp { position:absolute; width:min(430px,78%); aspect-ratio:1; border-radius:4px;
    box-shadow: 6px 8px 18px rgba(0,0,0,.45); overflow:hidden; background:#ddd; }
  .lp svg { width:100%; height:100%; display:block; }
  .lp.atras1 { right:2%; top:6px; transform:rotate(2.2deg); filter:brightness(.82); }
  .lp.atras2 { right:9%; top:-8px; transform:rotate(-1.6deg); filter:brightness(.68); }
  .lp.atras3 { right:16%; top:2px; transform:rotate(3.4deg); filter:brightness(.55); }
  .lp.frente { left:3%; top:26px; transform:rotate(-1.2deg); z-index:5; transition:transform .45s ease; }
  .lp.frente.virado { transform:rotate(1deg) translateY(-8px); }
  .etiqueta { position:absolute; z-index:8; width:92px; height:92px; border-radius:50%;
    background:#fdf6d8; border:2px dashed #b45309; color:#7c2d12; display:flex; flex-direction:column;
    align-items:center; justify-content:center; font-family:"Comic Sans MS","Segoe Print",cursive;
    transform:rotate(-12deg); box-shadow:2px 3px 8px rgba(0,0,0,.35); text-align:center; line-height:1.05; }
  .etiqueta b { font-size:21px; } .etiqueta span { font-size:12px; }
  .etiqueta.preco { left:44%; top:18px; }
  .etiqueta.raro { right:4%; bottom:96px; width:78px; height:78px; transform:rotate(10deg); background:#fde2e2; border-color:#9a3412; }
  .frente-engradado { position:relative; height:88px; margin:0 -30px; z-index:6;
    background:repeating-linear-gradient(0deg,#96622f 0 26px,#7d5027 26px 30px);
    border-top:4px solid #6e4525; display:flex; align-items:center; justify-content:space-between; padding:0 26px; }
  .frente-engradado .carimbo { font-family:"Courier New",monospace; font-weight:bold; letter-spacing:3px;
    color:#4a2f18; border:3px solid #4a2f18; padding:4px 12px; transform:rotate(-2deg); opacity:.85; }
  button.virar { font-family:"Comic Sans MS","Segoe Print",cursive; font-size:17px; cursor:pointer;
    background:#fdf6d8; color:#7c2d12; border:2px dashed #b45309; border-radius:50px; padding:9px 20px;
    transform:rotate(-1.5deg); box-shadow:2px 3px 8px rgba(0,0,0,.3); }
  button.virar:hover { background:#fff3c4; }
  /* divisória de papelão */
  .divisoria { background:#c9a877; border-radius:4px 14px 4px 4px; padding:22px 24px 26px;
    box-shadow: inset 0 0 40px rgba(120,80,30,.35), 0 14px 28px rgba(0,0,0,.45);
    font-family:"Comic Sans MS","Segoe Print",cursive; transform:rotate(.6deg); }
  .divisoria h2 { margin:0 0 4px; font-size:25px; color:#4a2f18; }
  .divisoria p { margin:0 0 14px; color:#5d4023; font-size:15px; }
  .divisoria label { display:block; font-size:15px; color:#4a2f18; margin:12px 0 4px; }
  .divisoria input, .divisoria select, .divisoria textarea { width:100%; font-family:inherit; font-size:16px;
    background:rgba(255,250,230,.75); border:none; border-bottom:2px solid #8a6a3f; padding:6px 8px; color:#2b1d12; }
  .divisoria textarea { border:2px solid #8a6a3f; border-radius:4px; resize:vertical; }
  .linha { display:grid; grid-template-columns:1fr 1fr; gap:14px; }
  button.gerar { margin-top:18px; width:100%; font-family:inherit; font-size:20px; cursor:pointer;
    background:#7c2d12; color:#fdf6d8; border:none; border-radius:50px; padding:12px; transform:rotate(-.8deg); }
  button.gerar:hover { background:#9a3412; }
  .variantes { display:flex; gap:10px; margin-top:16px; }
  .variantes button { flex:1; font-family:inherit; cursor:pointer; background:#fdf6d8; border:2px solid #8a6a3f;
    border-radius:4px; padding:7px 2px; font-size:14px; color:#4a2f18; }
  .variantes button.ativa { background:#7c2d12; color:#fdf6d8; }
  #recado { min-height:22px; margin-top:12px; color:#7c2d12; font-size:15px; }
  #tracklist { margin-top:14px; background:rgba(255,250,230,.6); border-radius:4px; padding:12px 16px;
    font-size:15px; color:#2b1d12; white-space:pre-wrap; }
  footer { text-align:center; color:#c9a877; font-style:italic; padding:0 16px 34px; }
</style>
</head>
<body>
<header>
  <h1>ARA 832 — Capas de Álbuns</h1>
  <p>arte de disco que combina com o som · remexa o engradado, a capa nasce na hora</p>
</header>
<main class="banca">
  <section class="engradado" aria-label="Engradado de discos">
    <div class="pilha">
      <div class="lp atras3" id="atras3"></div>
      <div class="lp atras2" id="atras2"></div>
      <div class="lp atras1" id="atras1"></div>
      <div class="lp frente" id="frente"></div>
      <div class="etiqueta preco"><span>só</span><b>R$ 25</b><span>na feira</span></div>
      <div class="etiqueta raro"><b>RARO!</b><span>1ª prensagem</span></div>
    </div>
    <div class="frente-engradado">
      <span class="carimbo">ARA 832 · FEIRA</span>
      <button class="virar" id="virar" type="button">↻ virar o disco</button>
    </div>
  </section>
  <section class="divisoria" aria-label="Controles na divisória de papelão">
    <h2>✎ encomenda da banca</h2>
    <p>escreve aí que eu desenho a capa combinando com o som:</p>
    <label>artista <input id="artista" value="Maré Alta"></label>
    <label>álbum <input id="album" value="Sol de Feira"></label>
    <div class="linha">
      <label>gênero
        <select id="genero">
          <option>rock</option><option>jazz</option><option selected>mpb</option>
          <option>eletronica</option><option>classica</option><option>hip-hop</option>
          <option>sertanejo</option><option>indie</option>
        </select></label>
      <label>clima
        <select id="clima">
          <option selected>ensolarado</option><option>noturno</option>
          <option>melancolico</option><option>festivo</option><option>minimalista</option>
        </select></label>
    </div>
    <label>faixas (uma por linha: título | segundos)
      <textarea id="faixas" rows="8">Abertura da Banca | 184
Café com Rapadura | 226
Engradado Azul | 198
Feira Livre | 257
Vinil na Sacola | 213
Tarde de Sábado | 241
Agulha e Sulco | 176
Último Disco | 289</textarea></label>
    <button class="gerar" id="gerar" type="button">desenhar a capa ✦</button>
    <div class="variantes" id="variantes"></div>
    <div id="recado" role="status"></div>
    <div id="tracklist"></div>
  </section>
</main>
<footer>100% local — nada sai desta banca (127.0.0.1:8320)</footer>
<script>
var atual = null, variante = 0, virado = false;
function $(id){ return document.getElementById(id); }
function mostrar(){
  if(!atual) return;
  $("frente").innerHTML = virado ? atual.contracapa_svg : atual.variantes[variante].svg;
  $("frente").classList.toggle("virado", virado);
  $("atras1").innerHTML = atual.variantes[(variante+1)%3].svg;
  $("atras2").innerHTML = atual.variantes[(variante+2)%3].svg;
  $("atras3").innerHTML = atual.contracapa_svg;
  var botoes = $("variantes").children;
  for(var i=0;i<botoes.length;i++) botoes[i].classList.toggle("ativa", i===variante && !virado);
  var linhas = ["lado A ("+fmt(atual.duracao_lado_a_s)+")"];
  atual.lado_a.forEach(function(f){ linhas.push("  "+f.numero+". "+f.titulo+" — "+f.duracao); });
  linhas.push("lado B ("+fmt(atual.duracao_lado_b_s)+")");
  atual.lado_b.forEach(function(f){ linhas.push("  "+f.numero+". "+f.titulo+" — "+f.duracao); });
  linhas.push("total "+atual.duracao_total+" · contraste "+atual.contraste.titulo_fundo+":1 · motivo: "+atual.motivo);
  $("tracklist").textContent = linhas.join("\n");
}
function fmt(s){ return Math.floor(s/60)+":"+("0"+(s%60)).slice(-2); }
function montarBotoes(){
  var caixa = $("variantes"); caixa.innerHTML = "";
  ["capa 1","capa 2","capa 3"].forEach(function(nome, i){
    var b = document.createElement("button"); b.type="button"; b.textContent = nome;
    b.title = atual.variantes[i].nome;
    b.onclick = function(){ variante=i; virado=false; mostrar(); };
    caixa.appendChild(b);
  });
}
function gerar(){
  var faixas = $("faixas").value.split("\n").map(function(l){ return l.trim(); }).filter(Boolean).map(function(l){
    var p = l.split("|"); return { titulo:(p[0]||"").trim(), duracao_s: parseInt((p[1]||"0").trim(),10) };
  });
  var corpo = { artista:$("artista").value, album:$("album").value,
    genero:$("genero").value, clima:$("clima").value, faixas:faixas };
  fetch("/api/capa", { method:"POST", headers:{"Content-Type":"application/json"}, body:JSON.stringify(corpo) })
    .then(function(r){ return r.json().then(function(j){ return {ok:r.ok, j:j}; }); })
    .then(function(res){
      if(!res.ok){ $("recado").textContent = "ops: " + (res.j.erro || "algo deu errado"); return; }
      atual = res.j; variante = 0; virado = false;
      $("recado").textContent = "pronto! paleta " + atual.paleta.fundo + " / " + atual.paleta.primaria + " / " + atual.paleta.secundaria;
      montarBotoes(); mostrar();
    })
    .catch(function(e){ $("recado").textContent = "ops: " + e; });
}
$("gerar").onclick = gerar;
$("virar").onclick = function(){ virado = !virado; mostrar(); };
gerar();
</script>
</body>
</html>
`
