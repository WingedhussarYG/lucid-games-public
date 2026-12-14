import {seq,sum,clamp,random,roll,pos,skills,line,add,rules,game,plan,finish,winner} from './match.mjs'
import {pack,labels} from './pack.mjs'
export {labels}
export const leagues=Object.fromEntries(Object.entries(pack).map(([k,v])=>[k,v.length]))
const clubs=Object.values(pack).flat(), index=new Map(clubs.map(t=>[t.id,t]))
const internationalPool={},marketPool=[]
for(let t of clubs)for(let [i,p] of t.p.entries()){
 ;(internationalPool[p[6]]??=[]).push(p)
 if(i>=13)marketPool.push([t.id,p])
}
export const areas=['US CA PR BR AR MX CU DO BS PA UY CL VE CO VI NI','KR JP CN PH TW AU NZ IN IR LB JO QA SA AE KZ SY GU BH ID TH','ES DE FR IT GR TR LT RS IL GB SI HR ME BA MK PL GE CZ SK FI SE IS EE LV PT BE NL HU AT RO CY UA','AO SN NG EG ZA TN CI CM SS CV CD ML MA UG RW GN'].map(s=>s.split(' '))
export const nations=areas.flat(), cups=['Continental Prime','Union Trophy','Champions Shield','Europa Challenge','East Circuit','Asia Crown','Americas Crown'],international=['World Crown','Global Summer','Europe','Asia','Americas','Africa','Eastern Games']
export const arenas=['Northstar Capital','Kensei Industries','Valmont Group','Meridian Media','Atlas Cloud','Redwood Devices','Pioneer Market','Orbit Compute','Prairie Holdings','Silver Screen Global','Frontier Aerospace','Harborstone Equity','Rheinwerk Systems','Adler Mobility','Maison Aurelle','Crownbridge Capital']
const accents=['#06a891','#e55635','#4d80eb','#9e65d5','#ca8d14','#dd4677','#1679ad','#249659']
const first='Aven Remi Tavi Quin Miro Elian Jori Dario Callen Rion Zeno Arden Teo Levy Cael Olin Jinel Nilo Alto Sion Kian Alby Evin Haru Kaito Jovanil Ren Minu Ivo Nolan Ezra Milanoe'.split(' '),last='Vale Harlow Dellis Rayne Ito Arden Dalen Sorrel Rowe Caspar Dorn Voss Mercer Lumen Novak Keller Weiss Arlo Jin Moreno Silva Kimmar Choi Bae Cano Cruz Penn Reed Young Hart Okoro Adey Dae Alvessan Frost Itoff Hale Seo Arai Owen Storm Mann Bauer Neri Bell Fenn Hill Ward'.split(' ')
export function club(l,i){
 let row=pack[l][i]
 return {id:row.id,name:row.name,nation:row.n,league:l,conf:row.c,color:accents[(i+l.charCodeAt(0))%8],power:60+(i*41+(l.charCodeAt(1)||0))%17,w:0,l:0,pf:0,pa:0}
}
export function list(l){return seq(leagues[l],i=>club(l,i))}
export const me=s=>s.teams.find(t=>t.id===s.teamId),college=s=>s.l==='U',cap=s=>s.l==='US'?165:s.l==='U'?12:s.l==='KR'?5:12
export const payroll=s=>sum(s.roster,p=>p.salary),cash=s=>me(s).budget/1e6
export function ledger(s,v,key){me(s).budget+=Math.round(v*1e6);s.ledger.unshift([s.year,s.day,key,v]);s.ledger.length=Math.min(100,s.ledger.length)}
export function mail(s,key,body='',tab='inbox',due=0,id=0){
 let x={uid:++s.msg,key,body,day:s.day,year:s.year,tab,due,id,read:false,closed:false}
 s.mail.unshift(x);if(s.mail.length>120){let j=s.mail.findLastIndex(o=>o.closed||!o.due);if(j>=0)s.mail.splice(j,1)}
 return x
}
export function player(g,j,base,nation,age=22+roll(g,12),id=++g.uid){
 let k=j%5,v=clamp(base+roll(g,13)-6,39,94),height=184+k*5+roll(g,10)
 let p={id,name:first[roll(g,first.length)]+' '+last[roll(g,last.length)],nation,age,pos:k,height,span:height+roll(g,14),rating:v,ceiling:Math.min(98,v+roll(g,17)),usage:roll(g,40)+v-45,range:clamp(68-k*8+roll(g,31)-15),role:k===0?1:k===1?2:k===4?4:0,minutes:j<5?32:j<10?13:0,start:j<5,close:j<5,years:1+roll(g,4),salary:1,hurt:0,fatigue:roll(g,15),morale:70,stat:line(),gp:0}
 for(let a of skills)p[a]=clamp(v+roll(g,27)-13+(['guard','pass','handle','speed','pull','catch'].includes(a)?(2-k)*4:['box','rim','power','orb','drb','screen','post'].includes(a)?(k-2)*5:0))
 return p
}
function salary(s,p){return +Math.max(.02,cap(s)*Math.pow(p.rating/72,5)/16).toFixed(2)}
function initContract(s,p,j){p.salary=salary(s,p);p.minutes=j<5?(s.l==='US'?33:28):j<10?(s.l==='US'?15:12):0
 if(college(s)){p.grade=p.grade||1+roll(s,4);p.eligible=5-p.grade;p.age=17+p.grade;p.academic=60+roll(s,40);p.years=p.eligible;p.salary*=.62}
 return p}
