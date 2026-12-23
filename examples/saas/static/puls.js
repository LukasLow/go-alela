'use strict';
const $ = id => document.getElementById(id);
const paths = {
  pulse:'M2 12h5l3-9 4 18 3-9h5',alert:'M12 3 2 21h20ZM12 9v5m0 3v.2',
  pause:'M8 5v14m8-14v14',code:'M8 6 2 12l6 6m8-12 6 6-6 6M14 4l-4 16',
  check:'M21 12a9 9 0 1 1-3-7M8 11l4 4 9-10',clock:'M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0M12 7v5l4 2',
  search:'M17 10a7 7 0 1 1-14 0 7 7 0 0 1 14 0m-2 5 6 6',
  web:'M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0M3 12h18M12 3q-8 9 0 18 8-9 0-18',
  mail:'M3 5h18v14H3ZM3 6l9 7 9-7',box:'M12 2 2 7v10l10 5 10-5V7ZM2 7l10 5 10-5M12 12v10',
  calendar:'M3 5h18v16H3ZM7 3v4m10-4v4M3 10h18'
};
function icon(el,name){
  const svg=document.createElementNS('http://www.w3.org/2000/svg','svg');
  for(const [k,v] of Object.entries({viewBox:'0 0 24 24',fill:'none',stroke:'currentColor','stroke-width':1.8,'stroke-linecap':'round','stroke-linejoin':'round','aria-hidden':'true'}))svg.setAttribute(k,v);
  const path=document.createElementNS(svg.namespaceURI,'path');path.setAttribute('d',paths[name]);svg.append(path);el.replaceChildren(svg);
}
document.querySelectorAll('[data-icon]').forEach(el=>icon(el,el.dataset.icon));
const statuses={up:'Erreichbar',down:'Gestört',paused:'Pausiert'};
const titles={atelier:'Atelier Studio',nord:'Nord Digital'};
let state,filter='all',selection,wire,serial=0,retry;
const percent=n=>n.toLocaleString('de-DE',{minimumFractionDigits:2,maximumFractionDigits:2})+' %';
const mean=(a,key)=>a.reduce((s,m)=>s+m[key],0)/a.length;
const error=e=>$('error').textContent=e.message;
function node(tag,text,cls){
 const el=document.createElement(tag);if(text!=null)el.textContent=text;if(cls)el.className=cls;return el;
}
function bars(target,m){
 target.replaceChildren(...m.history.map(s=>node('span',null,s)));
 target.setAttribute('aria-label',m.history.filter(s=>s==='up').length+' von '+m.history.length+' Messungen erreichbar');
}
function render(){
 if(!state)return;
 const all=state.monitors, active=all.filter(m=>m.status!=='paused'), good=all.filter(m=>m.status==='up');
 $('alerts').textContent=active.length-good.length;
 $('active').textContent=good.length+' / '+active.length;
 $('activeNote').textContent=active.length===good.length?'Keine Störungen':(active.length-good.length)+' mit Störung';
 $('uptime').textContent=active.length?percent(mean(active,'uptime')):'–';
 $('latency').textContent=good.length?Math.round(mean(good,'latency'))+' ms':'–';
 const q=$('query').value.toLowerCase();
 const shown=all.filter(m=>(filter==='all'||filter===m.status)&&(m.name+' '+m.url).toLowerCase().includes(q));
 const rows=$('rows'), existing=new Map([...rows.children].map(r=>[r.dataset.id,r]));
 let cursor=rows.firstChild;
 for(const m of shown){
  let row=existing.get(m.id);
  if(!row){
   row=node('button',null,'row');row.dataset.id=m.id;
   const service=node('span',null,'service'), badge=node('i'), text=node('span');
   icon(badge,({api:'code',portal:'calendar',cdn:'box',mail:'mail',status:'pulse'})[new URL(m.url).hostname.split('.')[0]]||'web');
   text.append(node('b',m.name),node('small',m.url.replace(/^https?:\/\//,'')));service.append(badge,text);
   row.append(service,node('span'),node('span',null,'history'),node('span'),node('span'),node('span','›'));
   row.onclick=()=>{selection=m.id;detail();$('detail').showModal()};
  }
  const [,pill,history,time,uptime]=row.children;
  pill.className='pill '+m.status;pill.textContent=statuses[m.status];bars(history,m);
  time.textContent=m.status==='up'?m.latency+' ms':'–'; uptime.textContent=percent(m.uptime);
  if(cursor!==row)rows.insertBefore(row,cursor);cursor=row.nextSibling;
 }
 while(cursor){const next=cursor.nextSibling;cursor.remove();cursor=next}
 $('amount').textContent=shown.length+' von '+all.length+' Monitoren';
 $('empty').hidden=shown.length>0;$('empty').textContent='Keine passenden Monitore.';
 if($('detail').open)detail();
}
function detail(){
 const m=state.monitors.find(m=>m.id===selection);
 if(!m){$('detail').close();return}
 $('service').textContent=m.name;$('address').textContent=m.url;bars($('bars'),m);
 $('summary').textContent=statuses[m.status]+' · '+percent(m.uptime)+' Verfügbarkeit';
 $('toggle').textContent=m.status==='paused'?'Fortsetzen':'Pausieren';
}
function accept(snapshot){
 if(state&&(snapshot.workspace!==state.workspace||snapshot.revision<state.revision))return;
 state=snapshot;$('workspace').value=state.workspace;$('crumb').textContent=titles[state.workspace];$('avatar').textContent=titles[state.workspace][0];
 $('updated').textContent='Stand '+new Date().toLocaleTimeString('de-DE');render();
}
async function request(path,method='GET',body){
 const res=await fetch('/api/v1/'+path,{method,headers:body?{'Content-Type':'application/json'}:{},body:body?JSON.stringify(body):undefined,cache:'no-store'});
 const data=res.status===204?null:await res.json().catch(()=>null);
 if(!res.ok){
   if(res.status===401)lock();
   throw new Error(data?.error||'Anfrage fehlgeschlagen ('+res.status+')');
 }
 return data;
}
function stop(){serial++;clearTimeout(retry);wire?.close();wire=null;$('transport').textContent='Offline'}
function lock(){
 stop();state=null;sessionStorage.setItem('puls-logout','1');$('rows').replaceChildren();$('error').textContent='';
 for(const d of document.querySelectorAll('dialog[open]'))d.close();
 $('login').showModal();
}
async function login(workspace){
 stop();state=null;
 await request('session','POST',{workspace});
 sessionStorage.removeItem('puls-logout');$('login').close();$('error').textContent='';$('query').value='';choose('all');
 accept(await request('monitors'));connect();
}
function connect(sse=$('protocol').value==='sse'){
 stop();const gen=serial;
 $('transport').textContent='Verbinden …';
 const channel=sse?new EventSource('/api/v1/events'):new WebSocket((location.protocol==='https:'?'wss://':'ws://')+location.host+'/api/v1/ws');
 wire=channel;
 function receive(e){
  if(gen!==serial)return;
  $('transport').textContent=sse?'Live · SSE':'Live · WebSocket';
  accept(JSON.parse(e.data));
 }
 channel.addEventListener(sse?'snapshot':'message',receive);
 const lost=()=>{
  if(gen!==serial)return;
  stop();const token=serial;
  retry=setTimeout(async()=>{
   if(token!==serial)return;
   try{
    const snapshot=await request('monitors');
    if(token!==serial)return;
    if(snapshot.workspace!==state.workspace)state=null;
    accept(snapshot);connect($('protocol').value!=='ws');
   }catch(e){if(token===serial)retry=setTimeout(lostRetry,3000)}
  },800);
  function lostRetry(){if(token===serial)connect()}
 };
 channel.addEventListener(sse?'error':'close',lost);
}
function choose(f){
 filter=f;
 document.querySelectorAll('[data-filter]').forEach(b=>b.classList.toggle('chosen',b.dataset.filter===f));
 document.querySelectorAll('[data-view]').forEach(b=>b.classList.toggle('selected',b.dataset.view===(f==='up'?'all':f)));
 document.querySelector('h1').textContent=({down:'Störungen',paused:'Pausiert'})[f]||'Monitore';render();
}
document.querySelectorAll('[data-filter],[data-view]').forEach(b=>b.onclick=()=>choose(b.dataset.filter||b.dataset.view));
document.querySelectorAll('.dismiss').forEach(b=>b.onclick=()=>b.closest('dialog').close());
document.querySelectorAll('[data-login]').forEach(b=>b.onclick=()=>login(b.dataset.login).catch(error));
$('query').oninput=render;
$('workspace').onchange=e=>login(e.target.value).catch(error);
$('api').onclick=$('connection').onclick=()=>$('developer').showModal();
$('protocol').onchange=()=>{connect();$('developer').close()};
$('create').onclick=()=>{$('form').reset();$('form').querySelector('output').textContent='';$('edit').showModal()};
$('form').onsubmit=async e=>{
 e.preventDefault();const button=e.target.querySelector('.primary');button.disabled=true;
 try{await request('monitors','POST',Object.fromEntries(new FormData(e.target)));$('edit').close();$('query').value='';choose('all');accept(await request('monitors'))}
 catch(err){e.target.querySelector('output').textContent=err.message}finally{button.disabled=false}
};
async function mutate(remove){
 const m=state.monitors.find(m=>m.id===selection);
 if(remove&&!confirm(m.name+' wirklich löschen?'))return;
 await request('monitors/'+encodeURIComponent(m.id),remove?'DELETE':'PATCH',remove?undefined:{status:m.status==='paused'?'up':'paused'});
 $('detail').close();accept(await request('monitors'));
}
$('toggle').onclick=()=>mutate(false).catch(error);
$('remove').onclick=()=>mutate(true).catch(error);
$('login').oncancel=e=>e.preventDefault();
$('logout').onclick=async()=>{try{await request('session','DELETE');sessionStorage.setItem('puls-logout','1');lock()}catch(e){error(e)}};
async function start(){
 const session=await request('session');
 if(session.workspace){accept(await request('monitors'));connect()}
 else if(sessionStorage.getItem('puls-logout'))lock();
 else await login('atelier');
}
start().catch(error);
