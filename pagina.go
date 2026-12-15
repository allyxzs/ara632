package main

// Balcão de expedição de correio: tampo de madeira, balança de ponteiro,
// caixas de papelão com fita, carimbos tortos e etiquetas coladas.
// Layout de mesa — nada de grade de cartões genérica.
const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 632 · Ponte de Entregas — balcão de expedição</title>
<style>
  * { box-sizing: border-box; }
  body { margin:0; font-family: Georgia, "Times New Roman", serif; color:#3d2a18;
    background:
      repeating-linear-gradient(90deg, #8a6238 0 118px, #7d5830 118px 122px),
      #8a6238; }
  .tampo { max-width:1060px; margin:0 auto; padding:26px 22px 44px;
    background: repeating-linear-gradient(0deg, rgba(0,0,0,.05) 0 2px, transparent 2px 46px); }
  .placa { display:inline-block; background:#f3e7cf; border:3px double #6b4a26;
    padding:14px 26px 10px; transform:rotate(-.6deg); box-shadow:3px 4px 0 rgba(40,24,8,.35); }
  .placa h1 { margin:0; font-size:30px; letter-spacing:.5px; }
  .placa p { margin:4px 0 0; font-style:italic; color:#7a5c3d; }
  .mesa { display:flex; gap:22px; align-items:flex-start; margin-top:26px; flex-wrap:wrap; }
  /* balança de ponteiro */
  .balanca { width:210px; background:#e8ddc4; border:2px solid #6b4a26; border-radius:8px 8px 4px 4px;
    padding:14px 14px 10px; box-shadow:4px 5px 0 rgba(40,24,8,.3); text-align:center; }
  .mostrador { width:150px; height:150px; margin:0 auto; border-radius:50%; position:relative;
    background:#fdf6e0; border:5px solid #31597f; }
  .mostrador .risco { position:absolute; left:50%; top:50%; width:2px; height:64px;
    background:#9a7b4f; transform-origin:top center; }
  .ponteiro { position:absolute; left:calc(50% - 2px); top:18px; width:4px; height:60px;
    background:#b3541e; transform-origin:bottom center; transform:rotate(-38deg);
    transition:transform .7s cubic-bezier(.2,1.6,.4,1); }
  .eixo { position:absolute; left:calc(50% - 7px); top:calc(50% - 7px); width:14px; height:14px;
    border-radius:50%; background:#31597f; }
  .balanca .leitura { font-family:"Courier New",monospace; font-weight:bold; margin-top:10px; }
  .prato { height:14px; margin:12px -6px 2px; background:#31597f; border-radius:0 0 60px 60px; }
  /* caixa de papelão com os pedidos */
  .caixa { flex:1 1 420px; background:#c69a5e; border:2px solid #8a6238; position:relative;
    padding:20px 20px 16px; box-shadow:5px 6px 0 rgba(40,24,8,.3); }
  .caixa::before { content:""; position:absolute; top:0; bottom:0; left:50%; width:44px;
    transform:translateX(-50%); background:rgba(230,214,170,.55);
    border-left:1px dashed rgba(107,74,38,.6); border-right:1px dashed rgba(107,74,38,.6); }
  .caixa h2, .etiquetas h2 { margin:0 0 8px; font-size:19px; position:relative; }
  .caixa p { position:relative; margin:0 0 10px; font-size:14px; }
  textarea { position:relative; width:100%; height:190px; font-family:"Courier New",monospace;
    font-size:12.5px; background:#fdf6e0; border:1px solid #8a6238; padding:10px; color:#3d2a18; }
  .acoes { position:relative; display:flex; gap:12px; margin-top:12px; flex-wrap:wrap; }
  button { font-family:inherit; font-size:15px; cursor:pointer; padding:9px 18px;
    background:#b3541e; color:#fdf6e0; border:2px solid #6b3310; box-shadow:2px 3px 0 rgba(40,24,8,.4); }
  button:active { transform:translate(2px,3px); box-shadow:none; }
  button.secundario { background:#2e6b4f; border-color:#17402e; }
  /* etiquetas coladas na mesa */
  .etiquetas { margin-top:28px; }
  .etiquetas h2 { color:#f3e7cf; text-shadow:1px 2px 0 rgba(40,24,8,.5); }
  .fila { display:flex; flex-wrap:wrap; gap:18px; }
  .etiqueta { width:300px; background:#fdf6e0; border:1px solid #b39b6d; padding:14px 16px 12px;
    position:relative; box-shadow:3px 4px 0 rgba(40,24,8,.3); font-family:"Courier New",monospace; }
  .etiqueta:nth-child(odd) { transform:rotate(-1.1deg); }
  .etiqueta:nth-child(even) { transform:rotate(.8deg); }
  .etiqueta .topo { display:flex; justify-content:space-between; border-bottom:2px dashed #b39b6d;
    padding-bottom:6px; margin-bottom:8px; font-weight:bold; }
  .etiqueta .codigo { letter-spacing:1px; }
  .etiqueta div { font-size:13px; line-height:1.55; }
  .carimbo { position:absolute; right:10px; bottom:12px; transform:rotate(-11deg);
    border:3px double #2e6b4f; color:#2e6b4f; padding:2px 9px; font-weight:bold;
    letter-spacing:2px; opacity:.85; border-radius:4px; }
  .barras { height:34px; margin-top:10px;
    background:repeating-linear-gradient(90deg,#3d2a18 0 2px,transparent 2px 5px,#3d2a18 5px 8px,transparent 8px 11px); }
  .resumo { margin-top:22px; background:#f3e7cf; border:2px solid #6b4a26; padding:14px 20px;
    transform:rotate(.3deg); box-shadow:3px 4px 0 rgba(40,24,8,.3); font-family:"Courier New",monospace;
    font-size:14px; white-space:pre-wrap; }
  .rejeitado { color:#8c2b1d; }
  footer { margin-top:26px; color:#f3e7cf; font-style:italic; font-size:14px; }
</style>
</head>
<body>
<div class="tampo">
  <div class="placa">
    <h1>ARA 632 · Ponte de Entregas</h1>
    <p>balcão de expedição — pedidos viram remessas sem digitação</p>
  </div>

  <div class="mesa">
    <div class="balanca" aria-label="balança de expedição">
      <div class="mostrador" id="mostrador"><div class="ponteiro" id="ponteiro"></div><div class="eixo"></div></div>
      <div class="prato"></div>
      <div class="leitura" id="leitura">peso faturado: — kg</div>
    </div>

    <section class="caixa">
      <h2>Caixa de pedidos (JSON)</h2>
      <p>Cole os pedidos ou use a demonstração. Peso cubado, região pelo CEP,
      tarifa, etiqueta e fila são calculados aqui mesmo — nada sai da máquina.</p>
      <textarea id="entrada" spellcheck="false"></textarea>
      <div class="acoes">
        <button id="pesar">Pesar e etiquetar</button>
        <button id="demo" class="secundario">Pedidos de demonstração</button>
      </div>
    </section>
  </div>

  <section class="etiquetas">
    <h2>Fila de postagem</h2>
    <div class="fila" id="fila"></div>
    <div class="resumo" id="resumo">A balança aguarda a primeira caixa…</div>
  </section>

  <footer>Local e privado: servidor só em 127.0.0.1:6320. Envio externo só com
  URL/credencial declaradas por você — e credencial sempre mascarada (••••1234).</footer>
</div>

<script>
const $ = id => document.getElementById(id);
// riscos do mostrador da balança
for (let i = 0; i <= 10; i++) {
  const r = document.createElement('div'); r.className = 'risco';
  r.style.transform = 'rotate(' + (-70 + i * 14) + 'deg) translateY(-64px)';
  $('mostrador').appendChild(r);
}
function mostrar(res) {
  const fila = $('fila'); fila.innerHTML = '';
  let pesoTotal = 0;
  (res.fila_postagem || []).forEach(r => {
    pesoTotal += r.peso_faturado_kg;
    const el = document.createElement('article'); el.className = 'etiqueta';
    el.innerHTML = '<div class="topo"><span>' + r.transportadora + '</span>' +
      '<span class="codigo">' + r.etiqueta + '</span></div>' +
      '<div>Para: <b>' + r.destinatario + '</b></div>' +
      '<div>CEP ' + r.cep + ' · ' + r.regiao + '</div>' +
      '<div>peso faturado ' + r.peso_faturado_kg.toFixed(3) + ' kg' +
      ' (real ' + r.peso_real_kg + ', cubado ' + r.peso_cubado_kg.toFixed(3) + ')</div>' +
      '<div>R$ ' + r.custo.toFixed(2) + ' · prazo ' + r.prazo_dias + ' dia(s) · previsão ' + r.data_prevista + '</div>' +
      '<div>postagem nº ' + r.posicao_fila + '</div>' +
      '<div class="barras"></div><div class="carimbo">POSTAR</div>';
    fila.appendChild(el);
  });
  $('ponteiro').style.transform = 'rotate(' + Math.min(70, -70 + pesoTotal * 4) + 'deg)';
  $('leitura').textContent = 'peso faturado: ' + pesoTotal.toFixed(3) + ' kg';
  let texto = 'Resumo por transportadora\n';
  (res.resumo_por_transportadora || []).forEach(r => {
    texto += ' - ' + r.transportadora + ': ' + r.remessas + ' remessa(s), ' +
      r.peso_faturado_kg.toFixed(3) + ' kg, R$ ' + r.custo_total.toFixed(2) + '\n';
  });
  texto += 'Total: ' + res.total_remessas + ' remessa(s) · R$ ' + res.custo_total.toFixed(2);
  (res.rejeitados || []).forEach(r => { texto += '\nRejeitado ' + r.pedido_id + ': ' + r.motivo; });
  $('resumo').textContent = texto;
}
async function demo() {
  const res = await (await fetch('/api/demo')).json();
  $('entrada').value = JSON.stringify({data_referencia:'2026-12-15', origem_cep:'01310-100',
    pedidos:[{id:'P-1', destinatario:'Ana Fictícia', cep:'20040-020', peso_kg:1.2,
      altura_cm:10, largura_cm:20, comprimento_cm:30, valor_declarado:150}]}, null, 2);
  mostrar(res);
}
$('demo').onclick = demo;
$('pesar').onclick = async () => {
  const resp = await fetch('/api/remessas', {method:'POST',
    headers:{'Content-Type':'application/json'}, body:$('entrada').value});
  const res = await resp.json();
  if (!resp.ok) { $('resumo').textContent = 'Erro: ' + (res.erro || resp.status); return; }
  mostrar(res);
};
demo();
</script>
</body>
</html>
`