function fromRecord(g,t,row,j,year){
 const [id,name,pos,height,age,grade,nation]=row
 let p=player(g,pos,t.power-(j>=5?6:0),nation,(age||21+roll(g,12))+year-2026,id)
 p.name=name;p.grade=grade;p.start=p.close=j<5;p.minutes=j<5?28:j<10?12:0
 if(height){p.span+=height-p.height;p.height=height}
 return p
}
export function squad(t,l,year,full=false){
 let g={seed:[...t.id].reduce((n,c)=>n*31+c.charCodeAt(0),2026)>>>0,uid:0}
 let rows=index.get(t.id)?.p||internationalPool[t.id]?.slice(0,16)||[]
 let players=(full?rows:rows.slice(0,13)).map((r,j)=>fromRecord(g,t,r,j,year))
 if(!index.has(t.id))while(players.length<13){
 let j=players.length;players.push(player(g,j,t.power-(j>=5?6:0),t.nation,21+roll(g,12),t.id+'-'+j))}
 for(let j in t.deals)players[j]=t.deals[j]
 return {...t,players}
}
export function swap(s,id,out){
 let i=s.reserve.findIndex(p=>p.id===id),j=s.roster.findIndex(p=>p.id===out)
 if(i<0||j<0||s.live)return false
 let a=s.reserve[i],b=s.roster[j]
 if(!s.sandbox&&payroll(s)-b.salary+a.salary>cap(s)*1.24)return false
 for(let key of ['start','close','minutes'])[a[key],b[key]]=[b[key],a[key]]
 s.reserve[i]=b;s.roster[j]=a;return true
}
export function create(l='US',i=0,role='gm',sandbox=false,seed=111,nat=''){
 let teams=list(l),t=teams[i],s={gameId:'court-manager',engineVersion:1,schemaVersion:1,ruleSetVersion:'26A',dataPackVersion:1,careerId:crypto.randomUUID(),revision:0,seed,teams,teamId:t.id,career:{mode:role,clubJob:role==='owner'&&l!=='U',sandbox},sandbox,l,year:2026,role,nat,uid:1000,msg:0,mail:[],ledger:[],history:[],record:[],news:[],board:65,fans:50,staff:[1,1,1],training:0,policy:0,price:2,scouts:[],reports:{},targets:[],plan:plan(),ntPlan:plan(),sponsor:0,picks:2,auto:false,notes:[],alumni:[],parentSupport:{receipts:[],dividends:[]}}
 t.budget=(sandbox?100000: l==='US'?95:15)*1e6;t.facilities={gym:1,clinic:1,arena:1}
 s.roster=squad(t,l,s.year,true).players.map((p,j)=>initContract(s,p,j));s.reserve=s.roster.splice(13)
 let scale=Math.min(1,.88*cap(s)/payroll(s));for(let p of [...s.roster,...s.reserve])p.salary=+(p.salary*scale).toFixed(3)
 if(s.role==='national'){s.roster=[];s.reserve=[];s.nat=nat||'KR'}
 season(s);return s
}
export function schedule(l){
 let n=leagues[l],rounds=l==='US'?82:l==='KR'?54:l==='JP'?60:l==='U'?30:l==='PH'?33:Math.max(24,2*(n-1))
 let ring=seq(n+n%2),out=[]
 for(let d=0;d<rounds;d++){
 let pairs=[]
 for(let j=0;j<ring.length/2;j++){let pair=[ring[j],ring[ring.length-1-j]];if((j+d)%2)pair.reverse();if(!pair.includes(n))pairs.push(pair)}
 out.push(pairs);ring.splice(1,0,ring.pop())
 }return out
}
export function standings(s){return [...s.teams].sort((a,b)=>b.w/Math.max(1,b.w+b.l)-a.w/Math.max(1,a.w+a.l)||(b.pf-b.pa)-(a.pf-a.pa)||b.power-a.power)}
export function talent(s){
 let u=college(s)
 const initial=s.year===2026?marketPool.filter(([id])=>id!==s.teamId).sort((a,b)=>(a[1][0]%65521)-(b[1][0]%65521)):[]
 s.pool=seq(64,j=>{
 let type=u?['school','portal','academy','college']:['freeAgent','draft','reserve','academy','college','freeAgent']
 let source=type[j%type.length],young=['draft','school','academy','college'].includes(source)
 let p=player(s,j,young?57+roll(s,16):58+roll(s,18),j%4?me(s).nation:nations[roll(s,nations.length)],young?17+roll(s,4):u?19+roll(s,3):22+roll(s,12))
 if(initial[j]){
 let row=initial[j][1];p=fromRecord(s,{power:p.rating},row,j,s.year)
 if(young||u)p.age=young?18+roll(s,3):19+roll(s,3)
 }
 p.source=source;p.salary=salary(s,p)*(u?.65:1);p.interest=30+roll(s,60);p.grade=source==='portal'?2+roll(s,2):1;p.academic=45+roll(s,55);p.eligible=5-p.grade;p.games=10+roll(s,16);p.ppg=+(p.rating*.23+roll(s,9)-5).toFixed(1);p.error=roll(s,17)-8;return p})
 s.scouts=[];s.reports={};s.targets=[];s.offers=[];s.trades=[]
}
export function estimate(s,p){let n=s.reports[p.id]?.level||0;let spread=[10,6,3,1][n];let mid=Math.round(p.rating+p.error*spread/10);return [Math.max(20,mid-spread),Math.min(99,mid+spread),[20,55,80,95][n]]}
export function observe(s,p){if(!s.pool.includes(p)||s.scouts.some(x=>x.id===p.id)||s.scouts.length>=1+s.staff[0]||cash(s)<.02||(s.reports[p.id]?.level||0)>=3)return false
 ledger(s,-.02,'scout');s.scouts.push({id:p.id,due:s.day+3});return true}
