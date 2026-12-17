package main

const PaginaHTML = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 1008 — Forest Guardian</title>
<style>
:root{--bg:#0c0f0a;--panel:rgba(255,255,255,.055);--line:rgba(251,146,60,.22);--txt:#f5f0e8;--mut:#b8ab98;--acc:#fb923c;--acc2:#facc15}
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 500px at 85% -10%,rgba(251,146,60,.20),transparent),radial-gradient(700px 500px at -10% 110%,rgba(74,222,128,.12),transparent),var(--bg);color:var(--txt);padding:22px}
.wrap{max-width:1120px;margin:auto}header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
h1{margin:0;font-size:clamp(26px,4vw,40px)}h1 span{color:var(--acc)}.sub{color:var(--mut);margin:4px 0 0}
.langs{display:flex;gap:6px}.langs button{background:var(--panel);color:var(--mut);border:1px solid var(--line);border-radius:999px;padding:7px 16px;cursor:pointer;font-weight:700}
.langs button.on{background:var(--acc);color:#1a0e02;border-color:var(--acc)}
.card{background:var(--panel);border:1px solid var(--line);border-radius:20px;padding:18px;backdrop-filter:blur(10px);margin-top:18px}
.grid{display:grid;grid-template-columns:170px repeat(4,1fr) 110px;gap:8px;align-items:stretch}
.head{color:var(--mut);font-size:13px;font-weight:700;text-transform:uppercase;letter-spacing:.06em;padding:4px 8px}
.frag{display:contents;cursor:pointer}.cell{border-radius:14px;padding:12px;border:1px solid rgba(255,255,255,.08);background:rgba(0,0,0,.25)}
.name{font-weight:800}.area{color:var(--mut);font-size:13px}
.dot{display:inline-block;width:12px;height:12px;border-radius:50%;margin-right:8px;box-shadow:0 0 12px currentColor}
.big{font-size:30px;font-weight:900}.green{color:#4ade80}.amber{color:#facc15}.red{color:#f87171}
.sel .cell{outline:2px solid var(--acc)}
.cols{display:grid;grid-template-columns:repeat(auto-fit,minmax(280px,1fr));gap:18px}
label{display:block;color:var(--mut);font-size:14px;margin:12px 0 4px}input[type=range]{width:100%;accent-color:var(--acc)}
.val{font-weight:800;color:var(--acc2)}ul{margin:8px 0;padding-left:20px;line-height:1.55}
.note{color:var(--mut);font-size:13px;margin-top:16px;line-height:1.5}
@media(max-width:760px){.grid{grid-template-columns:1fr 1fr}.head{display:none}}
</style></head><body><div class="wrap">
<header><div><h1>ARA 1008 · <span data-i18n="title"></span></h1><p class="sub" data-i18n="subtitle"></p></div>
<nav class="langs"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>

<section class="card"><h2 data-i18n="matrix"></h2><div class="grid" id="matrix"></div>
<p class="note" data-i18n="clickHint"></p></section>

<div class="cols">
<section class="card"><h2><span data-i18n="simulate"></span>: <span id="selName"></span></h2>
<label><span data-i18n="moisture"></span> <span class="val" id="vMoist"></span></label><input type="range" id="moist" min="0" max="100" value="18">
<label><span data-i18n="dryDays"></span> <span class="val" id="vDays"></span></label><input type="range" id="days" min="0" max="90" value="46">
<label><span data-i18n="wind"></span> <span class="val" id="vWind"></span></label><input type="range" id="wind" min="0" max="60" value="22">
<p><span data-i18n="overall"></span>: <span class="big" id="simOverall"></span> <span id="simLevel"></span></p></section>

<section class="card"><h2 data-i18n="plan"></h2><ul id="planList"></ul></section>
</div>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N = {
"en":{"title":"Forest Guardian","subtitle":"Fire, drought, pest and deforestation risk per forest fragment — local and private.","matrix":"Risk matrix","clickHint":"Select a fragment to see its prevention plan and simulate field conditions.","simulate":"Simulate","moisture":"Soil moisture (%)","dryDays":"Days without rain","wind":"Wind (km/h)","overall":"Overall risk","plan":"Prevention plan","limits":"Honest limits: scores are simple field formulas from readings you supply. They do not replace official fire, environmental or civil-defense agencies, satellite monitoring, or a forester's judgement. In an emergency, call your local emergency services.","fire":"Fire","drought":"Drought","pests":"Pests","deforestation":"Deforestation","fragment":"Fragment","green":"green","amber":"amber","red":"red","ha":"ha","firebreaks":"Open/maintain firebreaks around the fragment","patrol24h":"Round-the-clock fire patrol while risk stays red","noBurning":"Suspend any controlled burning nearby","patrolDaily":"Daily patrol at the hottest hours","mulch":"Mulch seedlings and exposed soil to hold moisture","waterPoints":"Check water points for wildlife and firefighting","trapMonitoring":"Install/inspect pest traps weekly","removeInfested":"Remove heavily infested trees under technical guidance","edgePatrol":"Patrol edges and access roads for encroachment","fenceSignage":"Repair fences and boundary signage","routineMonitoring":"Routine monthly monitoring"},
"pt":{"title":"Guardião de Florestas","subtitle":"Risco de incêndio, seca, pragas e desmate por fragmento florestal — local e privado.","matrix":"Matriz de riscos","clickHint":"Selecione um fragmento para ver o plano de prevenção e simular condições de campo.","simulate":"Simular","moisture":"Umidade do solo (%)","dryDays":"Dias sem chuva","wind":"Vento (km/h)","overall":"Risco geral","plan":"Plano de prevenção","limits":"Limites honestos: os índices são fórmulas simples de campo a partir das leituras que você informa. Não substituem órgãos oficiais de incêndio, meio ambiente ou defesa civil, monitoramento por satélite, nem o julgamento de um engenheiro florestal. Em emergência, ligue para os serviços de emergência locais.","fire":"Incêndio","drought":"Seca","pests":"Pragas","deforestation":"Desmate","fragment":"Fragmento","green":"verde","amber":"amarelo","red":"vermelho","ha":"ha","firebreaks":"Abrir/manter aceiros ao redor do fragmento","patrol24h":"Patrulha de fogo 24h enquanto o risco estiver vermelho","noBurning":"Suspender qualquer queima controlada por perto","patrolDaily":"Patrulha diária nas horas mais quentes","mulch":"Cobrir mudas e solo exposto para reter umidade","waterPoints":"Verificar pontos de água para fauna e combate ao fogo","trapMonitoring":"Instalar/inspecionar armadilhas de pragas semanalmente","removeInfested":"Remover árvores muito infestadas com orientação técnica","edgePatrol":"Patrulhar bordas e estradas de acesso contra invasão","fenceSignage":"Reparar cercas e sinalização de limites","routineMonitoring":"Monitoramento mensal de rotina"},
"es":{"title":"Guardián de Bosques","subtitle":"Riesgo de incendio, sequía, plagas y deforestación por fragmento forestal — local y privado.","matrix":"Matriz de riesgos","clickHint":"Selecciona un fragmento para ver su plan de prevención y simular condiciones de campo.","simulate":"Simular","moisture":"Humedad del suelo (%)","dryDays":"Días sin lluvia","wind":"Viento (km/h)","overall":"Riesgo general","plan":"Plan de prevención","limits":"Límites honestos: los índices son fórmulas simples de campo a partir de las lecturas que aportas. No sustituyen a los organismos oficiales de incendios, medio ambiente o defensa civil, la monitorización por satélite ni el criterio de un ingeniero forestal. En una emergencia, llama a los servicios de emergencia locales.","fire":"Incendio","drought":"Sequía","pests":"Plagas","deforestation":"Deforestación","fragment":"Fragmento","green":"verde","amber":"ámbar","red":"rojo","ha":"ha","firebreaks":"Abrir/mantener cortafuegos alrededor del fragmento","patrol24h":"Patrulla contra incendios 24 h mientras el riesgo siga en rojo","noBurning":"Suspender cualquier quema controlada cercana","patrolDaily":"Patrulla diaria en las horas más calurosas","mulch":"Cubrir plántulas y suelo expuesto para retener humedad","waterPoints":"Revisar puntos de agua para fauna y extinción","trapMonitoring":"Instalar/inspeccionar trampas de plagas semanalmente","removeInfested":"Retirar árboles muy infestados con orientación técnica","edgePatrol":"Patrullar bordes y caminos de acceso contra invasiones","fenceSignage":"Reparar cercas y señalización de límites","routineMonitoring":"Monitoreo mensual de rutina"}
};
const FRAGMENTS = [
 {name:"Serra Alta",areaHa:420,soilMoisturePct:18,daysWithoutRain:46,tempC:34,windKmh:22,heatSpots:3,canopyPct:71,pestPct:12,deforestPressure:55},
 {name:"Vale do Rio Claro",areaHa:260,soilMoisturePct:44,daysWithoutRain:12,tempC:29,windKmh:10,heatSpots:0,canopyPct:88,pestPct:6,deforestPressure:20},
 {name:"Borda da Estrada",areaHa:95,soilMoisturePct:26,daysWithoutRain:30,tempC:32,windKmh:16,heatSpots:1,canopyPct:54,pestPct:28,deforestPressure:82},
 {name:"Reserva Neblina",areaHa:610,soilMoisturePct:63,daysWithoutRain:4,tempC:24,windKmh:6,heatSpots:0,canopyPct:94,pestPct:3,deforestPressure:8}];
let lang = localStorage.getItem("ara1008-lang") || "en";
let selected = 0;
const clamp = v => Math.max(0, Math.min(100, Math.round(v*10)/10));
const level = v => v>=70 ? "red" : v>=40 ? "amber" : "green";
function assess(f){
 const dry=100-f.soilMoisturePct;
 const fire=clamp(dry*.30+Math.min(f.daysWithoutRain,60)/60*30+Math.max(0,f.tempC-25)*1.2+f.windKmh*.5+f.heatSpots*6);
 const drought=clamp(dry*.50+Math.min(f.daysWithoutRain,90)/90*40+Math.max(0,f.tempC-28));
 const pests=clamp(f.pestPct*1.4+(100-f.canopyPct)*.2+Math.max(0,f.tempC-24)*.8);
 const deforestation=clamp(f.deforestPressure*.8+(100-f.canopyPct)*.3+f.heatSpots*3);
 const overall=clamp(.35*fire+.20*drought+.20*pests+.25*deforestation);
 const plan=[];
 if(fire>=70)plan.push("firebreaks","patrol24h","noBurning");else if(fire>=40)plan.push("firebreaks","patrolDaily");
 if(drought>=40)plan.push("mulch","waterPoints");
 if(pests>=40)plan.push("trapMonitoring","removeInfested");
 if(deforestation>=40)plan.push("edgePatrol","fenceSignage");
 if(!plan.length)plan.push("routineMonitoring");
 return {fire,drought,pests,deforestation,overall,plan};
}
function render(){
 const t=I18N[lang];
 document.documentElement.lang = lang==="pt" ? "pt-BR" : lang;
 document.querySelectorAll("[data-i18n]").forEach(el=>el.textContent=t[el.dataset.i18n]);
 document.querySelectorAll(".langs button").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 const keys=["fire","drought","pests","deforestation"];
 let html='<div class="head">'+t.fragment+'</div>'+keys.map(k=>'<div class="head">'+t[k]+'</div>').join("")+'<div class="head">'+t.overall+'</div>';
 FRAGMENTS.forEach((f,i)=>{
  const a=assess(f);
  html+='<div class="frag'+(i===selected?" sel":"")+'" data-i="'+i+'"><div class="cell"><div class="name">'+f.name+'</div><div class="area">'+f.areaHa+' '+t.ha+'</div></div>'
   +keys.map(k=>'<div class="cell"><span class="dot '+level(a[k])+'" style="background:currentColor"></span><span class="big">'+Math.round(a[k])+'</span></div>').join("")
   +'<div class="cell"><span class="big '+level(a.overall)+'">'+Math.round(a.overall)+'</span><div class="area">'+t[level(a.overall)]+'</div></div></div>';
 });
 document.getElementById("matrix").innerHTML=html;
 document.querySelectorAll(".frag").forEach(el=>el.onclick=()=>{selected=+el.dataset.i;syncSliders();render();});
 const f=FRAGMENTS[selected];
 document.getElementById("selName").textContent=f.name;
 const sim=Object.assign({},f,{soilMoisturePct:+moist.value,daysWithoutRain:+days.value,windKmh:+wind.value});
 const a=assess(sim);
 vMoist.textContent=moist.value+"%";vDays.textContent=days.value;vWind.textContent=wind.value+" km/h";
 simOverall.textContent=a.overall.toFixed(1);simOverall.className="big "+level(a.overall);
 simLevel.textContent=t[level(a.overall)];
 document.getElementById("planList").innerHTML=a.plan.map(c=>"<li>"+t[c]+"</li>").join("");
}
function syncSliders(){const f=FRAGMENTS[selected];moist.value=f.soilMoisturePct;days.value=f.daysWithoutRain;wind.value=f.windKmh;}
document.querySelectorAll(".langs button").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1008-lang",lang);render();});
[moist,days,wind].forEach(el=>el.oninput=render);
syncSliders();render();
</script></body></html>
`
