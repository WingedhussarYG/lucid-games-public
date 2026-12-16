'use strict';
(() => {
const names={ko:'한국어',en:'English',ja:'日本語',zh:'简体中文',es:'Español',fr:'Français',de:'Deutsch'};
const $=s=>document.querySelector(s), escape=s=>String(s??'').replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
const norm=s=>s.toLowerCase().normalize('NFKD').replace(/[\u0300-\u036f\s··]/g,'');
let saved='';
try{saved=localStorage.getItem('lgp.lang')}catch{}
let lang=[new URL(location.href).searchParams.get('lang'),saved,...(navigator.languages||[]).map(s=>s.split('-')[0]),'ko'].find(k=>Object.hasOwn(names,k));
const L=k=>ATLAS.labels[k]?.[lang]||k;
const W=i=>escape(data.words[lang][i]);
const img=p=>'data:image/png;base64,'+p;
const layers={start:'#f7f3dc',minerals:'#f4bc43',food:'#ee8c7b',relic:'#d5a8ff',sites:'#b3cedb',towns:'#72cdd9'};
const hidden=new Set();
const flags=m=>m.flags.includes('legacy')?'archive':m.pool?'random':'menu';
const groupOf=m=>m.camp!=null?'mission':m.kinds?'areas':m.gal?'space':flags(m);
const compass='<svg viewBox="0 0 36 36" fill="none" stroke="currentColor"><circle cx="18" cy="18" r="14"/><path d="M18 0v36M0 18h36M29 7l-8 14-14 8 8-14Z" fill="currentColor"/><path d="m18 18 11-11-8 14Z" fill="#163c39"/></svg>';
let showAfterNavigation=false;
let game,data,items,all,byKey,item,mode,filter='',q='',list=[],planet=0,seat=0;
function url(g,k='',l=lang){
 const route=ATLAS.slugs[g]+'/'+(k?k+'/':'');
 return LOCAL?'#'+route:'/wiki/maps/'+route+'?lang='+l;
}
function route(){
 const path=LOCAL?location.hash.slice(1):location.pathname.replace(/^\/wiki\/maps\/?/,'');
 const [slug,k]=path.split('/');
 const g=Object.keys(ATLAS.slugs).find(x=>ATLAS.slugs[x]===slug)||'realms';
 if(game!==g){
  game=g;data=ATLAS[g];items=data.maps;
  all=items.concat(data.missions,data.shapes,g==='cw'?[{key:'galaxy',gal:true}]:[]);
  byKey=new Map(all.map(x=>[x.key,x]));
  mode=null;q=filter='';planet=0;
 }
 const pick=byKey.get(k)||byKey.get(g==='cw'?'p_kolari':'arabia');
 if(!mode||!rows().some(x=>target(x)===pick.key)){mode=groupOf(pick);q=filter=''}
 if(item!==pick)seat=0;
 item=pick;
}
const title=m=>m.gal?L('space'):W(m.name);
const category=m=>m.gal?L('space'):m.camp!=null?W(m.camp):m.kinds?m.kinds.map(v=>W(data.kinds[v])).join(' · '):W(m.cat);
function target(x){return mode==='environs'?x.map:x.key}
function rows(){
 switch(mode){
 case 'areas':return data.shapes;
 case 'space':return all.filter(m=>m.gal);
 case 'environs':return data.worlds;
 case 'mission':return data.missions;
 case 'tactical':return items.filter(m=>m.flags.includes('tactical'));
 default:return items.filter(m=>flags(m)===mode);
 }
}
function nav(m,text=title(m),cls=''){
 return '<a data-nav class="'+cls+'" href="'+url(game,m.key)+'">'+text+'</a>';
}
function thumb(m){
 return '<span class="thumb">'+(m.pic?'<img loading="lazy" alt="" src="'+img(m.pic)+'">':m.gal?'✧':'?')+'</span>';
}
function modes(){
 return ['menu','tactical','random',...(game==='cw'?['areas','space','environs']:['mission','archive'])];
}
function head(){
 const keep=mode;
 const pills=modes().map(k=>{mode=k;const n=rows().length;return '<button data-mode="'+k+'" aria-pressed="'+(keep===k)+'">'+L(k)+(k==='space'?'':'<small>'+n+'</small>')+'</button>'}).join('');
 mode=keep;
 const tabs=['realms','cw'].map(g=>'<a data-nav href="'+url(g)+'" aria-current="'+(g===game)+'">'+L(g)+'<small>'+ATLAS[g].version+'</small></a>').join('');
 const links=LOCAL?'':'<a href="/?lang='+lang+'">'+L('home')+'</a>';
 const logo=LOCAL?'<span>'+L('wiki')+'</span>':'<a href="/wiki/?lang='+lang+'">'+L('wiki')+'</a>';
 const o=Object.keys(names).map(k=>'<option value="'+k+'" '+(lang===k?'selected':'')+'>'+names[k]+'</option>').join('');
 const cat=[...new Set(rows().flatMap(x=>x.kinds?x.kinds.map(i=>W(data.kinds[i])):[category(x)]))];
 const select=cat.length>1?'<select class="category" aria-label="'+L('type')+'"><option value="">'+L('all')+'</option>'+cat.map((x,i)=>'<option value="'+(i+1)+'" '+(filter===x?'selected':'')+'>'+x+'</option>').join('')+'</select>':'';
 document.documentElement.lang=lang==='zh'?'zh-Hans':lang;
 $('#atlas').innerHTML='<header><div class="frame"><div class="row between top"><div class="brand">'+compass+'LUCID GAMES<b>'+logo+'</b></div><div class="row">'+links+'<select id="language" aria-label="Language">'+o+'</select></div></div><div class="row between mast"><h1>'+L('h')+'</h1><nav class="tabs" aria-label="'+L('games')+'">'+tabs+'</nav></div></div></header>'+
 '<main class="frame"><div class="sheet"><aside class="sidebar"><div class="sidehead"><div class="row pills">'+pills+'</div><div class="row searchbox"><input type="search" class="search" placeholder="'+L('query')+'" aria-label="'+L('query')+'" value="'+escape(q)+'"><button class="subnav mobile" id="showlist" aria-expanded="false">'+L('back')+'</button></div>'+select+'<div class="meta row between"><span id="count" role="status"></span><button class="reset">'+L('reset')+'</button></div></div><nav class="results" aria-label="'+L(mode)+'"></nav></aside><div><article id="detail" class="card"></article><footer class="atlasfoot">LUCID GAMES　/　'+L(game)+'　·　'+data.version+'</footer></div></div></main><dialog class="mapdialog"></dialog>';
 $('#language').onchange=e=>{
  lang=e.target.value;try{localStorage.setItem('lgp.lang',lang)}catch{}
  if(!LOCAL)history.replaceState(null,'',url(game,item.key));
  filter='';render();
 };
 const input=$('.search');
 input.oninput=()=>{q=input.value;drawer(true);results()};
 input.onfocus=()=>drawer(true);
 input.onkeydown=e=>{if(e.key==='Enter'&&list.length){go(url(game,target(list[0])))}};
 $('#showlist').onclick=()=>drawer(!$('.sidebar').classList.contains('open'));
 if($('.category'))$('.category').onchange=e=>{filter=cat[Number(e.target.value)-1]||'';results()};
 $('.reset').onclick=()=>{filter=q='';input.value='';if($('.category'))$('.category').value='';results()};
}
function drawer(isOpen){
 $('.sidebar').classList.toggle('open',isOpen);
 $('#showlist').setAttribute('aria-expanded',String(isOpen));
 $('#showlist').textContent=L(isOpen?'close':'back');
}
function results(){
 const term=norm(q);
 const base=rows();
 const matches=x=>!term||norm([x.key,title(x),category(x),ATLAS.labels['site_'+x.key]?.[lang]||'',...(data.models?.[x.key]||[]).map(v=>L(v.label)),x.desc!=null?W(x.desc):'',x.civ!=null?W(x.civ):'',x.map?title(byKey.get(x.map)):'',x.name!=null?data.words.ko[x.name]:'',x.name!=null?data.words.en[x.name]:'',...(x.flags||[]).map(L),...(x.names||[]).map(W),x.key==='p_kolari'?L('seoul'):''].join(' ')).includes(term);
 list=base.filter(x=>(!filter||(x.kinds?x.kinds.map(i=>W(data.kinds[i])).includes(filter):category(x)===filter))&&matches(x));
 $('#count').textContent=L(mode)+'　'+list.length+' / '+base.length;
 $('.results').innerHTML=list.map(x=>{
  const m=byKey.get(target(x));
  return '<a data-nav class="result" aria-current="'+(m.key===item.key)+'" href="'+url(game,m.key)+'">'+thumb(m)+'<span><strong>'+title(x)+'</strong><small>'+(mode==='environs'?title(m):category(x))+'</small></span></a>';
 }).join('')||'<p class="empty">'+L('empty')+'</p>';
 const active=$('.result[aria-current=true]'),box=$('.results');
 if(active)box.scrollTop=Math.max(0,active.offsetTop-box.offsetTop-box.clientHeight/3);else box.scrollTop=0;
}
function modelAt(m,k,n){
 // Only the summit and the two large coastal sites get their distinct models.
 // Smaller crags, camps and the bridge also use those same marker kinds.
 if(k===42&&n!==20)return;
 const rows=data.models?.[m.key];
 if(k===14)return rows?.find(v=>v.label===({22:'model_14_16',24:'model_14_17'})[n]);
 return rows?.find(v=>v.kind===k);
}
function plot(){
 const m=item,mission=m.camp!=null,land=!!m.kinds,w=m.size|| (land?256:144),h=land?160:w;
 let s='<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 '+w+' '+h+'" role="img" aria-label="'+title(m)+'"><image width="'+w+'" height="'+h+'" href="'+img(m.pic)+'"/>';
 if(!land){
  s+='<g stroke="#fff" stroke-opacity=".15" stroke-width=".22">';
  for(let i=1;i<6;i++){const j=i*w/6;s+='<path d="M0 '+j+'H'+w+'M'+j+' 0V'+h+'"/>'}
  s+='</g>';
 }
 if(mission&&!hidden.has('towns'))for(const [x,y,t]of m.base)s+='<rect x="'+(x-2)+'" y="'+(y-2)+'" width="4" height="4" fill="'+(['','#65f1ff','#ff876b','#f5eebc'][t]||'#fff')+'" stroke="#142d35" stroke-width=".6"/>';
 if(m.pts){
  if(!hidden.has('sites'))for(const [i,j,n,k]of m.sites){
   const model=modelAt(m,k,n);
   if(model){
    const side=k===42?Math.round(w*.325):k===11||k===41?n*1.38:n*1.06;
    const x=i+(n-side)/2,y=Math.max(0,j+n-side);
    s+='<image href="'+model.src+'" x="'+x+'" y="'+y+'" width="'+side+'" height="'+side+'" preserveAspectRatio="xMidYMax meet"><title>'+L(model.label)+'</title></image>';
    continue;
   }
   // The diagram uses the footprint as a scale, and the map's own site type as the symbol.
   const mount=k===4||k===42||k===43;
   const stone=k===2||k===6||k===41||k===15;
   const block=k===16||k===18||k===-1;
   const f='<g transform="translate('+i+' '+j+') scale('+n/20+')" stroke-linejoin="round">';
   let icon;
   if(mount){
    icon='<path d="M.6 13 2 7 4 8 7 2 11 3 15 1 19 10 18 16 10 19 3 17Z" fill="#43524a" opacity=".65"/><path d="M1 15 6 5 9 10 13 2 19 15 13 14 9 18 6 14Z" fill="#b0ad92" stroke="#354c43" stroke-width=".5"/><path d="M13 2 19 15 13 14 9 18ZM6 5 9 10 6 14 3 13Z" fill="#5c6c62"/><path d="m9 10 4-8 3 6-3-2-1 3-1-1Z" fill="#ece6cf"/>';
   }else if(k===15){
    icon='<rect width="20" height="20" fill="#a1ab75" stroke="#534b3e" stroke-width=".55"/><path d="M9 19V4h2v15M3 13h14" stroke="#eae0bb" fill="#eae0bb"/><path d="M2 11V2H18V11M3 14h14v4H3Z" stroke="#594e3c" fill="none" stroke-width=".65"/><rect x="2" y="5" width="5" height="5" rx="1.4" fill="#4c8d9b"/><path d="M7 4h6M7 8h6M6 11h8M7 18h6M13.5 5H17M14 9H17M3 3h3" stroke="#25404a" stroke-width="1.85"/><path d="M7 4h6M7 8h6M6 11h8M7 18h6M13.5 5H17M14 9H17M3 3h3" stroke="#ceaa78" stroke-width=".4"/>';
   }else if(stone){
    icon='<path d="M2 10 4 3 11 1 17 5 19 13 14 19 5 17Z" fill="#b59764" stroke="#554027" stroke-width=".65"/><path d="M5 6H15V15H5ZM8 8H12V12H8Z" fill="#fae6ae" stroke="#765234"/><path d="m5 6 5-3 5 3M5 15l5-3 5 3" fill="#895c3d"/>';
   }else if(k===92){
    icon='<circle cx="10" cy="10" r="8" fill="#efd295" stroke="#5d4727" stroke-width="2"/>';
   }else{
    const shade=block?['#a7b6b9','#889fa4','#c3c8bb','#d5c4b1'][(i+j)%4]:'#b9c4c6';
    icon='<path d="M2 3h16v15H2z" fill="#31454a" opacity=".67"/><path d="M1 1h15v14H1z" fill="'+shade+'" stroke="#334c51" stroke-width=".9"/><path d="M3 4h11M3 7h8" stroke="#f3f1de" stroke-width="1.2"/>';
    if(n>=6)icon+='<path d="M3 11h7M12 8v5" stroke="#405566" stroke-width="1.3"/>';
   }
   s+=f+icon+'</g>';
  }
  m.pts.forEach((p,i)=>{
   const a=atob(p),k=i<2?'minerals':i===7?'relic':'food';
   if(hidden.has(k))return;
   s+='<g stroke="#193039" stroke-width=".28" fill="'+(i===1?'#e7e4d7':layers[k])+'"><title>'+W(m.names[i+1])+'</title>';
   for(let j=0;j<a.length;j+=2){
    const x=a.charCodeAt(j)+.5,y=a.charCodeAt(j+1)+.5;
    s+=i===7?'<path d="M'+x+' '+(y-1.45)+'l1.35 1.45-1.35 1.45-1.35-1.45Z"/>':'<circle cx="'+x+'" cy="'+y+'" r="'+(i<2?.65:.51)+'"/>';
   }
   s+='</g>';
  });
  if(!hidden.has('start'))for(let i=0;i<m.start.length;i+=2){
   const x=m.start[i],y=m.start[i+1];
   s+='<g transform="translate('+x+' '+y+')"><circle r="3.55" fill="'+(i===2*seat?'#963f20':'#113937')+'" stroke="#fff6de" stroke-width=".55"/><text fill="white" font-size="4.7" y="1.62" text-anchor="middle" font-weight="700">'+(i/2+1)+'</text></g>';
  }
 }
 return s+'</svg>';
}
function dot(c){return '<i class="swatch" style="--c:'+c+'"></i>'}
function figure(keys,cap){
 return '<div class="figure"><button class="chart" aria-label="'+L('zoom')+'"><span class="drawing">'+plot()+'</span><span class="expand" aria-hidden="true">⤢</span></button><p class="figcap">'+cap+'</p><div class="keys">'+keys.map(k=>'<button class="pill" data-layer="'+k+'" aria-pressed="'+!hidden.has(k)+'">'+dot(layers[k])+L(k)+'</button>').join('')+'</div></div>';
}
function section(label,body){return '<section class="section"><h3>'+label+'</h3>'+body+'</section>'}
function refs(arr){return '<div class="refs">'+arr.map(m=>nav(m)).join('')+'</div>'}
function node(k,v){return '<div class="node"><span>'+k+'</span><b>'+v+'</b></div>'}
function stats(arr){return '<div class="numbers">'+arr.map(([k,v])=>'<div class="stat"><small>'+L(k)+'</small><b>'+v+'</b></div>').join('')+'</div>'}
function atlasMap(m){
 const keys=['start','minerals','food','relic',...(m.sites.length?['sites']:[])];
 const vals=m.counts.map((n,i)=>node(W(m.names[i]),n.toLocaleString(lang))).join('');
 const distances=m.pts.map((pts,i)=>{
  const b=atob(pts);let min=Infinity;
  for(let j=0;j<b.length;j+=2)min=Math.min(min,Math.hypot(b.charCodeAt(j)+.5-m.start[2*seat],b.charCodeAt(j+1)+.5-m.start[2*seat+1]));
  return [min,i+1];
 }).filter(([v])=>Number.isFinite(v)).sort((a,b)=>a[0]-b[0]).slice(0,4);
 const near=distances.map(([v,i])=>node(W(m.names[i]),'≈ '+v.toFixed(1))).join('');
 let info=stats([['forest',m.forest+'%'],[m.medium,m.water+'%'],['ford',m.ford+'%']]);
 info+=section(L('nodes'),'<div class="nodes">'+vals+(m.sites.length?node(L('sites'),m.sites.length):'')+'</div>');
 if(near)info+=section(L('near').replace('1',seat+1),'<div class="keys">'+[0,1,2,3].map(i=>'<button class="pill" data-seat="'+i+'" aria-pressed="'+(seat===i)+'">'+L('start')+' '+(i+1)+'</button>').join('')+'</div><div class="nodes">'+near+'</div><p class="meta">'+L('distance')+'</p>');
 if(!m.flags.includes('legacy'))info+=section(L('sizes'),data.sizes.join('　·　'));
 const hint=m.key==='p_kolari'?'seoul':m.key==='p_fogarof'?'keep':null;
 let html='<div class="content">'+figure(keys,L('sample'))+'<div class="info">'+info+'</div></div><p class="note">'+L('note')+'</p>';
 if(hint)html+='<div class="callout"><b>'+L('guide')+'</b>'+W(m.desc)+'</div>';
 const models=data.models?.[m.key];
 if(models)html+=section(L('sites'),'<div class="model-list">'+models.map((v,i)=>
  '<button data-view="'+i+'" aria-label="'+L(v.label)+' · '+L('zoom')+'"><img alt="" src="'+v.src+'"><span>'+L(v.label)+'　⤢</span></button>').join('')+'</div>');
 const worlds=(data.worlds||[]).filter(x=>x.map===m.key);
 if(worlds.length)html+=section(L('environs'),worlds.map(x=>'<div class="node"><b>'+title(x)+'</b><span>'+category(x)+'</span></div>').join(''));
 const missions=data.missions.filter(x=>x.map===m.key);
 if(missions.length)html+=section(L('mission')+' · '+missions.length,'<div class="refs">'+missions.map(x=>nav(x,category(x)+' · '+title(x))).join('')+'</div>');
 const pools=items.filter(x=>x.pool?.includes(m.key));
 if(pools.length)html+=section(L('random'),refs(pools));
 return html;
}
function mission(m){
 const base=byKey.get(m.map);
 const stages=data.missions.filter(x=>x.camp===m.camp);
 return '<div class="content">'+figure(m.base.length?['towns']:[],L('story'))+'<div class="info">'+
 '<div class="refs">'+[L('ally'),L('enemy'),L('neutral')].map((t,i)=>'<span>'+dot(['#65f1ff','#ff876b','#f5eebc'][i])+t+' '+m.base.filter(b=>b[2]===i+1).length+'</span>').join('')+'</div>'+
 section(L('layout'),nav(base)+'　·　'+m.size+' × '+m.size+'<p class="note">'+W(m.civ)+'</p>')+
 section(category(m),'<div class="refs">'+stages.map((s,j)=>nav(s,(j+1)+'. '+title(s))).join('')+'</div>')+'</div></div>';
}
function shape(m){
 return figure([],L('landtip'))+stats([['lands',60],['coast',m.coast],['routes',m.routes]])+
 section(L('type'),category(m)+'<p class="note">'+L('pattern')+'　·　'+L('lands')+' '+data.regionSizes.join(' / ')+'</p>')+
 section(L('areas'),refs(data.shapes.filter(x=>x!==m&&m.kinds.some(k=>x.kinds.includes(k)))));
}
function galaxy(){
 const ps=data.galaxy,p=ps[planet],world=data.worlds.find(x=>x.key===p.key),ids=new Set(p.lanes);
 const button=(i,fixed)=>'<button data-planet="'+i+'" aria-pressed="'+(i===planet)+'" '+(fixed?'class="sun" style="left:'+(ps[i].x*100)+'%;top:'+(ps[i].y*100)+'%"':'')+' aria-label="'+(i+1)+' '+W(ps[i].name)+'">'+(i+1)+(fixed?'':' · '+W(ps[i].name))+'</button>';
 let links='',on='';
 ps.forEach((v,i)=>v.lanes.forEach(j=>{
  if(j<=i)return;
  const to=ps[j],active=planet===i||planet===j;
  const edge='<line x1="'+v.x*1000+'" x2="'+to.x*1000+'" y1="'+v.y*650+'" y2="'+to.y*650+'" stroke="'+(active?'#ffc17b':'#446771')+'" stroke-width="'+(active?3.6:1.7)+'"/>';
  if(active)on+=edge;else links+=edge;
 }));
 return '<div class="sky"><svg viewBox="0 0 1000 650" preserveAspectRatio="none">'+links+on+'</svg>'+ps.map((_,i)=>button(i,true)).join('')+'</div><div class="galaxy">'+
 '<h3><strong>'+(planet+1)+' · '+W(p.name)+'</strong>　'+L('sector')+' '+p.regions+'　·　'+L('lane')+' '+ids.size+'</h3><p class="note">'+title(world)+'　→　'+nav(byKey.get(world.map))+'</p><div class="refs">'+p.lanes.map(i=>button(i,false)).join('')+'</div></div>';
}
function detail(){
 const m=item,kind=groupOf(m),idx=list.findIndex(x=>target(x)===item.key);
 const note=ATLAS.labels['site_'+m.key]?.[lang];
 const sub=m.key==='p_kolari'?L('seoul'):m.key==='p_fogarof'?L('keep'):m.gal?L('spaceinfo'):m.kinds?L('pattern'):m.camp!=null?category(m):W(m.desc);
 const tags=(m.flags||[]).map(k=>'<span class="tag">'+L(k)+'</span>').join('');
 const crumb=[L(game),L(kind),...(m.gal||m.camp!=null?[]:[category(m)])].join('　/　');
 document.title=title(m)+' · '+L(game)+' · '+L('wiki');
 const body=m.pool?section(L('pool')+' · '+m.pool.length,'<div class="refcards">'+m.pool.map(k=>nav(byKey.get(k),thumb(byKey.get(k))+title(byKey.get(k)))).join('')+'</div>'):
 m.gal?galaxy():m.kinds?shape(m):m.camp!=null?mission(m):atlasMap(m);
 const move=(i,t)=>i>=0&&i<list.length?nav(byKey.get(target(list[i])),t):'';
 $('#detail').innerHTML='<div class="head"><div class="row between"><div class="kicker">'+crumb+'</div><div class="row">'+tags+'</div></div><h2>'+title(m)+'</h2><p>'+sub+'</p>'+(note?'<p class="site-note">'+escape(note)+'</p>':'')+'</div>'+
 (mode==='environs'?'<p class="note">'+L('envinfo')+'</p>':'')+body+
 '<div class="row between detailfoot"><div class="row">'+(idx>=0?move(idx-1,'← '+L('prev'))+move(idx+1,L('next')+' →'):'')+'</div>'+
 (LOCAL?'':'<button id="copy">'+L('link')+'</button>')+'</div>';
 if($('#copy'))$('#copy').onclick=async()=>{try{await navigator.clipboard.writeText(new URL(url(game,m.key),location.href).href);$('#copy').textContent=L('copied')}catch{window.prompt(L('link'),location.href)}};
 document.querySelectorAll('button[data-view]').forEach(btn=>btn.onclick=()=>{
  const v=data.models[m.key][Number(btn.dataset.view)],dlg=$('.mapdialog');
  dlg.innerHTML='<div class="row between"><strong>'+L(v.label)+'</strong><button>'+L('close')+' ×</button></div><img class="model-view" alt="'+L(v.label)+'" src="'+v.src+'">';
  dlg.querySelector('button').onclick=()=>dlg.close();
  dlg.onclick=e=>{if(e.target===dlg)dlg.close()};
  dlg.showModal();
 });
 if($('.chart'))$('.chart').onclick=()=>{
  const dlg=$('.mapdialog');
  dlg.innerHTML='<div class="row between"><strong>'+title(item)+'</strong><button>'+L('close')+' ×</button></div>'+plot();
  dlg.querySelector('button').onclick=()=>dlg.close();dlg.onclick=e=>{if(e.target===dlg)dlg.close()};dlg.showModal();
 };
}
function go(href){
 if(LOCAL){if(location.hash!==href){location.hash=href;return}}
 else history.pushState(null,'',href);
 render();
}
function render(){
 route();head();
 if(showAfterNavigation){drawer(true);showAfterNavigation=false}
 results();detail();
 window.scrollTo(0,0);
}
document.addEventListener('click',e=>{
 const a=e.target.closest('a[data-nav]');
 if(a&&!e.ctrlKey&&!e.shiftKey&&!e.metaKey&&!e.altKey&&e.button===0){
  e.preventDefault();go(a.getAttribute('href'));return;
 }
 const b=e.target.closest('button');if(!b)return;
 if(b.dataset.mode){
  mode=b.dataset.mode;q=filter='';
  const first=rows()[0];
  if(first){showAfterNavigation=matchMedia('(max-width:720px)').matches;go(url(game,target(first)))}
 }
 if(b.dataset.layer){
  const k=b.dataset.layer;if(hidden.has(k))hidden.delete(k);else hidden.add(k);
  b.setAttribute('aria-pressed',String(!hidden.has(k)));$('.drawing').innerHTML=plot();
 }
 if(b.dataset.seat!=null){seat=Number(b.dataset.seat);detail();$('[data-seat][aria-pressed=true]').focus({preventScroll:true})}
 if(b.dataset.planet!=null){planet=Number(b.dataset.planet);detail();$('.sun[aria-pressed=true]').focus({preventScroll:true})}
});
window.addEventListener(LOCAL?'hashchange':'popstate',render);
render();
})();
