package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1112 — Daily Movement Diary</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 12% -10%,#4c1d95,transparent),radial-gradient(820px 520px at 112% 112%,#7c2d12,transparent),#150a22;color:#fff7ed}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#ede9fe;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#fb923c,#a78bfa);color:#1e1033}
h1{font-size:clamp(30px,5vw,52px);margin:18px 0 4px}.sub{color:#d8c8f5;max-width:760px;line-height:1.55}
.card{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.38);margin-top:18px}
.bars{display:flex;align-items:flex-end;gap:clamp(6px,1.6vw,18px);height:300px;padding-top:34px;border-bottom:2px solid rgba(167,139,250,.55)}
.col{flex:1 1 0;display:flex;flex-direction:column;align-items:center;justify-content:flex-end;height:100%;min-width:0}
.bar{width:100%;max-width:64px;border-radius:12px 12px 4px 4px;background:linear-gradient(180deg,#fdba74,#f97316);position:relative;transition:height .6s;min-height:4px}
.cap{position:absolute;left:0;right:0;top:-22px;height:14px;border-radius:8px;background:#a78bfa;box-shadow:0 0 14px #a78bfa}
.val{font-weight:800;font-size:clamp(13px,2vw,18px);margin-bottom:6px}
.dates{display:flex;gap:clamp(6px,1.6vw,18px);margin-top:10px}
.dates span{flex:1 1 0;text-align:center;color:#c4b5fd;font-size:clamp(10px,1.6vw,14px);min-width:0}
.legend{display:flex;flex-wrap:wrap;gap:18px;color:#d8c8f5;font-size:14px;margin-top:14px}
.sw{display:inline-block;width:16px;height:12px;border-radius:4px;margin-right:7px;vertical-align:-1px}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(160px,1fr));gap:14px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.12);border-radius:20px;padding:16px}
.kpi b{font-size:32px;display:block}.kpi span{color:#d8c8f5;font-size:13px;text-transform:uppercase;letter-spacing:.08em}
.row{display:flex;flex-wrap:wrap;gap:10px;justify-content:space-between;padding:12px 16px;border-radius:16px;background:rgba(255,255,255,.06);margin-top:10px;border-left:6px solid #fb923c}
.row.note{border-color:#a78bfa}
textarea{width:100%;min-height:150px;border-radius:16px;border:1px solid rgba(255,255,255,.2);background:#12071f;color:#fff7ed;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 24px;font-weight:800;background:linear-gradient(90deg,#fb923c,#a78bfa);color:#1e1033;cursor:pointer;margin-top:12px}
.note{color:#cdbcf0;font-size:14px;line-height:1.6;margin-top:18px}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1112</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<section class="card"><h2 data-i18n="chart"></h2>
<div class="bars" id="bars"></div><div class="dates" id="dates"></div>
<div class="legend"><span><i class="sw" style="background:#fb923c"></i><span data-i18n="legminutes"></span></span><span><i class="sw" style="background:#a78bfa"></i><span data-i18n="legnote"></span></span></div></section>
<section class="card"><h2 data-i18n="indicators"></h2><div class="kpis">
<div class="kpi"><span data-i18n="total"></span><b id="k-total">–</b></div>
<div class="kpi"><span data-i18n="average"></span><b id="k-avg">–</b></div>
<div class="kpi"><span data-i18n="trend"></span><b id="k-trend">–</b></div>
<div class="kpi"><span data-i18n="symptomdays"></span><b id="k-sym">–</b></div>
<div class="kpi"><span data-i18n="avgenergy"></span><b id="k-energy">–</b></div>
<div class="kpi"><span data-i18n="streak"></span><b id="k-streak">–</b></div></div></section>
<section class="card"><h2 data-i18n="log"></h2><div id="rows"></div></section>
<section class="card"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="summarize"></button>
<p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={
en:{title:"Daily Movement Diary",subtitle:"A private diary of daily movement: minutes, perceived energy and your own symptom notes, summarized without interpreting them — local and offline.",chart:"Minutes per day",legminutes:"movement minutes",legnote:"day with a symptom note (your record)",indicators:"Summary",total:"Total minutes",average:"Average min/day",trend:"Trend (2nd half vs 1st)",symptomdays:"Days with symptom notes",avgenergy:"Avg perceived energy",streak:"Longest active streak (days)",log:"Daily log",try:"Summarize your diary",tryhint:"Paste JSON like the example (entries with date, minutes, energy, symptoms) and summarize locally.",summarize:"Summarize",limits:"Honest limits: this is only a record and summary of what you wrote down. It does not diagnose, prescribe or replace a health professional, and it never interprets your symptom notes. If symptoms persist, worsen or worry you, seek a health professional.",up:"up",down:"down",steady:"steady",energy:"energy",minutes:"min",ok:"Summary updated.",err:"Invalid JSON or entries."},
pt:{title:"Diário de Movimento Diário",subtitle:"Diário privado de movimento diário: minutos, energia percebida e suas próprias anotações de sintomas, resumidos sem interpretá-los — local e offline.",chart:"Minutos por dia",legminutes:"minutos de movimento",legnote:"dia com sintoma anotado (seu registro)",indicators:"Resumo",total:"Minutos totais",average:"Média min/dia",trend:"Tendência (2ª metade vs 1ª)",symptomdays:"Dias com sintomas anotados",avgenergy:"Energia percebida média",streak:"Maior sequência ativa (dias)",log:"Registro diário",try:"Resuma seu diário",tryhint:"Cole JSON como o exemplo (entries com date, minutes, energy, symptoms) e resuma localmente.",summarize:"Resumir",limits:"Limites honestos: isto é apenas registro e resumo do que você anotou. Não diagnostica, não prescreve e não substitui um profissional de saúde, e nunca interpreta suas anotações de sintomas. Se os sintomas persistirem, piorarem ou preocuparem, procure um profissional de saúde.",up:"subindo",down:"descendo",steady:"estável",energy:"energia",minutes:"min",ok:"Resumo atualizado.",err:"JSON ou registros inválidos."},
es:{title:"Diario de Movimiento Diario",subtitle:"Diario privado de movimiento diario: minutos, energía percibida y tus propias notas de síntomas, resumidos sin interpretarlos — local y sin conexión.",chart:"Minutos por día",legminutes:"minutos de movimiento",legnote:"día con síntoma anotado (tu registro)",indicators:"Resumen",total:"Minutos totales",average:"Promedio min/día",trend:"Tendencia (2ª mitad vs 1ª)",symptomdays:"Días con síntomas anotados",avgenergy:"Energía percibida media",streak:"Racha activa más larga (días)",log:"Registro diario",try:"Resume tu diario",tryhint:"Pega JSON como el ejemplo (entries con date, minutes, energy, symptoms) y resume localmente.",summarize:"Resumir",limits:"Límites honestos: esto es solo registro y resumen de lo que anotaste. No diagnostica, no prescribe y no sustituye a un profesional de salud, y nunca interpreta tus notas de síntomas. Si los síntomas persisten, empeoran o te preocupan, consulta a un profesional de salud.",up:"subiendo",down:"bajando",steady:"estable",energy:"energía",minutes:"min",ok:"Resumen actualizado.",err:"JSON o registros no válidos."}};
let lang=localStorage.getItem("ara1112-lang")||"en"; if(!I18N[lang])lang="en";
let data=null;
function esc(s){return s.replace(/[&<>"']/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c]));}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function render(){const d=data,t=I18N[lang];
 const max=Math.max(1,...d.entries.map(e=>e.minutes));
 document.getElementById("bars").innerHTML=d.entries.map(e=>'<div class="col"><div class="val">'+e.minutes+'</div><div class="bar" style="height:'+Math.max(2,e.minutes/max*78)+'%">'+(e.has_symptoms?'<div class="cap"></div>':"")+'</div></div>').join("");
 document.getElementById("dates").innerHTML=d.entries.map(e=>"<span>"+e.date.slice(5)+"</span>").join("");
 document.getElementById("k-total").textContent=d.total_minutes;
 document.getElementById("k-avg").textContent=d.avg_minutes.toFixed(1);
 document.getElementById("k-trend").textContent=t[d.trend]+" "+(d.trend_delta_pct>=0?"+":"")+d.trend_delta_pct.toFixed(1)+"%";
 document.getElementById("k-sym").textContent=d.symptom_days;
 document.getElementById("k-energy").textContent=d.avg_energy.toFixed(1)+"/10";
 document.getElementById("k-streak").textContent=d.longest_streak;
 document.getElementById("rows").innerHTML=d.entries.map(e=>'<div class="row'+(e.has_symptoms?" note":"")+'"><strong>'+e.date+'</strong><span>'+e.minutes+" "+t.minutes+" · "+t.energy+" "+e.energy+'/10</span>'+(e.has_symptoms?"<span>"+esc(e.symptoms)+"</span>":"")+"</div>").join("");}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1112-lang",lang);apply();});
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/summarize",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0; data=await r.json(); render(); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
document.getElementById("input").value=JSON.stringify({entries:[{date:"2026-12-16",minutes:60,energy:8,symptoms:""},{date:"2026-12-17",minutes:50,energy:8,symptoms:""}]},null,2);
apply();
</script></body></html>`