export function sign(s,p,mult=1,years=2,option=false){
 let u=college(s),draft=p.source==='draft',price=+(p.salary*mult).toFixed(3)
 if(!s.pool.includes(p)||p.age<18||s.roster.length>=15||s.role==='national'||(u&&p.academic<50)||draft&&(s.phase!=='off'||!s.picks)||u&&p.source==='portal'&&s.day>9&&s.phase!=='off')return 'ineligible'
 if(!s.sandbox&&(price*.1>cash(s)||payroll(s)+price>cap(s)*(s.l==='US'?(draft?1.32:1):1)))return 'overCap'
 if(!draft&&!s.sandbox&&p.interest+mult*58+s.fans*.12<111){p.interest=Math.min(95,p.interest+5);mail(s,'counter',p.name+' • '+(price*1.15).toFixed(2),'market',s.day+3,p.id);return 'counter'}
 if(draft)s.picks--
 ledger(s,-price*.1,'contract');p.salary=price;p.option=option;p.years=(u?p.eligible:years)+(s.phase==='off'?1:0);p.newOff=s.phase==='off';p.stat=line();p.gp=0;p.start=p.close=false;p.minutes=0
 s.roster.push(p);s.pool.splice(s.pool.indexOf(p),1);s.scouts=s.scouts.filter(x=>x.id!==p.id);s.mail.filter(x=>x.id===p.id).forEach(x=>x.closed=true)
 mail(s,'signed',p.name,'roster');return 'signed'
}
export function trade(s,p,t,j,pick){
 if(college(s)||!p||!s.roster.includes(p)||!t||t===me(s)||p.hurt||s.day>Math.floor(s.rounds*.7)||pick>s.picks||s.trades.includes(t.id+j))return false
 let q=squad(t,s.l,s.year).players[j];if(!q||s.roster.some(x=>x.id===q.id))return false;q.salary=salary(s,q)
 if(!s.sandbox&&(payroll(s)-p.salary+q.salary>cap(s)*1.12||q.rating+(30-q.age)*.5>p.rating+(30-p.age)*.5+pick*6))return false
 s.trades.push(t.id+j);s.picks-=pick;q.minutes=p.minutes;q.start=p.start;q.close=p.close
 s.roster[s.roster.indexOf(p)]=q;t.deals??={};t.deals[j]=p;mail(s,'trade',p.name+' → '+q.name,'roster');return true
}
function ntPool(s){
 let available=s.roster.filter(p=>p.nation===s.nat&&p.age>=18&&!p.hurt)
 let other=squad({id:s.nat,nation:s.nat,power:72},'N',s.year).players
 return [...available,...other.filter(p=>![...s.roster,...(s.reserve||[])].some(x=>x.id===p.id))]
}
export function selectNT(s){s.call=ntPool(s).filter(p=>!p.hurt).sort((a,b)=>b.rating-a.rating).slice(0,12).map(p=>p.id)}
const continent=l=>areas.findIndex(a=>a.includes(l))
function season(s){
 s.spoke=-1;s.day=0;s.phase='regular';s.rounds=schedule(s.l).length;s.queue=[];s.results=[];s.last=null;s.live=null;s.brackets=[];s.honours=[];s.cups=[];s.picks=2;s.eliminated=false
 for(let t of s.teams){Object.assign(t,{w:0,l:0,pf:0,pa:0})}
 talent(s);selectNT(s)
 if(s.role!=='national')s.queue=seq(s.rounds,d=>({kind:'league',d}))
 let area=continent(me(s).nation)
 if(!college(s)&&s.role!=='national'){
 let entry=area===2?[s.rank?Math.min(3,Math.floor((s.rank-1)/2)):roll(s,4)]:area===1?[4,5]:area===0&&!['US','CA'].includes(me(s).nation)?[6]:[]
 if((s.rank||1)<=8)for(let c of entry){let clubs=Object.keys(leagues).filter(l=>l!=='U'&&l!==s.l&&continent(club(l,0).nation)===area).flatMap(l=>list(l).slice(0,5));addCup(s,'cup',c,[me(s),...clubs.filter(t=>t.id!==s.teamId).slice(0,7)],4+c)}
 }
 let y=(s.year-2026)%4
 for(let [c,n] of [[0,0],[1,1],[2,2],[3,2],[4,2],[5,2],[6,3]])if(y===n){
 let pool=c<2?nations:areas[[0,0,2,1,0,3,1][c]],field=pool.map(id=>({id,name:id,nation:id,power:62+roll(s,16),color:accents[roll(s,8)]}))
 if(c===6)field=field.filter(t=>!['AU','NZ'].includes(t.id))
 let active=field.find(t=>t.id===s.nat);if(active)field=[active,...field.filter(t=>t!==active)]
 let count=[32,12,24,16,12,16,16][c];addCup(s,'national',c,field,Math.min(14,s.queue.length),count)
 }
 if(s.role==='national'&&!s.queue.some(q=>q.active))addCup(s,'national',0,[s.nat,...nations.filter(n=>n!==s.nat).slice(0,7)].map(id=>({id,name:id,nation:id,power:70,color:accents[1]})),0,8,true)
 mail(s,'season',s.year+' / '+(s.year+1),'league')
 for(let p of s.roster.filter(p=>p.years===1))mail(s,college(s)?'graduation':'renew',p.name,'roster',s.rounds,p.id)
}
function addCup(s,kind,c,field,d,count=field.length,friendly=false){
 let comp={kind,c,field,count,friendly,round:0};let index=s.cups.push(comp)-1
 s.queue.splice(d,0,{kind,index,active:field.some(t=>t.id===(kind==='national'?s.nat:s.teamId))})
}
let cache={}
function pairs(s,q){
 if(q.kind==='league'){let a=cache[s.l]??=schedule(s.l);return a[q.d].map(([i,j])=>[s.teams[i],s.teams[j]])}
 let comp=s.cups[q.index],field=comp.field
 let size=field.length>comp.count?Math.min(field.length>>1,field.length-comp.count):field.length-2**Math.floor(Math.log2(field.length-1))
 return seq(size,i=>[field[i],field[field.length-1-i]])
}
export function next(s){let q=s.queue[0];if(!q)return null
 let own=q.kind==='national'?s.nat:s.role==='national'?'':s.teamId
 let pair=pairs(s,q).find(pair=>pair.some(t=>t.id===own))
 return {q,pair,k:pair?.[0].id===own?0:1,nt:q.kind==='national',comp:s.cups[q.index]}}
