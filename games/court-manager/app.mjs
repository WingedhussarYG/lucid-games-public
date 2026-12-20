import {domesticView,domesticTitle} from './domestic-view.mjs'
import {seniorText,seniorLabel,seniorBoard} from './national-view.mjs'
import * as W from './world.mjs'
import * as M from './match.mjs'
import * as S from './store.mjs'
import {langs,tr} from './i18n.mjs'
import {paint,floor,advertising} from './court.mjs'
const $=id=>document.getElementById(id),root=$('app'),{me,cap,cash,payroll,college,next,estimate}=W,{seq,sum,pos,clamp}=M
let lang=(S.boot?.prefs?.['sports-suite-language-v1']||localStorage.getItem('cmLang')||navigator.language).slice(0,2)
if(!langs.includes(lang))lang='en'
const mods=S.boot?.mods?.mods?.filter(x=>x.content)||[]
const textMod=x=>String(x).replace(/[<>&]/g,'')
function extraMod(file){
 if(file.format!=='lucid-mod'||file.schema!==1||!Array.isArray(file.permissions)||!file.games?.['court-manager']||!/^[a-z0-9-]{3,48}$/.test(file.id)||!/^\d+\.\d+\.\d+$/.test(file.version))throw Error('MOD')
 let content=file.games['court-manager']
 if(Object.keys(content).some(k=>!['clubs','people','staff','leagues','text','minVersion','maxVersion'].includes(k)))throw Error('MOD')
 if(content.text&&!file.permissions.includes('text')||(content.clubs||content.people||content.staff||content.leagues)&&!file.permissions.includes('names'))throw Error('MOD')
 for(let v of Object.values(content.clubs||{}))if(v.crest)throw Error('MOD')
 mods.push({id:file.id,version:file.version,content,manual:true})
}
const modKey='court-mod-'+S.edition
try{if(S.boot?.courtMod){extraMod(S.boot.courtMod);mods.at(-1).manual=false}}catch{}
try{let previous=localStorage.getItem(modKey);if(previous)extraMod(JSON.parse(previous))}catch{}
function mapped(text){
 if(!mods.length||!s)return esc(text)
 for(let t of s.teams)if(text.includes(t.name))text=text.replaceAll(t.name,()=>over('clubs',t.id,'name',t.name))
 for(let p of [...s.roster,...s.reserve,...s.pool,...s.alumni,...W.staffPool])if(text.includes(p.name))text=text.replaceAll(p.name,()=>over(p.job!=null?'staff':'people',p.id,'name',p.name))
 return esc(text)
}
import * as Inbox from './inbox.mjs'
let mailTags={}
let newTitle='',newColor='#087464',query='',mailType='all',mailPage='all'
let s,tab='home',L='US',clubIndex=0,role='gm',nat='',slot=1,filter='all',position='all',focus=0,side=0,rotation=0,view=2,camera=0,speed=1,running=false,draw,af,backup,needSave=false,feed,toastTimer,lastEvent,scoutSort='rating'
const esc=x=>String(x??'').replace(/[&<>"']/g,c=>'&#'+c.charCodeAt(0)+';')
function over(section,id,field,base){let result=base
 for(let m of mods){let r=m.content[section]?.[id]
 if(S.edition==='private'&&field==='crest')continue
 let v=field==='name'?r?.names?.[lang]||r?.name:r?.[field]
 if(typeof v==='string'&&v.length<=220)result=v}
 return result}
const T=k=>{let v=tr(k,lang);for(let m of mods){let o=m.content.text?.[lang]?.[v];if(typeof o==='string')v=o}return esc(v)}
const name=t=>esc(over('clubs',t.id,'name',t.name)),pn=p=>esc(over(p.job!=null?'staff':'people',p.id,'name',p.name)),color=t=>{let c=over('clubs',t.id,'color',t.color);return /^#[0-9a-f]{6}$/i.test(c)?c:'#198b81'}
const locale=()=>lang==='en'?'en-US':lang
const country=k=>{try{return new Intl.DisplayNames([locale()],{type:'region'}).of(k)}catch{return k}}
const league=l=>!W.labels[l]?T('clubDomestic')+' · '+esc(country(l)):esc(over('leagues',l,'name',W.labels[l]))+' · '+(l==='U'?country('US'):l==='REG'?'REG':country(l==='TP'?'TW':l))
const money=v=>'$'+v.toLocaleString(locale(),{minimumFractionDigits:2,maximumFractionDigits:2})+'M',clock=t=>Math.floor(t/60)+':'+String(t%60).padStart(2,'0')
function badge(t){let src=over('clubs',t.id,'crest','');return /^\/__lucid_mods\/[\w-]+\/assets\/[\w./-]+\.(png|webp|jpg|jpeg)$/.test(src)&&!src.includes('..')?`<img class="badge" src="${esc(src)}">`:`<b class="badge" style="--club:${color(t)}">${esc(over('clubs',t.id,'name',t.name).slice(0,2).toUpperCase())}</b>`}
const btn=(a,l,cl='',disabled=false)=>`<button data-a="${a}" class="${cl}" ${disabled?'disabled':''}>${l}</button>`
const sel=(id,items,v)=>`<select aria-label="${id}" id="${id}">${items.map(x=>{let [k,l]=Array.isArray(x)?x:[x,T(x)];return `<option value="${esc(k)}" ${String(k)===String(v)?'selected':''}>${l}</option>`}).join('')}</select>`
const opts=(id,arr,n)=>sel(id,arr.map((a,i)=>[i,T(a)]),n)
const panel=(h,x,cl='')=>`<section class="${cl}"><h3>${h}</h3>${x||empty()}</section>`
const empty=()=>`<p class="dim">${T('empty')}</p>`
const table=(h,rows)=>`<div class="scroll"><table><thead><tr>${h.map(k=>'<th>'+T(k)+'</th>').join('')}</tr></thead><tbody>${rows.map(r=>'<tr>'+r.map(c=>'<td>'+c+'</td>').join('')+'</tr>').join('')}</tbody></table></div>`
const stat=(label,value)=>`<div class="stat"><small>${T(label)}</small><strong>${value}</strong></div>`
const grid=(a,b)=>`<div class="grid"><div>${a}</div><div>${b}</div></div>`
const line=(a,b)=>`<div class="row"><div>${a}</div><div>${b}</div></div>`
const meter=v=>`<meter value="${clamp(v,0,100)}" max="100"></meter> ${Math.round(v)}`
const languages=()=>sel('language',langs.map((x,i)=>[x,['한국어','English (US)','日本語','中文','Español','Deutsch','Français'][i]]),lang)
const brand=()=>`<div class="brand"><i>◉</i> COURT <em>MANAGER</em></div>`
const dateText=(day,year=s.year)=>new Date(Date.UTC(year,9,1+day*(s.l==='US'?2:college(s)?4:3))).toLocaleDateString(locale(),{timeZone:'UTC',month:'short',day:'numeric'})
const phase=()=>dateText(s.day)+' · '+T(s.phase)+' • '+s.year+'–'+String(s.year+1).slice(-2)+' / D'+(s.day+1)
const careerList=()=>seq(5,i=>{let item=S.slots.find(x=>x.slot===i+1);return line('<b>0'+(i+1)+'</b>　'+(item?esc(item.title)+' <small>'+esc(item.day)+'</small>':'—'),(item?btn('load:'+ (i+1),T('continue')):'')+(s?btn('save:'+(i+1),T('save'),i+1===S.active?'primary':''):''))}).join('')
function setup(){
 let club=W.club(L,clubIndex)
 root.innerHTML=`<div class="setup"><header>${brand()}<span>${S.edition.toUpperCase()}　${languages()}</span></header>
 <div class="poster"><div><small>LUCID GAMES　 /　 BASKETBALL</small><h1>COURT<br><em>MANAGER</em></h1><div>20 PRO LEAGUES　/　REGIONAL　/　US COLLEGE</div></div><div id="wood"></div></div>
 ${grid(panel(T('new'),line(T('selectLeague'),sel('L',Object.keys(W.leagues).map(l=>[l,league(l)]),L))+line(T('role'),sel('role',L==='U'?['coach','director']:['gm','front','coach','owner','national'],role))+(role!=='national'?line(badge(club)+' '+T('team'),sel('club',W.list(L).map((t,j)=>[j,name(t)]),clubIndex)):'')+line(T('national'),sel('nat',[...(role==='national'?[]:[['','—']]),...W.nations.map(k=>[k,country(k)])],nat))+line(S.boot?T(S.mode):sel('mode',['player','sandbox'],S.mode),T('slot')+' '+sel('slot',seq(5,i=>i+1),slot))+(role!=='national'&&L!=='U'?'<details><summary>'+T('found')+'</summary><input id="newTitle" type="text" maxlength="32" placeholder="'+T('clubName')+'" value="'+esc(newTitle)+'">'+line(T('colour'),'<input type="color" id="newColor" value="'+newColor+'">')+'</details>':'')+(role==='national'?'':leagueButtons(false))+btn('start',T('start')+'　→','primary wide')),panel(T('continue'),careerList()+fileInput()+timeline()))}</div>`
 $('wood').append(floor(color(club),'#da6134','Court Manager'))
}
function fileInput(){return `<div class="tools">${btn('import',T('import'))}<input id="file" type="file" hidden accept=".json">${s?btn('export',T('export'))+btn('exportSlot',T('launcherFile')):''}</div>`}
function competition(n){if(n?.comp?.local)return domesticTitle(n.comp,T);return !n?T('off'):n.q.kind==='dual'?league(s.secondary):n.nt?seniorLabel(n.comp,lang)+' '+n.comp.field.length:n.q.kind==='cup'?T(W.cups[n.comp.c]):n.q.kind==='playoffs'?(n.comp.playIn?'Play-in':n.comp.confRound?T('confRound'):college(s)?n.comp.c?T('secondDraw')+' '+(s.selection?.nitIds?.length||32):T('mainDraw')+' '+(s.selection?.mainIds?.length||68):T('playoffs')):league(s.l)}
function collegeDate(team){
 return !team?'collegeBye':team.conf===me(s).conf?'confGame':'nonconfGame'
}
function fixture(){
 let n=next(s)
 if(!n)return (s.profile.years[0]?.move?panel(T(s.profile.years[0].move),btn('tab:league',T('league')+' →')+' '+T(s.profile.years[0].move==='promoted'?'season':'lowerYear')):'')+careerMove()+(s.draft?btn('tab:market',T('draftRoom'),'primary wide'):'')+panel(T('off'),s.honours.map(x=>line(x[0]==='national'?seniorText(lang,x[1]):x[0]==='cup'?T(W.cups[x[1]]):T('playoffs'),mapped(x[2]))).join('')+btn('year',T('start')+' '+(s.year+1)+' →','primary wide'))
 let teams=n.pair
 return `<section class="fixture"><small>${T('next')}　/　${college(s)&&s.conferenceSeason&&n.q.kind==='league'?T(collegeDate(teams?.[1-n.k])):competition(n)}</small>
 <div class="versus">${teams?teams.map(t=>`<div>${badge(t)}<b>${name(t)}</b><small>${t.w??0} W　${t.l??0} L</small></div>`).join('<em>VS</em>'):'<b>'+competition(n)+'</b>'}</div>
 <div class="tools">${teams?btn('watch','▶　'+T(s.live?'continue':'watch'),'primary'):''}${btn('quick',T('quick'))}${btn('week',T('week'))}${btn('run',T('run'))}</div></section>`
}
function calendar(){
 const days=W.agenda(s)
 const tasks=s.mail.filter(o=>Inbox.mailInfo(s,o).pending).sort((a,b)=>a.due-b.due)
 const rows=days.map((q,i)=>'<div class="dayline '+(i?'':'now')+'"><time>'+dateText(q.day)+'</time><div><b>'+T(college(s)&&s.conferenceSeason&&q.kind==='regular'?collegeDate(q.team):q.kind)+'</b>　'+(q.team?(q.home?'vs ':'@ ')+name(q.team):'')+
 tasks.filter(m=>m.due===q.day).map(m=>btn('mail:'+m.uid,T(m.key),'link')).join('')+'</div></div>').join('')
 return grid(panel(T('forecast'),rows,'short'),panel(T('urgent'),tasks.map(m=>line(dateText(m.due),btn('mail:'+m.uid,T(m.key)+' · '+mapped(m.body),'link'))).join(''))+panel(T('history'),s.results.map(([d,t,x])=>line(dateText(d),mapped(t)+' · '+x)).join(''),'short'))
}
function mailUI(){return {btn,sel,T,pn,mapped,empty,W,dateText,money,locale}}
function mailFilters(){return {page:mailPage,type:mailType,query,tags:mailTags}}
function messages(limit=120,full=false){return Inbox.renderInbox(s,mailFilters(),mailUI(),limit,full)}
function inbox(){
 const ui=mailUI()
 return panel(T('inbox'),'<div class="tools">'+sel('cadence',Inbox.cadences,s.reportCadence||'dayReport')+
 sel('mailPage',['all','urgent','unread','pin','archive'],mailPage)+sel('mailType',['all',...new Set(s.mail.map(m=>m.key))],mailType)+
 '<input type="search" id="mailSearch" aria-label="'+T('search')+'" placeholder="'+T('search')+'" value="'+esc(query)+'">'+
 btn('clearMail',T('clearMail'))+btn('read',T('read'))+'</div>'+Inbox.inboxTools(s,mailTags,ui)+'<div id="letters">'+messages(1000,true)+'</div>')
}
function home(){
 let t=me(s),u=s.role==='national'
 return (s.role==='coach'&&!college(s)?'<p>'+T('boardAuto')+'</p>':!W.permitted(s,'bench')?'<p>'+T('benchAuto')+'</p>':'')+`<div class="stats">${stat('league',u?s.nat:'#'+(W.standings(s).indexOf(t)+1)+' / '+s.teams.length)}${stat('wins',u?s.results.filter(x=>x[3]).length:t.w+' – '+t.l)}${stat('board',s.board+'%')}${stat('fans',s.fans+'%')}${u?'':stat('cash',money(cash(s)))}</div>`+grid(fixture()+scheduleStrip()+panel(T('roster'),u?ntTable():rosterTable(s.roster.filter(p=>p.start&&!W.unavailable(p)),true)),panel(T('inbox')+btn('tab:inbox','↗'),messages(5))+panel(T('news'),press()+s.news.slice(0,4).map(([k,v])=>line(T(k),mapped(v))).join(''))+panel('SNS',s.posts.slice(0,5).map(([y,d,k,z])=>line('D'+d+' · '+T(z),T(k))).join('')))
}
function press(){
 const t=W.mediaTopic(s)
 const history=s.media.length?'<details><summary>'+T('mediaLog')+' · '+s.media.length+'</summary>'+s.media.slice(0,20).map(r=>
 line(r.year+' D'+r.day+' · '+T(r.topic)+'<br>'+mapped(r.text)+'<br>'+T(r.key)+' '+esc(r.detail),T(r.reaction)+'<br>'+T('fans')+' '+r.fans+'% · '+T('board')+' '+r.board+'%')).join('')+'</details>':''
 return sentimentPanel()+(t?'<p>'+mapped(t.text)+'</p><strong>'+T(t.key)+'</strong><p><input id="quote" maxlength="180" placeholder="'+T('statement')+'"></p>'+
 btn('press:1',T('praise'))+btn('press:2',T('demand'))+btn('press:3',T('pledge'),'',s.phase==='off'):'')+history
}
function rosterTable(players,mini=false){return table(['#','','name','OVR','MIN','PTS','REB','AST','fatigue',...(mini?[]:['age','salary','years','morale','injury'])],players.map(p=>[p.no,pos[p.pos],btn('player:'+p.id,pn(p),'link'),p.rating,p.minutes,...[p.stat.pts,p.stat.orb+p.stat.drb,p.stat.ast].map(v=>(v/(p.gp||1)).toFixed(1)),meter(p.fatigue),...(mini?[]:[p.age,money(p.salary),p.years,p.morale,p.hurt||'—'])]))}
function dossier(p){
 let u=college(s);if(!p)return ''
 return panel(pn(p)+'　'+pos[p.pos],(p.campus?line(T('college'),name(p.campus)+' · '+p.campus.gp+' GP / '+p.campus.pts+' PTS'):'')+`<div class="stats">${stat('OVR',p.rating)}${stat('cm',p.height+' / '+p.span)}${stat('age',p.age)}${stat('salary',money(p.salary))}${u?stat('academic',p.academic):stat('years',p.years)}</div><div class="ratings">${M.skills.map(k=>line(T(k),meter(p[k]))).join('')}</div>`+
 playerHistory(p)+room(p)+pathCard(p)+splitCard(p)+development(p)+seasonsTable(p)+numbersMenu(p)+meetings(p)+(college(s)?studentCard(p):line(T('contract'),T(W.rights(s,p))+' · '+money(sum(seq(p.years),i=>W.annual(p,i))))+terms(p))+line(T('role'),opts('job',['Flex','Playmaker','Shooter','Cutter','Rim protector'],p.role))+
 (u?(p.eligible>1?btn('declare:'+p.id,T(p.declared?'withdraw':'declare'),'',s.phase!=='off'):''):btn('renew:'+p.id,T('renew'),'primary',p.years>1)+btn('waive:'+p.id,T('waive')+' '+money(W.guaranteed(p)),'',s.roster.length<=10))+btn('dismiss',T('close')))
}
function tactics(m){
 if(!W.permitted(s,'bench'))return panel(T('coach'),T('benchAuto'))
 let nt=m?.nt||s.role==='national',a=m?m.plans[m.k]:nt?s.ntPlan:s.plan,r=m?m.players[m.k]:nt?W.ntPool(s).filter(p=>s.call.includes(p.id)):s.roster
 let controls=Object.entries({attack:['Pick & roll','Drive & kick','Motion','Post','Transition'],def:['Drop','Switch','Blitz','Zone'],pace:['−','＝','＋'],crash:['−','＝','＋'],style:['Auto','Offence','Defence','Small','Big']}).map(([k,v])=>line(T(k),opts('plan-'+k,v,a[k]))).join('')+line(T('focus'),sel('plan-focus',[[0,'—'],...r.map(p=>[p.id,pn(p)])],a.focus))
 for(const key of ['handler','screenBy'])controls+=line(T(key),sel('plan-'+key,[[0,T('auto')],...r.map(p=>[p.id,pn(p)])],a[key]||0))
 if(m)return controls
 return scouting()+(nt?'':staggerCard(r))+grid(panel(T('tactics'),controls+`<div id="diagram"></div>`),panel(T('style')+'　'+sum(r,p=>p.minutes)+' / '+(s.l==='US'&&!nt?240:200),nt?ntTable():table(['name','MIN','START','CLUTCH'],r.map(p=>[pos[p.pos]+' '+pn(p),`<input id="min-${p.id}" type="number" min="0" max="${s.l==='US'?48:40}" value="${p.minutes}">`,...['start','close'].map(k=>btn((k==='start'?'startFive':k)+':'+p.id,p[k]?'●':'○',p[k]?'on':''))]))))
}
let search={},marketView='market',routeKey='',routeTeam=-1,method='filmStudy',lead=-1
const patterns=['leadGuard','spotWing','wingStop','rollBig','stretchBig','protectRim','secondCreator','switchDefender']
function candidateRoles(p){
 // Archetypes use position and visible preferences, not hidden ability.
 return [p.pos<2,p.pos>=1&&p.pos<=3&&p.range>=40,p.pos>=1&&p.pos<=3&&p.range<55,
 p.pos>=3&&p.range<50,p.pos>=3&&p.range>=38,p.pos>=3&&p.height>=203,
 p.pos>=1&&p.pos<=2&&p.usage>=16,p.pos>=1&&p.pos<=3&&p.height>=190&&p.height<=211].flatMap((x,i)=>x?[patterns[i]]:[])
}
function candidates(){
 const areas=[...new Set(s.pool.map(p=>p.nation))].sort()
 const choices=(key,values)=>sel(key,[['all',T(key)+' · '+T('all')],...values],search[key]||'all')
 const tools=btn('saveCriteria',T('saveCriteria'))+btn('loadCriteria',T('loadCriteria'),'',!s.scoutingBrief)+choices('region',areas.map(k=>[k,esc(country(k))]))+
 choices('roleFit',patterns)+choices('age',[18,20,22,25,30].map(n=>[n,'≤ '+n]))+
 choices('costMax',[.1,.5,1,3,5,10].map(n=>[n,'≤ '+money(n)]))
 const match=(k,test)=>!search[k]||search[k]==='all'||test(search[k])
 const list=s.pool.filter(p=>!p.draftOwner&&(filter==='all'||filter===p.source||filter==='targets'&&s.targets.includes(p.id))&&
 (position==='all'||position===pos[p.pos])&&match('region',x=>p.nation===x)&&match('roleFit',x=>candidateRoles(p).includes(x))&&
 match('age',x=>p.age<=+x)&&match('costMax',x=>p.salary<=+x))
 list.sort((p,q)=>scoutSort==='rating'?sum(estimate(s,q).slice(0,2))-sum(estimate(s,p).slice(0,2)):p[scoutSort]-q[scoutSort])
 return {list,tools}
}
function pathName(key,i){return name(W.pathwayTeam(key,i))}
function developmentTable(){
 if(!s.pathways)return panel(T('pathways'),T('pathLater'))
 const keys=W.circuits(s),key=keys.includes(routeKey)?routeKey:keys[0]
 const rows=W.pathwayTable(s,key),group=s.pool.filter(p=>!p.draftOwner&&p.path?.key===key)
 const ids=new Set(group.map(p=>p.path.team))
 const selected=routeTeam<0?'all':routeTeam
 return panel(T('pathways')+' · '+T('scoutOnly'),line(sel('routeKey',keys,key),sel('routeTeam',[['all',T('all')],...rows.map(r=>[r.i,(ids.has(r.i)?'● ':'')+pathName(key,r.i)])],selected))+
 line(T('current'),s.year+' · '+s.pathways.played[key]+' / '+(key==='campus'?30:14))+
 table(['name','team','age','GP','PTS','scout'],group.filter(p=>routeTeam<0||p.path.team===routeTeam).map(p=>[btn('target:'+p.id,pn(p),'link'),pathName(key,p.path.team),p.age,p.games,p.ppg,btn('star:'+p.id,s.targets.includes(p.id)?'★':'☆')])))+
 panel(T('league'),table(['#','team','W','L','PF','PA'],rows.map((r,i)=>[i+1,btn('route:'+r.i,pathName(key,r.i),routeTeam===r.i?'on':'link'),r.w,r.l,r.pf,r.pa])),'short')
}
function evaluator(r){
 const a=W.staffPool.find(v=>v.id===r.agent)
 return (a?pn(a):T('desk'))+' · Lv.'+(r.by||r.grade||1)
}
function archiveTable(rows){
 const active=new Set(s.pool.map(p=>p.id))
 return rows.length?table(['season','name','source','reviewer','scout','GP','PTS','OVR','%'],rows.map(r=>[
 r.year+' · D'+r.day,active.has(r.id)?btn('target:'+r.id,pn(r),'link'):pn(r),T(r.source),evaluator(r),
 T(r.method),r.gp,r.ppg,r.lo+'–'+r.hi,r.confidence])):empty()
}
function reportArchive(){
 return panel(T('workload'),s.scouts.map(r=>{
  const p=s.pool.find(p=>p.id===r.id)
  return p?line(btn('target:'+p.id,pn(p),'link'),T(r.method||'filmStudy')+' · '+evaluator(r)+' · D'+r.due):''
 }).join(''))+panel(T('activity'),archiveTable(s.reportLog),'short')
}
function pathCard(p){
 const path=p.path,history=p.pathHistory||[]
 const earlier=history.length?table(['season','source','team','GP','PTS','REB','AST'],history.map(r=>[r.year,T(r.key),pathName(r.key,r.team),r.gp,r.pts,r.reb,r.ast])):''
 if(!path)return earlier
 const games=W.pathwayLog(s,p)
 return line(T(path.key),btn('clubPath:'+p.id,pathName(path.key,path.team),'link'))+earlier+
 (games.length?'<details class="game-log"><summary>'+T('history')+' · '+games.length+' GP</summary>'+
 table(['#','team','PF','PA','MIN','PTS','REB','AST'],games.reverse().map(g=>[g.d,pathName(path.key,g.opp),g.pf,g.pa,g.min,g.pts,g.reb,g.ast]))+'</details>':'')
}
function reportCard(p){
 const staff=[0,3].flatMap(k=>{const a=W.employee(s,k);return a?[[k,pn(a)+' · '+esc(country(a.region))]]:[]})
 if(!staff.some(([k])=>k===lead))lead=-1
 const {days,fee}=W.scoutTerms(s,p,method,lead)
 const r=s.reports[p.id],busy=s.scouts.find(x=>x.id===p.id)
 const history=s.reportLog.filter(x=>x.id===p.id)
 const level=W.reportLevel(s,p)
 return line(esc(country(p.nation))+' · '+p.age,candidateRoles(p).map(T).join(' / '))+
 pathCard(p)+
 (r?line(T('report')+' · '+r.year+' D'+r.day,estimate(s,p)[2]+'%'+(level<r.level?' · '+T('aged'):'')):'')+
 (busy?line(T('workload'),evaluator(busy)+' · D'+busy.due):s.phase==='off'||level>=3?'':line(sel('method',['filmStudy','fieldStudy','interview'],method),sel('reviewer',[[-1,T('desk')],...staff],lead))+
 (method==='fieldStudy'?'<p>'+T('fieldHint')+'</p>':'')+
 btn('scout:'+p.id,T('scout')+' · $'+fee.toFixed(3)+'M · '+days+'D','primary',lead!==-1&&s.scouts.some(x=>x.agent===W.employee(s,lead)?.id)))+
 (history.length?'<details class="game-log"><summary>'+T('activity')+' · '+history.length+'</summary>'+archiveTable(history)+'</details>':'')
}

function market(){
 const tabs='<div class="tools">'+['market','pathways','activity'].map(k=>btn('section:'+k,T(k),k===marketView?'on':'')).join('')+'</div>'
 if(marketView==='pathways')return tabs+developmentTable()
 if(marketView==='activity')return tabs+reportArchive()
 const {list,tools}=candidates()
 let p=s.pool.find(p=>p.id===focus&&!p.draftOwner)
 return tabs+rulesPanel()+draftPanel()+(college(s)?admissions():'')+comparison(list)+panel(T('market')+'　'+s.roster.length+'/15　'+money(payroll(s))+' / '+money(cap(s))+'　'+T('draft')+' ×'+s.picks+(s.phase==='off'&&s.draftSlot?'　#'+s.draftSlot:'')+(s.l==='US'?'　MLE '+(s.mle?'–':'✓'):''),
 `<div class="tools">${sel('filter',['all','targets',...new Set(s.pool.map(p=>p.source))],filter)}${sel('pos',['all',...pos],position)}${sel('sort',[['rating','OVR'],'age','salary'],scoutSort)}${tools}<span>${list.length} / ${s.pool.length}</span>${college(s)?'':btn('tab:trade',T('trade'))}</div>`+
 (p?panel(pn(p)+'　'+T(p.source),playerHistory(p)+recruitCard(p)+(p.source==='draft'?line(T('draftSession'),p.workout?p.workout.score+' · #'+p.workout.range+' · '+T('scoutRisk')+' '+(p.workout.physical||'—')+' / 100':btn('assess:'+p.id,T('draftSession')+' $0.025M')):'')+(p.foreignClub?line(T('abroad'),name(p.foreignClub)+' · '+league(p.foreignClub.league)):'')+(p.campus?line(T('college'),name(p.campus)+' · '+p.campus.gp+' GP / '+p.campus.pts+' PTS'):'')+`<div class="stats">${stat('OVR',estimate(s,p).slice(0,2).join('–'))}${stat('GP',p.games)}${stat('PTS',p.ppg)}${stat('academic',p.academic)}${stat('♥',p.interest)}</div>`+reportCard(p)+(p.source==='campus'||p.age<18?T('scoutOnly'):line(money(p.salary),sel('mult',[[1,'100%'],[1.15,'115%'],[1.3,'130%']],1)+(college(s)?'':(s.l==='US'&&p.source==='freeAgent'?sel('termType',['standard','twoWay','shortTerm'],'standard'):'')+sel('years',[1,2,3,4],2)+' <label><input type="checkbox" id="option"> +1</label>')+btn('sign:'+p.id,T('contract'),'primary',college(s)&&!p.committed||p.source==='draft'&&s.draft?.order[s.draft.cursor]?.owner!==s.teamId)))):'')+
 table(['','name','source','age','OVR','%','PTS','salary','scout',''],list.map(p=>[pos[p.pos],btn('target:'+p.id,pn(p),'link'),T(p.source),p.age,estimate(s,p).slice(0,2).join('–'),estimate(s,p)[2],p.ppg,money(p.salary),s.scouts.find(x=>x.id===p.id)?.due?('D'+s.scouts.find(x=>x.id===p.id).due):btn('scout:'+p.id,'＋','',s.phase==='off'||W.reportLevel(s,p)>=3),btn('star:'+p.id,s.targets.includes(p.id)?'★':'☆')])) )
}
let thirdId=""
function trade(){
 let teams=s.teams.filter(t=>t.id!==s.teamId),t=teams[rotation]||teams[0],other=W.squad(t,s.l,s.year).players
 const third=teams.find(x=>x.id===thirdId&&x!==t)
 const extra=(n)=>line('＋ '+n,sel('extraGive'+n,[[0,'—'],...s.roster.map(p=>[p.id,pn(p)])],0)+sel('extraTake'+n,[[0,'—'],...other.map(p=>[p.id,pn(p)])],0))
 return desk()+panel(T('trade'),line(name(me(s))+' → '+name(t),sel('give',s.roster.map(p=>[p.id,pn(p)+' · '+p.rating]),0))+
 line(T('team'),sel('peer',teams.map((x,j)=>[j,name(x)]),rotation))+
 line(name(t)+' → '+name(third||me(s)),sel('take',other.map(p=>[p.id,pn(p)+' · '+p.rating]),0))+extra(2)+extra(3)+
 line(T('thirdTeam'),sel('thirdTeam',[['','—'],...teams.filter(x=>x!==t).map(x=>[x.id,name(x)])],third?.id||''))+
 (third?line(name(third)+' → '+name(me(s)),sel('send',W.squad(third,s.l,s.year).players.map(p=>[p.id,pn(p)+' · '+p.rating]),0)):'')+
 line(T('draft'),sel('pick',seq(s.picks+1),0)+(s.l==='US'?sel('protection',[[-1,'—'],...[0,5,10].map(n=>[n,(s.year+1)+' R1 · '+T('protection')+' '+n])],-1):''))+
 btn('offer',T('trade'),'primary')+(s.l==='US'?line('R1 ⇄ R1',s.swapRight?name(s.teams.find(x=>x.id===s.swapRight.other)):btn('buySwap',T('swapRight'))):''))+
 panel(T('history'),(s.bargains||[]).map((r,i)=>line(r.year+' D'+r.day+' · '+mapped(r.details),T(r.result)+
 (r.counter&&!r.closed&&s.year===r.year&&s.day<r.due?' · '+T('draft')+' ×'+r.counter.picks+' · D'+r.due+btn('agreeTrade:'+i,T('approve'))+btn('denyTrade:'+i,'×'):'')
 )).join(''),'short')
}
function medical(){return grid(panel(T('training'),line(T('load'),opts('load',['−','＝','＋'],s.load))+line(T('training'),opts('training',['rest','3PT','DEF','AST','REB'],s.training))+line(T('training')+' · '+T('auto'),btn('auto',s.auto?'ON':'OFF'))+['scout','medical','coach'].map((k,j)=>line(T(k)+'　Lv.'+s.staff[j],btn('staff:'+j,'＋ $0.20M'))).join('')),panel(T('medical'),s.roster.map(p=>line(pn(p)+rehabCard(p),p.hurt?'＋ '+p.hurt+' D '+(p.treatment?T(p.treatment==='safe'?'safeCare':'fastCare'):btn('rehab:'+p.id,T('safeCare')+' $0.025M')+btn('heal:'+p.id,T('fastCare')+' $0.05M')):meter(p.fatigue))).join('')))}
function finance(){
 let t=me(s)
 return futureBudget()+grid(panel(T('finance'),line(T('cash'),money(cash(s)))+line(T('cap'),money(payroll(s))+' / '+money(cap(s)))+line(T('price'),opts('price',['—','$15','$30','$45','$60'],s.price))+line(T('sponsor'),opts('sponsor',W.arenas.slice(0,4),s.sponsor))+Object.entries(t.facilities).map(([k,n])=>line(T(k)+'　Lv.'+n,s.builds.some(b=>b.key===k)?s.builds.find(b=>b.key===k).left+'D':btn('facility:'+k,'＋ '+usd(W.constructionQuote(s,k).due),'',n>=6||!!s.live))).join('')+
 (s.career.clubJob?parentPanel():'') ),panel(T('history'),s.ledger.map(([y,d,k,v])=>line(y+' D'+d+'　'+T(k),money(v))).join('')))
}
const usd=n=>n.toLocaleString(locale(),{style:'currency',currency:'USD',maximumFractionDigits:0})
const supportType=c=>T(({sponsor:'groupSponsor',capital:'capital',facility:'facilityFund'})[c.purpose]||'revenue')+(c.facilityKey?' · '+T(c.facilityKey):'')
function parentPanel(){
 const ps=s.parentSupport,q=W.dividendQuote(s)
 return '<h3>Sports Empire</h3><p class="dim">'+T('supportHelp')+'</p>'+
 line(esc(feed?.issuer?.company||'Sports Empire')+(feed?.issuer?' · W'+feed.issuer.week:''),btn('support','↻ '+T('supportRefresh'),'primary',!S.boot))+
 coupons()+Object.entries(ps.funds).filter(([,n])=>n>0).map(([key,n])=>line(T('facilityFund')+' · '+T(key),usd(n))).join('')+
 ps.sponsors.map(d=>line(esc(W.partnerName(d,feed))+' · '+T('groupSponsor')+' '+d.paidYears+'/'+d.years,T('paidSoFar')+' '+usd(d.paid)+' / '+usd(d.total))).join('')+
 (!s.sandbox?line(T('seasonNet'),usd(q.net))+line(T('cashReserve'),usd(q.reserve))+
 line(T('autoDividend')+' · 10%',btn('dividend',T('dividend')+' '+usd(q.amount),'',!q.amount||!!s.live||s.phase!=='off')):'')+
 '<details><summary>'+T('history')+' · Sports Empire</summary>'+
 ps.receipts.slice().reverse().map(r=>line((r.year||'')+' '+supportType(r),T(r.status==='claimed'?'takeSupport':'rejectSupport')+' · '+usd(r.amount))).join('')+
 ps.dividends.slice().reverse().map(d=>line(d.season+' '+T('dividend'),usd(d.amount))).join('')+'</details>'
}
function coupons(){
 if(!Array.isArray(feed?.coupons))return ''
 return feed.coupons.map((c,i)=>W.currentSupport(s,feed,c,feed.issuer?.runId)?
  line(supportType(c)+' · '+usd(c.amount)+(c.purpose==='sponsor'?' / '+c.years+' '+T('dealYears'):'')+
  '<br><small>'+T('supportLeft')+' '+(c.expiresWeek-feed.issuer.week)+'</small>',
  btn('claim:'+i,T('takeSupport'),'primary',!!s.live||!W.canClaim(s,c))+btn('decline:'+i,T('rejectSupport'),'',!!s.live)):'').join('')
}
function ntTable(){
 const short=s.ntShort||s.call
 return !s.nat?empty():table(['','name','OVR','GP',seniorText(lang,'candidates')+' '+short.length+'/24',seniorText(lang,'selected')+' '+s.call.length+'/12'],
 W.ntPool(s).map(p=>[pos[p.pos],pn(p),p.rating,s.passports[p.id]?.caps||0,btn('ntShort:'+p.id,short.includes(p.id)?'●':'○','',!!s.live||s.call.includes(p.id)),btn('call:'+p.id,s.call.includes(p.id)?'●':'○','',!!s.live)]))
}
function seniorView(){return seniorBoard(s,{lang,T,esc,country,panel,line,table})}
function conferencePanel(){
 if(!college(s)||!s.conferenceSeason)return ''
 const team=me(s),gp=team.w+team.l,ordered=W.collegeOrder(W.standings(s))
 const groups=W.conferenceTables(s)
 const rows=group=>table(['#','team','W','L','PF','PA','±'],group.map((t,i)=>[i+1,(t.id===team.id?'◆ ':'')+name(t),t.cw,t.cl,t.cpf,t.cpa,t.cpf-t.cpa]))
 const summary=line(T('campusOpp'),gp?(team.sos/gp).toFixed(1):'—')+
  line(T('campusProjection'),gp?'#'+(ordered.indexOf(team)+1)+' / '+ordered.length:'—')+
  '<p>'+T('campusTip')+'</p><p>'+T('confSeed')+'</p>'
 const mine=groups.find(g=>g[0].conf===team.conf)
 return grid(panel(T('confTable')+' · '+(team.conf+1),rows(mine)),panel(T('qualify'),summary+
  groups.filter(g=>g!==mine).map(g=>'<details><summary>'+T('confTable')+' · '+(g[0].conf+1)+' · '+name(g[0])+'</summary>'+rows(g)+'</details>').join(''),'short'))
}
function leaguePage(){
 if(s.role==='national')return panel(T('history'),s.history.map(h=>line(h.year+' · '+country(s.nat),h.national?h.w+' W · '+h.l+' L':'—')).join(''))+panel(T('season'),s.results.map(([d,t,x,w])=>line(dateText(d)+' · '+mapped(t),x+' '+(w?'W':'L'))).join(''),'short')
 return conferencePanel()+grid(panel(league(s.l),table(['#','team','W','L','PF','PA','±'],W.standings(s).map((t,i)=>[i+1,(t.id===s.teamId?'◆ ':'')+name(t),t.w,t.l,t.pf,t.pa,t.pf-t.pa])),'short'),panel(T('history'),s.history.map(h=>line(h.year+' #'+h.rank+(h.dual?' · '+h.dual.league+' #'+h.dual.rank:''),h.honours.map(x=>mapped(x[2])).join(' · '))).join('')+s.alumni.slice(0,40).map(p=>'<details><summary>'+line(pn(p),T(p.dest)+'　'+p.pts+' PTS'+(p.pro?' → '+name(W.list(p.pro.league||'US').find(t=>t.id===p.pro.team))+(p.pro.pick?' #'+p.pro.pick:'')+' · '+p.pro.gp+' GP / '+p.pro.pts+' PTS':''))+'</summary>'+seasonsTable(p)+'</details>').join(''))+panel(T('season'),s.results.map(([d,t,x,w])=>line('D'+d+' • '+mapped(t),x+' '+(w?'W':'L'))).join(''),'short'))
}

function score(m){
 return `<div class="score">${[0,1].map(k=>`<div>${badge(m.teams[k])}<span>${name(m.teams[k])}<small>PF ${m.fouls[k]} ${m.fouls[k]>=m.r.bonus?'BONUS':''}　TO ${m.outs[k]} ${m.ball===k?'●':''}</small></span><b>${m.score[k]}</b></div>`).join(`<strong>${m.done?'FT':(m.q>m.r.periods?'OT'+(m.q-m.r.periods):(m.l==='U'?'H':'Q')+m.q)+' '+clock(m.left)}<small>${m.done?'':m.clock}</small></strong>`)}</div>`
}
function log(m,n=5){return m.events.slice(-n).reverse().map(e=>line(e.q+'　'+clock(e.left)+'　'+pn(m.players[e.a][e.five[e.a][e.i]]),T(e.event)+'　'+e.score.join(' – '))).join('')}
function box(m,k){return table(['name','MIN','PTS','FG','3PT','FT','REB','AST','STL','BLK','TO','PF','±'],m.players[k].map(p=>{let a=p.stat;return ['#'+p.no+' '+pn(p),clock(a.sec),a.pts,a.fg+'/'+a.fga,a.tp+'/'+a.tpa,a.ft+'/'+a.fta,a.orb+a.drb,a.ast,a.stl,a.blk,a.to,a.pf,a.pm]}))}
function review(){let m=s.last;if(!m)return empty()
 return score(m)+matchups(m,side)+analytics(m,side)+panel(T('review'),m.teams.map((t,k)=>btn('side:'+k,name(t),side===k?'on':'')).join('')+box(m,side))+grid(panel(T('shot'),'<div id="diagram"></div>')+panel('NET ±',Object.entries(m.groups[side]).sort((a,b)=>b[1].sec-a[1].sec).slice(0,7).map(([ids,r])=>line(ids.split('-').map(j=>pn(m.players[side][j]).split(' ').pop()).join(' • '),clock(r.sec)+'　'+r.pm+(r.att&&r.def?' · '+(r.pm*200/(r.att+r.def)).toFixed(1)+' / 100':''))).join('')),panel(T('actionsLog'),log(m,500),'short'))
}
function controls(m){
 let k=m.k
 return `<div class="tools">${btn('toggle',running?'Ⅱ '+T('pause'):'▶ '+T('continue'),'primary')}${btn('speed',speed+'×')}${btn('view',view===2?'3D':'2D')||''}${view===3?btn('camera',T(['Wide','Track','Baseline'][camera])):''}${btn('timeout',T('timeout'),'',!m.outs[k]||!W.permitted(s,'bench'))}${btn('quick',T('quick'))}</div>`
}
function subs(m){
 if(!W.permitted(s,'bench'))return T('benchAuto')
 let k=m.k,list=m.players[k]
 return line(sel('out',m.five[k].map((j,i)=>[i,'#'+list[j].no+' '+pn(list[j])+' • '+list[j].stat.pf+' PF']),0),sel('in',list.flatMap((p,j)=>m.five[k].includes(j)||p.hurt||p.red||p.stat.pf>=m.r.limit?[]:[[j,'#'+p.no+' '+pn(p)+' '+Math.round(p.energy)+'%']]),''))+btn('sub',T('sub')+(m.dead?'':' • '+T('timeout')),'wide',!m.dead&&!m.outs[k])
}
function boards(m){
 const a=advertising(m)
 return '<span>'+esc(a.left)+'</span><small>'+esc(a.label)+'</small><span>'+esc(a.right)+'</span>'
}
function match(){
 let m=s.live;if(!m)return review()
 return `<div class="broadcast"><div id="score">${score(m)}</div><div class="tv"><canvas id="court"></canvas><div id="ribbon">${ribbon(m)}</div><div id="ad" class="ad">${boards(m)}</div></div><div id="controls">${controls(m)}</div></div><div class="under">${grid(panel(T('sub'),'<div id="subs">'+subs(m)+'</div>')+panel(T('actionsLog'),'<div id="events">'+log(m,7)+'</div>'),panel(T('tactics'),tactics(m)))}${panel(T('roster'),'<div id="box">'+box(m,m.k)+'</div>')}</div>`
}
function recalc(){
 let m=s.live;if(!m||tab!=='match')return
 $('ad').innerHTML=boards(m);$('score').innerHTML=score(m);$('ribbon').innerHTML=ribbon(m);$('events').innerHTML=log(m,7);$('subs').innerHTML=subs(m);$('box').innerHTML=box(m,m.k)
}
function play(){
 let m=s.live,node=$('court')
 if(!node||!m)return
 function fallback(){running=false;view=2;render();toast('2D')}
 try{m.partners??=[];draw=paint(node,{...m,teams:m.teams.map(t=>({...t,color:color(t),name:over('clubs',t.id,'name',t.name)}))},view,camera);node.addEventListener('webglcontextlost',e=>{e.preventDefault();if(node.isConnected)fallback()});draw.draw(m.events.at(-1),.6)}catch(e){if(view===3){fallback();return}throw e}
 let start=0,e
 function loop(time){
 if(!running||tab!=='match'||m!==s.live)return
 if(!start){if(m.done){running=false;action('quick');return}start=time;e=M.step(m);if(m.events.length%10===0)persist().catch(()=>{running=false})}
 let u=Math.min(1,(time-start)*speed/1800)
 draw.draw(e,u)
 if(u===1){recalc();start=0}
 af=requestAnimationFrame(loop)
 }
 if(running)af=requestAnimationFrame(loop)
}
function page(){
 if(s.upper&&tab==='home')return panel(T('lowerYear'),line(name(me(s)),W.standings(s).indexOf(me(s))+1+' / 8')+(s.queue.length?btn('run',T('run'),'primary'):fixture()))+leaguePage()
 let u=s.role==='national'
 switch(tab){
 case 'home':return home()
 case 'inbox':return inbox()
 case 'calendar':return calendar()
 case 'roster':return assignments()+dossier(s.roster.find(x=>x.id===focus))+panel(T('roster')+'　'+s.roster.length+'/15',rosterTable(s.roster))+(s.reserve.length?panel(T('reserve'),line(T('roster'),sel('moveOut',s.roster.map(p=>[p.id,pn(p)+' · '+p.rating]),0))+s.reserve.map(p=>line(pos[p.pos]+'　'+pn(p)+' · '+p.rating+' · '+money(p.salary),btn((p.loan?'activate:':'swap:')+p.id,p.loan?T('recall')+' ⇅':'⇅'))).join('')):'')
 case 'tactics':return tactics()
 case 'market':return market()
 case 'trade':return trade()
 case 'medical':return medical()
 case 'finance':return finances26()+finance()
 case 'office':return office()
 case 'league':return domesticView(s,{T,table,line,name,panel,cap,esc})+association()+youthView()+recordsPanel()+(s.legacyDraw?panel(T('legacyDraw'),'!'):'')+worldView()+careerBoard()+(college(s)?admissions():'')+campusArchive()+leaguePage()+reportPage()+cupResults()
 case 'national':return panel(T('national')+' • '+country(s.nat||'KR')+' '+s.call.length+'/12',line(T('training'),opts('ntTraining',['auto','attack','def','rest'],s.ntTraining||0))+
 line(T('tactics'),opts('ntAttack',['Pick & roll','Drive & kick','Motion','Post','Transition'],s.ntPlan.attack)+opts('ntDef',['Drop','Switch','Blitz','Zone'],s.ntPlan.def))+
 btn('selectNT',T('auto'),'',!!s.live)+ntTable())+seniorView()
 case 'review':return review()
 case 'settings':return timeline()+panel(T('settings')+'　'+S.edition+' · '+T(S.mode)+'　v2.7.1',careerList()+fileInput()+btn('undo',T('restore'),'',!backup)+btn('new',T('new'))+line('MOD',btn('mod','＋ JSON')+btn('clearMods','↺')+'<input id="modfile" type="file" hidden accept=".json">')+line('MOD',mods.map(x=>esc(x.id)+' '+esc(x.version)).join(', ')||'—'))
 case 'match':return match()
 }
}
function render(){
 cancelAnimationFrame(af);draw?.dispose();draw=null;document.documentElement.lang=locale()
 if(!s){setup();return}
 let u=s.role==='national',tabs=['home','inbox','calendar',...(u?[]:['roster']),'tactics',...(u?[]:['market','office','medical','finance']),...(s.nat?['national']:[]),'league','review','settings']
 if(s.upper)tabs=['home','league','settings']
 if(s.live)tabs.splice(2,0,'match')
 let t=me(s)
 root.innerHTML=`<div class="shell ${tab==='match'?'full':''}"><aside>${brand()}<div class="identity">${badge(t)}<strong>${u?country(s.nat):name(t)}<small>${T(s.role)}　•　${s.l}</small></strong></div><nav>${tabs.map((k,j)=>btn('tab:'+k,'<small>'+('0'+(j+1)).slice(-2)+'</small> '+(k==='match'?'● LIVE':T(k))+(k==='inbox'?'　'+s.mail.filter(o=>!o.read&&!o.archive).length:''),tab===k?'active':'')).join('')}</nav><footer>LUCID GAMES　/　${S.edition.toUpperCase()}</footer></aside><main><header>${tab==='match'?btn('tab:home','← '+T('home')):''}<div><small>${phase()}</small><h2>${tab==='match'?'LIVE　/　'+view+'D':T(tab)}</h2></div><div class="tools">${languages()}${btn('save:'+S.active,'↓ '+T('save')+' '+S.active)}${tab!=='home'&&tab!=='match'?btn('tab:home',T('next')+' →','primary'):''}</div></header>${page()}</main></div>`
 root.querySelectorAll('[data-a]').forEach(el=>{if(restricted(el.dataset.a.split(':')[0]))el.disabled=true})
 root.querySelectorAll('input,select').forEach(el=>{if(lockedInput(el.id))el.disabled=true})
 if($('diagram')){
 let c=floor(color(t),'#d75c42',over('clubs',t.id,'name',t.name));$('diagram').append(c)
 let g=c.getContext('2d')
 if(tab==='review')for(let e of s.last.events)if(e.shot&&e.a===side){g.fillStyle=e.pts?'#00786c':'#c32f17';g.beginPath();g.arc(840+e.x*60,450+e.z*60,15,0,7);g.fill()}
 else{}
 if(tab==='tactics')for(let [j,p] of s.roster.filter(p=>p.start).entries()){g.fillStyle='#103740';g.font='bold 40px sans-serif';g.fillText(pos[p.pos],810+j*150,150+(j*175)%670)}
 }
 if(tab==='match')play()
}
function toast(t){$('toast').textContent=t;$('toast').hidden=false;clearTimeout(toastTimer);toastTimer=setTimeout(()=>$('toast').hidden=true,3000)}
const protectActions=new Set(['undo','sign','renew','approve','negotiate','exercise','waive','release','hire','extendStaff','offer','submitPackage','takeAI','agreeTrade','claim','decline','dividend','pay','proJob','year','takeLeague','changeTeam','buySwap','pickStep','untilPick','autoPick','recruit','transfer','retain','nilAccept'])
function saveNotice(e){toast(T(e.notice||(e.status===409?'conflictReload':'invalid')))}
async function persist(n=S.active,safe=false){if(!s)return;try{s.mods=mods.map(m=>[m.id,m.version]);await S.save(s,n,safe);if(S.historyError)toast(T('historyError'))}catch(e){saveNotice(e);console.error(e);throw e}}
function go(k){if(k!==tab){marketView='market';search={};position=filter='all';focus=0}tab=k;running=false;scrollTo(0,0)}
function guard(n){return !S.slots.some(x=>x.slot===n)||confirm(T('overwrite')+' #'+n+'?')}
function reset(x){mailTags={};pointSlot=0;resetProposal();historyId='';marketView='market';search={};routeKey='';routeTeam=lead=-1;method='filmStudy';mailPage=mailType="all";query="";foreignClub=foreignSlot=0;worldLeague='';s=W.upgrade(x);contractRequest++;backup=feed=null;go('home');position=filter='all';focus=rotation=0}
function val(id){return $(id)?.value}
async function action(a){
 let [k,arg,ageBand]=a.split(':'),j=Number(arg),p=s?.roster.find(x=>x.id===j),q=s?.pool.find(x=>x.id===j),m=s?.live,ok=true,dirty=false
 if(s&&['approve','passOffer','renew'].includes(k))p??=s.reserve.find(x=>x.id===j)
 if(s&&restricted(k)){toast(T('ineligible'));return}
 if(m&&['hire','release','negotiate','waive','trade','sign','renew','offer','heal','call','selectNT','declare','year','undo'].includes(k)){toast(T('watch'));return}
 const count=s?.requests.length
 const snapshot=['rewind','pay','deny','sellPasses','takeLeague','claim','decline','dividend','year','facility'].includes(k)?structuredClone(s):null
 switch(k){
 case 'initial':selectedLeagues=selectedLeagues.includes(arg)?selectedLeagues.filter(l=>l!==arg):[...selectedLeagues,arg];break
 case 'detail':dirty=ok=W.detailLeague(s,arg);break
 case 'dual':dirty=ok=W.dualRegister(s);break
 case 'cupRoster':dirty=ok=W.cupRoster(s,j,+ageBand);break
 case 'cupReserve':dirty=ok=W.cupReserve(s,j);break
 case 'regExtra':dirty=ok=W.registerExtra(s,j);break
 case 'pyramid':dirty=ok=W.pyramidMode(s);break
 case 'youth':dirty=ok=W.youthPick(s,+ageBand,j);break
 case 'sendDown':dirty=ok=W.sendDown(s,p||s.reserve.find(x=>x.id===j),loanTeam,loanGames);break
 case 'activate':dirty=ok=W.activate(s,j,+val('moveOut'));break
 case 'recall':dirty=ok=W.recall(s,p||s.reserve.find(x=>x.id===j));break
 case 'takeLeague':{
  const l=val('worldLeague')
  if(!confirm(T('changeTeam')+' · '+l+'?'))return
  dirty=ok=W.takeLeague(s,l,foreignClub)
  if(ok)reset(s)
  break
 }
 case 'sellPasses':dirty=ok=W.sellPasses(s,share,discount);if(ok)backup=null;break
 case 'pay':case 'deny':ok=W.decideExpense(s,j,k==='pay');dirty=true;backup=null;break
 case 'checkpoint':await persist();await S.checkpoint(s);pointSlot=S.active;toast(T('checkpoint')+' ✓');break
 case 'archiveSave':await S.exportSave(await S.readPoint(arg));return
 case 'erasePoint':if(confirm(T('deletePoint')+'?'))await S.removePoint(arg);break
 case 'rewind':{
  const r=S.points.find(x=>x.id===arg)
  if(!r||!confirm(T('restoreDate')+' #'+r.slot+' · '+r.name+' · '+r.year+' D'+(r.day+1)+'?'))return
  if(s?.live){running=false;await persist()}
  reset(await S.restore(arg,r.slot));break
 }
 case 'tab':if(tab==='match'&&s.live)dirty=true;go(arg);if(arg==='settings')pointSlot=S.active;if(['finance','match'].includes(arg)&&s.career.clubJob&&S.boot)await refreshContracts(true);break
 case 'start':if(!guard(slot))return;{const career=W.create(L,clubIndex,role,S.mode==='sandbox',crypto.getRandomValues(new Uint32Array(1))[0],nat)
 if($('newTitle')&&newTitle.trim()&&!W.found(career,newTitle,newColor)){toast(T('invalid'));return}
 career.detail=selectedLeagues.filter(k=>career.world[k]);reset(career);newTitle='';await persist(slot)};break
 case 'load':reset(await S.load(j));break
 case 'save':if(j!==S.active&&!guard(j))return;await persist(j);toast(T('save')+' ✓');break
 case 'export':case 'exportSlot':await S.exportSave(s,k==='exportSlot');return
 case 'mod':$('modfile').click();return
 case 'clearMods':localStorage.removeItem(modKey);for(let l=mods.length-1;l>=0;l--)if(mods[l].manual)mods.splice(l,1);dirty=true;break
 case 'import':$('file').click();return
 case 'new':await persist();reset(null);slot=1;selectedLeagues=[];break
 case 'undo':if(backup){await S.checkpoint(s,'safety');reset(backup);dirty=true}break
 case 'clearMail':mailTags={};mailType=mailPage='all';query='';break
 case 'readGroup':{
  const letters=Inbox.visibleMail(s,mailFilters(),mailUI())
  const group=Inbox.groups(s,letters.filter(m=>!m.pin&&!Inbox.mailInfo(s,m).pending),s.reportCadence||'dayReport').find(g=>g.start===j&&g.year===+ageBand)
  if(group){for(const m of group.letters)m.read=true;dirty=true}break
 }
 case 'coverage':go('market');position=pos[j];search={};filter='all';marketView='market';focus=0;break
 case 'stopOnLimit':s.stopOnLimit=s.stopOnLimit===false;dirty=true;break
 case 'saveCriteria':s.scoutingBrief={criteria:{...search},position,filter,sort:scoutSort};dirty=true;break
 case 'loadCriteria':if(s.scoutingBrief){const b=s.scoutingBrief;search={...b.criteria};position=pos.includes(b.position)?b.position:'all';filter=['all','targets',...s.pool.map(p=>p.source)].includes(b.filter)?b.filter:'all';scoutSort=['age','salary','rating'].includes(b.sort)?b.sort:'rating';focus=0}break
 case 'holdMail':{
  const o=s.mail.find(m=>m.uid===j)
  if(!o||!Inbox.mailInfo(s,o).pending)return
  o.defer=!o.defer;o.read=true;dirty=true;break
 }
 case 'maildo':{
  const o=s.mail.find(m=>m.uid===j)
  if(!o||s.live)return
  const info=Inbox.mailInfo(s,o)
  if(ageBand==='rotation'){dirty=ok=Inbox.applyProposal(s,o,W.permitted(s,'bench'));break}
  const target=s.pool.find(p=>p.id===o.id&&!p.draftOwner)
  if(['star','scout'].includes(ageBand)&&o.tab==='market'&&target&&!o.closed){
   dirty=ok=ageBand==='star'?W.markProspect(s,target):W.observe(s,target,'filmStudy')
   if(ok)o.read=true
   break
  }
  const allowed={authorize:['pay','deny'],meeting:['talk'],renewOffers:['approve','passOffer'],counter:['withdrawBid']}
  if(!info.pending||!allowed[o.key]?.includes(ageBand)||restricted(ageBand))return
  if(o.key==='counter'&&(o.tab!=='market'||!target))return
  if(o.key==='authorize'&&!W.permitted(s,'budget'))return
  o.read=true
  return action(ageBand+':'+(o.key==='authorize'?o.uid:o.id))
 }
 case 'mail':{let x=s.mail.find(o=>o.uid===j);if(!x)return;x.read=true;go(x.tab);focus=x.id;if(x.tab==='market'){marketView='market';search={};filter='all';position=pos[x.position]||'all';if(focus&&!s.pool.some(t=>t.id===focus)){focus=0;toast(T('ineligible'))}}dirty=true;break}
 case 'pin':case 'archive':{let o=s.mail.find(o=>o.uid===j);if(!o||k==='archive'&&Inbox.mailInfo(s,o).pending&&!o.archive)return;o[k]=!o[k];dirty=true;break}
 case 'assess':dirty=ok=W.assess(s,q);break
 case 'captain':if(p){s.captain=s.captain===j?0:j;dirty=true}break
 case 'shift':{let player=s.roster.find(x=>x.id===focus);if(player&&j>=0&&j<8){player.shifts=(player.shifts||0)^(1<<j);dirty=true}break}
 case 'approval':dirty=ok=W.assignRenewals(s,'approval',!s.approval);break
 case 'approve':case 'passOffer':dirty=ok=W.decideRenewal(s,p,k==='approve');break
 case 'read':s.mail.filter(x=>!x.archive).forEach(x=>x.read=true);dirty=true;break
 case 'watch':W.begin(s);if(s.live&&s.career.clubJob)await refreshContracts(true);go('match');running=true;dirty=true;break
 case 'toggle':running=!running;if(!running){cancelAnimationFrame(af);recalc();$('controls').innerHTML=controls(m);await persist();return}break
 case 'speed':speed=speed===16?1:speed*2;$('controls').innerHTML=controls(m);return
 case 'view':view=5-view;break
 case 'camera':camera=(camera+1)%3;break
 case 'timeout':ok=M.timeout(m,m.k);running=false;dirty=true;break
 case 'sub':if(!m.dead)M.timeout(m,m.k);ok=M.substitute(m,m.k,+val('out'),+val('in'));running=false;dirty=true;break
 case 'quick':case 'week':case 'run':{
 running=false
 let limit=k==='quick'?1:k==='week'?5:300
 const blocker=limit>1&&Inbox.pauseReason(s)
 if(blocker){go('inbox');mailTags={};query='';mailPage='urgent';mailType='all';toast(T('pauseMail')+' · '+T(blocker.key));break}
 let paused=false
 for(let i=0;i<limit&&s.queue.length;i++){
 let msg=s.msg;W.advance(s)
 if(i+1<limit&&s.day%7===0&&s.queue.length)await persist()
 if(s.auto){s.training=s.roster.some(p=>p.fatigue>55)?0:1}
 if(i+1<limit&&(Inbox.pauseReason(s)||s.mail.some(x=>x.uid>msg&&x.due&&!x.closed&&(s.stopOnLimit!==false||!['limit','overCap'].includes(x.key))&&(x.due<=s.day+4||!s.auto)))){paused=true;break}
 }
 if(paused){go('inbox');mailTags={};query='';mailPage='urgent';mailType='all';toast(T('pauseMail'))}
 else go(tab==='match'?'review':'home')
 side=s.last?.k||0;backup=null;dirty=true;break}
 case 'pickStep':case 'untilPick':dirty=ok=W.draftAdvance(s,k==='untilPick');break
 case 'draftList':filter='draft';position='all';search={};focus=0;break
 case 'autoPick':case 'passPick':if(k==='passPick'&&!confirm(T('passPick')+'?'))return;dirty=ok=W.passDraft(s,k==='autoPick');focus=0;break
 case 'buySwap':if(confirm(T('swapRight')+'?'))dirty=ok=W.buySwap(s,s.teams.filter(t=>t.id!==s.teamId)[rotation]);break
 case 'year':if(s.approval&&s.delegate){W.delegate(s);if(W.expiring(s).some(p=>p.review)&&!confirm(T('reviewWarning'))){go('office');dirty=true;break}}if(s.draft?.order.slice(s.draft.cursor).some(x=>!x.done&&x.owner===s.teamId)&&!confirm(T('autoPick')+'?')){s=snapshot;render();return}await S.checkpoint(s,'safety');W.rollover(s);resetProposal();backup=feed=null;go('home');dirty=true;break
 case 'alum':go('roster');focus=j;break
 case 'player':focus=j;break
 case 'section':marketView=arg;focus=0;break
 case 'route':routeTeam=j;scrollTo(0,0);break
 case 'clubPath':if(q?.path){marketView='pathways';routeKey=q.path.key;routeTeam=q.path.team;scrollTo(0,0)}break
 case 'target':if(tab!=='market')go('market');marketView='market';focus=j;scrollTo(0,0);break
 case 'dismiss':focus=0;break
 case 'startFive':case 'close':{let key=k==='startFive'?'start':'close';if(!p[key]&&s.roster.filter(x=>x[key]).length>=5){let old=s.roster.find(x=>x[key]&&x.pos===p.pos)||s.roster.filter(x=>x[key]).at(-1);old[key]=false}p[key]=!p[key];dirty=true;break}
 case 'exercise':dirty=ok=W.exercise(s,p);break
 case 'renew':backup=structuredClone(s);ok=W.renew(s,p,p.rfa||undefined);dirty=true;break
 case 'swap':ok=W.swap(s,j,+val('moveOut'));dirty=ok;break
 case 'addLeg':{
  const from=val('giveClub'),to=val('receiveClub'),id=+val('assetChoice'),leg={kind:assetType,from,to}
  if(assetType==='pick'){
   const pick=W.tradablePicks(s,from)[id]
   if(!pick){ok=false;break}
   Object.assign(leg,pick,{protect:protect==='0'?[]:protect.split(',').map(Number)})
  }else if(assetType==='cash'){leg.amount=+val('packageCash');if(!Number.isFinite(leg.amount)||leg.amount<=0){ok=false;break}}
  else{leg.id=id;leg.label=W.packageRoster(s,s.teams.find(t=>t.id===from)).find(p=>p.id===id)?.name}
  if(proposal.length>=30){ok=false;break}
  proposal.push(leg);origin=to;recipient=from;protect='0';break
 }
 case 'removeLeg':proposal.splice(j,1);break
 case 'clearPackage':resetProposal();break
 case 'submitPackage':{
  const copy=structuredClone(s),result=W.packageDeal(s,proposal)
  if(result==='tradeDone'){backup=copy;resetProposal();dirty=true}
  toast(T(result));break
 }
 case 'editAI':{
  const o=s.offers.find(x=>x.uid===j)
  if(o?.result==='pendingBid'&&o.due>s.day){proposal=structuredClone(o.legs);origin=s.teamId;recipient=o.peer;dirty=W.decideOffer(s,j,false);o.result='counter'}
  break
 }
 case 'takeAI':case 'passAI':ok=W.decideOffer(s,j,k==='takeAI');dirty=true;backup=null;break
 case 'tutor':ok=dirty=W.teamAction(s,p,null,'language');break
 case 'mediate':ok=dirty=W.teamAction(s,s.roster.find(x=>x.id===focus),p,'mediate');break
 case 'offer':{
  const peer=s.teams.filter(t=>t.id!==s.teamId)[rotation].id
  const offer={give:['give','extraGive2','extraGive3'].map(k=>+val(k)).filter(Boolean),take:['take','extraTake2','extraTake3'].map(k=>+val(k)).filter(Boolean),peer,third:val('thirdTeam'),send:+val('send')||0,picks:+val('pick'),protect:+val('protection')>=0?+val('protection'):null}
  backup=structuredClone(s)
  const result=W.proposeTrade(s,offer);dirty=ok=!!result
  if(result)toast(T(result));if(result==='tradeDone')go('roster')
  break}
 case 'agreeTrade':case 'denyTrade':ok=W.answerTrade(s,j,k==='agreeTrade');dirty=true;break
 case 'withdrawBid':dirty=ok=W.withdrawBid(s,j);break
 case 'sign':backup=structuredClone(s);{let result=W.sign(s,q,+val('mult'),+val('years')||1,$('option')?.checked||false,val('termType')||'standard');toast(T(result));if(result==='signed')go('roster');dirty=true}break
 case 'nilAccept':case 'fileNIL':case 'appearance':dirty=ok=W.nilAction(s,p,k==='nilAccept'?'accept':k);break
 case 'transfer':case 'retain':dirty=ok=W.transfer(s,p,k==='retain');break
 case 'combine':dirty=ok=W.combine(s,p);break
 case 'declare':dirty=ok=W.declare(s,p);break
 case 'recruit':dirty=ok=W.recruit(s,q,q?.contact||0);break
 case 'proJob':if(confirm(T('jobChange'))){backup=structuredClone(s);dirty=ok=W.takeProJob(s,+val('destination'));if(ok){go('market');rotation=0;filter='draft'}}break
 case 'scout':ok=W.observe(s,q,focus===j?method:'filmStudy',focus===j?lead:-1);dirty=ok;break
 case 'star':dirty=ok=W.markProspect(s,q);break
 case 'auto':s.auto=!s.auto;dirty=true;break
 case 'heal':case 'rehab':dirty=ok=W.recover(s,p,k==='heal');break
 case 'talk':case 'promise':dirty=ok=W.talk(s,p,k==='promise');break
 case 'posneed':go('market');position=pos[j];filter='all';focus=0;break
 case 'staff':dirty=ok=W.staffUpgrade(s,j);break
 case 'facility':dirty=ok=W.construct(s,arg);if(ok)backup=null;break
 case 'changeTeam':if(confirm(T('changeTeam'))){backup=structuredClone(s);dirty=ok=W.changeTeam(s,arg);if(ok){rotation=0;go('home')}}break
 case 'press':ok=dirty=W.press(s,j,val('quote'));break
 case 'hire':{let a=W.staffPool.find(x=>x.id===j);if(W.employee(s,a.job)&&!confirm(T('replace')+'?'))return;ok=W.hire(s,j);dirty=ok;break}
 case 'release':if(!confirm(T('release')+'?'))return;dirty=ok=W.releaseEmployee(s,j);break
 case 'extendStaff':dirty=ok=W.extendEmployee(s,j);break
 case 'negotiate':backup=structuredClone(s);W.delegate(s);dirty=true;go('inbox');break
 case 'waive':if(confirm(T('waive')+'?')){backup=structuredClone(s);ok=W.waive(s,p);dirty=ok;focus=0}break
 case 'prev':staffPage--;break
 case 'more':staffPage++;break
 case 'side':side=j;break
 case 'selectNT':W.selectNT(s);dirty=true;break
 case 'call':dirty=ok=W.toggleCall(s,Number.isFinite(j)?j:arg);break
 case 'ntShort':dirty=ok=W.toggleCandidate(s,Number.isFinite(j)?j:arg);break
 case 'support':await refreshContracts(true);if(!coupons())toast(T('empty'));break
 case 'claim':case 'decline':{
  const old=feed?.coupons?.[j],issuer=feed?.issuer?.runId
  feed=S.boot?await S.request('/api/court-support'):null
  const current=W.currentSupport(s,feed,old,issuer)
  dirty=ok=W.paySupport(s,current,feed?.issuer?.week,k==='claim',feed?.issuer?.company,feed?.issuer?.runId)
  if(ok)backup=null
  break
 }
 case 'dividend':dirty=ok=W.dividend(s);if(ok)backup=null;break
 }
 if(s&&count!=null&&s.requests.length>count){ok=dirty=true;backup=null;toast(T('awaiting'));go('finance')}
 if(!ok)toast(T('ineligible'))
 if(dirty)try{await persist(S.active,protectActions.has(k))}catch(err){if(snapshot){s=snapshot;render()}throw err}
 render()
}
let busy=false
root.onclick=async e=>{let a=e.target.closest('[data-a]')?.dataset.a;if(!a||busy)return;busy=true;try{await action(a)}catch(e){console.error(e);saveNotice(e)}finally{busy=false}}
root.oninput=e=>{
 const {id,value}=e.target
 if(id==='newTitle')newTitle=value
 if(id==='newColor')newColor=value
 if(id==='mailSearch'){query=value;$('letters').innerHTML=messages(1000,true)}
}
root.onchange=async e=>{
 let {id,value:v}=e.target
 try{
 if(id==='quote'||id==='newTitle'||id==='newColor'||id==='mailSearch')return
 if(s&&lockedInput(id))return
 if(id==='youthYear'){youthYear=+v;render();return}
 if(id==='seatShare'){share=+v;render();return}
 if(id==='discount'){discount=+v;render();return}
 if(id==='loanTeam'){loanTeam=+v;return}
 if(id==='loanGames'){loanGames=+v;return}
 if(id==='pointSlot'){pointSlot=+v;render();return}
 if(id==='threshold'&&[100000,200000,300000,500000,1000000,2000000,5000000].includes(+v))s.threshold=+v
 if(id==='giveClub'){origin=v;render();return}
 if(id==='receiveClub'){recipient=v;return}
 if(id==='assetKind'){assetType=v;protect='0';render();return}
 if(id==='chain'){protect=v;return}
 if(id==='assetChoice'||id==='packageCash')return
 if(id==='archivePlayer'){historyId=v;render();return}
 if(id.startsWith('rehabPlan-')){if(!W.rehabPlan(s,s.roster.find(p=>p.id===+id.split('-')[1]),v))toast(T('ineligible'));await persist();render();return}
 if(id==='cadence'&&Inbox.cadences.includes(v)){s.reportCadence=v;await persist();render();return}
 if(id.startsWith('inbox-')){mailTags[id.slice(6)]=v;render();return}
 if(id==='mailType'){mailType=v;render();return}
 if(id==='mailPage'){mailPage=v;render();return}
 if(id==='mentor'||id==='individual'){
  const p=s.roster.find(a=>a.id===focus)
  if(p&&W.permitted(s,'bench'))p[id]=+v
 }
 if(id==='stagger0'||id==='stagger1'){
  if(W.permitted(s,'bench')){
   const ix=+id.at(-1);s.plan.stagger??=[0,0]
   s.plan.stagger[ix]=+v
   if(s.plan.stagger[1-ix]===+v)s.plan.stagger[1-ix]=0
  }
 }
 if(id==='ntTraining'&&!s.live)s.ntTraining=+v
 if(id==='ntAttack'&&!s.live)s.ntPlan.attack=+v
 if(id==='ntDef'&&!s.live)s.ntPlan.def=+v
 if(id==='language'){lang=v;localStorage.setItem('cmLang',v)}
 if(id==='L'){L=v;clubIndex=0;role=L==='U'?'coach':'gm'}
 if(id==='club')clubIndex=+v
 if(id==='role'){role=v;if(v==='national'&&!nat)nat='KR'}
 if(id==='nat')nat=v
 if(id==='mode')await S.refresh(v)
 if(id==='slot'){slot=+v;pointSlot=slot}
 if(id==='modfile'){if(e.target.files[0].size>1000000)throw Error('MOD');let raw=await e.target.files[0].text();extraMod(JSON.parse(raw));localStorage.setItem(modKey,raw);for(let i=mods.length-2;i>=0;i--)if(mods[i].manual)mods.splice(i,1)}
 if(id==='file'){
  const f=e.target.files[0]
  e.target.value=''
  if(!f||busy)return
  if(f.size>32*1024*1024)throw Error('File size')
  busy=true
  try{
   const n=s?S.active:slot
   const {state,relation}=await S.inspectImport(JSON.parse(await f.text()),n)
   const prior=S.slots.find(r=>r.slot===n)
   const incoming=state.role==='national'?state.nat:me(state).name
   const details=[incoming+' · '+state.year+' D'+(state.day+1)+' · r'+state.revision+' → #'+n]
   if(prior)details.push(prior.title+' · '+prior.day, T(({fork:'divergent',older:'olderFile',other:'otherCareer',legacy:'legacyFile'})[relation]||'overwrite'),T('safety'))
   if(!confirm(details.join('\n')))return
   const imported=W.upgrade(state)
   await S.save(imported,n,true);reset(imported);render()
  }finally{busy=false}
  return
 }
 if(['termType','protection','destination','extraGive2','extraTake2','extraGive3','extraTake3','send','moveOut','mult','years','option','take','give','pick','in','out'].includes(id))return
 if(id==='jobFilter'){jobFilter=v;staffPage=0}
 if(id==='regionFilter'){regionFilter=v;staffPage=0}
 if(id==='jersey'&&!W.renumber(s,s.roster.find(p=>p.id===focus),+v))toast(T('ineligible'))
 if(['noticeLead','delegate','limit'].includes(id)&&!W.assignRenewals(s,id,+v))toast(T('ineligible'))
 if(['region','age','roleFit','costMax','filter','pos'].includes(id))focus=0
 if(['region','age','roleFit','costMax'].includes(id))search[id]=v
 if(id==='routeKey'){routeKey=v;routeTeam=-1}
 if(id==='routeTeam')routeTeam=v==='all'?-1:+v
 if(id==='method')method=v
 if(id==='reviewer')lead=+v
 if(id==='filter')filter=v
 if(id==='pos')position=v
 if(id==='sort')scoutSort=v
 if(id==='worldLeague'){worldLeague=v;foreignClub=foreignSlot=0}
 if(id==='foreignClub'){foreignClub=+v;foreignSlot=0}
 if(id==='foreignSlot')foreignSlot=+v
 if(id==='peer'){rotation=+v;thirdId=''}
 if(id==='thirdTeam')thirdId=v
 if(id==='job')s.roster.find(p=>p.id===focus).role=+v
 if(id.startsWith('min-'))s.roster.find(x=>x.id===+id.slice(4)).minutes=clamp(+v,0,s.l==='US'?48:40)
 if(id.startsWith('plan-')){
 let m=tab==='match'?s.live:null,pl=m?m.plans[m.k]:s.role==='national'?s.ntPlan:s.plan
 pl[id.slice(5)]=isNaN(+v)?v:+v;if(m){running=false;Object.assign(m.nt?s.ntPlan:s.plan,pl)}
 }
 if(['load','training','price','sponsor'].includes(id))s[id]=id==='price'?Math.max(1,+v):+v
 if(s)await persist();render()
 }catch(err){console.error(err);saveNotice(err)}
}
addEventListener('visibilitychange',()=>{if(document.hidden&&s&&running){running=false;persist().catch(()=>{});if(tab==='match')render()}})
window.lucidDesktop?.onBeforeClose?.(()=>s?.live?persist():S.drain())
async function init(){try{await S.refresh();slot=seq(5,i=>i+1).find(n=>!S.slots.some(x=>x.slot===n))||1}catch(e){toast(T('invalid'));console.error(e)}render()}
init()

let jobFilter='all',regionFilter='all',staffPage=0
function office(){
 let roles=W.jobs,options=[[0,T('manual')]],members=roles.map((k,i)=>{
 let a=W.employee(s,i)
 if(a&&(i===0||i===3))options.push([i+1,T(k)+' · '+pn(a)])
 return line(T(k),a?pn(a)+' · Lv.'+a.grade+' · '+s.staffTerms[i]+' '+(s.staffTerms[i]===s.year?btn('extendStaff:'+i,T('renew')+' '+money(a.fee)):'')+btn('release:'+i,'×','',!!s.live):'—')
 }).join('')
 let list=W.staffPool.filter(a=>(jobFilter==='all'||a.job===+jobFilter)&&(regionFilter==='all'||regionFilter===a.region))
 let pages=Math.max(1,Math.ceil(list.length/16));staffPage=Math.min(pages-1,staffPage)
 const due=W.expiring(s)
 let management=college(s)?'':panel(T('delegate'),
 line(T('noticeLead'),sel('noticeLead',[[0,T('noticeDefault')],...options.slice(1)],s.noticeLead))+
 '<p class="dim">'+T('noticeHelp')+'</p>'+
 line(T('renew'),sel('delegate',options,s.delegate))+line(T('limit'),sel('limit',[3,5,7,10,15].map(x=>[x,'+'+x+'%']),s.limit))+
 line(T('stopOnLimit'),btn('stopOnLimit',s.stopOnLimit===false?'OFF':'ON',s.stopOnLimit===false?'':'on'))+
 line(T('approval'),btn('approval',s.approval?'ON':'OFF',s.approval?'on':''))+
 line(T('expiring')+'　'+due.length,btn('negotiate',T('negotiate'),'primary',!s.delegate||!!s.live||!due.length))+
 '<p class="dim">'+T('hint')+'</p>'+due.map(p=>line(pn(p)+(s.reserve.includes(p)?' · '+T('reserve'):'')+'<br>'+money(p.salary)+
 (p.review?' → '+money(p.review.rate*p.salary):p.held?' · '+T(p.held):p.defer===s.year?' · '+T('passOffer'):''),
 p.review?btn('approve:'+p.id,T('approve'),'primary',!!s.live)+btn('passOffer:'+p.id,T('passOffer'),'',!!s.live):
 btn('renew:'+p.id,T('renew')+' '+money(p.salary*(p.rfa||(p.option?1.03:1.08))),'',!!s.live))).join(''))
 return grid(panel(T('office')+'　'+money(cash(s)),members),management)+
 (s.approvals.length?panel(T('delegate')+' · '+T('history'),s.approvals.map(r=>line(r.year+' D'+r.day+' · '+pn({name:r.name,id:r.player}),pn(W.staffPool.find(a=>a.id===r.agent)||{name:'—'})+' · '+T(r.decision)+' +'+Math.round((r.rate-1)*100)+'%')).join(''),'short'):'')+panel(T('hire')+' · '+list.length,
 `<div class="tools">${sel('jobFilter',['all',...roles.map((k,i)=>[i,T(k)])],jobFilter)}${sel('regionFilter',['all',...[...new Set(W.staffPool.map(a=>a.region))].sort().map(k=>[k,country(k)])],regionFilter)}${btn('prev','←','',!staffPage)}${staffPage+1} / ${pages}${btn('more','→','',staffPage+1===pages)}</div>`+
 table(['name','region','role','Lv.','salary',''],list.slice(staffPage*16,staffPage*16+16).map(a=>[pn(a),country(a.region),T(roles[a.job]),a.grade,money(a.fee),btn('hire:'+a.id,W.employee(s,a.job)===a?'✓':T(W.employee(s,a.job)?'replace':'hire'),'',W.employee(s,a.job)===a||cash(s)<a.fee||!!s.live)])))
}
function ribbon(m){
 let e=m.events.at(-1)
 if(!e)return name(m.teams[m.ball])+'　•　'+T('attack')
 let k=['steal','block','foul'].includes(e.event)?1-e.a:e.a,p=m.players[k].find(x=>x.id===(k===e.a?e.who:e.def))
 return `<b style="border-color:${color(m.teams[k])}">#${p?.no??'–'}　${pn(p)}</b>　${T(e.event)}　${e.pts?'+'+e.pts+'　':''} <small>${p.stat.pts} PTS　${p.stat.orb+p.stat.drb} REB　${p.stat.ast} AST</small>`
}
function numbersMenu(p){
 let used=new Set([...s.roster,...s.reserve].filter(x=>x!==p).map(x=>x.no))
 return line(T('jersey'),sel('jersey',seq(100).filter(n=>!used.has(n)).map(n=>[n,'#'+n]),p.no))
}
function reportPage(){
 let rows=W.leaderboard(s).slice(0,50).map(({name,id,t,r})=>[pn({id,name}),nameClub(t),r[5],...[6,7,8,9].map(i=>(r[i]/r[5]).toFixed(1)),r[10]+'/'+r[11],r[12],r[13],r[15]+r[6]])
 let comp=s.cups.find(c=>!c.federation&&c.groups&&c.groups.some(g=>g.some(x=>x.id===s.nat)))
 let group=comp?.groups.find(g=>g.some(x=>x.id===s.nat))
 return seniorView()+(group?panel(T('qualify')+' · '+T(W.international[comp.c]),table(['team','W','L','PF','PA'],group.map(t=>[country(t.id),t.w,t.l,t.pf,t.pa]))):'')+panel(T('leaders'),table(['name','team','GP','PTS','REB','AST','MIN','FG','3PT','FT','Σ PTS'],rows),'short')+
 (s.leaders.length?panel(T('history'),s.leaders.map(([y,id,name,g,p])=>line(y+' · '+pn({id,name}),(p/g).toFixed(1)+' PTS')).join('')):'')
}
const nameClub=t=>name(t)


function comparison(list){
 let pinned=list.filter(p=>s.targets.includes(p.id))
 let group=(pinned.length?pinned:list).slice().sort((a,b)=>W.fit(s,b)-W.fit(s,a)).slice(0,5)
 const range=(p,key)=>{
  const lv=W.reportLevel(s,p)
  if(!lv)return '—'
  const radius=[0,10,5,2][lv],v=p[key]+Math.round((p.error||0)*radius/10)
  return clamp(v-radius)+'–'+clamp(v+radius)
 }
 return panel(T('compare')+'　'+(pinned.length?'★':'')+'　'+T('workload')+' '+s.scouts.length+'/'+(1+s.staff[0]),table(['name','fitScore','salary','roleFit','catch','pull','handle','pass','guard','drb','scout'],group.map(p=>{
  let pending=s.scouts.find(x=>x.id===p.id)
  return [btn('target:'+p.id,pos[p.pos]+' '+pn(p),'link'),W.fit(s,p),money(p.salary),candidateRoles(p).map(T).join(' · ')||'—',...['catch','pull','handle','pass','guard','drb'].map(k=>range(p,k)),pending?'D−'+(pending.due-s.day):estimate(s,p)[2]+'%']
 })))
}
function meetings(p){
 return line(T('meeting'),p.trial?T('pledgedMin')+' · '+p.trial.left+' GP / '+clock(p.trial.seconds):p.cooldown>0?'D−'+p.cooldown:btn('talk:'+p.id,T('meeting'),'',p.hurt>0)+btn('promise:'+p.id,T('pledgedMin'),'',p.hurt>0))+
 (p.ramp?line(T('safeCare'),[0,24,18,12][p.ramp]+' MIN'):'')
}
function scheduleStrip(){
 let n=s.role==='national'?Math.min(s.day,s.rounds):W.leagueDay(s)
 return '<section class="seasonStrip">'+line(T('regular')+'　'+n+' / '+s.rounds,T('urgent')+'　'+btn('tab:inbox',s.mail.filter(x=>Inbox.mailInfo(s,x).pending).length+' ↗','link'))+
 '<progress style="width:100%;accent-color:#09ac94" max="'+s.rounds+'" value="'+n+'"></progress>'+
 (s.role==='national'?'':line(T('depthPlan'),pos.map((v,i)=>btn('posneed:'+i,v+' '+W.eligible(s).filter(p=>p.pos===i).length,s.vacancies.includes(i)?'primary':'')).join(' ')))+'</section>'
}

function futureBudget(){
 return panel(T('commitments'),table(['season','roster','salary','secured','guarantee','tax','room'],W.commitments(s).map(r=>[r.year,r.players,money(r.base),money(r.guaranteed),money(r.dead),money(r.tax),money(r.space)]))+
 (college(s)?'':line(T('pendingBid'),money(W.reservedPay(s)))+s.pending.map(o=>line(pn(s.pool.find(p=>p.id===o.id)||{name:'—'}),money(o.price)+' · D'+o.due+btn('withdrawBid:'+o.id,T('withdrawBid')))).join('')+rulesCard()+[...s.encumbered,...s.draftAssets,...s.pickLog.slice(-6)].map(a=>line(T('draft')+' '+a.year+' · R'+a.round,(a.owner?name(s.teams.find(t=>t.id===a.owner)):'—')+(a.used?' ✓':'')+(a.protection?' · '+T('protection')+' '+a.protection:''))).join('')+s.moves.slice(0,6).map(x=>line(x.year+' D'+x.day,mapped(x.details)+'　'+T('draft')+' ×'+x.pick)).join('')))
}

function careerMove(){
 if(!college(s)||!W.graduates(s).length)return ''
 return panel(T('jobChange'),line(T('draft'),W.graduates(s).map(pn).join(' · '))+line(T('team'),sel('destination',W.list('US').map((t,i)=>[i,name(t)]),0))+btn('proJob',T('jobChange')))
}
function seasonsTable(p){
 return !p.seasons?.length?'':table(['season','team','GP','PTS','REB','AST'],p.seasons.map(x=>[x.year,esc(over('clubs',x.team,'name',x.teamName)),x.gp,x.pts,x.reb,x.ast]))
}
function campusArchive(){
 let a=s.priorCampus
 if(!a)return ''
 return panel(name(a)+' · '+T('college'),a.history.slice(0,6).map(h=>line(h.year,'#'+h.rank+'　'+h.w+' – '+h.l)).join('')+s.roster.filter(p=>a.students.includes(p.id)).map(p=>line(pn(p),btn('alum:'+p.id,T('history')))).join(''))
}
function recruitCard(p){
 if(!college(s)||p.age<18)return ''
 const rival=s.teams.find(t=>t.id===p.rival)
 return line(T('recruit')+' · '+money(1-s.recruitSpent),rival?name(rival):'—')+
 (p.committed?T('verbal'):p.rejected?T('declined'):btn('recruit:'+p.id,T(['contact','visit','aid'][p.contact||0])+' · $'+[.005,.025,.05][p.contact||0]+'M','primary'))
}

function analytics(m,k){
 const {zones,periods,loss,actions}=M.report(m,k)
 return grid(panel(T('shot'),table(['','FG','%'],zones.map(([made,n],i)=>[T(['paint','mid','3PT'][i]),made+'/'+n,n?(made*100/n).toFixed(1):'—']))+
 line(T('PTS'),Object.entries(periods).map(([q,p])=>'Q'+q+' · '+p).join('　'))+
 line(T('TO'),loss.map((n,i)=>T(['steal','violation','turnover'][i])+' '+n).join('　'))),
 panel(T('tactics'),table(['attack','def','eventsCount','PTS','TO'],Object.entries(actions).map(([key,r])=>{
  let [a,b]=key.split('-')
  return [T(['Pick & roll','Drive & kick','Motion','Post','Transition'][a]),T(['Drop','Switch','Blitz','Zone'][b]),r.n,r.pts,r.to]
 }))))
}
function cupResults(){
 return s.cups.filter(c=>c.stats).map(c=>{
  const top=Object.entries(c.stats).flatMap(([id,rows])=>rows.filter(r=>r[5]).map(r=>({id,r}))).sort((a,b)=>b.r[6]-a.r[6]).slice(0,10)
  if(!top.length)return ''
  const title=c.kind==='cup'?T(W.cups[c.c]):seniorLabel(c,lang)
  return panel(title+' · '+T('leaders'),table(['team','name','GP','PTS','REB','AST'],top.map(({id,r})=>[c.kind==='national'?country(id):esc(over('clubs',id,'name',c.names[id])),pn({id:r[0],name:r[1]}),...r.slice(5,9)])))
 }).join('')
}

function terms(p){
 return (p.contractType&&p.contractType!=='standard'?line(T(p.contractType),p.untilDay?'D'+p.untilDay:p.allowance+' GP'):'')+
 table(['season','salary','secured'],seq(p.years,i=>[s.year+i,p.newOff&&!i?'—':money(W.annual(p,i)),money(W.guaranteed(p,i))]))+
 (p.rfa?line(T('matchOffer'),money(p.rfa*p.salary)):p.option?btn('exercise:'+p.id,T('exercise'),'',p.years!==1):'')
}
function studentCard(p){
 return line(T('eligibility'),p.grade+' / '+p.eligible+' · '+T('academic')+' '+p.academic+(p.wait?' · '+p.wait+'D':''))+
 line(T('aid'),money(p.salary))+nilCard(p)+
 (s.phase==='off'&&!p.reserve&&!p.newOff?
 (p.transferTo?name(s.teams.find(t=>t.id===p.transferTo)):p.eligible>1&&!p.declared?btn('transfer:'+p.id,T('portal'))+(p.request?btn('retain:'+p.id,T('retain')+' $0.03M'):''):'')+
 (p.combine?.year===s.year?line(T('combine'),p.combine.score):p.declared||p.eligible===1?btn('combine:'+p.id,T('combine')):''):'')
}
function admissions(){
 const f=W.funding(s)
 return panel(T('eligibility'),line(T('aid')+' '+f.count+'/15',money(f.school)+' / '+money(cap(s))+' · NIL '+money(f.outside))+
 line(T('graduation'),pos.map((k,j)=>k+' ×'+s.roster.filter(p=>p.pos===j&&(p.eligible<=1||p.declared||p.transferTo)).length).join(' · '))+
 (s.selection?line(T('qualify'),s.selection.seed?'A #'+s.selection.seed+(s.selection.automatic.includes(s.teamId)?' ✓':''):s.selection.nit?'B #'+s.selection.nit:'—'):'')+
 s.transfers.slice(0,5).map(x=>line(x.year+' · '+pn(x),name(W.list('U').find(t=>t.id===x.team)))).join(''))
}
function scouting(){
 const n=next(s)
 if(!n?.pair)return ''
 const t=n.pair[1-n.k],r=W.squad(t,s.l,s.year).players
 const top=k=>r.slice().sort((a,b)=>b[k]-a[k])[0]
 return panel(T('opponent')+' · '+name(t),['handle','catch','screen','drb'].map(k=>line(T(k),pn(top(k))+' · '+meter(top(k)[k]))).join(''))
}
function matchups(m,k){
 const own=m.events.filter(e=>e.a===k),opp=m.events.filter(e=>e.a!==k)
 const total=events=>events.length+' · '+sum(events,e=>e.pts)+' PTS'
 let pairs=new Map()
 for(const e of own)if(e.screenId){
  const ids=[e.handlerId,e.screenId].map(id=>pn(m.players[k].find(x=>x.id===id))).join(' × ')
  if(!pairs.has(ids))pairs.set(ids,[])
  pairs.get(ids).push(e)
 }
 return panel(T('Pick & roll')+' · '+T('eventsCount')+' / PTS',[...pairs].sort((a,b)=>b[1].length-a[1].length).slice(0,4).map(([id,events])=>line(id,total(events))).join('')+line(T('mismatch'),total(own.filter(e=>e.mismatch)))+line(T('orb')+' / '+T('counterRush'),own.filter(e=>e.rebound?.[0]===k).length+' / '+total(opp.filter(e=>e.rush))))
}
function careerBoard(){
 const b=s.profile
 return panel(T('reputation')+' · '+b.rep+' / '+T('contract')+' '+b.until,(s.phase==='off'?(b.offers||[]).map(id=>line(name((s.upper||s.teams).find(t=>t.id===id)),btn('changeTeam:'+id,T('changeTeam')))).join(''):'')+
 table(['season','team','#','board','fans','academic','national','★'],b.years.slice(0,25).map(x=>[x.year,x.national?country(x.team):name({id:x.team,name:x.name}),x.national?x.w+' W · '+x.l+' L':(x.tier?'D'+x.tier+' · ':'')+x.rank+'/'+x.target+(x.move?' · '+T(x.move):''),x.board,x.fans,x.academic||'—',x.caps,x.awards])))
}
let worldLeague='',foreignClub=0,foreignSlot=0
function worldView(){
 const keys=Object.keys(s.world)
 if(!keys.length)return ''
 const l=keys.includes(worldLeague)?worldLeague:keys[0]
 const g=s.world[l],leaders=W.worldTable(s,l)
 return panel(T('takeLeague'),line(league(l),T('detailed')+' · '+(g.detailed||0)+' GP')+(!s.career.clubJob&&!college(s)?line(name(leaders.find(t=>t.i===foreignClub)||leaders[0]),btn('takeLeague',T('changeTeam')+' · '+T('off'),'primary',s.phase!=='off')):''))+foreignCard(l,g,leaders)+panel(T('worldTable')+' · '+g.round,line(T('league'),sel('worldLeague',keys.map(k=>[k,league(k)]),l))+
 table(['#','team','W','L','PF','PA','name','PTS'],leaders.map((t,i)=>{
  const pts=g.rows[t.i].slice(5),best=Math.max(...pts),p=W.squad(t,l,s.year).players[pts.indexOf(best)]
  return [i+1,name(t),t.w,t.l,t.pf,t.pa,p?pn(p):'—',best]
 }))+(g.splits||[]).map(a=>line(pn(a),a.gp+' GP · '+a.pts+' PTS')).join(''),'short')
}
function rulesCard(){
 const b=W.limits(s.year),r=W.krBudget(s)
 const exact=n=>'$'+n.toLocaleString(locale(),{maximumFractionDigits:3})+'M'
 const won=n=>'₩'+Math.round(n*1400*1e6).toLocaleString(locale())
 return line('26F · '+s.year,T(s.year>2026?'projected':'simRules'))+
 (s.l==='US'?line(T('cap')+' / '+T('tax'),exact(b.cap)+' / '+exact(b.tax))+
 line(T('apron')+' 1 / 2',exact(b.first)+' / '+exact(b.second))+
 line('MLE · '+T('standard')+' / '+T('tax')+' / '+T('room'),[b.standard,b.taxpayer,b.room].map(exact).join(' · '))+
 (s.exception?line('MLE · '+T(s.exception),exact(s.usedException)+' / '+exact(b[s.exception]))+line(T('hardLimit'),exact(s.hardLimit)):''):
 s.l==='KR'?line(T('krRules'),'USD 1 = ₩1,400')+
 line(T('domestic'),won(r.domestic)+' / '+won(b.domestic))+
 line(T('imports')+' · '+r.imports+'/2',exact(r.foreign)+' / '+exact(b.foreign))+
 line(T('individual'),exact(r.individual)+' / '+exact(b.individual))+
 line(T('asianSlot'),exact(r.asian)+' / '+exact(b.asian)):'')
}
function nilCard(p){
 const o=W.nilOffer(s,p)
 if(!o)return ''
 const action=o.stage==='proposal'?'nilAccept':o.stage
 const label=['fileNIL','nilAccept','appearance'].includes(action)&&s.phase==='regular'?btn(action+':'+p.id,T(action),'primary',action==='appearance'&&!!p.hurt):T(o.stage)
 return line('NIL · '+esc(W.arenas[o.sponsor]),'$'+o.amount.toLocaleString(locale())+' · '+label)+
 line(T('nilPaid'),'$'+(p.nilIncome||0).toLocaleString(locale())+(o.due&&!o.paid&&o.stage!=='lapsed'?' · D'+(o.due+1):''))
}
function foreignCard(l,g,teams){
 const t=teams.find(t=>t.i===foreignClub)||teams[0]
 const group=W.squad(t,l,s.year).players.slice(0,10)
 const split=g.splits?.find(a=>a.club===t.i)
 const j=foreignSlot===10&&split?10:group[foreignSlot]?foreignSlot:0
 const p=j===10?split:group[j]
 const stats=W.foreignLog(s,l,t.i,j===10?6:j,j===10)
 const target=s.pool.find(x=>x.id===p.id&&x.foreignClub)
 return panel(T('foreignScout'),line(league(l),sel('foreignClub',teams.map(x=>[x.i,name(x)]),t.i))+
 line(T('name'),sel('foreignSlot',[...group.map((x,k)=>[k,pos[x.pos]+' · '+pn(x)]),...(split?[[10,pn(split)+' ↗']]:[])],j))+
 (target?line(T('abroad'),btn('target:'+p.id,T('scout'),'primary')):'')+
 line('Σ · '+stats.length+' GP',['pts','reb','ast'].map(k=>sum(stats,v=>v[k])+' '+k.toUpperCase()).join(' · '))+
 table(['#','team','PF','PA','MIN','PTS','REB','AST','FG','3PT','FT'],stats.slice().reverse().map(v=>[v.d,name(v.opp===-1?me(s):teams.find(x=>x.i===v.opp)),v.pf,v.pa,v.min,v.pts,v.reb,v.ast,v.fg+'/'+v.fga,v.tp,v.ft])),'short')
}

function restricted(k){
 if(['activate','recall','sendDown','addLeg','submitPackage','takeAI','editAI','passAI','agreeTrade','denyTrade','withdrawBid','autoPick','passPick','buySwap','negotiate','approve','passOffer','approval','stopOnLimit','waive','sign','renew','offer','exercise','swap'].includes(k))return !W.permitted(s,'market')
 if(['extendStaff','staff','hire','release','facility'].includes(k))return !W.permitted(s,'budget')
 if(['sub','timeout','startFive','close','auto','shift','captain'].includes(k))return !W.permitted(s,'bench')
 return false
}
function lockedInput(k){
 if(['threshold','price','sponsor'].includes(k))return !W.permitted(s,'budget')
 if(['noticeLead','delegate','limit'].includes(k))return !W.permitted(s,'market')
 if(/^(min-|plan-|stagger|individual|mentor|job$|training$|load$)/.test(k))return !W.permitted(s,'bench')
 return false
}
function splitCard(p){
 const keys={league:'regular',national:'national',cup:'cup',legacy:'legacy',playoffs:'playoffs'}
 const rows=Object.entries(p.splits||{}).map(([kind,x])=>[T(keys[kind]),x.gp,x.pts,x.reb,x.ast,clock(x.sec)])
 return rows.length?'<details open><summary>'+T('split')+'</summary>'+table(['','GP','PTS','REB','AST','MIN'],rows)+'</details>':''
}
function development(p){
 if(!W.permitted(s,'bench'))return ''
 const seniors=s.roster.filter(v=>v.age>=p.age+3)
 const segments=college(s)?4:8
 return '<details open><summary>'+T('workout')+' · '+T('shift')+'</summary>'+
 line(T('workout'),opts('individual',['auto','3PT','DEF','AST','REB'],p.individual||0))+
 line(T('captain'),btn('captain:'+p.id,s.captain===p.id?'★':'☆'))+
 line(T('mentor'),sel('mentor',[[0,'—'],...seniors.map(q=>[q.id,pn(q)])],p.mentor||0))+
 '<div class="tools shift">'+seq(segments,i=>btn('shift:'+i,(college(s)?'H':'Q')+(1+(i>>1))+(i%2?'b':'a'),(p.shifts||0)&(1<<i)?'on':'')).join('')+'</div></details>'
}
function staggerCard(r){
 const opts=[[0,'—'],...r.map(p=>[p.id,pn(p)])]
 return panel(T('shift'),line('A / B',sel('stagger0',opts,s.plan.stagger?.[0]||0)+sel('stagger1',opts,s.plan.stagger?.[1]||0)))
}

function draftPanel(){
 if(college(s)||s.role==='national')return ''
 const d=s.draft||s.draftHistory?.[0]
 if(!d)return ''
 const next=d.order[d.cursor],own=next?.owner===s.teamId
 const club=id=>{const t=s.teams.find(t=>t.id===id);return t?name(t):'—'}
 const picks=next?line('#'+(d.cursor+1)+' · '+club(next.owner),own?
 btn('draftList',T('draft'),'primary')+btn('autoPick',T('autoPick'))+btn('passPick',T('passPick')):
 btn('pickStep',T('onePick'))+btn('untilPick',T('myTurn'),'primary')):''
 return panel(T('draftRoom')+' · '+d.year,picks+
 '<details><summary>'+T('history')+' · '+d.order.filter(x=>x.done).length+'/'+d.order.length+'</summary>'+
 table(['#','team','→','name'],d.order.map((x,i)=>[i+1,club(x.origin),club(x.owner),x.player?pn({id:x.player,name:x.name||s.roster.find(p=>p.id===x.player)?.name||'—'}):x.done?T('passPick'):'…']))+'</details>')
}

let contractRequest=0
let proposal=[],origin='',recipient='',assetType='player',protect='0',historyId=''
function tradeLeg(x){
 const t=s.teams.find(t=>t.id===x.from),other=s.teams.find(t=>t.id===x.to)
 const body=x.kind==='cash'?money(x.amount):x.kind==='pick'?pickLabel(x)+(x.protect?.length?' · '+T('protection')+' '+x.protect.join(' → ')+' → 0':''):pn(W.packageRoster(s,t).find(p=>p.id===x.id)||{id:x.id,name:x.label||String(x.id)})
 return name(t)+' → '+name(other)+'<br><b>'+body+'</b>'
}
function pickLabel(x){
 return name(s.teams.find(t=>t.id===x.origin))+' · '+(x.year+1)+' R'+x.round
}
function desk(){
 const rule=W.draftRules(s)
 const clubs=s.teams.map(t=>[t.id,name(t)])
 const t=s.teams.find(t=>t.id===origin)||me(s)
 const options=clubs.filter(([id])=>id!==t.id)
 const assets=assetType==='player'?W.packageRoster(s,t).map(p=>[p.id,pn(p)+' · '+p.rating+' · '+money(p.salary)]):
  assetType==='pick'?W.tradablePicks(s,t.id).map((x,j)=>[j,pickLabel(x)]):[]
 const selected=options.some(x=>x[0]===recipient)?recipient:options[0][0]
 const content=line(T('team'),sel('giveClub',clubs,t.id)+' → '+sel('receiveClub',options,selected))+
 line(T('trade'),sel('assetKind',[['player',T('name')],['cash',T('cash')],...(rule.rounds?[['pick',T('draft')]]:[])],assetType))+
 line(assetType==='cash'?'$ M':T('offerPart'),assetType==='cash'?'<input id="packageCash" type="number" min=".001" step=".001" value=".25">':sel('assetChoice',assets,assets[0]?.[0]))+
 (assetType==='pick'?line(T('protection'),sel('chain',['0','3','5','10','5,3','10,5','10,3'].map(v=>[v,v==='0'?'—':v.split(',').join(' → ')+' → 0']),protect)):'')+
 btn('addLeg','＋ '+T('offerPart'),'',assetType!=='cash'&&!assets.length)+proposal.map((x,i)=>line(tradeLeg(x),btn('removeLeg:'+i,'×'))).join('')+
 (proposal.length?line(T(W.packageDeal(s,proposal,false)),btn('submitPackage',T('trade'),'primary')+btn('clearPackage','↺')):'')
 const offers=s.offers.filter(o=>o.year===s.year).map(o=>line(mapped(o.details)+(o.legs.some(x=>x.kind==='cash')?' + '+money(o.legs.find(x=>x.kind==='cash').amount):''),
 o.result==='pendingBid'&&s.phase==='regular'&&s.day<o.due?'D−'+(o.due-s.day)+btn('takeAI:'+o.uid,T('approve'),'primary')+btn('editAI:'+o.uid,T('counter'))+btn('passAI:'+o.uid,'×'):T(o.result==='pendingBid'?'lapsed':o.result))).join('')
 const list=s.rightsBook.map(x=>line(pickLabel(x),name(s.teams.find(t=>t.id===x.owner))+' · '+[...x.protect,0].join(' → '))).join('')
 return (offers?panel(T('aiOffer'),offers,'short'):'')+panel(T('tradeDesk'),content+(list?'<details><summary>'+T('draft')+'</summary>'+list+'</details>':''))
}
function playerHistory(p){
 const b=W.passport(s,p)
 if(!b.games.length&&!b.stops.length&&!b.caps)return ''
 const clubLabel=(id,l)=>['N','U16','U17','U18','U19','U20'].includes(l)?country(id):esc(over('clubs',id,'name',s.teams.find(t=>t.id===id)?.name||(W.leagues[l]?W.list(l).find(t=>t.id===id)?.name:null)||id))
 return '<details><summary>'+T('journey')+' · '+T('national')+' '+b.caps+'</summary>'+
 b.stops.map(([y,d,l,id,event])=>line(y+' D'+d+' · '+T(event),clubLabel(id,l))).join('')+
 table(['season','team','GP','PTS','REB','AST'],b.games.map(([y,l,t,...r])=>[y,clubLabel(t,l)+' · '+(l==='N'?T('national'):l),...r]))+'</details>'
}
function recordsPanel(){
 const records=Object.entries(s.passports).filter(([,b])=>b.caps||b.games.length||b.stops.length).sort((a,b)=>b[1].caps-a[1].caps||a[1].name.localeCompare(b[1].name))
 if(!records.length)return ''
 const id=records.find(x=>x[0]===historyId)?.[0]||records[0][0]
 const live=[...s.roster,...s.reserve,...s.pool].find(x=>String(x.id)===id)
 return panel(T('journey'),sel('archivePlayer',records.map(([k,b])=>[k,pn({id:+k,name:b.name})+' · '+b.nation]),id)+playerHistory(live||{id}))
}
function room(p){
 const peers=s.roster.filter(q=>q!==p).sort((a,b)=>W.bond(s,p,a)-W.bond(s,p,b))
 const used=p.supportDay===s.year+'/'+s.day
 return '<details><summary>'+T('relationships')+' · '+(p.chemistry||'—')+'</summary>'+
 line(T('adapt')+' · '+W.language(s).toUpperCase()+' '+W.fluency(s,p)+'%',btn('tutor:'+p.id,T('tutor')+(p.tutor?' ✓':''),p.tutor?'on':'',used||W.fluency(s,p)>=100))+
 peers.map(q=>line(pn(q)+' · '+W.bond(s,p,q),btn('mediate:'+q.id,T('mediate'),'',used))).join('')+'</details>'
}
function rehabCard(p){
 const r=p.injury
 if(!r)return p.priorInjury?' · '+T(p.priorInjury.site)+(p.risk?' ⚠ '+p.risk:''):''
 return '<br>'+T(r.site)+' · '+r.grade+' · '+T(r.phase)+'<br>'+sel('rehabPlan-'+p.id,['standardPlan','mobility','strengthPlan','skill'].map((k,i)=>{
 const value=['standard','mobility','strength','skill'][i]
 return [value,T(k)+(value===W.recommended(r.site)?' ★':'')]
 }),r.plan)
}
function sentimentPanel(){
 const f=s.fanBase
 return '<details><summary>'+T('sentiment')+' · '+W.loyalty(s)+'/100</summary>'+
 ['local','core','results','trust'].map(k=>line(T('fan_'+k),meter(f[k]))).join('')+
 line(T('pledge'),'✓ '+f.kept+' / × '+f.broken)+
 (f.years.length?table(['season','fan_local','fan_core','fan_results','fan_trust'],f.years.map(o=>[o.year,o.local,o.core,o.results,o.trust])):'')+'</details>'
}
function rulesPanel(){
 if(college(s)||s.role==='national')return ''
 const d=W.draftRules(s)
 return line(T('draft')+' · '+(s.year+1),T(d.system)+(d.rounds?' · R1–'+d.rounds+' · '+d.age+'+':''))
}
function resetProposal(){origin=recipient='';proposal=[];assetType='player';protect='0'}

// The launcher provides a read-only, mode-scoped feed. Never treat a pending offer as a signed deal.
async function refreshContracts(explicit=false){
 if(!S.boot||!s?.career.clubJob||document.hidden||!explicit&&busy)return
 const career=s,id=++contractRequest
 let latest
 try{latest=await S.request('/api/court-support')}catch{return}
 if(career!==s||id!==contractRequest||!explicit&&busy)return
 if(latest&&(latest.edition!==s.edition||latest.format!=='lucid-support-coupons'||latest.version!==1||!Array.isArray(latest.coupons)))return
 const changed=JSON.stringify(feed)!==JSON.stringify(latest)
 feed=latest
 if(s.live){
  const ads=s.live.partners??=[]
  ads.splice(0,ads.length,...(s.live.nt?[]:W.activePartners(s,feed)))
  if(tab==='match'&&$('ad'))$('ad').innerHTML=boards(s.live)
 }
 if(!explicit&&changed&&tab==='finance')render()
}
if(S.boot){
 const channel=typeof BroadcastChannel==='function'?new BroadcastChannel('lgp-saves'):null
 if(channel)channel.onmessage=e=>{if(e.data?.slug==='sports-empire'&&e.data.mode===S.mode)refreshContracts()}
 addEventListener('focus',()=>refreshContracts())
 setInterval(()=>{if(['finance','match'].includes(tab))refreshContracts()},5000)
}

let selectedLeagues=[],share=30,discount=15,loanTeam=0,loanGames=6,pointSlot=0
function leagueButtons(current){
 const picked=current?s.detail:selectedLeagues
 const keys=current?Object.keys(s.world):Object.keys(W.leagues).filter(k=>k!==L&&k!=='U')
 return '<details><summary>'+T('detailed')+' · '+picked.filter(l=>keys.includes(l)).join(' / ')+'</summary>'+
 keys.map(l=>btn((current?'detail:':'initial:')+l,(picked.includes(l)?'✓ ':'＋ ')+league(l),picked.includes(l)?'primary':'',current&&(s.live||s.secondary===l))).join('')+'</details>'
}
function clubEntries(){
 if(!s.clubSeats||s.upper||college(s))return ''
 const events=s.cups.filter(c=>c.clubRoute)
 const rank=line(T('clubSlots'),'#'+s.clubSeats.rank)
 const rows=events.map(c=>{
  const index=s.cups.indexOf(c)
  const offer=c.c===2&&c.offers.includes(s.teamId)?line(T(W.cups[3]),btn('cupReserve:'+index,(c.opted?'✓ ':'＋ ')+T('clubReserve'),c.opted?'primary':'',!!c.round||!!s.live)):''
  const entries=c.registered.filter(id=>s.roster.some(p=>p.id===id&&!p.reserve))
  const registered=c.stage==='clubComplete'?'':'<details><summary>'+T('roster')+' · '+entries.length+'/15</summary><small>'+T('clubReplacement')+'</small><div>'+
   s.roster.filter(p=>!p.reserve).map(p=>btn('cupRoster:'+index+':'+p.id,(entries.includes(p.id)?'✓ ':'＋ ')+pn(p),entries.includes(p.id)?'primary':'',!!s.live)).join('')+'</div></details>'
  const g=c.groups?.find(g=>g.some(t=>t.id===s.teamId))
  const group=g?table(['team','W','L','PF','PA'],g.map(t=>[esc(over('clubs',t.id,'name',c.names?.[t.id]||c.field.find(a=>a.id===t.id)?.name||t.id)),t.w,t.l,t.pf,t.pa])):''
  const route=c.route==='clubReserve'?T('clubPrelim')+' → '+T(W.cups[3]):T(c.route)
  return line('<b>'+T(W.cups[c.c])+'</b> · '+route,T(c.stage)+' · '+(c.played||0)+' GP')+offer+registered+group
 }).join('')
 const history=(s.clubHistory||[]).map(c=>'<details><summary>'+c.year+' · '+T(W.cups[c.c])+' · '+c.played+' GP · ★ '+esc(c.winner)+'</summary>'+table(['name','GP','PTS','REB','AST'],c.lines.map(([id,n,...stats])=>[pn({id,name:n}),...stats]))+'</details>').join('')
 return '<h4>'+T('cup')+' · '+T('clubSeats')+'</h4>'+rank+(rows||'<p>'+T('clubMiss')+'</p>')+'<p>'+T('clubRule')+'</p>'+history
}
function association(){
 if(s.role==='national')return ''
 const l=W.secondLeague(s)
 const dual=s.secondary
 const extra=dual?W.dualTable(s):[]
 let content=leagueButtons(true)+clubEntries()
 if(W.openPyramid(s)){
  content+=line(T('pyramid'),btn('pyramid',(s.pyramid?'✓ ':'＋ ')+T('pyramidRule'),s.pyramid?'primary':'',!!s.day||!!s.second||!!s.upper||s.live))
  if(s.upper)content+='<p>'+T('lowerYear')+'</p>'
 }
 if(!college(s)&&!s.upper)content+='<p>'+T('clubRegionRule')+'</p>'
 if(l)content+=line(T('dual')+' · '+league(l),btn('dual',(dual?'✓ ':'＋ ')+T('opening'),dual?'primary':'',!!s.day||!!s.live||!!s.extra?.local))
 if(dual){
  content+='<details><summary>'+T('roster')+' · '+league(l)+' · '+s.extra.registered.length+'/15 · D'+(s.extra.filed+1)+'</summary>'+
   [...s.roster,...s.reserve].filter(p=>!p.reserve).map(p=>btn('regExtra:'+p.id,(s.extra.registered.includes(p.id)?'✓ ':'＋ ')+pn(p),'',!!s.extra.log.length||!!s.live)).join('')+'</details>'+
   table(['#','team','W','L','PF','PA'],extra.map((t,i)=>[i+1,(t.id===s.teamId?'◆ ':'')+name(t),t.w,t.l,t.pf,t.pa]))
 }
 if(s.mobility.length)content+=table(['season','league','promoted','relegated'],s.mobility.slice(0,15).map(x=>[x.year,esc(x.l),esc(x.promoted),esc(x.relegated)]))
 return panel(T('detailed'),content)
}
function assignments(){
 if(college(s)||s.upper)return ''
 const opts=seq(8,i=>[i,'#'+(i+1)])
 const list=[...s.roster,...s.reserve].filter(p=>!p.reserve&&(p.age<=24||p.loan)).sort((a,b)=>Number(!!b.loan)-Number(!!a.loan))
 const body=list.map(p=>line(pn(p)+' · '+p.age+(p.loan?' → #'+(p.loan.team+1)+' · '+p.loan.log.length+' GP · '+sum(p.loan.log,r=>r.pts)+' PTS · R'+p.loan.end:''),
  p.loan?btn('recall:'+p.id,s.reserve.includes(p)?T('reserve')+' ↩':T('recall'),'primary'):btn('sendDown:'+p.id,T('sendDown'),'',s.live||p.hurt||p.juniorDuty||s.phase!=='regular'||s.pathways?.played.reserve>=14))).join('')
 const rows=s.assignments.slice(0,30).map(a=>[a.year,pn(a),'#'+(a.team+1),'D'+(a.returned+1),a.log.length,...['min','pts','reb','ast'].map(k=>sum(a.log,r=>r[k]))])
 return panel(T('sendDown')+' / '+T('recall'),line(T('reserve')+' · R'+(s.pathways?.played.reserve||0)+'/14',sel('loanTeam',opts,loanTeam)+sel('loanGames',[3,6,14].map(n=>[n,n+' GP']),loanGames))+body+
 (rows.length?table(['season','name','team','recall','GP','MIN','PTS','REB','AST'],rows):''))
}
let youthYear=0
const youthTitle=c=>'U'+c.age+([17,19].includes(c.age)&&(!c.winner||c.sheets)?' '+T('jrWorld'):'')
function juniorReport(c){
 const names=Object.values(c.box)
 const results=c.results.map(([a,b,x,y],i)=>{
  const title=country(a)+' '+x+' – '+y+' '+country(b),pair=c.sheets?.[i]
  if(!pair)return line(country(a)+' / '+country(b),x+' – '+y)
  return '<details><summary>'+title+'</summary>'+pair.map((team,j)=>'<b>'+country(j?b:a)+'</b>'+
   table(['name','','MIN','PTS','REB','AST'],team.map(([id,sec,...score])=>[pn(c.box[id]),pos[c.box[id].pos],(sec/60).toFixed(1),...score]))).join('')+'</details>'
 }).join('')
 const squads=!c.sheets?table(['name','GP','PTS','REB','AST'],names.map(p=>[pn(p),p.gp,p.pts,p.reb,p.ast])):
 [...new Set(names.map(p=>p.nation))].sort((a,b)=>Number(b===c.nation)-Number(a===c.nation)).map(n=>{
  const players=names.filter(p=>p.nation===n).sort((a,b)=>b.sec-a.sec)
  const report=players.map(p=>{
   const note=p.sec<600?T('jrSample'):T('jrRate')+' · '+['pts','reb','ast'].map(k=>k.toUpperCase()+' '+(p[k]*2400/p.sec).toFixed(1)).join(' · ')
   return line(pn(p)+' · '+pos[p.pos]+' · OVR '+p.rating+'<br>'+T('jrOpp')+' · '+(p.gp?Math.round(p.opp/p.gp):'—'),note)
  }).join('')
  return '<details><summary>'+country(n)+' · '+T('roster')+' · '+players.length+'</summary>'+
   table(['name','','age','jrRole','GP','MIN','PTS','REB','AST'],players.map(p=>[pn(p),pos[p.pos],p.age,T('jrRole').split(' / ')[p.start?0:1],p.gp,(p.sec/60).toFixed(1),p.pts,p.reb,p.ast]))+
   '<details><summary>'+T('report')+'</summary>'+report+'</details></details>'
 }).join('')
 return '<details><summary>'+c.year+' · '+youthTitle(c)+' · '+country(c.nation)+'　★ '+country(c.winner)+'</summary>'+results+squads+'</details>'
}
function youthView(){
 const upcoming=s.juniors.filter(c=>!c.winner).map(c=>{
  const locked=!!c.roster
  return '<details><summary>'+youthTitle(c)+' · '+country(c.nation)+' · D'+(c.day+1)+' · '+T('priority')+' '+c.selected.length+'/12</summary>'+
   W.youthPool(s,c.age).map(p=>btn('youth:'+p.id+':'+c.age,(c.roster||c.selected).includes(p.id)?'✓ '+pn(p)+' · '+p.age:pn(p)+' · '+p.age+' · '+p.rating,'',locked||s.live)).join('')+'</details>'
 }).join('')
 const years=[...new Set(s.youthLog.map(c=>c.year))]
 const year=years.includes(youthYear)?youthYear:years[0]
 return panel(T('youthCup'),upcoming+(years.length?line(T('history'),sel('youthYear',years.map(y=>[y,y]),year)):'')+
  s.youthLog.filter(c=>c.year===year).map(juniorReport).join(''))
}
function finances26(){
 const a=s.tickets||W.passQuote(s,share,discount),can=W.permitted(s,'budget')&&!s.live
 const option=(id,values,v)=>sel(id,values.map(n=>[n,n+'%']),v)
 const sales=!a?'':panel(T('passes'),(!s.tickets?line(T('seatShare'),option('seatShare',[10,30,50,70],share))+line(T('discount'),option('discount',[5,15,25],discount)):'')+
 line(a.sold+' / '+a.seats+' × '+usd(a.unit),usd(a.total))+
 (s.tickets?line(T('passIncome')+' · '+a.played.length+'/'+a.days.length,usd(a.earned))+line(T('prepaid'),usd(a.total-a.earned-a.refund)):btn('sellPasses',T('passes')+' · '+T('opening'),'primary',!can||W.leagueDay(s)>0||s.phase!=='regular'))+
 (s.ticketHistory.length?table(['season','team','passes','passIncome','passRefund'],s.ticketHistory.slice(0,10).map(b=>[b.year,esc(b.team),b.sold,usd(b.earned),usd(b.refund)])):''))
 const approvals=panel(T('authorize'),line(T('threshold'),sel('threshold',[100000,200000,300000,500000,1000000,2000000,5000000].map(n=>[n,usd(n)]),s.threshold))+
 s.requests.slice(0,30).map(r=>line(T(r.key)+' · '+(r.key==='facility'?T(r.label):esc(r.label))+'<br>'+usd(r.amount)+' · '+r.year+' D'+(r.due+1),
 r.status==='awaiting'?btn('pay:'+r.id,T('approve'),'primary',!can)+btn('deny:'+r.id,T('rejectSupport'),'',!can):T(r.status))).join(''))
 return grid(sales,approvals)
}
function timeline(){
 const n=pointSlot||(s?S.active:S.points[0]?.slot||slot),rows=S.points.filter(r=>r.slot===n)
 return panel(T('restoreDate'),(S.historyError?'<p>'+T('historyError')+'</p>':'')+
 line(T('slot')+' '+sel('pointSlot',seq(5,i=>[i+1,'0'+(i+1)]),n),s?btn('checkpoint','＋ '+T('checkpoint')+' #'+S.active,'primary'):'')+
 rows.map(r=>line(esc(r.name)+' · '+r.year+' D'+(r.day+1)+' · '+T(r.phase)+'<br><small>'+new Date(r.time).toLocaleString(locale())+' · '+T(({auto:'weekly',manual:'checkpoint',season:'season',safety:'safety',conflict:'conflictCopy'})[r.kind])+' · '+esc(r.digest.slice(0,8))+'</small>',
 btn('rewind:'+r.id,T('restoreDate'))+btn('archiveSave:'+r.id,T('export'))+btn('erasePoint:'+r.id,'×'))).join(''),'short')
}
