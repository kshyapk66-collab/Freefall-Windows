package main

const uiHTML = `<!DOCTYPE html><html lang="hi"><head><meta charset="utf-8">
<title>Freefall</title><style>
body{font-family:Segoe UI,system-ui;background:#17191F;color:#F3F4F7;margin:0;padding:22px}
h1{margin:0 0 4px}.sub{color:#B4B9C4;margin-bottom:16px}
.card{background:#22252D;border:1px solid #3A3E48;border-radius:14px;padding:16px;margin-bottom:14px}
input,select,textarea{width:100%;box-sizing:border-box;background:#17191F;color:#F3F4F7;border:1px solid #3A3E48;border-radius:9px;padding:11px;margin:5px 0}
button{background:#C93C12;color:#fff;border:0;border-radius:9px;padding:12px 20px;font-weight:700;cursor:pointer}
button.ghost{background:#3A3E48;color:#F3F4F7}
.row{display:flex;gap:10px}.row>*{flex:1}
#log{white-space:pre-wrap;background:#101216;border-radius:9px;padding:12px;min-height:130px;font-size:13px}
.badge{font-size:11px;padding:2px 8px;border-radius:20px;background:#1d5c38}
.badge.paid{background:#6b4a00}.badge.free{background:#14532d}
a{color:#FF9A78}label{font-size:13px;color:#B4B9C4}
#talk{font-size:17px;padding:16px}
</style></head><body>
<h1><img src="/logo.png" alt="Freefall" style="height:44px;vertical-align:middle"></h1><div class="sub">Talk, it clicks. Voice + screen agent — Windows par easy chalane ke liye contribution. Upstream: walidboulanouar/freefall (MIT). Default sasta-accha model: <b>Claude Haiku 5.5</b> (OpenRouter).</div>
<div class="card">
<button id="talk" style="width:100%">🎙️ Dabaa ke bolo (Push-to-Talk)</button>
<textarea id="task" rows="2" placeholder="Ya yahan likho… jaise: scroll down / notepad kholo / Chrome me YouTube kholo aur BGMI search karo"></textarea>
<div class="row">
<div><label>Mode</label><select id="mode"><option value="drive">Drive (asal me karega)</option><option value="dry">Dry-run (sirf plan)</option><option value="guide">Guide (batayega, karega nahi)</option></select></div>
<div><label>Model provider</label><select id="provider"></select></div>
<div><label>Model naam (khali = default)</label><input id="model" placeholder="anthropic/claude-haiku-5.5"></div>
</div>
<div class="row"><button id="run">▶ Chalao</button><button class="ghost" id="stop">⏹ Roko (Esc)</button></div>
<p style="color:#B4B9C4;font-size:13px">Instant commands bina model/free: scroll down, upar scroll, click karo, next tab, zoom in, wapas, likho …, kholo notepad. Send/delete/pay/password par app pehle confirm mangega.</p>
<div id="log">Ready hai boss.</div></div>
<div class="card"><h3>⚙️ Settings — API Keys</h3>
<p style="color:#B4B9C4;font-size:13px">Key sirf tumhare PC ki local file me save hoti hai, kahin bheji nahi jati, app/repo me embedded nahi hai.</p>
<div id="settings"></div><button id="save">Keys Save Karo</button></div>
<script>
const log=m=>{document.getElementById('log').textContent=m};
let providers=[];
async function load(){
 providers=await (await fetch('/api/providers')).json();
 const sel=document.getElementById('provider'), box=document.getElementById('settings');
 sel.innerHTML='';box.innerHTML='';
 providers.forEach(p=>{
  const o=document.createElement('option');o.value=p.ID;
  o.textContent=p.Name+' ['+p.Badge+']'+(p.hasKey?' ✓':'');sel.appendChild(o);
  const d=document.createElement('div');
  d.innerHTML='<label>'+p.Name+' <span class="badge '+(p.Badge=='PAID'?'paid':'free')+'">'+p.Badge+'</span> '+(p.hasKey?'✓ key saved':'')+' — <a href="'+p.KeyURL+'" target="_blank">key kahan se milegi</a></label>'+
   (p.EnvKey?'<input type="password" id="k_'+p.EnvKey+'" placeholder="'+p.EnvKey+'">':'<input disabled value="Key nahi chahiye — local model apne PC par">');
  box.appendChild(d);
 });
}
load();
document.getElementById('save').onclick=async()=>{
 const body={};providers.forEach(p=>{if(p.EnvKey){const v=document.getElementById('k_'+p.EnvKey).value;if(v)body[p.EnvKey]=v}});
 await fetch('/api/settings',{method:'POST',body:JSON.stringify(body)});
 log('Keys save ho gayi, sirf is PC par.');load();
};
let confirmed=false;
async function run(){
 const task=document.getElementById('task').value.trim();if(!task)return log('Pehle bolo ya likho kya karna hai.');
 log('Soch raha hai…');
 const r=await (await fetch('/api/command',{method:'POST',body:JSON.stringify({Task:task,Mode:document.getElementById('mode').value,Provider:document.getElementById('provider').value,Model:document.getElementById('model').value,Confirmed:confirmed})})).json();
 confirmed=false;
 if(r.needsConfirm){log('⚠️ '+r.error+'\nPlan: '+JSON.stringify(r.actions)+'\nPakka karna hai to phir Chalao dabao.');confirmed=true;return}
 if(!r.ok)return log('❌ '+r.error);
 log('Source: '+r.source+'\n'+r.results.join('\n'));
}
document.getElementById('run').onclick=run;
document.getElementById('stop').onclick=()=>log('Rok diya. Kuch nahi chal raha.');
document.addEventListener('keydown',e=>{if(e.key=='Escape')log('Esc — rok diya.')});
const SR=window.SpeechRecognition||window.webkitSpeechRecognition;
document.getElementById('talk').onclick=()=>{
 if(!SR)return log('Is window me voice nahi mila — likh ke chalao, ya Edge me kholo.');
 const rec=new SR();rec.lang='hi-IN';rec.interimResults=true;
 rec.onresult=e=>{let t='';for(const r of e.results)t+=r[0].transcript;
  document.getElementById('task').value=t;
  if(e.results[e.results.length-1].isFinal)run();};
 rec.onerror=e=>log('Voice error: '+e.error+' — likh ke try karo.');
 log('Sun raha hai… bolo');rec.start();
};
</script></body></html>`
