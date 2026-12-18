package main

const paginaHTML = `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1468 — Backyard Astronomy Club</title><style>
*{box-sizing:border-box}body{margin:0;font-family:Inter,system-ui,sans-serif;background:#070b16;color:#eef4ff;min-height:100vh}
.wrap{max-width:1120px;margin:auto;padding:22px}header{display:flex;flex-wrap:wrap;gap:14px;justify-content:space-between;align-items:center}
.pill{border:1px solid #a3e63566;background:#ffffff12;border-radius:999px;padding:7px 13px;color:#a3e635;font-weight:700}
.lang button{background:#ffffff14;color:#fff;border:1px solid #ffffff2a;border-radius:999px;padding:8px 13px;cursor:pointer} .lang button.on{background:#a3e635;color:#071018;font-weight:800}
.hero{margin:24px 0;padding:30px;border-radius:30px;background:radial-gradient(circle at 82% 18%,#a3e63555,transparent 34%),linear-gradient(135deg,#101a33,#0a1022);border:1px solid #ffffff1f;box-shadow:0 24px 70px #0008;overflow:hidden;position:relative}
h1{font-size:clamp(2.2rem,6vw,4.6rem);line-height:.95;margin:.25em 0} .sub{color:#c7d4ee;max-width:680px;font-size:1.08rem}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,250px),1fr));gap:16px} .card{background:#ffffff0d;border:1px solid #ffffff1c;border-radius:24px;padding:20px;backdrop-filter:blur(12px)}
.big{font-size:2.6rem;font-weight:900;color:#a3e635} button.run{background:#a3e635;color:#071018;border:0;border-radius:999px;padding:13px 20px;font-weight:900;cursor:pointer}
pre{white-space:pre-wrap;word-break:break-word;background:#04070f;border-radius:18px;padding:16px;max-height:420px;overflow:auto} .muted{color:#aebdd8}
.chairs{position:absolute;right:36px;top:26px;width:230px;height:230px}.chairs i{position:absolute;width:44px;height:38px;border-radius:12px;background:#a3e635;box-shadow:0 10px 22px #0008}.chairs i:nth-child(1){left:93px;top:0}.chairs i:nth-child(2){right:8px;top:55px;background:#fff}.chairs i:nth-child(3){right:30px;bottom:18px}.chairs i:nth-child(4){left:30px;bottom:18px;background:#fff}.chairs i:nth-child(5){left:8px;top:55px}</style></head><body><div class="wrap">
<header><span class="pill">ARA 1468 · 127.0.0.1:14680</span><nav class="lang" aria-label="Language">
<button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<section class="hero"><div class="chairs" aria-hidden="true"><i></i><i></i><i></i><i></i><i></i></div><p class="pill" data-i="kicker"></p><h1 data-i="title"></h1><p class="sub" data-i="subtitle"></p>
<p><button class="run" id="run" data-i="run"></button></p><p class="muted" data-i="privacy"></p></section>
<section class="grid"><article class="card"><div class="big" id="score">—</div><h2 data-i="result"></h2><p class="muted" data-i="resultHint"></p></article>
<article class="card"><h2 data-i="how"></h2><p data-i="howText"></p></article>
<article class="card"><h2 data-i="limits"></h2><p data-i="limitsText"></p></article></section>
<section class="card" style="margin-top:16px"><h2 data-i="output"></h2><pre id="out">…</pre></section></div>
<script>
const I18N={
 en:{"kicker": "ARA 1468 · local-first", "title": "Backyard Astronomy Club", "subtitle": "Chairs in a circle, scopes assigned, targets queued.", "run": "Run deterministic demo", "privacy": "Runs only on this machine. No account, no cloud, no telemetry.", "result": "Headline result", "resultHint": "Computed locally from the fixed offline demo data.", "how": "How it works", "howText": "Members, scopes and targets in; chair circle, scope assignments and a timed queue out — computed locally.", "limits": "Honest limits", "limitsText": "A planning aid with fixed demo data — verify real-world details with qualified people and official sources before acting.", "output": "Demo output (JSON)"},
 pt:{"kicker": "ARA 1468 · local e privado", "title": "Backyard Astronomy Club", "subtitle": "Cadeiras em círculo, telescópios distribuídos, alvos na fila.", "run": "Executar demonstração determinística", "privacy": "Roda só nesta máquina. Sem conta, sem nuvem, sem telemetria.", "result": "Resultado principal", "resultHint": "Calculado localmente a partir dos dados fixos da demonstração offline.", "how": "Como funciona", "howText": "Membros, telescópios e alvos entram; círculo de cadeiras, distribuições e fila cronometrada saem — tudo local.", "limits": "Limites honestos", "limitsText": "Ajuda de planejamento com dados fixos de demonstração — confira detalhes do mundo real com pessoas qualificadas e fontes oficiais antes de agir.", "output": "Saída da demonstração (JSON)"},
 es:{"kicker": "ARA 1468 · local y privado", "title": "Backyard Astronomy Club", "subtitle": "Sillas en círculo, telescopios asignados, objetivos en fila.", "run": "Ejecutar demostración determinista", "privacy": "Funciona solo en esta máquina. Sin cuenta, sin nube, sin telemetría.", "result": "Resultado principal", "resultHint": "Calculado localmente a partir de los datos fijos de la demostración sin conexión.", "how": "Cómo funciona", "howText": "Miembros, telescopios y objetivos entran; círculo de sillas, asignaciones y cola cronometrada salen, todo local.", "limits": "Límites honestos", "limitsText": "Ayuda de planificación con datos fijos de demostración: verifica los detalles del mundo real con personas cualificadas y fuentes oficiales antes de actuar.", "output": "Salida de la demostración (JSON)"},
};
let lang=localStorage.getItem("ara1468-lang")||"en"; if(!I18N[lang])lang="en";
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;document.querySelectorAll("[data-i]").forEach(e=>e.textContent=I18N[lang][e.dataset.i]);
document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1468-lang",lang);apply();});
async function run(){const r=await fetch("/api/demo");const d=await r.json();document.getElementById("out").textContent=JSON.stringify(d,null,2);
document.getElementById("score").textContent=d.headline??d.score??"✓";}
document.getElementById("run").onclick=run;apply();run();
</script></body></html>`
