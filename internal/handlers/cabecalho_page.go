package handlers

// Página /config/cabecalho. O preview é o PNG que o próprio go-impressao
// desenha (/config/cabecalho/preview), o mesmo que vai para a impressora.
const cabecalhoPageHTML = `<!doctype html>
<html lang="pt-br">
<head>
<meta charset="utf-8" />
<meta name="viewport" content="width=device-width, initial-scale=1" />
<title>Cabeçalho dos cupons</title>
<style>
  :root { --borda:#e5e7eb; --texto:#111827; --suave:#6b7280; --fundo:#f3f4f6; --destaque:#2563eb; }
  * { box-sizing: border-box; }
  body { font-family: system-ui, -apple-system, Segoe UI, Roboto, Arial, sans-serif; margin: 0; padding: 24px; color: var(--texto); background: #fff; }
  h1 { font-size: 22px; margin: 0 0 4px; }
  h2 { font-size: 16px; margin: 0 0 12px; }
  a { color: var(--destaque); }
  .sub { color: var(--suave); font-size: 13px; margin: 0 0 16px; }
  .card { border: 1px solid var(--borda); border-radius: 12px; padding: 16px; margin: 0 0 16px; }
  .geral { display: flex; gap: 24px; flex-wrap: wrap; align-items: flex-start; }
  .geral > div { min-width: 260px; }
  .largura { display: grid; grid-template-columns: minmax(300px, 420px) 1fr; gap: 24px; align-items: start; }
  @media (max-width: 980px) { .largura { grid-template-columns: 1fr; } }
  label { display: block; font-size: 13px; margin: 0 0 10px; }
  label > span { display: block; color: var(--suave); margin-bottom: 4px; }
  select, input[type=text], input[type=number], textarea { width: 100%; padding: 8px 10px; font-size: 14px; border: 1px solid #d1d5db; border-radius: 8px; font-family: inherit; }
  textarea { min-height: 64px; resize: vertical; }
  .check { display: flex; align-items: center; gap: 8px; margin: 0 0 6px; font-size: 14px; }
  .check input { width: 16px; height: 16px; }
  .campos { display: grid; grid-template-columns: 1fr 1fr; gap: 2px 12px; margin-bottom: 10px; }
  .linha2 { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
  .range { display: flex; align-items: center; gap: 10px; }
  .range input { flex: 1; }
  .range output { min-width: 52px; text-align: right; font-variant-numeric: tabular-nums; font-size: 13px; }
  button { padding: 9px 14px; font-size: 14px; border-radius: 8px; border: 1px solid #d1d5db; background: #fff; cursor: pointer; }
  button.primario { background: var(--destaque); color: #fff; border-color: var(--destaque); }
  button:disabled { opacity: .6; cursor: default; }
  .acoes { display: flex; gap: 10px; align-items: center; flex-wrap: wrap; }
  .ok { color: #047857; font-size: 13px; }
  .err { color: #b91c1c; font-size: 13px; }
  .aviso { background: #fffbeb; border: 1px solid #fde68a; color: #92400e; padding: 8px 12px; border-radius: 8px; font-size: 13px; margin: 0 0 16px; }
  .logoBox { width: 160px; height: 90px; border: 1px dashed #d1d5db; border-radius: 8px; display: flex; align-items: center; justify-content: center; background: #fafafa; overflow: hidden; }
  .logoBox img { max-width: 100%; max-height: 100%; }
  .logoBox .vazio { color: var(--suave); font-size: 12px; }
  .previewArea { background: var(--fundo); border-radius: 12px; padding: 20px; display: flex; flex-direction: column; align-items: center; gap: 8px; min-height: 160px; }
  .papel { background: #fff; box-shadow: 0 1px 6px rgba(0,0,0,.12); padding: 14px 0 10px; }
  .papel img { display: block; }
  .papel .resto { margin-top: 12px; border-top: 1px dashed #cbd5e1; padding-top: 6px; text-align: center; color: #94a3b8; font-size: 11px; }
  .papel .vazio { color: #94a3b8; font-size: 12px; text-align: center; padding: 16px 0; }
  .medida { color: var(--suave); font-size: 12px; }
  .desab { opacity: .5; pointer-events: none; }
</style>
</head>
<body>
  <h1>Cabeçalho dos cupons</h1>
  <p class="sub">Logo, posição e informações da empresa no topo dos cupons (conferência, cupom de desconto, sangria, fechamento de caixa e cupons avulsos). <a href="/config">Voltar para a configuração</a></p>
  <div id="avisoEmpresa" class="aviso" style="display:none">Os dados da empresa ainda não chegaram do servidor. O preview usa dados de exemplo; no cupom saem os dados reais.</div>

  <div class="card">
    <div class="geral">
      <div>
        <h2>Uso</h2>
        <label class="check"><input type="checkbox" id="ativo" /> Usar este layout nos cupons</label>
        <p class="medida" style="max-width:300px">Desmarcado, os cupons continuam com o cabeçalho de texto antigo.</p>
      </div>
      <div>
        <h2>Logo</h2>
        <div style="display:flex; gap:14px; align-items:flex-start">
          <div class="logoBox" id="logoBox"><span class="vazio">Sem logo</span></div>
          <div>
            <input type="file" id="logoArquivo" accept="image/png,image/jpeg,image/gif" style="display:none" />
            <div class="acoes" style="margin-bottom:10px">
              <button type="button" id="btnLogo">Escolher imagem</button>
              <button type="button" id="btnTirarLogo">Remover</button>
            </div>
            <label style="width:240px"><span>Preto e branco (ponto de corte)</span>
              <div class="range"><input type="range" id="limiar" min="40" max="240" step="5" /><output id="limiarOut"></output></div>
            </label>
            <p class="medida" style="max-width:260px">A impressora térmica só imprime preto. Aumente se a logo sair clara demais; diminua se sair borrada.</p>
          </div>
        </div>
      </div>
    </div>
  </div>

  <div class="card" id="card80"></div>
  <div class="card" id="card58"></div>

  <div class="card">
    <div class="acoes">
      <button type="button" class="primario" id="btnSalvar">Salvar</button>
      <span id="msgSalvar"></span>
    </div>
    <div class="acoes" style="margin-top:14px">
      <label style="margin:0; min-width:260px"><span>Impressora para teste</span>
        <select id="tImpressora"><option value="">Padrão do Windows</option></select>
      </label>
      <label style="margin:0; width:120px"><span>Bobina</span>
        <select id="tModelo"><option value="80mm">80 mm</option><option value="58mm">58 mm</option><option value="56mm">56 mm</option></select>
      </label>
      <button type="button" id="btnTeste" style="align-self:flex-end">Salvar e imprimir teste</button>
      <span id="msgTeste" style="align-self:flex-end"></span>
    </div>
  </div>

<template id="tplLargura">
  <h2 data-titulo></h2>
  <div class="largura">
    <div data-form>
      <label><span>Posição da logo</span>
        <select data-k="logo_posicao">
          <option value="centro">No centro, informações embaixo</option>
          <option value="esquerda">À esquerda, informações ao lado</option>
          <option value="nenhuma">Sem logo</option>
        </select>
      </label>
      <label data-logo-largura><span>Largura da logo</span>
        <div class="range"><input type="range" data-k="logo_largura_mm" min="5" step="1" /><output data-out="logo_largura_mm"></output></div>
      </label>
      <span class="medida" style="display:block; margin-bottom:6px">Informações</span>
      <div class="campos">
        <label class="check"><input type="checkbox" data-k="mostrar_nome" /> Nome fantasia</label>
        <label class="check"><input type="checkbox" data-k="mostrar_razao" /> Razão social</label>
        <label class="check"><input type="checkbox" data-k="mostrar_cnpj" /> CNPJ</label>
        <label class="check"><input type="checkbox" data-k="mostrar_ie" /> Inscrição estadual</label>
        <label class="check"><input type="checkbox" data-k="mostrar_endereco" /> Endereço</label>
        <label class="check"><input type="checkbox" data-k="cnpj_ie_mesma_linha" /> CNPJ e IE na mesma linha</label>
      </div>
      <label><span>Linhas extras (telefone, Instagram...), até 4</span>
        <textarea data-k="texto_extra" maxlength="200" placeholder="(00) 00000-0000"></textarea>
      </label>
      <div class="linha2">
        <label><span>Tamanho do nome</span>
          <select data-k="nome_tamanho"><option value="normal">Normal</option><option value="grande">Grande</option><option value="muito_grande">Muito grande</option></select>
        </label>
        <label><span>Tamanho das informações</span>
          <select data-k="texto_tamanho"><option value="pequeno">Pequeno</option><option value="normal">Normal</option><option value="grande">Grande</option></select>
        </label>
      </div>
      <div class="linha2">
        <label data-alinhamento><span>Alinhamento do texto</span>
          <select data-k="alinhamento"><option value="centro">Centralizado</option><option value="esquerda">À esquerda</option></select>
        </label>
        <label class="check" style="align-self:end; margin-bottom:16px"><input type="checkbox" data-k="nome_negrito" /> Nome em negrito</label>
      </div>
      <button type="button" data-copiar></button>
    </div>
    <div class="previewArea">
      <div class="papel" data-papel><div data-img></div><div class="resto">restante do cupom</div></div>
      <span class="medida" data-medida></span>
    </div>
  </div>
</template>

<script>
// Escala do preview: px de tela por ponto da impressora (203 dpi = 8 pontos/mm)
var ESCALA = 0.75;
var LARGURAS = {
  "80": { chave: "largura_80", titulo: "Bobina de 80 mm", papelDots: 576, uteisDots: 568, maxLogoMM: 71, copiar: "Copiar para 58 mm", outra: "58" },
  "58": { chave: "largura_58", titulo: "Bobina de 58/56 mm", papelDots: 384, uteisDots: 376, maxLogoMM: 47, copiar: "Copiar do 80 mm", outra: "80" }
};
var estado = null;
var timers = {};
var seq = { "80": 0, "58": 0 };
var urls = {};

function $(id) { return document.getElementById(id); }
function msg(id, texto, tipo) { var el = $(id); el.className = tipo || ""; el.textContent = texto || ""; }

function montarCards() {
  Object.keys(LARGURAS).forEach(function (lg) {
    var info = LARGURAS[lg];
    var card = $("card" + lg);
    card.appendChild($("tplLargura").content.cloneNode(true));
    card.querySelector("[data-titulo]").textContent = info.titulo;
    card.querySelector("[data-k=logo_largura_mm]").max = String(info.maxLogoMM);
    card.querySelector("[data-papel]").style.width = Math.round(info.papelDots * ESCALA) + "px";
    card.querySelector("[data-papel]").style.paddingLeft = Math.round(8 * ESCALA) + "px";
    var btn = card.querySelector("[data-copiar]");
    btn.textContent = info.copiar;
    // Os dois botões copiam o 80 mm para o 58 mm
    btn.addEventListener("click", function () { copiarLayout("80", "58"); });
    card.querySelectorAll("[data-k]").forEach(function (el) {
      var ev = (el.type === "checkbox" || el.tagName === "SELECT") ? "change" : "input";
      el.addEventListener(ev, function () { lerForm(lg); atualizar(lg); });
    });
  });
}

function copiarLayout(de, para) {
  var origem = estado[LARGURAS[de].chave];
  var copia = JSON.parse(JSON.stringify(origem));
  copia.logo_largura_mm = Math.min(copia.logo_largura_mm, LARGURAS[para].maxLogoMM);
  estado[LARGURAS[para].chave] = copia;
  preencherForm(para);
  atualizar(para);
}

function preencherForm(lg) {
  var card = $("card" + lg);
  var l = estado[LARGURAS[lg].chave];
  card.querySelectorAll("[data-k]").forEach(function (el) {
    var v = l[el.dataset.k];
    if (el.type === "checkbox") el.checked = !!v; else el.value = (v === undefined || v === null) ? "" : String(v);
  });
  ajustarForm(lg);
}

function lerForm(lg) {
  var card = $("card" + lg);
  var l = estado[LARGURAS[lg].chave];
  card.querySelectorAll("[data-k]").forEach(function (el) {
    var k = el.dataset.k;
    if (el.type === "checkbox") l[k] = el.checked;
    else if (el.type === "range" || el.type === "number") l[k] = Number(el.value || 0);
    else l[k] = el.value;
  });
  ajustarForm(lg);
}

function ajustarForm(lg) {
  var card = $("card" + lg);
  var l = estado[LARGURAS[lg].chave];
  card.querySelector("[data-out=logo_largura_mm]").textContent = l.logo_largura_mm + " mm";
  var semLogo = l.logo_posicao === "nenhuma" || !estado.logo_base64;
  card.querySelector("[data-logo-largura]").classList.toggle("desab", semLogo);
  // Logo ao lado: o texto sai alinhado à esquerda na coluna ao lado da logo
  card.querySelector("[data-alinhamento]").classList.toggle("desab", l.logo_posicao === "esquerda" && !!estado.logo_base64);
}

function atualizarTodos() { atualizar("80"); atualizar("58"); }

function atualizar(lg) {
  clearTimeout(timers[lg]);
  timers[lg] = setTimeout(function () { gerarPreview(lg); }, 120);
}

async function gerarPreview(lg) {
  var meu = ++seq[lg];
  var card = $("card" + lg);
  var alvo = card.querySelector("[data-img]");
  try {
    var res = await fetch("/config/cabecalho/preview?largura=" + lg, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(estado) });
    if (meu !== seq[lg]) return;
    if (res.status === 204) {
      alvo.innerHTML = '<div class="vazio">Cabeçalho vazio (nenhuma informação marcada)</div>';
      card.querySelector("[data-medida]").textContent = "";
      return;
    }
    if (!res.ok) {
      var d = await res.json().catch(function () { return {}; });
      alvo.innerHTML = "";
      var e = document.createElement("div"); e.className = "vazio err"; e.textContent = d.erro || "Falha ao gerar o preview";
      alvo.appendChild(e);
      return;
    }
    var altura = Number(res.headers.get("X-Altura-Dots") || 0);
    var largura = Number(res.headers.get("X-Largura-Dots") || LARGURAS[lg].uteisDots);
    var blob = await res.blob();
    if (meu !== seq[lg]) return;
    if (urls[lg]) URL.revokeObjectURL(urls[lg]);
    urls[lg] = URL.createObjectURL(blob);
    var img = document.createElement("img");
    img.src = urls[lg];
    img.width = Math.round(largura * ESCALA);
    img.height = Math.round(altura * ESCALA);
    img.alt = "Preview do cabeçalho";
    alvo.innerHTML = "";
    alvo.appendChild(img);
    card.querySelector("[data-medida]").textContent = "Altura do cabeçalho: " + (altura / 8).toFixed(1).replace(".", ",") + " mm";
  } catch (e) {
    if (meu === seq[lg]) alvo.textContent = "Falha ao gerar o preview";
  }
}

function mostrarLogo() {
  var box = $("logoBox");
  box.innerHTML = "";
  if (estado.logo_base64) {
    var img = document.createElement("img");
    img.src = "data:image/png;base64," + estado.logo_base64;
    box.appendChild(img);
  } else {
    box.innerHTML = '<span class="vazio">Sem logo</span>';
  }
  ajustarForm("80"); ajustarForm("58");
}

// Reduz a imagem para no máximo 576 px (largura da bobina de 80 mm) antes de mandar
function carregarLogo(arquivo) {
  return new Promise(function (ok, falha) {
    var leitor = new FileReader();
    leitor.onerror = function () { falha(new Error("Não foi possível ler o arquivo")); };
    leitor.onload = function () {
      var img = new Image();
      img.onerror = function () { falha(new Error("Imagem inválida")); };
      img.onload = function () {
        var w = img.naturalWidth, h = img.naturalHeight;
        if (w > 576) { h = Math.round(h * 576 / w); w = 576; }
        var c = document.createElement("canvas");
        c.width = w; c.height = h;
        c.getContext("2d").drawImage(img, 0, 0, w, h);
        ok(c.toDataURL("image/png").split(",")[1]);
      };
      img.src = leitor.result;
    };
    leitor.readAsDataURL(arquivo);
  });
}

async function salvar() {
  var res = await fetch("/config/cabecalho/salvar", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(estado) });
  var d = await res.json().catch(function () { return {}; });
  if (!res.ok || !d.ok) throw new Error(d.erro || "Falha ao salvar");
  estado = d.cabecalho;
  return d;
}

async function carregarImpressoras() {
  try {
    var res = await fetch("/config/printer/drivers");
    var d = await res.json().catch(function () { return {}; });
    var sel = $("tImpressora");
    (d.items || []).forEach(function (it) {
      if (!it || !it.driver) return;
      var o = document.createElement("option");
      o.value = it.driver; o.textContent = it.driver;
      sel.appendChild(o);
    });
  } catch (e) { /* sem servidor: fica só a padrão */ }
}

async function iniciar() {
  montarCards();
  var res = await fetch("/config/cabecalho/dados");
  var d = await res.json();
  estado = d.cabecalho;
  $("avisoEmpresa").style.display = d.empresa_carregada ? "none" : "";
  $("ativo").checked = !!estado.ativo;
  $("limiar").value = String(estado.logo_limiar);
  $("limiarOut").textContent = String(estado.logo_limiar);
  preencherForm("80");
  preencherForm("58");
  mostrarLogo();
  atualizarTodos();
  carregarImpressoras();
}

$("ativo").addEventListener("change", function () { estado.ativo = $("ativo").checked; });
$("limiar").addEventListener("input", function () {
  estado.logo_limiar = Number($("limiar").value);
  $("limiarOut").textContent = $("limiar").value;
  atualizarTodos();
});
$("btnLogo").addEventListener("click", function () { $("logoArquivo").click(); });
$("logoArquivo").addEventListener("change", async function (ev) {
  var f = ev.target.files && ev.target.files[0];
  ev.target.value = "";
  if (!f) return;
  try {
    estado.logo_base64 = await carregarLogo(f);
    ["80", "58"].forEach(function (lg) {
      var l = estado[LARGURAS[lg].chave];
      if (l.logo_posicao === "nenhuma") { l.logo_posicao = "centro"; preencherForm(lg); }
    });
    mostrarLogo();
    atualizarTodos();
    msg("msgSalvar", "Logo carregada. Clique em Salvar para gravar.", "");
  } catch (e) {
    msg("msgSalvar", e.message, "err");
  }
});
$("btnTirarLogo").addEventListener("click", function () {
  estado.logo_base64 = "";
  mostrarLogo();
  atualizarTodos();
});
$("btnSalvar").addEventListener("click", async function () {
  var b = $("btnSalvar"); b.disabled = true;
  msg("msgSalvar", "Salvando...", "");
  try {
    await salvar();
    msg("msgSalvar", estado.ativo ? "Salvo. Os próximos cupons já saem com este cabeçalho." : "Salvo. O layout está desligado: marque \"Usar este layout nos cupons\" para valer.", "ok");
  } catch (e) {
    msg("msgSalvar", e.message, "err");
  } finally { b.disabled = false; }
});
$("btnTeste").addEventListener("click", async function () {
  var b = $("btnTeste"); b.disabled = true;
  msg("msgTeste", "Imprimindo...", "");
  try {
    await salvar();
    var corpo = {
      imprimir_agora: true,
      driver: $("tImpressora").value,
      modelo: $("tModelo").value,
      titulo: "Teste do cabecalho",
      linhas: [
        { tipo: "titulo", texto: "TESTE DO CABECALHO" },
        { tipo: "texto", texto: "Assim fica o topo dos cupons." },
        { tipo: "separador" }
      ]
    };
    var res = await fetch("/impressao/documento", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(corpo) });
    var d = await res.json().catch(function () { return {}; });
    if (!res.ok) throw new Error(d.erro || "Falha ao imprimir");
    msg("msgTeste", estado.ativo ? "Enviado para a impressora." : "Enviado, mas o layout está desligado: saiu o cabeçalho antigo.", estado.ativo ? "ok" : "err");
  } catch (e) {
    msg("msgTeste", e.message, "err");
  } finally { b.disabled = false; }
});

iniciar();
</script>
</body>
</html>`
