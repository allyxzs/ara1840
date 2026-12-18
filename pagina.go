package main

const paginaHTML = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1840 — Slow Travel Planner</title><style>
:root{--acc:#a3e635;--acc2:#2dd4bf}*{box-sizing:border-box}body{margin:0;font-family:system-ui,Segoe UI,Roboto,sans-serif;background:radial-gradient(900px 500px at 15% -10%,#a3e63533,transparent),radial-gradient(800px 480px at 95% 0%,#2dd4bf2e,transparent),#070b14;color:#e8eef7}
.wrap{max-width:1180px;margin:auto;padding:26px 18px 44px}header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{background:#ffffff14;border:1px solid #ffffff2a;border-radius:999px;padding:7px 14px;font-size:13px}.langs button{background:transparent;color:#cbd5e1;border:1px solid #ffffff33;border-radius:999px;padding:7px 14px;cursor:pointer;font-weight:700}.langs button.on{background:var(--acc);color:#081018;border-color:var(--acc)}
h1{font-size:clamp(30px,5vw,52px);margin:20px 0 8px;line-height:1.05}h1 em{color:var(--acc);font-style:normal}.sub{color:#aebacd;max-width:760px;font-size:17px}
.grid{display:grid;grid-template-columns:.9fr 1.1fr;gap:18px;margin-top:22px}@media(max-width:820px){.grid{grid-template-columns:1fr}}
.card{background:#ffffff0d;border:1px solid #ffffff1f;border-radius:24px;padding:20px;backdrop-filter:blur(10px);box-shadow:0 18px 44px #0008}
.card h2{margin:0 0 14px;font-size:17px;color:var(--acc)}textarea{width:100%;min-height:210px;background:#05090f;color:#dbeafe;border:1px solid #ffffff26;border-radius:16px;padding:13px;font-family:ui-monospace,monospace;font-size:13px}
.btns{display:flex;flex-wrap:wrap;gap:10px;margin-top:12px}button.act{border:0;border-radius:999px;padding:11px 20px;font-weight:800;cursor:pointer;background:linear-gradient(90deg,var(--acc),var(--acc2));color:#081018}button.ghost{background:#ffffff14;color:#e8eef7;border:1px solid #ffffff2a}
pre{white-space:pre-wrap;word-break:break-word;background:#05090f;border-radius:16px;padding:14px;font-size:13px;max-height:340px;overflow:auto}
.kpis{display:flex;flex-wrap:wrap;gap:10px}.kpi{flex:1 1 130px;background:#ffffff0d;border:1px solid #ffffff1c;border-radius:18px;padding:13px}.kpi b{display:block;font-size:23px;color:var(--acc)}.kpi span{font-size:12px;color:#9fb0c3}
.note{color:#fbbf24;font-size:13.5px}footer{color:#7d8da3;font-size:13px;margin-top:24px}
.train{display:grid;gap:12px}.window{position:relative;height:230px;border-radius:120px 120px 22px 22px;overflow:hidden;background:linear-gradient(#164e2e,#0a1f16 70%);border:6px solid #1c2b1e}.sun{position:absolute;right:16%;top:16%;width:56px;height:56px;border-radius:50%;background:var(--acc);box-shadow:0 0 44px var(--acc)}.hills{position:absolute;left:-10%;right:-10%;border-radius:50%}.h1{bottom:44px;height:130px;background:#14532d;animation:drift 9s linear infinite alternate}.h2{bottom:-30px;height:120px;background:#052e16;animation:drift 6s linear infinite alternate-reverse}@keyframes drift{from{transform:translateX(-18px)}to{transform:translateX(18px)}}.track{position:absolute;bottom:12px;left:0;right:0;height:6px;background:repeating-linear-gradient(90deg,var(--acc) 0 26px,transparent 26px 44px)}.seats{display:flex;gap:10px;justify-content:center}.seats span{width:64px;height:34px;border-radius:14px 14px 6px 6px;background:#16281a;border:1px solid var(--acc)}
</style></head><body><div class="wrap">
<header><span class="pill">ARA 1840 · <span data-i="local"></span>:18400</span>
<nav class="langs" aria-label="Language"><button data-lang="en">EN</button> <button data-lang="pt">PT</button> <button data-lang="es">ES</button></nav></header>
<h1><em>ARA 1840</em> · <span data-i="title"></span></h1><p class="sub" data-i="sub"></p>
<div class="grid"><section class="card"><h2 data-i="hero"></h2><div class="hero train"><div class="window"><div class="sun"></div><div class="hills h1"></div><div class="hills h2"></div><div class="track"></div></div><div class="seats"><span></span><span></span><span></span></div></div><p class="note" data-i="note"></p></section>
<section class="card"><h2 data-i="input"></h2><textarea id="inp">{
 "stays": [
  {
   "place": "Porto",
   "nights": 14,
   "nightly": 55,
   "mode": "train",
   "km": 310
  },
  {
   "place": "Coimbra",
   "nights": 10,
   "nightly": 42,
   "mode": "train",
   "km": 120
  },
  {
   "place": "Évora",
   "nights": 7,
   "nightly": 48,
   "mode": "bus",
   "km": 210
  },
  {
   "place": "Sintra",
   "nights": 5,
   "nightly": 65,
   "mode": "bike",
   "km": 45
  }
 ]
}</textarea>
<div class="btns"><button class="act" id="go" data-i="analyze"></button><button class="act ghost" id="demob" data-i="demo"></button></div>
<h2 style="margin-top:18px" data-i="summary"></h2><div class="kpis" id="kpis"></div>
<h2 style="margin-top:18px" data-i="result"></h2><pre id="out">—</pre></section></div>
<footer data-i="footer"></footer></div>
<script>
const I18N={"en": {"title": "Slow Travel Planner", "sub": "Longer stays, local routines and low-carbon legs — see what slowing down saves.", "hero": "Slow train window", "note": "Emission factors are rough planning estimates, not certified accounting. Check timetables with operators.", "demo": "Run demo", "analyze": "Analyze", "input": "Input (JSON)", "result": "Result", "local": "Local only · 127.0.0.1", "lang": "Language", "health": "Health", "summary": "Summary", "items": "Breakdown", "loading": "Loading…", "error": "Could not analyze: check the JSON.", "footer": "ARA local-first agent · no cloud, no telemetry, zero dependencies."}, "pt": {"title": "Planejador de Viagem Lenta", "sub": "Estadias mais longas, rotinas locais e trechos de baixo carbono — veja o que desacelerar economiza.", "hero": "Janela do trem lento", "note": "Fatores de emissão são estimativas grosseiras de planejamento, não contabilidade certificada. Confira horários com as operadoras.", "demo": "Rodar demo", "analyze": "Analisar", "input": "Entrada (JSON)", "result": "Resultado", "local": "Só local · 127.0.0.1", "lang": "Idioma", "health": "Saúde", "summary": "Resumo", "items": "Detalhes", "loading": "Carregando…", "error": "Não deu para analisar: confira o JSON.", "footer": "Agente ARA local-first · sem nuvem, sem telemetria, zero dependências."}, "es": {"title": "Planificador de Viaje Lento", "sub": "Estadías más largas, rutinas locales y tramos de bajo carbono — mira lo que ahorra ir despacio.", "hero": "Ventana del tren lento", "note": "Los factores de emisión son estimaciones aproximadas, no contabilidad certificada. Consulta horarios con los operadores.", "demo": "Ejecutar demo", "analyze": "Analizar", "input": "Entrada (JSON)", "result": "Resultado", "local": "Solo local · 127.0.0.1", "lang": "Idioma", "health": "Salud", "summary": "Resumen", "items": "Detalle", "loading": "Cargando…", "error": "No se pudo analizar: revisa el JSON.", "footer": "Agente ARA local-first · sin nube, sin telemetría, cero dependencias."}};
let lang=localStorage.getItem('ara1840-lang')||'en'; if(!I18N[lang])lang='en';
function apply(l){lang=l;localStorage.setItem('ara1840-lang',l);document.documentElement.lang=l==='pt'?'pt-BR':l;
document.querySelectorAll('[data-i]').forEach(e=>e.textContent=I18N[l][e.dataset.i]);
document.querySelectorAll('[data-lang]').forEach(b=>b.classList.toggle('on',b.dataset.lang===l));}
document.querySelectorAll('[data-lang]').forEach(b=>b.onclick=()=>apply(b.dataset.lang));
const out=document.getElementById('out'),kpis=document.getElementById('kpis');
function show(r){out.textContent=JSON.stringify(r,null,1);
kpis.innerHTML=Object.entries(r.summary||{}).map(([k,v])=>'<div class="kpi"><b>'+v+'</b><span>'+k+'</span></div>').join('');}
async function post(){out.textContent=I18N[lang].loading;try{const r=await fetch('/api/plan',{method:'POST',headers:{'Content-Type':'application/json'},body:document.getElementById('inp').value});
const j=await r.json(); if(!r.ok)throw new Error(j.error||r.status); show(j);}catch(e){out.textContent=I18N[lang].error+' '+e.message;}}
document.getElementById('go').onclick=post;
document.getElementById('demob').onclick=async()=>{const r=await fetch('/api/demo');show(await r.json());};
document.querySelectorAll('.pin').forEach(p=>p.onclick=()=>{const el=document.getElementById('pinLabel');if(el)el.textContent=p.dataset.pin;});
const fc=document.getElementById('fareCard'); if(fc)fc.onclick=()=>{document.getElementById('tapMsg').textContent='✓ OK';post();};
apply(lang); post();
</script></body></html>`