export function eligible(s){return s.roster.filter(p=>!p.hurt&&!p.red)}
export function depth(s){while(eligible(s).length<7&&s.role!=='national'){
 let p=initContract(s,player(s,s.roster.length,50,me(s).nation,19),12);p.salary=0;p.years=1;p.reserve=true;s.roster.push(p);mail(s,'reserve',p.name,'roster')}}
export function begin(s){
 if(s.live)return s.live
 let n=next(s);if(!n?.pair)return
 if(!n.nt)depth(s)
 let teams=n.pair.map((t,k)=>{
 let team=squad(t,s.l,s.year)
 if(n.k===k){team.players=n.nt?ntPool(s).filter(p=>s.call.includes(p.id)):s.roster
 if(n.nt&&team.players.length<10){selectNT(s);team.players=ntPool(s).filter(p=>s.call.includes(p.id))}
 }else for(let j in t.deals)team.players[j]=t.deals[j]
 return {id:t.id,name:t.name,color:t.color,players:team.players}
 })
 let plans=teams.map((t,k)=>k===n.k?{...(n.nt?s.ntPlan:s.plan)}:{...plan(),def:roll(s,4),attack:roll(s,5),pace:roll(s,3)})
 let m=game(roll(s,4294967295),n.nt?'N':n.q.kind==='cup'?'F':s.l,teams,plans)
 m.k=n.k;m.nt=n.nt;return s.live=m
}
function record(s,m){
 let k=m.k,win=winner(m)===k,delta=win?2:-2
 s.fans=clamp(s.fans+delta);s.board=clamp(s.board+delta)
 let title=m.teams.map(t=>t.name).join(' • '),score=m.score.join(' – ')
 s.results.unshift([s.day,title,score,win]);s.news.unshift([win?'victory':'defeat',title+'  '+score]);s.news.length=Math.min(40,s.news.length)
 for(let x of m.players[k]){
 let p=s.roster.find(p=>p.id===x.id);if(!p||!x.stat.sec)continue
 if(!m.nt){add(p.stat,x.stat);p.gp++;p.morale=clamp(p.morale+delta+(x.stat.sec/60<p.minutes*.55?-3:1))}
 else p.caps=(p.caps||0)+1
 p.fatigue=clamp(p.fatigue+x.stat.sec/84,0,85)
 if(random(s)<(.009+p.fatigue/2900)/(1+.18*me(s).facilities.clinic)){p.hurt=2+roll(s,6);mail(s,'injury',p.name+'  +'+p.hurt,'medical',s.day+2,p.id)}
 }
 if(!m.nt){
 let cost=(payroll(s)+sum(s.staff)*cap(s)*.005+Math.max(0,payroll(s)-cap(s))*1.6)/s.rounds
 let income=cap(s)*(.65+.09*s.sponsor+(k===0?.8:0)*(s.price/2)*Math.min(1,(s.fans+55)/(s.price*48))+.025*me(s).facilities.arena)/s.rounds
 ledger(s,income,'revenue');ledger(s,-cost,'wages')}
 mail(s,win?'victory':'defeat',score,'review')
 s.last=m;s.live=null
}
function tick(s){
 s.day++
 for(let p of s.roster){if(p.hurt&&!--p.hurt)mail(s,'return',p.name,'roster')
 if(p.red&&college(s)&&s.day%4===0){p.academic+=5;p.red=p.academic<50}
 p.fatigue=clamp(p.fatigue-12-s.staff[1]*2+(s.training?5:-8),0,90)
 if(!p.hurt&&s.training&&random(s)<(.03+me(s).facilities.gym*.01+s.staff[2]*.01)){let k=['','catch','guard','pass','drb'][s.training];p[k]=clamp(p[k]+1);if(random(s)<.12&&p.rating<p.ceiling)p.rating++}}
 s.scouts=s.scouts.filter(x=>{if(x.due>s.day)return true;let p=s.pool.find(p=>p.id===x.id);if(p){let level=(s.reports[p.id]?.level||0)+1;s.reports[p.id]={level,day:s.day,by:s.staff[0]};mail(s,'report',p.name+' · '+estimate(s,p).slice(0,2).join('–'),'market',0,p.id)}return false})
 for(let o of s.mail)if(!o.closed&&o.due&&o.due<s.day)o.closed=true
 if(s.day%5===0&&s.role!=='national'){let p=s.pool[roll(s,s.pool.length)];if(p&&p.source==='freeAgent'&&!s.targets.includes(p.id)){s.pool.splice(s.pool.indexOf(p),1);mail(s,'signed',p.name+' → '+s.teams[roll(s,s.teams.length)].name,'market')}}
}
function ai(s,a,b){
 let pace=s.l==='US'?112:82,x=pace+roll(s,31)-15+a.power-68+2,y=pace+roll(s,31)-15+b.power-68
 if(x===y)x+=2;return [x,y]
}
export function advance(s){
 let n=next(s);if(!n)return
 let {q,pair,comp}=n,match=pair?finish(begin(s)):null,won=[]
 let pp=pairs(s,q)
 for(let [a,b] of pp){
 let [x,y]=match&&a.id===pair[0].id&&b.id===pair[1].id?match.score:ai(s,a,b)
 let w=match&&a.id===pair[0].id&&b.id===pair[1].id?winner(match):+(y>x)
 won.push(w?b:a)
 if(q.kind==='league'){a.w+=1-w;b.w+=w;a.l+=w;b.l+=1-w;a.pf+=x;b.pf+=y;a.pa+=y;b.pa+=x}
 }
 if(match)record(s,match)
 s.queue.shift();tick(s)
 if(comp){
 let field=comp.field
 comp.field=[...won,...field.slice(pp.length,field.length-pp.length)];comp.round++
 if(comp.field.length>1)s.queue.splice(q.kind==='cup'?Math.min(4,s.queue.length):0,0,q)
 else s.honours.push([q.kind,comp.c,comp.field[0].name])
 }
 if(!s.queue.length&&s.phase==='regular'){
 let st=standings(s);s.rank=st.indexOf(me(s))+1
 if(s.role!=='national'){
 s.phase='playoffs'
 if(college(s)){
 let auto=seq(32,i=>st.find(t=>t.conf===i)).filter(Boolean),field=[...auto,...st.filter(t=>!auto.includes(t)).slice(0,68-auto.length)]
 let nit=st.filter(t=>!field.includes(t)).slice(0,32)
 addCup(s,'playoffs',1,nit,0);addCup(s,'playoffs',0,field,0)
 }else addCup(s,'playoffs',0,st.slice(0,s.l==='US'?16:s.l==='KR'?6:8),0)
 mail(s,'playoffs','#'+s.rank,'league')
 }}
 if(!s.queue.length){s.phase='off';s.history.unshift({year:s.year,rank:s.rank,w:me(s).w,l:me(s).l,honours:s.honours});mail(s,'off',''+s.year,'market')
 for(let p of s.roster)if(college(s)&&p.eligible>1&&p.rating>=74){p.declared=true;mail(s,'declare',p.name,'roster')}}
 return match
}
export function renew(s,p){
 if(!s.roster.includes(p)||p.years>1||college(s)||(!s.sandbox&&payroll(s)+p.salary*.08>cap(s)*(s.l==='US'?1.24:1)))return false
 p.salary*=p.option?1.03:1.08;p.years+=2;p.option=false
 for(let x of s.mail)if(x.id===p.id&&x.key==='renew')x.closed=true
 return true
}
export function rollover(s){
 if(s.phase!=='off')return
 let u=college(s)
 s.reserve=s.reserve.filter(p=>{p.age++;if(u){p.grade++;p.eligible--}return --p.years>0&&p.age<=39});s.roster=s.roster.filter(p=>{
 p.age+=p.newOff?0:1;p.years--;if(u&&!p.newOff){p.grade++;p.eligible--;p.academic=clamp(p.academic+roll(s,17)-6);p.red=p.academic<50}
 p.newOff=false;if(p.reserve||p.age>39||u&&(p.declared||p.eligible<=0)||p.years<1){
 if(!p.reserve)s.alumni.unshift({year:s.year,id:p.id,name:p.name,pts:p.stat.pts,gp:p.gp,dest:u?(p.rating>68?'draft':'graduation'):p.age>39?'retire':'freeAgent'})
 return false}
 let change=p.age<25?roll(s,4):p.age>31?-roll(s,4):0
 p.rating=clamp(p.rating+change,25,p.ceiling);for(let a of skills)p[a]=clamp(p[a]+change)
 p.stat=line();p.gp=0;p.fatigue=0;return true})
 if(s.role!=='national')while(s.roster.length<13){let j=s.roster.length
 if(s.reserve.length){s.roster.push(s.reserve.shift());continue}
 let p=initContract(s,player(s,j,57+roll(s,11),me(s).nation,u?18:20),j);if(u){p.eligible=p.years=4;p.grade=1;p.age=18}p.salary=Math.min(p.salary,Math.max(.01,(cap(s)-payroll(s))/(14-j)))
 s.roster.push(p)}
 for(let t of s.teams)t.power=clamp(t.power+roll(s,9)-4+(t.power>76?-3:t.power<60?3:0),50,86)
 s.roster.sort((a,b)=>b.rating-a.rating).forEach((p,j)=>{p.start=p.close=j<5;p.minutes=j<5?(s.l==='US'?33:28):j<10?(s.l==='US'?15:12):0})
 for(let o of s.mail)o.closed=true
 s.year++;season(s)
}
export {ntPool}

