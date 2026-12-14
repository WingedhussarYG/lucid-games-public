import * as W from './world.mjs'
import * as M from './match.mjs'
import * as S from './store.mjs'
import {langs,tr} from './i18n.mjs'
import {paint,floor} from './court.mjs'
const $=id=>document.getElementById(id),root=$('app'),{me,cap,cash,payroll,college,next,estimate}=W,{seq,sum,pos,clamp}=M
let lang=(S.boot?.prefs?.['sports-suite-language-v1']||localStorage.getItem('cmLang')||navigator.language).slice(0,2)
if(!langs.includes(lang))lang='en'
const mods=S.boot?.mods?.mods?.filter(x=>x.content)||[]
const textMod=x=>String(x).replace(/[<>&]/g,'')
function extraMod(file){
 if(file.format!=='lucid-mod'||file.schema!==1||!Array.isArray(file.permissions)||!file.games?.['court-manager']||!/^[a-z0-9-]{3,48}$/.test(file.id)||!/^\d+\.\d+\.\d+$/.test(file.version))throw Error('MOD')
 let content=file.games['court-manager']
 if(Object.keys(content).some(k=>!['clubs','people','leagues','text','minVersion','maxVersion'].includes(k)))throw Error('MOD')
 if(content.text&&!file.permissions.includes('text')||(content.clubs||content.people||content.leagues)&&!file.permissions.includes('names'))throw Error('MOD')
 for(let v of Object.values(content.clubs||{}))if(v.crest)throw Error('MOD')
 mods.push({id:file.id,version:file.version,content,manual:true})
}
const modKey='court-mod-'+S.edition
try{let previous=localStorage.getItem(modKey);if(previous)extraMod(JSON.parse(previous))}catch{}
function mapped(text){
 if(!mods.length||!s)return esc(text)
 for(let t of s.teams)if(text.includes(t.name))text=text.replaceAll(t.name,()=>over('clubs',t.id,'name',t.name))
 for(let p of [...s.roster,...s.reserve,...s.pool,...s.alumni])if(text.includes(p.name))text=text.replaceAll(p.name,()=>over('people',p.id,'name',p.name))
 return esc(text)
}
let s,tab='home',L='US',clubIndex=0,role='gm',nat='',slot=1,filter='all',position='all',focus=0,side=0,rotation=0,view=2,camera=0,speed=1,running=false,draw,af,backup,needSave=false,feed,toastTimer,lastEvent,scoutSort='rating'
const esc=x=>String(x??'').replace(/[&<>"']/g,c=>'&#'+c.charCodeAt(0)+';')
function over(section,id,field,base){let result=base
 for(let m of mods){let r=m.content[section]?.[id]
 if(S.edition==='private'&&field==='crest')continue
 let v=field==='name'?r?.names?.[lang]||r?.name:r?.[field]
 if(typeof v==='string'&&v.length<=220)result=v}
 return result}
const T=k=>{let v=tr(k,lang);for(let m of mods){let o=m.content.text?.[lang]?.[v];if(typeof o==='string')v=o}return esc(v)}
const name=t=>esc(over('clubs',t.id,'name',t.name)),pn=p=>esc(over('people',p.id,'name',p.name)),color=t=>{let c=over('clubs',t.id,'color',t.color);return /^#[0-9a-f]{6}$/i.test(c)?c:'#198b81'}
const country=k=>{try{return new Intl.DisplayNames([lang],{type:'region'}).of(k)}catch{return k}}
const league=l=>esc(over('leagues',l,'name',W.labels[l]))+' · '+(l==='U'?country('US'):l==='REG'?'REG':country(l==='TP'?'TW':l))
const money=v=>'$'+v.toFixed(2)+'M',clock=t=>Math.floor(t/60)+':'+String(t%60).padStart(2,'0')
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
const languages=()=>sel('language',langs.map((x,i)=>[x,['한국어','English','日本語','中文','Español','Deutsch','Français'][i]]),lang)
const brand=()=>`<div class="brand"><i>◉</i> COURT <em>MANAGER</em></div>`
const phase=()=>T(s.phase)+' • '+s.year+'–'+String(s.year+1).slice(-2)+' / D'+(s.day+1)
const careerList=()=>seq(5,i=>{let item=S.slots.find(x=>x.slot===i+1);return line('<b>0'+(i+1)+'</b>　'+(item?esc(item.title)+' <small>'+esc(item.day)+'</small>':'—'),(item?btn('load:'+ (i+1),T('continue')):'')+(s?btn('save:'+(i+1),T('save'),i+1===S.active?'primary':''):''))}).join('')
function setup(){
 let club=W.club(L,clubIndex)
 root.innerHTML=`<div class="setup"><header>${brand()}<span>${S.edition.toUpperCase()}　${languages()}</span></header>
 <div class="poster"><div><small>LUCID GAMES　 /　 BASKETBALL</small><h1>COURT<br><em>MANAGER</em></h1><div>20 PRO LEAGUES　/　REGIONAL　/　US COLLEGE</div></div><div id="wood"></div></div>
 ${grid(panel(T('new'),line(T('league'),sel('L',Object.keys(W.leagues).map(l=>[l,league(l)]),L))+line(T('role'),sel('role',L==='U'?['coach','director']:['gm','coach','owner','national'],role))+(role!=='national'?line(badge(club)+' '+T('team'),sel('club',W.list(L).map((t,j)=>[j,name(t)]),clubIndex)):'')+line(T('national'),sel('nat',[...(role==='national'?[]:[['','—']]),...W.nations.map(k=>[k,country(k)])],nat))+line(S.boot?T(S.mode):sel('mode',['player','sandbox'],S.mode),T('slot')+' '+sel('slot',seq(5,i=>i+1),slot))+btn('start',T('start')+'　→','primary wide')),panel(T('continue'),careerList()+fileInput()))}</div>`
 $('wood').append(floor(color(club),'#da6134','Court Manager'))
}
function fileInput(){return `<div class="tools">${btn('import',T('import'))}<input id="file" type="file" hidden accept=".json">${s?btn('export',T('export')):''}</div>`}
function competition(n){return !n?T('off'):n.nt?W.international[n.comp.c]+' '+(n.comp.field.length>n.comp.count?'Q':'')+n.comp.field.length:n.q.kind==='cup'?W.cups[n.comp.c]:n.q.kind==='playoffs'?(college(s)?n.comp.c?'Campus 32':'National 68':T('playoffs')):league(s.l)}
function fixture(){
 let n=next(s)
 if(!n)return panel(T('off'),s.honours.map(x=>line(x[0]==='national'?W.international[x[1]]:x[0]==='cup'?W.cups[x[1]]:T('playoffs'),mapped(x[2]))).join('')+btn('year',T('start')+' '+(s.year+1)+' →','primary wide'))
 let teams=n.pair
 return `<section class="fixture"><small>${T('next')}　/　${competition(n)}</small>
 <div class="versus">${teams?teams.map(t=>`<div>${badge(t)}<b>${name(t)}</b><small>${t.w??0} W　${t.l??0} L</small></div>`).join('<em>VS</em>'):'<b>'+competition(n)+'</b>'}</div>
 <div class="tools">${teams?btn('watch','▶　'+T(s.live?'continue':'watch'),'primary'):''}${btn('quick',T('quick'))}${btn('week',T('week'))}${btn('run',T('run'))}</div></section>`
}
function messages(limit=120){return s.mail.filter(x=>filter!=='urgent'||x.due&&!x.closed).slice(0,limit).map(o=>btn('mail:'+o.uid,`<small>D${o.day+1}　${o.due&&!o.closed?'◆ D−'+(o.due-s.day):''}</small><b>${T(o.key)}</b><span>${mapped(o.body)}</span>`,'message '+(o.read?'seen':''))).join('')}
function home(){
 let t=me(s),u=s.role==='national'
 return `<div class="stats">${stat('league',u?s.nat:'#'+(W.standings(s).indexOf(t)+1)+' / '+s.teams.length)}${stat('wins',u?s.results.filter(x=>x[3]).length:t.w+' – '+t.l)}${stat('board',s.board+'%')}${stat('fans',s.fans+'%')}${u?'':stat('cash',money(cash(s)))}</div>`+grid(fixture()+panel(T('roster'),u?ntTable():rosterTable(s.roster.filter(p=>p.start),true)),panel(T('inbox')+btn('tab:inbox','↗'),messages(5))+panel(T('news'),press()+s.news.slice(0,4).map(([k,v])=>line(T(k),mapped(v))).join('')))
}
function press(){return s.last&&s.spoke!==s.results.length?btn('press:1',T('praise'))+btn('press:2',T('demand')):''}
function rosterTable(players,mini=false){return table(['','name','OVR','MIN','PTS','REB','AST','fatigue',...(mini?[]:['age','salary','years','morale','injury'])],players.map(p=>[pos[p.pos],btn('player:'+p.id,pn(p),'link'),p.rating,p.minutes,...[p.stat.pts,p.stat.orb+p.stat.drb,p.stat.ast].map(v=>(v/(p.gp||1)).toFixed(1)),meter(p.fatigue),...(mini?[]:[p.age,money(p.salary),p.years,p.morale,p.hurt||'—'])]))}
function dossier(p){
 let u=college(s);if(!p)return ''
 return panel(pn(p)+'　'+pos[p.pos],`<div class="stats">${stat('OVR',p.rating)}${stat('cm',p.height+' / '+p.span)}${stat('age',p.age)}${stat('salary',money(p.salary))}${u?stat('academic',p.academic):stat('years',p.years)}</div><div class="ratings">${M.skills.map(k=>line(T(k),meter(p[k]))).join('')}</div>`+
 line(T('role'),opts('job',['Flex','Playmaker','Shooter','Cutter','Rim protector'],p.role))+
 (u?(p.eligible>1?btn('declare:'+p.id,T(p.declared?'withdraw':'declare')):''):btn('renew:'+p.id,T('renew'),'primary',p.years>1))+btn('dismiss',T('close')))
}
function tactics(m){
 let nt=m?.nt||s.role==='national',a=m?m.plans[m.k]:nt?s.ntPlan:s.plan,r=m?m.players[m.k]:nt?W.ntPool(s).filter(p=>s.call.includes(p.id)):s.roster
 let controls=Object.entries({attack:['Pick & roll','Drive & kick','Motion','Post','Transition'],def:['Drop','Switch','Blitz','Zone'],pace:['−','＝','＋'],crash:['−','＝','＋'],style:['Auto','Offence','Defence','Small','Big']}).map(([k,v])=>line(T(k),opts('plan-'+k,v,a[k]))).join('')+line(T('focus'),sel('plan-focus',[[0,'—'],...r.map(p=>[p.id,pn(p)])],a.focus))
 if(m)return controls
 return grid(panel(T('tactics'),controls+`<div id="diagram"></div>`),panel(T('style')+'　'+sum(r,p=>p.minutes)+' / '+(s.l==='US'&&!nt?240:200),nt?ntTable():table(['name','MIN','START','CLUTCH'],r.map(p=>[pos[p.pos]+' '+pn(p),`<input id="min-${p.id}" type="number" min="0" max="${s.l==='US'?48:40}" value="${p.minutes}">`,...['start','close'].map(k=>btn((k==='start'?'startFive':k)+':'+p.id,p[k]?'●':'○',p[k]?'on':''))]))))
}
function market(){
 let list=s.pool.filter(p=>(filter==='all'||filter===p.source||filter==='targets'&&s.targets.includes(p.id))&&(position==='all'||position===pos[p.pos]))
 list.sort((p,q)=>scoutSort==='rating'?sum(estimate(s,q).slice(0,2))-sum(estimate(s,p).slice(0,2)):p[scoutSort]-q[scoutSort])
 let p=s.pool.find(p=>p.id===focus)
 return panel(T('market')+'　'+s.roster.length+'/15　'+money(payroll(s))+' / '+money(cap(s))+'　'+T('draft')+' ×'+s.picks,
 `<div class="tools">${sel('filter',['all','targets',...new Set(s.pool.map(p=>p.source))],filter)}${sel('pos',['all',...pos],position)}${sel('sort',[['rating','OVR'],'age','salary'],scoutSort)}${college(s)?'':btn('tab:trade',T('trade'))}</div>`+
 (p?panel(pn(p)+'　'+T(p.source),`<div class="stats">${stat('OVR',estimate(s,p).slice(0,2).join('–'))}${stat('GP',p.games)}${stat('PTS',p.ppg)}${stat('academic',p.academic)}${stat('♥',p.interest)}</div>`+line(T('scout'),btn('scout:'+p.id,'$0.02M • 3D')+' '+(s.reports[p.id]?'D'+s.reports[p.id].day+' / Lv.'+s.reports[p.id].by:''))+line(money(p.salary),sel('mult',[[1,'100%'],[1.15,'115%'],[1.3,'130%']],1)+(college(s)?'':sel('years',[1,2,3,4],2)+' <label><input type="checkbox" id="option"> +1</label>')+btn('sign:'+p.id,T('contract'),'primary'))):'')+
 table(['','name','source','age','OVR','%','PTS','salary','scout',''],list.map(p=>[pos[p.pos],btn('target:'+p.id,pn(p),'link'),T(p.source),p.age,estimate(s,p).slice(0,2).join('–'),estimate(s,p)[2],p.ppg,money(p.salary),s.scouts.find(x=>x.id===p.id)?.due?('D'+s.scouts.find(x=>x.id===p.id).due):btn('scout:'+p.id,'＋'),btn('star:'+p.id,s.targets.includes(p.id)?'★':'☆')])) )
}
function trade(){
 let teams=s.teams.filter(t=>t.id!==s.teamId),t=teams[rotation]||teams[0],other=W.squad(t,s.l,s.year).players
 return panel(T('trade'),line(name(me(s)),sel('give',s.roster.map(p=>[p.id,pn(p)+' • '+p.rating]),0))+line(T('team'),sel('peer',teams.map((x,j)=>[j,name(x)]),rotation))+line(T('name'),sel('take',other.map((p,j)=>[j,pn(p)+' • '+p.rating]),0))+line(T('draft'),sel('pick',seq(s.picks+1),0))+btn('offer',T('trade'),'primary'))
}
function medical(){return grid(panel(T('training'),line(T('training'),opts('training',['rest','3PT','DEF','AST','REB'],s.training))+line(T('auto'),btn('auto',s.auto?'ON':'OFF'))+['scout','medical','coach'].map((k,j)=>line(T(k)+'　Lv.'+s.staff[j],btn('staff:'+j,'＋ $0.20M'))).join('')),panel(T('medical'),s.roster.map(p=>line(pn(p),p.hurt?'＋ '+p.hurt+' D '+btn('heal:'+p.id,'−1 D • $0.05M'):meter(p.fatigue))).join('')))}
function finance(){
 let t=me(s)
 return grid(panel(T('finance'),line(T('cash'),money(cash(s)))+line(T('cap'),money(payroll(s))+' / '+money(cap(s)))+line(T('price'),opts('price',['—','$15','$30','$45','$60'],s.price))+line(T('sponsor'),opts('sponsor',W.arenas.slice(0,4),s.sponsor))+Object.entries(t.facilities).map(([k,n])=>line(T(k)+'　Lv.'+n,btn('facility:'+k,'＋ '+money(n*.35)))).join('')+
 (s.career.clubJob?line('Sports Empire',btn('support','↻')+btn('dividend',T('dividend'),'primary',s.phase!=='off'))+coupons():'') ),panel(T('history'),s.ledger.map(([y,d,k,v])=>line(y+' D'+d+'　'+T(k),money(v))).join('')))
}
function coupons(){return (feed?.coupons||[]).filter(validCoupon).map(c=>line(money(c.amount/1e6),btn('claim:'+feed.coupons.indexOf(c),'✓')+btn('decline:'+feed.coupons.indexOf(c),'×'))).join('')}
function validCoupon(c){return s.career.clubJob&&c.game===s.gameId&&c.edition===S.edition&&c.mode===S.mode&&c.status==='pending'&&c.clubId===s.teamId&&c.slot===S.active&&c.currency==='USD'&&c.expiresWeek>=feed.issuer.week&&Number.isSafeInteger(c.amount)&&c.amount>0&&!s.parentSupport.receipts.some(v=>v.id===c.id)}
function ntTable(){return !s.nat?empty():table(['','name','OVR',''],W.ntPool(s).map(p=>[pos[p.pos],pn(p),p.rating,btn('call:'+p.id,s.call.includes(p.id)?'●':'○')]))}
function leaguePage(){
 return grid(panel(league(s.l),table(['#','team','W','L','PF','PA','±'],W.standings(s).map((t,i)=>[i+1,(t.id===s.teamId?'◆ ':'')+name(t),t.w,t.l,t.pf,t.pa,t.pf-t.pa])),'short'),panel(T('history'),s.history.map(h=>line(h.year+' #'+h.rank,h.honours.map(x=>mapped(x[2])).join(' · '))).join('')+s.alumni.slice(0,40).map(p=>line(pn(p),T(p.dest)+'　'+p.pts+' PTS')).join(''))+panel(T('season'),s.results.map(([d,t,x,w])=>line('D'+d+' • '+mapped(t),x+' '+(w?'W':'L'))).join(''),'short'))
}

function score(m){
 return `<div class="score">${[0,1].map(k=>`<div>${badge(m.teams[k])}<span>${name(m.teams[k])}<small>PF ${m.fouls[k]} ${m.fouls[k]>=m.r.bonus?'BONUS':''}　TO ${m.outs[k]} ${m.ball===k?'●':''}</small></span><b>${m.score[k]}</b></div>`).join(`<strong>${m.done?'FT':(m.q>m.r.periods?'OT'+(m.q-m.r.periods):(m.l==='U'?'H':'Q')+m.q)+' '+clock(m.left)}<small>${m.done?'':m.clock}</small></strong>`)}</div>`
}
function log(m,n=5){return m.events.slice(-n).reverse().map(e=>line(e.q+'　'+clock(e.left)+'　'+pn(m.players[e.a][e.five[e.a][e.i]]),T(e.event)+'　'+e.score.join(' – '))).join('')}
function box(m,k){return table(['name','MIN','PTS','FG','3PT','FT','REB','AST','STL','BLK','TO','PF','±'],m.players[k].map(p=>{let a=p.stat;return [pn(p),clock(a.sec),a.pts,a.fg+'/'+a.fga,a.tp+'/'+a.tpa,a.ft+'/'+a.fta,a.orb+a.drb,a.ast,a.stl,a.blk,a.to,a.pf,a.pm]}))}
function review(){let m=s.last;if(!m)return empty()
 return score(m)+panel(T('review'),m.teams.map((t,k)=>btn('side:'+k,name(t),side===k?'on':'')).join('')+box(m,side))+grid(panel(T('shot'),'<div id="diagram"></div>')+panel('NET ±',Object.entries(m.groups[side]).sort((a,b)=>b[1].sec-a[1].sec).slice(0,7).map(([ids,r])=>line(ids.split('-').map(j=>pn(m.players[side][j]).split(' ').pop()).join(' • '),clock(r.sec)+'　'+r.pm)).join('')),panel('PLAY BY PLAY',log(m,500),'short'))
}
function controls(m){
 let k=m.k
 return `<div class="tools">${btn('toggle',running?'Ⅱ '+T('pause'):'▶ '+T('continue'),'primary')}${btn('speed',speed+'×')}${btn('view',view===2?'3D':'2D')||''}${view===3?btn('camera',['Wide','Track','Baseline'][camera]):''}${btn('timeout',T('timeout'),'',!m.outs[k])}${btn('quick',T('quick'))}</div>`
}
function subs(m){
 let k=m.k,list=m.players[k]
 return line(sel('out',m.five[k].map((j,i)=>[i,'#'+(j+1)+' '+pn(list[j])+' • '+list[j].stat.pf+' PF']),0),sel('in',list.flatMap((p,j)=>m.five[k].includes(j)||p.hurt||p.stat.pf>=m.r.limit?[]:[[j,pn(p)+' '+Math.round(p.energy)+'%']]),''))+btn('sub',T('sub')+(m.dead?'':' • '+T('timeout')),'wide',!m.dead&&!m.outs[k])
}
function match(){
 let m=s.live;if(!m)return review()
 return `<div id="score">${score(m)}</div><div class="gamegrid"><div><div class="tv"><canvas id="court"></canvas><div class="ad">${W.arenas[(s.day+3)%16]}　 ·　 ${W.arenas[(s.day+7)%16]}</div></div><div id="controls">${controls(m)}</div><div id="events">${log(m,3)}</div></div><div>${panel(T('tactics'),tactics(m)+'<div id="subs">'+subs(m)+'</div>')}</div></div>`+panel(T('roster'),'<div id="box">'+box(m,m.k)+'</div>')
}
function recalc(){
 let m=s.live;if(!m||tab!=='match')return
 $('score').innerHTML=score(m);$('events').innerHTML=log(m,3);$('subs').innerHTML=subs(m);$('box').innerHTML=box(m,m.k)
}
function play(){
 let m=s.live,node=$('court')
 if(!node||!m)return
 function fallback(){running=false;view=2;render();toast('2D')}
 try{draw=paint(node,{...m,teams:m.teams.map(t=>({...t,color:color(t),name:over('clubs',t.id,'name',t.name)}))},view,camera);node.addEventListener('webglcontextlost',e=>{e.preventDefault();if(node.isConnected)fallback()});draw.draw(m.events.at(-1),.6)}catch(e){if(view===3){fallback();return}throw e}
 let start=0,e
 function loop(time){
 if(!running||tab!=='match'||m!==s.live)return
 if(!start){if(m.done){running=false;action('quick');return}start=time;e=M.step(m);if(m.events.length%10===0)persist()}
 let u=Math.min(1,(time-start)*speed/1800)
 draw.draw(e,u)
 if(u===1){recalc();start=0}
 af=requestAnimationFrame(loop)
 }
 if(running)af=requestAnimationFrame(loop)
}
function page(){
 let u=s.role==='national'
 switch(tab){
 case 'home':return home()
 case 'inbox':return panel(T('inbox'),sel('filter',['all','urgent'],filter)+btn('read',T('read'))+messages())
 case 'roster':return dossier(s.roster.find(x=>x.id===focus))+panel(T('roster')+'　'+s.roster.length+'/15',rosterTable(s.roster))+(s.reserve.length?panel(T('reserve'),line(T('roster'),sel('moveOut',s.roster.map(p=>[p.id,pn(p)+' · '+p.rating]),0))+s.reserve.map(p=>line(pos[p.pos]+'　'+pn(p)+' · '+p.rating+' · '+money(p.salary),btn('swap:'+p.id,'⇅'))).join('')):'')
 case 'tactics':return tactics()
 case 'market':return market()
 case 'trade':return trade()
 case 'medical':return medical()
 case 'finance':return finance()
 case 'league':return leaguePage()
 case 'national':return panel(T('national')+' • '+country(s.nat||'KR')+' '+s.call.length+'/12',btn('selectNT',T('auto'))+ntTable())
 case 'review':return review()
 case 'settings':return panel(T('settings')+'　'+S.edition+' · '+T(S.mode)+'　v0.9',careerList()+fileInput()+btn('undo',T('restore'),'',!backup)+btn('new',T('new'))+line('MOD',btn('mod','＋ JSON')+btn('clearMods','↺')+'<input id="modfile" type="file" hidden accept=".json">')+line('MOD',mods.map(x=>esc(x.id)+' '+esc(x.version)).join(', ')||'—'))
 case 'match':return match()
 }
}
function render(){
 cancelAnimationFrame(af);draw?.dispose();draw=null;document.documentElement.lang=lang
 if(!s){setup();return}
 let u=s.role==='national',tabs=['home','inbox',...(u?[]:['roster']),'tactics',...(u?[]:['market','medical','finance']),...(s.nat?['national']:[]),'league','review','settings']
 if(s.live)tabs.splice(2,0,'match')
 let t=me(s)
 root.innerHTML=`<div class="shell"><aside>${brand()}<div class="identity">${badge(t)}<strong>${u?country(s.nat):name(t)}<small>${T(s.role)}　•　${s.l}</small></strong></div><nav>${tabs.map((k,j)=>btn('tab:'+k,'<small>'+('0'+(j+1)).slice(-2)+'</small> '+(k==='match'?'● LIVE':T(k))+(k==='inbox'?'　'+s.mail.filter(o=>!o.read).length:''),tab===k?'active':'')).join('')}</nav><footer>LUCID GAMES　/　${S.edition.toUpperCase()}</footer></aside><main><header><div><small>${phase()}</small><h2>${tab==='match'?'LIVE　/　'+view+'D':T(tab)}</h2></div><div class="tools">${languages()}${btn('save:'+S.active,'↓ '+T('save')+' '+S.active)}${tab!=='home'&&tab!=='match'?btn('tab:home',T('next')+' →','primary'):''}</div></header>${page()}</main></div>`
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
async function persist(n=S.active){if(!s)return;try{s.mods=mods.map(m=>[m.id,m.version]);await S.save(s,n)}catch(e){toast(T('invalid'));console.error(e);throw e}}
function go(k){if(k!==tab){filter='all';focus=0}tab=k;running=false;scrollTo(0,0)}
function guard(n){return !S.slots.some(x=>x.slot===n)||confirm(T('overwrite')+' #'+n+'?')}
function reset(x){s=x;backup=feed=null;go('home');position=filter='all';focus=rotation=0}
function val(id){return $(id)?.value}
async function action(a){
 let [k,arg]=a.split(':'),j=Number(arg),p=s?.roster.find(x=>x.id===j),q=s?.pool.find(x=>x.id===j),m=s?.live,ok=true,dirty=false
 if(m&&['trade','sign','renew','offer','heal','call','selectNT','declare','year','undo'].includes(k)){toast(T('watch'));return}
 switch(k){
 case 'tab':if(tab==='match'&&s.live)dirty=true;go(arg);break
 case 'start':if(!guard(slot))return;reset(W.create(L,clubIndex,role,S.mode==='sandbox',crypto.getRandomValues(new Uint32Array(1))[0],nat));await persist(slot);break
 case 'load':reset(await S.load(j));break
 case 'save':if(j!==S.active&&!guard(j))return;await persist(j);toast(T('save')+' ✓');break
 case 'export':S.exportSave(s);return
 case 'mod':$('modfile').click();return
 case 'clearMods':localStorage.removeItem(modKey);for(let l=mods.length-1;l>=0;l--)if(mods[l].manual)mods.splice(l,1);dirty=true;break
 case 'import':$('file').click();return
 case 'new':await persist();reset(null);slot=1;break
 case 'undo':if(backup){reset(backup);dirty=true}break
 case 'mail':{let x=s.mail.find(o=>o.uid===j);x.read=true;go(x.tab);focus=x.id;dirty=true;break}
 case 'read':s.mail.forEach(x=>x.read=true);dirty=true;break
 case 'watch':W.begin(s);go('match');running=true;dirty=true;break
 case 'toggle':running=!running;if(!running){cancelAnimationFrame(af);recalc();$('controls').innerHTML=controls(m);await persist();return}break
 case 'speed':speed=speed===16?1:speed*2;$('controls').innerHTML=controls(m);return
 case 'view':view=5-view;break
 case 'camera':camera=(camera+1)%3;break
 case 'timeout':ok=M.timeout(m,m.k);running=false;dirty=true;break
 case 'sub':if(!m.dead)M.timeout(m,m.k);ok=M.substitute(m,m.k,+val('out'),+val('in'));running=false;dirty=true;break
 case 'quick':case 'week':case 'run':{
 running=false
 let limit=k==='quick'?1:k==='week'?5:300
 for(let i=0;i<limit&&s.queue.length;i++){
 let msg=s.msg;W.advance(s)
 if(s.auto){s.roster.filter(p=>p.years===1&&!college(s)).forEach(p=>W.renew(s,p));s.training=s.roster.some(p=>p.fatigue>55)?0:1}
 else if(s.mail.some(x=>x.uid>msg&&x.due&&!x.closed))break
 }
 go(tab==='match'?'review':'home');side=s.last?.k||0;backup=null;dirty=true;break}
 case 'year':W.rollover(s);go('home');dirty=true;break
 case 'player':case 'target':focus=j;break
 case 'dismiss':focus=0;break
 case 'startFive':case 'close':{let key=k==='startFive'?'start':'close';if(!p[key]&&s.roster.filter(x=>x[key]).length>=5){let old=s.roster.find(x=>x[key]&&x.pos===p.pos)||s.roster.filter(x=>x[key]).at(-1);old[key]=false}p[key]=!p[key];dirty=true;break}
 case 'renew':backup=structuredClone(s);ok=W.renew(s,p);dirty=true;break
 case 'swap':ok=W.swap(s,j,+val('moveOut'));dirty=ok;break
 case 'offer':backup=structuredClone(s);ok=W.trade(s,s.roster.find(p=>p.id===+val('give')),s.teams.filter(t=>t.id!==s.teamId)[rotation],+val('take'),+val('pick'));dirty=true;if(ok)go('roster');break
 case 'sign':backup=structuredClone(s);{let result=W.sign(s,q,+val('mult'),+val('years')||1,$('option')?.checked||false);toast(T(result));if(result==='signed')go('roster');dirty=true}break
 case 'declare':p.declared=!p.declared;dirty=true;break
 case 'scout':ok=W.observe(s,q);dirty=true;break
 case 'star':s.targets=s.targets.includes(j)?s.targets.filter(id=>id!==j):[...s.targets,j];dirty=true;break
 case 'auto':s.auto=!s.auto;dirty=true;break
 case 'heal':if(cash(s)>=.05&&p.hurt){p.hurt--;W.ledger(s,-.05,'medical');dirty=true}else ok=false;break
 case 'staff':if(cash(s)>=.2&&s.staff[j]<5){s.staff[j]++;W.ledger(s,-.2,'training');dirty=true}else ok=false;break
 case 'facility':{let f=me(s).facilities;if(f[arg]<6&&cash(s)>=.35*f[arg]){W.ledger(s,-.35*f[arg],arg);f[arg]++;dirty=true}else ok=false;break}
 case 'press':s.spoke=s.results.length;s.fans=clamp(s.fans+(j===1?1:3));s.board=clamp(s.board+(j===1?2:-1));for(let p of s.roster)p.morale=clamp(p.morale+(j===1?3:-2));s.news.unshift([j===1?'praise':'demand',T('fans')+' +'+(j===1?1:3)]);dirty=true;break
 case 'side':side=j;break
 case 'selectNT':W.selectNT(s);dirty=true;break
 case 'call':{let id=Number.isFinite(j)?j:arg;if(s.call.includes(id))s.call=s.call.filter(i=>i!==id);else if(s.call.length<12)s.call.push(id);else ok=false;dirty=true;break}
 case 'support':feed=S.boot?await S.request('/api/court-support'):null;if(!coupons())toast(T('empty'));break
 case 'claim':case 'decline':{let c=feed.coupons[j];if(validCoupon(c)){s.parentSupport.receipts.push({id:c.id,status:k==='claim'?'claimed':'declined',amount:c.amount,purpose:c.purpose});if(k==='claim')W.ledger(s,c.amount/1e6,'revenue');dirty=true}break}
 case 'dividend':{let list=s.parentSupport.dividends,amount=Math.floor(Math.max(0,cash(s)-payroll(s)*.1)*50000)
 if(amount>0&&s.career.clubJob&&s.phase==='off'&&!list.some(x=>x.season===s.year)){list.push({id:'dv-'+(S.edition==='public'?'pub':'prv')+'-'+s.careerId+'-'+s.year,kind:'dividend',amount,season:s.year,currency:'USD',edition:S.edition,game:s.gameId,mode:S.mode,clubId:s.teamId});W.ledger(s,-amount/1e6,'dividend');dirty=true}else ok=false;break}
 }
 if(!ok)toast(T('ineligible'))
 if(dirty)await persist()
 render()
}
let busy=false
root.onclick=async e=>{let a=e.target.closest('[data-a]')?.dataset.a;if(!a||busy)return;busy=true;try{await action(a)}catch(e){console.error(e);toast(T('invalid'))}finally{busy=false}}
root.onchange=async e=>{
 let {id,value:v}=e.target
 try{
 if(id==='language'){lang=v;localStorage.setItem('cmLang',v)}
 if(id==='L'){L=v;clubIndex=0;role=L==='U'?'coach':'gm'}
 if(id==='club')clubIndex=+v
 if(id==='role'){role=v;if(v==='national'&&!nat)nat='KR'}
 if(id==='nat')nat=v
 if(id==='mode')await S.refresh(v)
 if(id==='slot')slot=+v
 if(id==='modfile'){if(e.target.files[0].size>1000000)throw Error('MOD');let raw=await e.target.files[0].text();extraMod(JSON.parse(raw));localStorage.setItem(modKey,raw);for(let i=mods.length-2;i>=0;i--)if(mods[i].manual)mods.splice(i,1)}
 if(id==='file'){let obj=JSON.parse(await e.target.files[0].text());S.verify(obj);let n=s?S.active:slot;if(!guard(n))return;reset(obj);await persist(n)}
 if(['moveOut','mult','years','option','take','give','pick','in','out'].includes(id))return
 if(id==='filter')filter=v
 if(id==='pos')position=v
 if(id==='sort')scoutSort=v
 if(id==='peer')rotation=+v
 if(id==='job')s.roster.find(p=>p.id===focus).role=+v
 if(id.startsWith('min-'))s.roster.find(x=>x.id===+id.slice(4)).minutes=clamp(+v,0,s.l==='US'?48:40)
 if(id.startsWith('plan-')){
 let m=tab==='match'?s.live:null,pl=m?m.plans[m.k]:s.role==='national'?s.ntPlan:s.plan
 pl[id.slice(5)]=isNaN(+v)?v:+v;if(m){running=false;Object.assign(m.nt?s.ntPlan:s.plan,pl)}
 }
 if(['training','price','sponsor'].includes(id))s[id]=id==='price'?Math.max(1,+v):+v
 if(s)await persist();render()
 }catch(err){console.error(err);toast(T('invalid'))}
}
addEventListener('visibilitychange',()=>{if(document.hidden&&s&&running){running=false;persist().catch(()=>{});if(tab==='match')render()}})
window.lucidDesktop?.onBeforeClose?.(()=>s?.live?persist():S.drain())
async function init(){try{await S.refresh();slot=seq(5,i=>i+1).find(n=>!S.slots.some(x=>x.slot===n))||1}catch(e){toast(T('invalid'));console.error(e)}render()}
init()
