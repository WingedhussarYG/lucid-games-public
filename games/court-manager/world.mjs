import * as domesticRules from './domestic.mjs'
import {campusCalendar,balanceHome} from './campus-calendar.mjs'
import {nationalSeason,nationalResult} from './national.mjs'
import {startPaths,advancePaths,sealPath,promoteYouth} from './pathways.mjs'
export {pathwayLog,pathwayTable,pathwayTeam,circuits} from './pathways.mjs'
import {limits,activePay,usOffer,usTrade,korean,krAllowed,seasonTax} from './regulations.mjs'
export {limits}
export const krBudget=s=>korean(s.roster,areas[1])
export const leagueDay=s=>s.rounds-s.queue.filter(q=>q.kind==='league').length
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
export const me=s=>s.teams.find(t=>t.id===s.teamId),college=s=>s.l==='U',cap=s=>s.l==='US'?limits(s.year).cap:s.l==='U'?12:s.l==='KR'?limits(s.year).domestic+1.26:s.l==='JP'&&s.domesticEdition?jpLimit(s.year):12
// Domestic cap projection in millions of game dollars.
const jpLimit=y=>+(6.5*1.025**Math.min(20,Math.max(0,y-2026))).toFixed(3)
export const payroll=s=>sum(s.roster,p=>p.salary),cash=s=>me(s).budget/1e6
export function ledger(s,v,key){if(s.role==="owner")postResult(seasonBooks(s),key,Math.round(v*1e6));me(s).budget+=Math.round(v*1e6);s.ledger.unshift([s.year,s.day,key,v]);s.ledger.length=Math.min(1000,s.ledger.length)}
export function mail(s,key,body='',tab='inbox',due=0,id=0){
 let x={uid:++s.msg,key,body,day:s.day,year:s.year,tab,due,id,read:false,closed:false}
 s.mail.unshift(x);if(s.mail.length>120){let j=s.mail.findLastIndex(o=>!o.pin&&(o.closed||!o.due));if(j>=0)s.mail.splice(j,1)}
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
 if(row[7]){for(let key of skills)p[key]=clamp(p[key]+row[7]-p.rating);p.rating=row[7]}
 p.name=name;p.grade=grade;p.start=p.close=j<5;p.minutes=j<5?28:j<10?12:0
 if(height){p.span+=height-p.height;p.height=height}
 return p
}
export function squad(t,l,year,full=false){
 let g={seed:[...t.id].reduce((n,c)=>n*31+c.charCodeAt(0),2026)>>>0,uid:0}
 const national=!index.has(t.id)&&t.id===t.nation&&/^[A-Z]{2}$/.test(t.id)
 let rows=t.pool||index.get(t.id)?.p||internationalPool[t.id]?.filter(r=>!r[4]||r[4]+year-2026<=40).slice(0,16)||[]
 let players=(full?rows:rows.slice(0,13)).map((r,j)=>fromRecord(g,t,r,j,t.pool?2026:year))
 if(!index.has(t.id))while(players.length<13){
 let j=players.length
 if(national){
  // Each unsourced slot has a repeatable cohort that ages and retires.
  const stage=year-2026+(j*7)%15,cohort=Math.floor(stage/15)
  const id=930000000+((t.id.charCodeAt(0)-65)*26+t.id.charCodeAt(1)-65)*100000+cohort*20+j
  players.push(player({seed:id},j,t.power-(j>=5?6:0),t.nation,20+stage%15,id))
 }else players.push(player(g,j,t.power-(j>=5?6:0),t.nation,21+roll(g,12),t.id+'-'+j))
 }
 if(t.tradeSize)players.length=t.tradeSize
 for(let j in t.deals)players[j]=t.deals[j]
 if(!full&&t.id&&t.league===l&&['TW','TP'].includes(l)){
  const reg=[],state={l,teamId:t.id,teams:[t]}
  for(const p of players)if(quota(state,[...reg,p]))reg.push(p)
  return {...t,players:numbers(reg)}
 }
 return {...t,players:numbers(players)}
}
export function swap(s,id,out){
 let i=s.reserve.findIndex(p=>p.id===id),j=s.roster.findIndex(p=>p.id===out)
 if(!permitted(s,'market')||i<0||j<0||s.live)return false
 let a=s.reserve[i],b=s.roster[j]
 if(!quota(s,s.roster.map(p=>p===b?a:p)))return false
 const nextRoster=s.roster.map(p=>p===b?a:p)
 if(unavailable(a)||unavailable(b)||a.untilDay||b.untilDay||!krAllowed(s,nextRoster,areas[1],s.roster))return false
 if(!s.sandbox&&s.l!=='KR'&&activePay(nextRoster)+legacyCost(s)>(s.hardLimit??cap(s)*(s.l==='JP'&&s.domesticEdition?1:1.24)))return false
 for(let key of ['start','close','minutes'])[a[key],b[key]]=[b[key],a[key]]
 s.reserve[i]=b;s.roster[j]=a;return true
}
export function create(l='US',i=0,role='gm',sandbox=false,seed=111,nat=''){
 let teams=list(l),t=teams[i],s={gameId:'court-manager',engineVersion:1,schemaVersion:1,ruleSetVersion:'26A',dataPackVersion:1,careerId:crypto.randomUUID(),revision:0,seed,teams,teamId:t.id,career:{mode:role,clubJob:role==='owner'&&l!=='U',sandbox},sandbox,l,year:2026,role,nat,uid:1000,msg:0,mail:[],ledger:[],history:[],record:[],news:[],board:65,fans:50,staff:[1,1,1],training:0,policy:0,price:2,scouts:[],reports:{},targets:[],plan:plan(),ntPlan:plan(),sponsor:0,picks:2,auto:false,notes:[],alumni:[],parentSupport:{receipts:[],dividends:[]}}
 t.budget=(sandbox?100000: l==='US'?95:15)*1e6;t.facilities={gym:1,clinic:1,arena:1}
 s.roster=squad(t,l,s.year,true).players.map((p,j)=>initContract(s,p,j));s.reserve=s.roster.splice(13)
 let scale=Math.min(1,.88*cap(s)/payroll(s));for(let p of [...s.roster,...s.reserve])p.salary=+(p.salary*scale).toFixed(3)
 if(l==='JP'){s.domesticEdition=27;const ratio=Math.min(1,.88*cap(s)/payroll(s));for(const p of [...s.roster,...s.reserve])p.salary=+(p.salary*ratio).toFixed(3)}
 normalizeKR(s,s.roster);if(s.role==='national'){s.roster=[];s.reserve=[];s.nat=nat||'KR'}
 upgrade(s);season(s);return s
}
export function schedule(l,balanced=true){
 if(l==='U')return campusCalendar(2026,balanced)
 return legacyCalendar(l,balanced)
}
function legacyCalendar(l,balanced){
 let n=leagues[l],rounds=l==='US'?82:l==='KR'?54:l==='JP'?60:l==='U'?30:l==='PH'?33:Math.max(24,2*(n-1))
 let ring=seq(n+n%2),out=[]
 for(let d=0;d<rounds;d++){
 let pairs=[]
 for(let j=0;j<ring.length/2;j++){let pair=[ring[j],ring[ring.length-1-j]];if((j+d)%2)pair.reverse();if(!pair.includes(n))pairs.push(pair)}
 out.push(pairs);ring.splice(1,0,ring.pop())
 }return balanced?balanceHome(out,n):out
}
export function standings(s){return s.domesticEdition&&s.l!=='U'?domesticRules.ranked(s):[...s.teams].sort((a,b)=>b.w/Math.max(1,b.w+b.l)-a.w/Math.max(1,a.w+a.l)||(b.pf-b.pa)-(a.pf-a.pa)||b.power-a.power)}
export function talent(s){
 const carry=promoteYouth(s)
 const previous=s.pool||[]
 for(const p of previous)if(s.targets.includes(p.id)||s.reports[p.id])archiveReport(s,p)

 let u=college(s)
 const draftTeams=list('U')
 const initial=s.year===2026?marketPool.filter(([id])=>id!==s.teamId).sort((a,b)=>(a[1][0]%65521)-(b[1][0]%65521)):[]
 s.pool=seq(64,j=>{
 let type=u?['school','portal','academy','college']:['freeAgent','draft','reserve','academy','college','freeAgent']
 let source=type[j%type.length],young=['draft','school','academy','college'].includes(source)
 let p=player(s,j,young?57+roll(s,16):58+roll(s,18),j%4?me(s).nation:nations[roll(s,nations.length)],young?17+roll(s,4):u?19+roll(s,3):22+roll(s,12))
 if(source==='draft'){
 let t=draftTeams[(j*31+s.year*17)%draftTeams.length]
 if(s.year===2026){let row=index.get(t.id).p[j%8];p=fromRecord(s,t,row,j,2026)}
 p.age=19+roll(s,4);p.campus={id:t.id,name:t.name,gp:28+roll(s,6)}
 }else if(initial[j]){
 let row=initial[j][1];p=fromRecord(s,{power:p.rating},row,j,s.year)
 if(young||u)p.age=young?18+roll(s,3):19+roll(s,3)
 }
 p.source=source;p.salary=salary(s,p)*(u?.65:1);p.interest=30+roll(s,60);p.grade=source==='portal'?2+roll(s,2):1;p.academic=45+roll(s,55);p.eligible=5-p.grade;p.games=10+roll(s,16);p.ppg=+(p.rating*.23+roll(s,9)-5).toFixed(1);if(p.campus){p.games=p.campus.gp;p.campus.pts=Math.round(p.games*p.ppg)}
 p.error=roll(s,17)-8;return p})
 for(const p of s.freeReturn||[])if(!s.pool.some(x=>x.id===p.id)&&![...s.roster,...s.reserve].some(x=>x.id===p.id))s.pool.push(p)
 s.freeReturn=[]
 if(s.role!=='national'){
  for(const p of carry){
   p.salary=salary(s,p)*(u?.65:1)
   if(!s.pool.some(x=>x.id===p.id))s.pool.push(p)
  }
  // Separate random stream, stable identities for prospective entrants.
  const g={seed:(s.year*2477+s.seed)>>>0}
  for(let j=0;j<8;j++){
   const p=player(g,j,53+roll(g,17),j%2?me(s).nation:nations[roll(g,nations.length)],j<5?16:15,++s.uid)
   s.pool.push({...p,source:'academy',youthTrack:true,collegeBound:!u,academic:52+roll(g,44),salary:salary(s,p),interest:40+roll(g,45),grade:1,eligible:4,error:roll(g,17)-8})
  }
 }
 const live=new Set(s.pool.map(p=>p.id))
 s.scouts=[];s.reports=Object.fromEntries(Object.entries(s.reports).filter(([id])=>live.has(+id)))
 s.targets=s.targets.filter(id=>live.has(id));s.offers=[];s.trades=[]
}
export function reportLevel(s,p){
 const r=s.reports[p.id]
 if(!r)return 0
 const age=s.year-(r.year??s.year)
 return Math.max(0,r.level-Math.max(0,age)-Number(!age&&s.day-r.day>=30))
}
export function estimate(s,p){
 const n=reportLevel(s,p),spread=[10,6,3,1][n]
 const mid=Math.round(p.rating+(p.error||0)*spread/10)
 return [Math.max(20,mid-spread),Math.min(99,mid+spread),[20,55,80,95][n]]
}
function archiveReport(s,p){
 if(!s.targets.includes(p.id)&&!s.reports[p.id]&&!s.notebook.some(x=>x.id===p.id))return
 const row={id:p.id,name:p.name,pos:p.pos,source:p.source,year:s.year,marked:s.targets.includes(p.id),report:s.reports[p.id]}
 s.notebook=[row,...s.notebook.filter(x=>x.id!==p.id)].slice(0,240)
}
export function markProspect(s,p){
 if(!p||p.draftOwner||!s.pool.includes(p))return false
 const marked=s.targets.includes(p.id)
 s.targets=marked?s.targets.filter(id=>id!==p.id):[...s.targets,p.id]
 archiveReport(s,p)
 return true
}
function restoreReports(s){
 const active=new Set(s.pool.map(p=>p.id))
 for(const r of s.notebook)if(active.has(r.id)){
  if(r.marked&&!s.targets.includes(r.id))s.targets.push(r.id)
  if(r.report)s.reports[r.id]??=r.report
 }
}
export function observe(s,p,method='filmStudy',lead=-1){
 if(!p||p.draftOwner||s.live||s.role==='national'||s.phase==='off'||!s.pool.includes(p)||s.scouts.some(x=>x.id===p.id)||s.scouts.length>=1+s.staff[0]||reportLevel(s,p)>=3)return false
 if(!['filmStudy','fieldStudy','interview'].includes(method)||![-1,0,3].includes(lead))return false
 const a=employee(s,lead)
 if(lead!==-1&&(!a||s.scouts.some(x=>x.agent===a.id)))return false
 const {fee,days}=scoutTerms(s,p,method,lead)
 if(cash(s)<fee)return false
 ledger(s,-fee,'scout')
 s.scouts.push({id:p.id,due:s.day+days,method,agent:a?.id,grade:a?.grade||s.staff[0],fee})
 return true
}
function completeReport(s,p,order,level){
 const method=order.method||'filmStudy',by=order.grade||s.staff[0]
 const r={level,year:s.year,day:s.day,by,method,agent:order.agent,gp:p.games||0,fee:order.fee||0}
 s.reports[p.id]=r
 const [lo,hi,confidence]=estimate(s,p)
 s.reportLog.unshift({...r,id:p.id,name:p.name,source:p.source,lo,hi,confidence,ppg:p.ppg||0})
 s.reportLog.length=Math.min(240,s.reportLog.length)
 archiveReport(s,p)
 mail(s,'report',p.name+' · '+lo+'–'+hi+' · '+confidence+'%','market',0,p.id).agent=order.agent
}
function deliverReports(s,closing=false){
 s.scouts=s.scouts.filter(x=>{
  if(!closing&&x.due>s.day)return true
  const p=s.pool.find(p=>p.id===x.id)
  if(p){
   const gain=x.method==='fieldStudy'&&p.games>=4?2:1
   completeReport(s,p,x,Math.min(3,reportLevel(s,p)+gain))
   if(x.method==='interview')p.interest=clamp(p.interest+3)
  }
  return false
 })
}
export function permitted(s,area){
 if(s.role==='national')return area==='bench'
 if(area==='bench')return !['front','director'].includes(s.role)
 if(area==='budget')return s.role!=='coach'
 return college(s)||s.role!=='coach'
}
export function sign(s,p,mult=1,years=2,option=false,type="standard",automatic=false){
 if(!permitted(s,'market')&&!(automatic&&p?.source==='draft'&&s.phase==='off')||!p||unavailable(p)||p.draftOwner||p.source==='campus'||p.source==='draft'&&(!s.picks||p.age<(s.draft?.age||18))||p.foreignClub&&(!s.world?.[p.foreignClub.league]||s.replacements[p.foreignClub.id]&&s.replacements[p.foreignClub.id].id!==p.id||s.phase!=='off'&&leagueDay(s)>Math.floor(s.rounds*.7)))return 'ineligible'
 let u=college(s),draft=p.source==='draft',price=+(p.salary*mult).toFixed(3)
 if(!Number.isFinite(mult)||mult<1||mult>1.3||!Number.isInteger(years)||years<1||years>4||s.live||!s.pool.includes(p)||p.age<18||s.roster.length>=15||s.role==='national'||(u&&(p.academic<50||p.rejected||!p.committed))||draft&&(s.phase!=='off'||!s.picks)||u&&p.source==='portal'&&s.day>9&&s.phase!=='off')return 'ineligible'
 if(draft){
  if(!s.draft)startDraft(s)
  if(!s.draft||s.draft.order[s.draft.cursor]?.owner!==s.teamId)return 'ineligible'
 }
 if(!['standard','twoWay','shortTerm'].includes(type))return 'ineligible'
 if(type!=='standard'){
  if(u||s.l!=='US'||draft||s.phase!=='regular'||p.source!=='freeAgent'||p.rating>72)return 'ineligible'
  if(type==='twoWay'&&(p.age>24||s.roster.filter(x=>x.contractType===type).length>=3))return 'ineligible'
  if(type==='shortTerm'&&(s.rounds-s.day<10||p.shortCount>=2))return 'ineligible'
  price=type==='twoWay'?.6:Math.min(1.2,price*10/s.rounds);years=1;option=false
 }
 if(u&&(!p.eligible||funding(s).count>=15||funding(s).school+price>cap(s)&&!s.sandbox))return 'overCap'
 if(!quota(s,[...s.roster,p]))return 'quota'
 const terms=s.l==='US'?usOffer(s,activePay(s.roster)+legacyCost(s)+reservedPay(s,p.id),price,draft,type,years):{}
 if(!s.sandbox&&(price*(type==='shortTerm'?1:.1)+reservedPay(s,p.id)*.1>cash(s)||!terms||!krAllowed(s,[...s.roster,{...p,salary:price}],areas[1],s.roster)||!['US','KR'].includes(s.l)&&payroll(s)+legacyCost(s)+price+reservedPay(s,p.id)>cap(s)))return 'overCap'
 if(!u&&!draft&&!s.sandbox&&p.interest+mult*58+s.fans*.12+(employee(s,8)?.grade||0)<111){const old=s.pending.find(o=>o.id===p.id)
 if(old&&old.due>=s.day&&old.price>=price)return 'counter'
 s.pending=s.pending.filter(x=>x.id!==p.id);s.pending.push({id:p.id,price,due:s.day+3});mail(s,'counter',p.name+' • '+(price*1.15).toFixed(2),'market',s.day+3,p.id);return 'counter'}
 if(!automatic&&!draft&&hold(s,'contract',[p.id,mult,years,option,type],price*(type==='shortTerm'?1:.1),p.name))return 'awaiting'
 if(u){
  student(p);p.scholar=true;p.signedYear=s.year;p.observation=s.reports[p.id]||null
  if(p.source==='portal'){p.previous=p.rival;p.wait=s.phase==='off'?0:3;p.red=!!p.wait}
 }
 archiveReport(s,p);sealPath(s,p)
 if(p.foreignClub)importPlayer(s,p)
 if(terms&&!s.sandbox)Object.assign(s,terms)
 delete p.untilDay;delete p.allowance;if(!u)p.red=false;p.contractType=type;p.rate=type==='standard'&&!u?.04:0
 if(type==='shortTerm'){p.untilDay=s.day+10;p.shortCount=(p.shortCount||0)+1;p.ask=p.salary}
 if(type==='twoWay')p.allowance=50
 s.pending=s.pending.filter(o=>o.id!==p.id)
 if(draft){p.draftReport=s.reports[p.id]||null;draftRecord(s,p);mail(s,'draft','#'+p.pick+' · '+p.name,'roster')}
 ledger(s,-price*(type==='shortTerm'?1:.1),'contract');p.salary=price;p.option=option;p.years=(u?p.eligible:years)+(s.phase==='off'?1:0);p.newOff=s.phase==='off';p.stat=line();p.gp=0;p.splits={};p.start=p.close=false;p.minutes=0
 delete p.no;numbers([...s.roster,...s.reserve,p]);s.roster.push(p);s.pool.splice(s.pool.indexOf(p),1);s.scouts=s.scouts.filter(x=>x.id!==p.id);s.mail.filter(x=>x.id===p.id).forEach(x=>x.closed=true)
 track(s,p,s.teamId,s.l,'signed')
 publicEvent(s,u?'campusQ':draft?'draftQ':'arrivalQ',p.name)
 mail(s,'signed',p.name,'roster');return 'signed'
}
export function trade(s,p,t,j,pick){return deal(s,[p],t,[j],pick)}
export function ntEligible(s,p){
 const b=s.passports?.[p.id]
 const nation=b?.federation||b?.lastCall?.[2]||p.nation
 return nation===s.nat&&!p.hurt&&!p.red&&!p.loan&&!p.juniorDuty&&p.age>=18&&p.age<=40&&
  !(b?.until>s.day&&b.injuryYear===s.year)&&!(b?.ntBan>s.day&&b.banYear===s.year)
}
function ntPool(s){return nationalCandidates(s)}
export function toggleCandidate(s,id){
 if(s.live||!ntPool(s).some(p=>p.id===id))return false
 const list=s.ntShort??=[]
 if(list.includes(id)){
  if(s.call.includes(id))return false
  s.ntShort=list.filter(x=>x!==id)
 }else if(list.length<24)list.push(id)
 else return false
 return true
}
export function toggleCall(s,id){
 if(s.live||!ntPool(s).some(p=>p.id===id))return false
 if(s.call.includes(id))s.call=s.call.filter(i=>i!==id)
 else if(s.call.length<12){
  if(!s.ntShort?.includes(id)&&!toggleCandidate(s,id))return false
  s.call.push(id)
 }else return false
 return true
}
function refreshCall(s,auto=false){
 const pool=ntPool(s).sort((a,b)=>b.rating-a.rating)
 const ids=pool.map(p=>p.id)
 const valid=id=>ids.includes(id)
 s.call=auto?[]:[...new Set(s.call||[])].filter(valid).slice(0,12)
 s.ntShort=[...new Set([...s.call,...(auto?[]:s.ntShort||[]).filter(valid),...ids])].slice(0,24)
 for(const id of s.ntShort)if(s.call.length<12&&!s.call.includes(id))s.call.push(id)
}

export function selectNT(s){refreshCall(s,true)}
const continent=l=>areas.findIndex(a=>a.includes(l))
function season(s){
 domesticRules.resetDomestic(s)
 if(college(s)){
  s.conferenceSeason=s.year
  for(const t of s.teams)Object.assign(t,{cw:0,cl:0,cpf:0,cpa:0})
 }
 for(const p of [...s.roster,...s.reserve])delete p.ntReturn
 s.balanced=true;s.secondary=null;delete s.extra;s.tickets=null;s.day=0;youthStart(s)
 s.question=null
 if(s.role!=="national")registerRoster(s)
 if(college(s))for(const p of s.roster){student(p);p.wait=0;p.red=p.academic<50||!p.eligible}
 s.nilBook=s.nilBook.filter(o=>o.year>=s.year-8);s.exception=null;s.hardLimit=null;s.usedException=0;s.profile.offers=[];s.selection=null;s.recruitSpent=0;s.vacancies=[];s.mle=false;s.draftSlot=1;s.spoke=-1;s.day=0;s.phase='regular';s.rounds=schedule(s.l).length;s.queue=[];s.results=[];s.last=null;s.live=null;s.brackets=[];s.honours=[];s.cups=[];s.picks=draftRules(s).rounds;s.draftAssets=picksFor(s);settlePicks(s);s.pending=[];s.splitStats=[];s.guarantees=s.guarantees.filter(g=>g.until>=s.year);s.eliminated=false
 for(let t of s.teams){Object.assign(t,{w:0,l:0,pf:0,pa:0,sos:0})}
 talent(s);startWorld(s);startPaths(s);restoreReports(s)
 for(const p of [...s.roster,...s.reserve])if(!p.reserve){
  const b=track(s,p,s.teamId,s.l,'roster')
  p.caps=b.caps
  if(!p.languages&&b.languages)p.languages={...b.languages}
 }
 selectNT(s)
 const rules=draftRules(s)
 if(!college(s))for(const p of s.pool)if(p.source==='draft'){
  if(!rules.rounds)p.source='freeAgent'
  else p.age=Math.max(p.age,rules.age)
 }
 for(const o of s.offers)if(o.result==='pendingBid')o.result='lapsed'
 s.picks=s.draftAssets.filter(a=>a.owner===s.teamId&&!a.used).length+s.rightsBook.filter(a=>a.owner===s.teamId&&a.origin!==s.teamId&&a.year===s.year&&!a.protect.length).length
 if(s.role!=='national')s.queue=seq(s.rounds,d=>({kind:'league',d}))
 if(s.upper){
  me(s).pool=s.roster.map(compactPlayer);s.rounds=14;s.queue=seq(14,d=>({kind:'league',d}))
  scheduleNationals(s)
  settleSponsors(s);mail(s,'lowerYear',me(s).name,'league');return
 }
 const teamsByLeague=Object.fromEntries(Object.keys(s.world).map(l=>[l,worldTeams(s,l)]))
 enterClubs(s,{...teamsByLeague,[s.l]:s.teams})
 scheduleNationals(s)
 if(s.l==='REG'&&s.role!=='national'&&!s.world[me(s).nation])dualRegister(s)
 settleSponsors(s)
 mail(s,'season',s.year+' / '+(s.year+1),'league')
 if(college(s))for(let p of s.roster.filter(p=>p.years===1))mail(s,'graduation',p.name,'roster',s.rounds,p.id).months=12
 monitor(s)
}
function scheduleNationals(s){
 for(const comp of nationalSeason(s,areas,accents,roll)){
  const index=s.cups.push(comp)-1
  const active=comp.entry.includes(s.nat)
  s.queue.splice(Math.min(14,s.queue.length),0,{kind:'national',index,active})
 }
 // A country with no competition this season gets a warm-up, not an extra title.
 if(s.nat&&!s.queue.some(q=>q.kind==='national'&&q.active)){
  const rival=nations.filter(id=>id!==s.nat)[roll(s,nations.length-1)]
  addCup(s,'national',0,[s.nat,rival].map(id=>({id,name:id,nation:id,power:70,color:accents[1]})),Math.min(2,s.queue.length),2,true)
 }
}
function addCup(s,kind,c,field,d,count=field.length,friendly=false){
 let comp={kind,c,field,count,friendly,round:0}
 if(kind==='national'&&field.length>count)poolPlay(comp)
 if(kind==='playoffs'&&!college(s))comp.series=true
 let index=s.cups.push(comp)-1
 s.queue.splice(d,0,{kind,index,active:field.some(t=>t.id===(kind==='national'?s.nat:s.teamId))})
}
let cache={}
function pairs(s,q){
 if(q.kind==='dual'){const pair=extraPair(s,q.d);return pair?[pair]:[]}
 if(q.kind==='league'){let a=domestic(s);return a[q.d].map(([i,j])=>[s.teams[i],s.teams[j]])}
 let comp=s.cups[q.index],field=comp.field
 if(comp.opening)return comp.opening.map(pair=>pair.map(id=>field.find(t=>t.id===id)))
 if(comp.gate)return comp.gate.games
 if(comp.playIn)return comp.playIn.pairs
 if(comp.confRound&&s.conferenceSeason)return comp.confRound.flatMap(g=>{
  const games=confGames(g),byes=g.length-games*2
  return seq(games,i=>[g[byes+i],g.at(-1-i)])
 })
 if(comp.confRound)return comp.confRound.flatMap(g=>seq(Math.floor(g.length/2),i=>[g[i],g[g.length-1-i]]))
 if(comp.fixtures?.length)return comp.fixtures[0].map(pair=>pair.map(id=>field.find(t=>t.id===id)))
 let size=field.length>comp.count?Math.min(field.length>>1,field.length-comp.count):field.length-2**Math.floor(Math.log2(field.length-1))
 if(comp.series){
 if(!comp.games){
 comp.target=comp.local?domesticRules.winnersRequired(comp):s.l==='US'?4:s.l==='KR'?(field.length===2?4:3):field.length===2?3:2
 comp.wins={}
 let offset=field.length-size*2
 comp.games=seq(size,i=>[field[offset+i],field[field.length-1-i]])
 }
 return comp.games.filter(pair=>!pair.some(t=>comp.wins[t.id]>=comp.target)).map(pair=>comp.local?domesticRules.homeGame(pair,comp.wins,comp.target):[2,3,5].includes(sum(pair,t=>comp.wins[t.id]||0))?[...pair].reverse():pair)
 }
 return seq(size,i=>[field[i],field[field.length-1-i]])
}
export function next(s){let q=s.queue[0];if(!q)return null
 let own=q.kind==='national'?s.nat:s.role==='national'?'':s.teamId
 let pair=s.upper&&q.kind!=='national'?null:pairs(s,q).find(pair=>pair.some(t=>t.id===own))
 return {q,pair,k:pair?.[0].id===own?0:1,nt:q.kind==='national',comp:s.cups[q.index]}}
export function eligible(s){return s.roster.filter(p=>!p.hurt&&!p.red&&!unavailable(p))}
function registerRoster(s){
 if(!s.l||s.sandbox||quota(s,s.roster))return
 const registered=[]
 for(const p of s.roster){
  if(quota(s,[...registered,p]))registered.push(p)
  else{s.reserve.push(p);mail(s,'quota',p.name,'roster',0,p.id)}
 }
 s.roster=registered
 for(let i=0;i<s.reserve.length&&s.roster.length<13;){
  let p=s.reserve[i]
  if(quota(s,[...s.roster,p]))s.roster.push(s.reserve.splice(i,1)[0]);else i++
 }
}
export function depth(s){while((eligible(s).length<7||s.l==='KR'&&eligible(s).filter(p=>p.nation==='KR').length<7)&&s.role!=='national'){
 let p=initContract(s,player(s,s.roster.length,50,me(s).nation,19),12);p.salary=0;p.years=1;p.reserve=true;numbers([...s.roster,...s.reserve,p]);s.roster.push(p);mail(s,'reserve',p.name,'roster')}}
export function begin(s){
 if(s.live)return s.live
 let n=next(s);if(!n?.pair)return
 if(!n.nt){registerRoster(s);depth(s)}
 else{
  refreshCall(s)
  if(n.comp.federation){
   const stage=n.comp.stages.at(-1)
   stage.call=s.call.slice()
  }
 }
 let teams=n.pair.map((t,k)=>{
 let team=squad(t,s.l,s.year)
 if(n.k===k){team.players=n.nt?ntPool(s).filter(p=>s.call.includes(p.id)):s.roster.filter(p=>!unavailable(p)&&(n.q.kind!=='dual'||s.extra.registered.includes(p.id)||p.reserve))
 if(n.comp?.clubRoute){
  const selected=team.players.filter(p=>p.reserve||n.comp.registered.includes(p.id))
  // Announce temporary injury replacements on the same competition list.
  for(const p of team.players)if(!p.red&&!p.hurt&&!selected.includes(p)&&selected.filter(t=>!t.hurt&&!t.red).length<8){
   const r=n.comp.registered
   if(r.length>=15){
    const slot=r.findIndex(id=>!team.players.some(t=>t.id===id&&!t.red&&!t.hurt))
    if(slot<0)continue
    r.splice(slot,1)
   }
   selected.push(p);r.push(p.id)
  }
  team.players=selected
 }
 if(n.q.kind==='dual')while(team.players.filter(p=>!p.hurt&&!p.red).length<8)team.players.push(player(s,team.players.length,49,me(s).nation,19))
 if(n.nt&&team.players.length<10){selectNT(s);team.players=ntPool(s).filter(p=>s.call.includes(p.id))}
 }else for(let j in t.deals)team.players[j]=t.deals[j]
 if(!n.nt&&s.l==='KR'&&k!==n.k){
  let count=team.players.filter(p=>p.nation==='KR'&&!p.hurt).length
  for(;count<7;count++)team.players.push(player(s,count,50,'KR',19))
 }
 if(n.nt&&n.k===k){
  const focus=s.ntTraining
  team.players=team.players.map(p=>{
   const copy={...p}
   for(const key of focus===1?['pass','catch','handle']:focus===2?['guard','drb','rim']:[])copy[key]=clamp(copy[key]+2)
   if(focus===3)copy.fatigue=Math.max(0,copy.fatigue-10)
   return copy
  })
 }
 const slot=s.l==='KR'?korean(team.players,areas[1]).slot:null
 return {id:t.id,name:t.name,color:t.color,players:numbers(team.players.map(p=>({...p,...(p.stat?{stat:{...p.stat}}:{}),fatigue:clamp((p.fatigue||0)+(s.passports[p.id]?.travel||0),0,95),foreign:s.l==='KR'&&!n.nt&&p.nation!=='KR'&&p.id!==slot})))}
 })
 let plans=teams.map((t,k)=>k===n.k?{...(n.nt?s.ntPlan:s.plan)}:{...plan(),def:roll(s,4),attack:roll(s,5),pace:roll(s,3)})
 let m=game(roll(s,4294967295),n.nt?'N':n.q.kind==='cup'?'F':s.l,teams,plans)
 m.k=n.k;m.nt=n.nt;m.partners=n.nt?[]:activePartners(s);m.homeNation=n.nt?'US':n.pair[0].nation;m.adSeed=(s.year+s.day*7)%97;return s.live=m
}
const compact=(stat,gp)=>({gp,pts:stat.pts,reb:stat.orb+stat.drb,ast:stat.ast,sec:stat.sec})
function record(s,m){
 let k=m.k,win=winner(m)===k,delta=win?2:-2
 s.fans=clamp(s.fans+delta);s.board=clamp(s.board+delta)
 let title=m.teams.map(t=>t.name).join(' • '),score=m.score.join(' – ')
 s.question=null
 if(s.promise){s.promise=false;s.board=clamp(s.board+delta*2);s.fans=clamp(s.fans+delta*2);mail(s,win?'cheers':'doubts',score,'home')
  publicEvent(s,win?'promiseWon':'promiseLost',title+' · '+score)
  opinion(s,s.question,win?'cheers':'doubts',delta*2,'')
 }
 s.results.unshift([s.day,title,score,win]);s.news.unshift([win?'victory':'defeat',title+'  '+score]);s.news.length=Math.min(40,s.news.length)
 for(let x of m.players[k]){
 if(m.nt&&x.stat.sec)logNational(s,x)
 let p=s.roster.find(p=>p.id===x.id);if(!p)continue
 if(!m.nt&&!p.hurt&&!p.red)afterGame(s,p,x)
 if(!x.stat.sec)continue
 const kind=s.queue[0].kind
  const record=(p.splits??={})[kind]??=compact(line(),0)
  add(record,compact(x.stat,1))
  if(!m.nt){if(kind!=='dual'){add(p.stat,x.stat);p.gp++}if(s.queue[0]?.kind==='league'&&p.contractType==='twoWay'&&--p.allowance<=0)p.red=true;p.morale=clamp(p.morale+delta+(x.stat.sec/60<p.minutes*.55?-3:1))}
 else p.caps=s.passports[p.id]?.caps||p.caps||0
 p.fatigue=clamp(p.fatigue+x.stat.sec/84+(m.nt?8:0),0,85)
 if(random(s)<(p.risk>0?1.7:1)*(s.training?.7+s.load*.3:1)*(.009+p.fatigue/2900)/(1+.18*me(s).facilities.clinic)){const n=roll(s,6);injury(s,p,p.risk&&p.priorInjury?p.priorInjury.site:undefined,n<3?1:n<5?2:3)}
 }
 if(!m.nt){
  for(const e of m.events||[])if(e.a===k&&e.assist){
   const pair=[e.h,e.i].map(j=>s.roster.find(p=>p.id===m.players[k][e.five[k][j]]?.id))
   if(pair.every(Boolean)&&pair[0]!==pair[1])adjustBond(s,...pair,1)
  }
 const regular=s.queue[0]?.kind==='league'
 if(regular&&k===0)recognize(s,s.queue[0].d)
 const payDates=college(s)&&s.conferenceSeason?30:s.rounds
 let tax=commitments(s,1)[0].tax;if(tax&&regular)ledger(s,-tax/payDates,'tax')
 let cost=(sum(s.roster,p=>p.contractType==='shortTerm'?0:p.salary)+sum(Object.keys(s.directors),k=>employee(s,k)?.fee||0)+sum(s.staff)*cap(s)*.005+(['KR','US'].includes(s.l)?0:Math.max(0,payroll(s)-cap(s))*1.6))/payDates
 const unit=cap(s)/payDates,trust=(loyalty(s)-50)/400
 for(const [key,rate] of Object.entries({broadcastFee:.56,sponsor:.09*s.sponsor,merch:(.06+s.fans*.001)*(1+trust),gate:k===0?regular&&s.tickets?(s.tickets.seats-s.tickets.sold)*15*Math.max(1,s.price)*Math.min(1,(s.fans+55)/(Math.max(1,s.price)*48))/1e6/unit:.8*(1+trust)*(s.price/2)*Math.min(1,(s.fans+55)/(s.price*48))+.05*me(s).facilities.arena:0,travel:k?-.032:0,maintenance:-.006*sum(Object.values(me(s).facilities))}))if(rate&&(regular||['gate','merch','travel'].includes(key)))ledger(s,unit*rate,key)
 if(regular)ledger(s,-cost,'wages')}
 const notice=mail(s,win?'victory':'defeat',score,'review')
 const fixture=s.queue[0],competition=s.cups[fixture.index]
 notice.matchup=title
 notice.competition=fixture.kind==='cup'?cups[competition.c]:fixture.kind==='national'?international[competition.c]:fixture.kind==='league'?'regular':fixture.kind
 const top=m.players[k].filter(x=>x.stat.sec>0).sort((a,b)=>b.stat.pts-a.stat.pts||b.stat.ast-a.stat.ast)[0]
 if(top)notice.leader={id:top.id,name:top.name,pts:top.stat.pts,reb:top.stat.orb+top.stat.drb,ast:top.stat.ast}
 s.last=m;s.live=null
}
function tick(s){
 for(const p of [...s.roster,...s.reserve,...s.pool])if(p.ntReturn&&!--p.ntReturn)delete p.ntReturn
 s.day++;expireRequests(s);playerDay(s);youthDay(s);expireTerms(s);if(college(s))settleNIL(s)
 s.builds=s.builds.filter(b=>{
  if(--b.left>0)return true
  me(s).facilities[b.key]++;mail(s,b.key,'Lv.'+me(s).facilities[b.key],'finance');return false
 });delegate(s);lockerDay(s)
 for(const p of [...s.reserve,...s.pool])if(p.hurt>0){rehabDay(s,p);if(!--p.hurt)cleared(s,p)}
 const [attack,defence,development,fitness]=[4,5,6,9].map(k=>employee(s,k)?.grade||0)
 for(let p of s.roster){if(p.cooldown>0)p.cooldown--;if(p.risk>0)p.risk--
 if(p.hurt)rehabDay(s,p)
 if(p.hurt&&!--p.hurt)cleared(s,p)
 if(college(s)&&!p.reserve){
  if(p.academic<50&&s.day%4===0)p.academic+=5
  if(p.wait>0&&!--p.wait)mail(s,'clearedPortal',p.name,'roster',0,p.id)
  p.red=!!p.wait||p.academic<50||p.eligible<=0
 }
 p.fatigue=clamp(p.fatigue-12-(s.training?0:Math.floor(fitness/2))-s.staff[1]*2-me(s).facilities.clinic+((s.training||p.individual)?5+5*(s.load-1):-8),0,90)
 const skill=p.individual||s.training
 if(s.captain===p.id&&!p.hurt&&s.day%7===0)for(const peer of s.roster)peer.morale=clamp(peer.morale+1)
 if(p.mentor&&s.day%6===0){
   const veteran=s.roster.find(a=>a.id===p.mentor&&a.age>=p.age+3&&!a.hurt)
   if(veteran&&p.iq<veteran.iq)p.iq=clamp(p.iq+1)
 }
 if(!p.hurt&&skill&&random(s)<(.03+me(s).facilities.gym*.01+s.staff[2]*.01+(p.individual?development:skill===1||skill===3?attack:defence)*.007)*(.6+.4*s.load)){let k=['','catch','guard','pass','drb'][skill];p[k]=clamp(p[k]+1);if(random(s)<.12&&p.rating<p.ceiling)p.rating++}}
 deliverReports(s)
 for(let o of s.mail)if(!o.closed&&o.due&&!['renew','renewOffers'].includes(o.key)&&o.due<s.day){o.closed=true;o.outcome='mailExpired'}
 for(const o of s.offers)if(o.result==='pendingBid'&&(s.day>=o.due||leagueDay(s)>Math.floor(s.rounds*.7))){
  o.result='lapsed';const m=s.mail.find(m=>m.uid===o.uid);if(m)m.closed=true
 }
 if(s.day%8===2)solicit(s)
 if(s.day%5===0&&s.role!=='national'&&!college(s)&&s.phase==='regular'){
  const p=s.pool[roll(s,s.pool.length)]
  if(p?.source==='freeAgent'&&!unavailable(p)&&!s.pending.some(o=>o.id===p.id))signByRival(s,p)
 }
}
function ai(s,a,b){
 let pace=s.l==='US'?112:82,x=pace+roll(s,31)-15+a.power-68+2,y=pace+roll(s,31)-15+b.power-68
 if(x===y)x+=2;return [x,y]
}
export function advance(s){
 let n=next(s);if(!n)return
 let {q,pair,comp}=n,match=pair?finish(begin(s)):null,won=[]
 let pp=pairs(s,q),scores=[]
 for(let [a,b] of pp){
 let ours=match&&a.id===pair[0].id&&b.id===pair[1].id
 const cup=comp&&['national','cup'].includes(q.kind)
 let aggregate
 if(cup){
  comp.stats??={};comp.names??={}
  for(const team of [a,b])comp.names[team.id]=team.name
  aggregate={seed:s.seed,l:q.kind==='national'?'N':'F',year:s.year,book:comp.stats}
  if(ours){addBox(aggregate,a,match.players[0]);addBox(aggregate,b,match.players[1])}
 }
 let [x,y]=ours?match.score:q.kind==='league'?simulation(s,a,b):cup?simulation(aggregate,a,b):ai(s,a,b)
 if(cup&&!ours)s.seed=aggregate.seed
 scores.push([x,y])
 if(ours&&q.kind==='league'){addBox(s,a,match.players[0]);addBox(s,b,match.players[1])}
 let w=match&&a.id===pair[0].id&&b.id===pair[1].id?winner(match):+(y>x)
 won.push(w?b:a)
 if(q.kind==='league'&&college(s)&&s.conferenceSeason&&a.conf===b.conf){
  a.cw+=1-w;b.cw+=w;a.cl+=w;b.cl+=1-w;a.cpf+=x;b.cpf+=y;a.cpa+=y;b.cpa+=x
 }
 if(q.kind==='league'){domesticRules.trackDomestic(s,q.d,a,b,x,y);if(college(s)){a.sos=(a.sos||0)+b.power;b.sos=(b.sos||0)+a.power}a.w+=1-w;b.w+=w;a.l+=w;b.l+=1-w;a.pf+=x;b.pf+=y;a.pa+=y;b.pa+=x}
 }
 if(q.kind==='dual')secondResult(s,q.d,pair,match)
 if(match)record(s,match)
 s.queue.shift()
 if(q.kind==='league'){advanceWorld(s,q.d+1);advancePaths(s,q.d+1)}
 tick(s);monitor(s)
 if(comp)progress(s,comp,q,pp,won,scores)
 if(q.kind==='league')domesticRules.checkpoint(s,q.d)
 if(!s.queue.length&&s.phase==='regular'){
 let st=standings(s);s.rank=st.indexOf(me(s))+1
 if(s.role!=='national'&&!s.upper){
 s.phase='playoffs';for(const p of s.roster)if(p.contractType==='twoWay')p.red=true
 if(college(s)){
 addCup(s,'playoffs',0,st,0);s.cups.at(-1).confRound=conferenceTables(s,st)
 }else if(s.l==='US'){
 let divisions=[0,1].map(i=>st.filter(t=>t.conf===i))
 addCup(s,'playoffs',0,st,0)
 let c=s.cups.at(-1)
 c.playIn={divisions,pairs:divisions.flatMap(d=>[[d[6],d[7]],[d[8],d[9]]])}
 }else if(s.domesticEdition)domesticRules.nationalFinals(s,st)
 else addCup(s,'playoffs',0,st.slice(0,s.l==='KR'?6:8),0)
 mail(s,'playoffs','#'+s.rank,'league')
 }}
 if(!s.queue.length){s.phase='off';finishSeason(s)}
 return match
}
function confGames(g){return g.length<2?0:g.length-2**Math.floor(Math.log2(g.length-1))}
export function conferenceTables(s,st=standings(s)){
 const groups=new Map()
 for(const t of st){
  if(!groups.has(t.conf))groups.set(t.conf,[])
  groups.get(t.conf).push(t)
 }
 const rate=t=>t.cw/Math.max(1,t.cw+t.cl)
 const sorted=[...groups].sort(([a],[b])=>a-b).map(([,g])=>g)
 if(s.conferenceSeason)for(const g of sorted)g.sort((a,b)=>rate(b)-rate(a)||(b.cpf-b.cpa)-(a.cpf-a.cpa))
 return sorted
}
export function collegeOrder(st){
 const metric=t=>t.w/Math.max(1,t.w+t.l)+(t.sos||0)/Math.max(1,t.w+t.l)/1000
 return st.slice().sort((a,b)=>metric(b)-metric(a))
}
function collegeBracket(s,st,auto){
 // Saved copies of a school can be distinct objects. Only the stable id determines entry.
 const ids=new Set(auto.map(t=>t.id)), expanded=s.year>=2026
 const order=collegeOrder(st)
 const winners=order.filter(t=>ids.has(t.id)),rest=order.filter(t=>!ids.has(t.id))
 const size=expanded?76:68, atLarge=rest.slice(0,size-winners.length)
 const admitted=new Set([...winners,...atLarge].map(t=>t.id))
 const field=order.filter(t=>admitted.has(t.id)), others=order.filter(t=>!admitted.has(t.id))
 const champs=new Set(conferenceTables(s,st).map(g=>g[0].id))
 const nit=[...new Set([...others.slice(0,4),...order.slice(0,125).filter(t=>champs.has(t.id)&&!admitted.has(t.id)),...others])].slice(0,expanded?24:32)
 const pick=arr=>arr.findIndex(t=>t.id===s.teamId)+1
 s.selection={automatic:winners.map(t=>t.id),seed:pick(field),nit:pick(nit),mainIds:field.map(t=>t.id),nitIds:nit.map(t=>t.id),year:s.year+1}
 mail(s,'qualify',s.selection.seed?'A #'+pick(field):pick(nit)?'B #'+pick(nit):'—','league')
 for(const [i,teams] of [[1,nit],[0,field]]){
  addCup(s,'playoffs',i,teams,0)
  const comp=s.cups.at(-1)
  comp.seeds=teams.map(t=>t.id)
  const entrants=i?(expanded?[teams.slice(8)]:[]):[winners.slice(expanded?-12:-4),atLarge.slice(expanded?-12:-4)]
  if(entrants.length)comp.opening=entrants.flatMap(g=>seq(g.length/2,j=>[g[j*2].id,g[j*2+1].id]))
 }
}
function migrateBracket(s){
 if(!college(s)||!s.selection||s.selection.mainIds||s.phase!=='playoffs')return
 const comps=s.cups.filter(c=>c.kind==='playoffs'&&!c.confRound).slice(-2)
 if(comps.length!==2)return
 const ids=comps.flatMap(c=>c.field.map(t=>t.id))
 if(new Set(ids).size===ids.length)return
 if(s.live||comps.some(c=>c.round)){s.legacyDraw=true;return}
 const old=s.cups.length-2
 s.cups.splice(old);s.queue=s.queue.filter(q=>q.index<old)
 collegeBracket(s,standings(s),s.selection.automatic.map(id=>({id})))
}
function finishSeason(s){
 closePasses(s);playerDay(s,true);youthDay(s,true)
 if(s.upper){
  for(const p of s.roster){
   const row=s.book[s.teamId]?.find(r=>r[0]===p.id)
   if(row){p.gp=row[5];p.stat.pts=row[6];p.stat.drb=row[7];p.stat.ast=row[8]}
  }
  delete me(s).pool
 }
 saveCampaign(s)
 const fans=s.fanBase
 fans.years.unshift({year:s.year,team:s.teamId,local:fans.local,core:fans.core,results:fans.results,trust:fans.trust,kept:fans.kept,broken:fans.broken})
 s.fans=clamp(Math.round(.75*s.fans+.25*loyalty(s)))
 deliverReports(s,true)
 if(s.world)for(const l of Object.keys(s.world))s.worldRanks[l]=worldTable(s,l).map(t=>t.i)
 if(s.role!=='national'&&!college(s)&&!s.upper){
  const ids=Object.fromEntries(Object.keys(s.world).map(l=>[l,worldTable(s,l).map(t=>t.id)]))
  saveClubYear(s,{...ids,[s.l]:standings(s).map(t=>t.id)})
 }
 if(s.nat)s.internationalLog.unshift({year:s.year,nat:s.nat,call:s.call.slice(),stats:s.cups.filter(c=>c.kind==='national'&&c.stats?.[s.nat]).map(c=>[c.c,c.stats[s.nat].filter(r=>r[5]).map(r=>[r[0],r[5],r[6]])])})
 
 if(s.role==='national'){
  const w=s.results.filter(r=>r[3]).length,l=s.results.length-w
  const awards=s.honours.filter(h=>h[0]==='national'&&h[2]===s.nat).length
  const profile=s.profile
  profile.rep=clamp(profile.rep+Math.sign(w-l)*4+awards*5)
  if(profile.until<=s.year)profile.until=s.year+(profile.rep>=55?3:1)
  profile.years.unshift({year:s.year,team:s.nat,name:s.nat,national:true,w,l,awards,board:s.board,fans:s.fans,rep:profile.rep,caps:w+l})
  s.rank=null;s.history.unshift({year:s.year,league:'N',national:true,nat:s.nat,w,l,honours:s.honours})
  mail(s,'off',w+'–'+l,'national');return
 }
 const profile=s.profile,academic=college(s)?sum(s.roster,p=>p.academic)/Math.max(1,s.roster.length):0
 const target=Math.max(1,Math.ceil(s.teams.length*(me(s).power>69?.4:.65)))
 const score=(s.rank<=target?6:-5)+(cash(s)>=0?2:-4)+(college(s)?(academic>=65?2:-3)+(s.roster.some(p=>p.signedYear===s.year)?2:-1):0)
 profile.rep=clamp(profile.rep+score)
 profile.years.unshift({team:s.teamId,name:me(s).name,year:s.year,rank:s.rank,target,rep:profile.rep,fans:s.fans,board:s.board,academic:Math.round(academic),caps:sum(s.roster,p=>p.caps||0),awards:s.honours.filter(h=>h[2]===me(s).name).length})
 if(profile.until<=s.year)profile.until=s.year+(profile.rep>=55?3:1)
 profile.offers=s.role==='national'||s.career.clubJob?[]:s.teams.filter(t=>t.id!==s.teamId&&t.power<=61+profile.rep/5).sort((x,y)=>y.power-x.power).slice(0,3).map(t=>t.id)
 
 s.draftSlot=null;startDraft(s);s.history.unshift({year:s.year,league:s.l,rank:s.rank,w:me(s).w,l:me(s).l,honours:s.honours});mail(s,'off',''+s.year,'market')
 if(s.localEvents?.length)s.history[0].local=s.localEvents.map(({kind,stage,name,winner})=>({kind,stage,name,winner}))
 if(s.l==='JP'&&s.domesticEdition){
  const licence=domesticRules.jpReview(s,payroll(s)+legacyCost(s),cap(s))
  s.history[0].licence=licence
  if(!licence.ok){s.board=clamp(s.board-6);s.profile.rep=clamp(s.profile.rep-3)}
  mail(s,'domLicence',licence.ok?'✓':'×','finance')
 }
 if(s.extra){
  for(const r of s.extra.book[s.teamId]||[]){
   const b=s.passports[r[0]]
   if(b&&r[5])registerLine(b,s.year,s.secondary,s.teamId,...r.slice(5,9))
  }
  const rows=dualTable(s)
  s.history[0].dual={league:s.secondary,rank:rows.findIndex(x=>x.id===s.teamId)+1,w:s.extra.w,l:s.extra.l,winner:rows[0].name}
 }
 if(s.pyramid)otherDivision(s)
 if(college(s))for(const p of s.roster)if(p.eligible>1&&!p.reserve&&(p.morale<48||p.minutes===0)){
  p.request=true;mail(s,'portal',p.name,'roster',s.day+1,p.id)
 }
 if(college(s))settleNIL(s,true)
 if(s.l==='US')for(const p of s.roster)if(p.years===1&&p.pick&&!p.reserve&&(p.service||0)<4){
  p.rfa=1.06+Math.max(0,p.rating-65)/200
  mail(s,'matchOffer',p.name+' · '+(p.salary*p.rfa).toFixed(2),'roster',s.day+1,p.id)
 }
 for(let p of s.roster)if(college(s)&&p.eligible>1&&p.rating>=74&&!p.reserve){p.declared=true;mail(s,'declare',p.name,'roster')}
}
export function renew(s,p,rate=p?.option?1.03:1.08){
 if(!permitted(s,'market')||p?.contractType==='shortTerm'||s.live||!p||!Number.isFinite(rate)||rate<1||rate>1.5||p.rfa&&rate+1e-7<p.rfa||!expiring(s).includes(p))return false
 if(!renewable(s,p,p.salary*rate))return false
 p.salary=+(p.salary*rate).toFixed(4);p.years+=2;p.option=false;p.rate=.04;p.service??=0;p.rfa=0
 if(p.contractType==='twoWay')p.red=false
 p.contractType='standard';delete p.untilDay;delete p.allowance
 for(let x of s.mail)if(x.id===p.id&&['renew','renewOffers','matchOffer'].includes(x.key))x.closed=true
 delete p.review;delete p.held;delete p.defer
 return true
}
export function rollover(s){
 if(s.phase!=='off')return
 expireRequests(s,true);dividend(s)
 delete s.legacyDraw
 let u=college(s)
 delegate(s)
 if(u)for(const p of s.roster)if(p.request&&!p.declared&&!p.transferTo&&p.morale<45)transfer(s,p,false)
 if(u){settleNIL(s,true);trackTransfers(s)}
 if(s.role==='coach'&&!u){
  // Only the front office can decide on these renewals.
  const desk={...s,role:'gm'}
  for(const p of s.roster.filter(p=>p.years===1&&!p.reserve&&p.rating>=66).sort((a,b)=>b.rating-a.rating)){
   if(renew(desk,p,Math.max(1.06,p.rfa||0)))mail(s,'signed',p.name,'roster')
  }
 }
 if(s.l==='US'&&s.role!=='national')s.taxYears=[...s.taxYears,commitments(s,1)[0].tax>0].slice(-4)
 finishDraft(s)
 if(s.role!=='national')rebuild(s)
 delete s.draft;delete s.swapRight
 s.reserve=s.reserve.filter(p=>{delete p.review;p.age++;if(u){p.grade++;p.eligible--}return --p.years>0&&p.age<=39});s.roster=s.roster.filter(p=>{
 logYear(s,p);p.service=(p.service||0)+(p.newOff?0:1);p.age+=p.newOff?0:1;p.years--;if(u&&!p.newOff){p.grade++;if(p.gp||p.grade>5)p.eligible--;p.years=p.eligible;if(p.grade>5)p.years=p.eligible=0;p.academic=clamp(p.academic+roll(s,17)-6);p.red=p.academic<50}
 if(u&&p.transferTo){
  const dest=s.teams.find(t=>t.id===p.transferTo)
  if(dest&&p.eligible>0){
   const row=[p.id,p.name,p.pos,p.age,p.rating,0,0,0,0,0,0,0,0,0,0,0,p.nation]
   const slot=s.book[dest.id].findIndex(row=>!s.transfers.some(x=>x.id===row[0]&&x.eligible>0))
   s.book[dest.id][slot]=row;dest.pool[slot]=[p.id,p.name,p.pos,p.height,p.age,p.grade,p.nation,p.rating]
   track(s,p,dest.id,'U','portal')
   s.transfers.unshift({id:p.id,name:p.name,year:s.year,team:dest.id,eligible:p.eligible,seasons:p.seasons,report:p.observation})
   return false
  }
 }
 if(!p.newOff&&!u&&p.years>0)p.salary=annual(p,1)
 p.newOff=false;if(p.reserve||p.age>39||u&&(p.declared||p.eligible<=0)||p.years<1){
 let pro=null
 if(u&&!p.reserve&&(p.rating+(p.combine?.bonus||0))>68){
 let pick=clamp(Math.round(1+(94-p.rating)*2+roll(s,8)),1,60)
 while(s.alumni.some(a=>a.year===s.year&&a.pro?.pick===pick))pick=pick%60+1
 pro={team:club('US',(pick+s.year)%30).id,pick,gp:0,pts:0,rating:p.rating}
 }
 if(u&&!pro&&!p.reserve)pro={team:club('ES',p.id%leagues.ES).id,league:'ES',gp:0,pts:0,rating:p.rating}
 if(!u&&p.pick&&p.age<=35&&s.l==='US')pro={team:club('ES',p.id%leagues.ES).id,league:'ES',gp:0,pts:0,rating:p.rating}
 if(!u&&!pro&&!p.reserve&&p.age<=39&&p.years<1){
  const free={...p,source:'freeAgent',salary:salary(s,p),ask:undefined,option:false,rfa:0,
   ppg:p.stat.pts/Math.max(1,p.gp),games:p.gp,error:0,interest:50,contractType:'standard',hurt:0,
   minutes:0,start:false,close:false,gp:0,stat:line(),splits:{},fatigue:0}
  for(const key of ['review','defer','no','untilDay','allowance','pick','trial','held','shortCount','notice'])delete free[key]
  ;(s.freeReturn??=[]).push(free)
 }
 if(!p.reserve){
  const b=track(s,p,pro?.team||null,pro?.league||'US',pro?'abroad':'freeAgent')
  if(!pro){delete b.club;delete b.league;b.stops.push([s.year,s.day,s.l,s.teamId,p.age>39?'retire':'freeAgent'])}
 }
 if(!p.reserve)s.alumni.unshift({pro,combine:p.combine,observation:p.observation,seasons:p.seasons,year:s.year,id:p.id,name:p.name,pts:p.stat.pts,gp:p.gp,dest:u?(pro.pick?'draft':'abroad'):pro?'abroad':p.age>39?'retire':'freeAgent'})
 return false}
 let change=p.age<25?roll(s,4):p.age>31?-roll(s,4):0
 p.rating=clamp(p.rating+change,25,p.ceiling);for(let a of skills)p[a]=clamp(p[a]+change)
 p.stat=line();p.gp=0;p.splits={};p.fatigue=0;delete p.review;return true})
 if(s.role!=='national')while(s.roster.length<13){let j=s.roster.length
 if(s.reserve.length){
 const j=s.reserve.findIndex(p=>quota(s,[...s.roster,p])&&krAllowed(s,[...s.roster,p],areas[1],s.roster))
 if(j!==-1){s.roster.push(s.reserve.splice(j,1)[0]);continue}
 }
 let p=initContract(s,player(s,j,57+roll(s,11),me(s).nation,u?18:20),j);if(u){p.eligible=p.years=4;p.grade=1;p.age=18}p.salary=Math.min(p.salary,Math.max(.01,(cap(s)-payroll(s))/(14-j)))
 if(s.l==='KR')p.salary=Math.min(p.salary,Math.max(0,limits(s.year).domestic-krBudget(s).domestic))
 s.roster.push(p)}
 for(let t of s.teams)t.power=clamp(t.power+roll(s,9)-4+(t.power>76?-3:t.power<60?3:0),50,86)
 s.roster.sort((a,b)=>b.rating-a.rating).forEach((p,j)=>{p.start=p.close=j<5;p.minutes=j<5?(s.l==='US'?33:28):j<10?(s.l==='US'?15:12):0})
 for(let o of s.mail)o.closed=true
 if(s.promise){s.promise=false;mail(s,'doubts','—','home')}
 if(!u){s.pickLog.push(...s.draftAssets.map(x=>({...x,origin:s.teamId})));s.pickLog=s.pickLog.slice(-40)}
 switchDivisions(s);delete s.prePathways;s.year++;workforce(s);numbers([...s.roster,...s.reserve]);season(s)
}
export {ntPool}

import {staffRows} from './staff.mjs'
export const jobs=['agent','physio','coach','ops','attackStaff','defenceStaff','developmentStaff','videoStaff','recruitStaff','fitnessStaff']
export const staffPool=staffRows.map(([id,name,region,job,grade],i)=>({id,name,region,job:job===2&&i%7?3+i%7:job,grade,fee:.04*grade})).sort((a,b)=>b.grade-a.grade)
export function numbers(players){
 let used=new Set()
 for(let p of players)if(Number.isInteger(p.no)&&p.no>=0&&p.no<=99&&!used.has(p.no))used.add(p.no);else delete p.no
 let n=1
 for(let p of players)if(p.no==null){while(used.has(n))n++;p.no=n;used.add(n)}
 return players
}
export function upgrade(s){
 if(!s)return s
 s.detail??=[];s.circuitsByLeague??={};s.mobility??=[];s.youthLog??=[];s.requests??=[];s.threshold??=s.l==='US'?2000000:500000;s.ticketHistory??=[];s.assignments??=[]
 if(s.queue&&!s.juniors){if(s.phase==='regular')youthStart(s);else s.juniors=[]}
 if(s.phase==='regular'&&s.juniors)for(const c of juniorCalendar(s)){
  if(!s.juniors.some(x=>x.age===c.age)&&!s.youthLog.some(x=>x.year===s.year&&x.age===c.age)){
   c.day=Math.max(c.day,s.day+2+s.juniors.length*2)
   s.juniors.push(c)
  }
 }
 s.worldRanks??={};s.replacements??={};s.internationalLog??=[];s.builds??=[];s.load??=1;s.transfers??=[];s.profile??={rep:50,until:s.year+2,years:[]};s.encumbered??=[];s.pickLog??=[];s.pending??=[];s.ruleSetVersion="26F";s.notebook??=[];s.reportLog??=[];s.nilBook??=[];s.taxYears??=[];s.recruitSpent??=0;s.guarantees??=[];s.draftAssets??=picksFor(s);s.splitStats??=[];s.moves??=[];s.vacancies??=[];s.directors??={};s.trainingBase??=[...s.staff];s.delegate??=0;s.limit??=10;s.book??={};s.leaders??=[];s.posts??=[];s.mle??=false
 s.rightsBook??=[];s.offers??=[];s.passports??={};s.bonds??={};s.fanBase??={local:50,core:50,results:50,trust:50,kept:0,broken:0,years:[]}
 s.parentSupport??={}
 const ps=s.parentSupport
 ps.version=1;ps.receipts??=[];ps.dividends??=[];ps.sponsors??=[];ps.funds??={};ps.capitalBasis??=me(s)?.budget||0
 s.noticeLead??=0;s.staffTerms??={};s.approvals??=[];s.media??=[]
 for(const k in s.directors)s.staffTerms[k]??=s.year+1
 if(college(s))for(const p of s.roster)student(p)
 if(s.queue&&s.cups){
  if(s.phase==='off'&&!s.draft)startDraft(s)
  if(!s.pathways&&s.role!=='national'&&s.pool){
   if(!s.day&&s.phase==='regular'&&!s.live)startPaths(s)
   else s.prePathways=true
  }
  for(const r of Object.values(s.reports||{}))r.year??=s.year
  migrateBracket(s);syncReviews(s);refreshRenewals(s)
  if(s.career.founded)for(const c of s.cups)for(const t of c.field||[])if(t.id===s.career.founded.id)Object.assign(t,{name:s.career.founded.name,color:s.career.founded.color})
 }
 if(!s.live&&s.role!=='national')registerRoster(s)
 if(s.queue&&s.phase==='regular'&&!draftRules(s).rounds&&!college(s)&&!s.encumbered.length&&s.draftAssets.every(a=>a.owner===s.teamId)){
  s.draftAssets=[];s.picks=0
  for(const p of s.pool)if(p.source==='draft')p.source='freeAgent'
 }
 if(s.queue)for(const p of [...s.roster,...s.reserve]){
  if(!p.reserve&&!s.passports[p.id])track(s,p,s.teamId,s.l,'roster')
  if(p.hurt&&!p.injury)p.injury={site:sites[(p.id+s.day)%sites.length],grade:1,length:p.hurt,plan:'standard',phase:'rest',year:s.year,day:s.day}
 }
 for(const p of [...s.roster,...s.reserve])if(!p.splits&&p.gp)p.splits={legacy:compact(p.stat,p.gp)}
 if(s.queue&&!s.world){startWorld(s);advanceWorld(s,s.rounds-s.queue.filter(q=>q.kind==='league').length)}
 numbers([...s.roster,...s.reserve])
 for(let m of [s.live,s.last])if(m)for(let a of m.players)numbers(a)
 return s
}
export function renumber(s,p,no){
 if(s.live||!s.roster.includes(p)||!Number.isInteger(no)||no<0||no>99||[...s.roster,...s.reserve].some(q=>q!==p&&q.no===no))return false
 p.no=no;return true
}
export function employee(s,k){return staffPool.find(a=>a.id===s.directors[k])}
export function hire(s,id){
 let a=staffPool.find(x=>x.id===id)
 if(!permitted(s,'budget')||!a||s.live||cash(s)<a.fee||Object.values(s.directors).includes(id))return false
 if(hold(s,'hire',[id,s.directors[a.job]||0],a.fee,a.name))return false
 if(employee(s,a.job))releaseEmployee(s,a.job)
 ledger(s,-a.fee,'office');s.directors[a.job]=a.id;s.staffTerms[a.job]=s.year+1
 if(a.job<3)s.staff[a.job]=Math.max(s.trainingBase[a.job],a.grade)
 mail(s,'signed',a.name,'office')
 return true
}
export function expiring(s){
 if(college(s)||s.role==='national')return []
 return [...s.roster,...s.reserve].filter(p=>p.years===1&&!p.reserve&&p.contractType!=='shortTerm').sort((a,b)=>b.rating-a.rating)
}
function officer(s,key){
 const job=s[key]-1,a=employee(s,job)
 if([0,3].includes(job)&&a?.job===job&&s.staffTerms[job]>=s.year&&permitted(s,'market'))return a
}
function proposedRate(p,a){
 return Math.max(1,p.rfa||0,p.option?1.03:1.11-a.grade*.012-(a.job===3?.006:0)+(p.morale<45?.02:0))
}
function cancelReview(s,p){
 delete p.review
 for(const o of s.mail)if(o.key==='renewOffers'&&o.id===p.id)o.closed=true
}
export function syncReviews(s){
 const a=officer(s,'delegate'),current=expiring(s)
 for(const p of [...s.roster,...s.reserve]){
  const o=p.review
  if(o&&(!s.approval||!a||o.agent!==a.id||o.year!==s.year||o.base!==p.salary||!current.includes(p)||o.rate>1+s.limit/100+1e-7||o.rate<(p.rfa||1)))cancelReview(s,p)
 }
 for(const o of s.mail)if(o.key==='renewOffers'&&!current.some(p=>p.id===o.id&&p.review))o.closed=true
}
export function assignRenewals(s,key,value){
 if(!permitted(s,'market')||s.live||college(s)||!['noticeLead','delegate','limit','approval'].includes(key))return false
 if(key==='limit'?![3,5,7,10,15].includes(value):key==='approval'?typeof value!=='boolean':value!==0&&!officer({...s,[key]:value},key))return false
 s[key]=value
 if(key!=='noticeLead'){
  syncReviews(s)
  for(const p of expiring(s))delete p.held
 }
 if(key==='noticeLead')for(const o of s.mail)if(o.key==='renew'&&o.months&&!o.closed&&o.year===s.year){
  const p=expiring(s).find(x=>x.id===o.id)
  if(p)annotateNotice(s,o,p)
 }
 return true
}
export function delegate(s){
 const a=officer(s,'delegate')
 if(s.live||college(s)||s.role==='national')return
 syncReviews(s)
 if(!a)return
 for(const p of expiring(s)){
  if(p.defer===s.year)continue
  const rate=proposedRate(p,a)
  let reason=rate>1+s.limit/100+1e-7?'limit':!renewable(s,p,p.salary*rate)?'overCap':''
  if(s.approval&&!reason){
   if(!p.review||p.review.rate!==rate){
    cancelReview(s,p)
    p.review={year:s.year,base:p.salary,rate,agent:a.id}
    delete p.held
    delegationLog(s,p,a,'renewOffers',rate)
    mail(s,'renewOffers',a.name+' → '+p.name+' · +'+Math.round((rate-1)*1000)/10+'%','office',renewalDue(s),p.id).agent=a.id
   }
   continue
  }
  if(p.review)cancelReview(s,p)
  if(!reason)reason=renew(s,p,rate)?'signed':'overCap'
  if(reason==='signed'||p.held!==reason){
   delegationLog(s,p,a,reason,rate)
   mail(s,reason,a.name+' → '+p.name+' · '+Math.round((rate-1)*1000)/10+'%','roster',reason==='signed'?0:s.day+3,p.id).agent=a.id
   p.held=reason==='signed'?'':reason
  }
 }
}
export function press(s,j,detail=''){
 const topic=mediaTopic(s)
 if(!topic||s.live||![1,2,3].includes(j)||j===3&&s.phase==='off')return false
 detail=String(detail).replace(/[<>\x00-\x1f]/g,' ').trim().slice(0,180)
 s.question=null
 s.spoke=s.results.length
 let win=s.results[0]?.[3]??true,delta=(win?[0,2,-1,3]:[0,-1,3,2])[j]
 s.fans=clamp(s.fans+delta);s.board=clamp(s.board+(j===2?1:j===1?2:0))
 for(let p of s.roster)p.morale=clamp(p.morale+[0,3,-2,1][j])
 let key=['','praise','demand','pledge'][j]
 s.news.unshift([key,(delta>0?'+':'')+delta+'%'])
 opinion(s,topic,key,delta,detail)
 if(j===3&&s.phase!=='off')s.promise=true
 return true
}
export function waive(s,p){
 let fee=p?guaranteed(p):0
 if(!permitted(s,'market')||s.live||!s.roster.includes(p)||unavailable(p)||college(s)||s.roster.length<=10||cash(s)<fee)return false
 if(hold(s,'waive',[p.id],fee,p.name))return false
 if(s.l==='US')for(let i=0;i<p.years;i++)s.guarantees.push({id:p.id,from:s.year+i,until:s.year+i,fee:guaranteed(p,i)});ledger(s,-fee,'waive');s.roster.splice(s.roster.indexOf(p),1)
 Object.assign(p,{source:'freeAgent',interest:36,ppg:p.stat.pts/Math.max(1,p.gp),games:p.gp,error:0,newOff:false,minutes:0,start:false,close:false})
 s.pool.push(p);for(let x of s.mail)if(x.id===p.id)x.closed=true
 mail(s,'waive',p.name,'market');return true
}
export function quota(s,players){
 let l=s.l,limit={KR:2,JP:4,CN:4,TW:4,TP:5,PH:4,AU:4,ES:8,DE:6,FR:6,IT:6,GR:7,TR:7,LT:6,RS:5,IL:6,BR:5,AR:5,PR:4}[l]
 if(!limit||s.sandbox)return true
 let f=players.filter(p=>!p.reserve&&p.nation!==me(s).nation)
 if(l==='KR' || l==='JP'){
 let asian=f.filter(p=>areas[1].includes(p.nation)).length
 return f.length-Math.min(1,asian)<=limit
 }
 return f.length<=limit
}
// Compact season register: id, name, position, age, rating, GP, PTS, REB, AST, MIN, FGM, FGA, 3PM, FTM, career GP, career PTS, nation.
function register(s,t){
 return s.book[t.id]??=squad(t,s.l,s.year).players.map(p=>[p.id,p.name,p.pos,p.age,p.rating,0,0,0,0,0,0,0,0,0,0,0,p.nation])
}
function addBox(s,t,group){
 let team=register(s,t)
 for(let p of group)if(p.stat.sec){
  let a=p.stat,row=team.find(r=>r[0]===p.id)
  if(!row){row=[p.id,p.name,p.pos,p.age,p.rating,0,0,0,0,0,0,0,0,0,0,0,p.nation];team.push(row)}
  for(let [i,n] of [1,a.pts,a.orb+a.drb,a.ast,a.sec/60,a.fg,a.fga,a.tp,a.ft].entries())row[5+i]+=n
 }
}
function simulation(s,a,b){
 let sec=s.l==='US'?48:40,plays=(s.l==='US'?99:s.l==='U'?69:77)+roll(s,11)-5
 let groups=[a,b].map(t=>register(s,t).slice().sort((x,y)=>y[4]-x[4]).slice(0,10)),points=[0,0]
 for(let g of groups)for(let p of g)p[5]++
 let elapsed=sec
 do{
 for(let g of groups)for(let j=0;j<5;j++){
 let p=g[j],r=g[j+5],m=r?Math.round(elapsed*(.60+random(s)*.14)):elapsed
 p[9]+=m;if(r)r[9]+=elapsed-m
 }
 for(let k=0;k<2;k++){
 let att=groups[k],def=groups[1-k],opp=sum(def,p=>p[4])/def.length
 for(let j=0;j<plays;j++){
 if(random(s)<.13)continue
 let i=roll(s,5),p=(random(s)<.68?att[i]:att[i+5])||att[i]
 if(random(s)<.126){
 for(let f=0;f<2;f++)if(random(s)<.745+(p[4]-65)*.003){p[13]++;p[6]++;points[k]++}
 continue
 }
 let three=random(s)<.45-.046*p[2];p[11]++
 if(random(s)<(three?.355:.531)+(p[4]-opp)*.003+(k===0?.009:0)){
 p[10]++;p[12]+=+three;p[6]+=2+three;points[k]+=2+three
 let h=att[roll(s,att.length)];if(h!==p&&random(s)<.7)h[8]++
 }else{
 let off=random(s)<.25,g=off?att:def
 g[Math.min(g.length-1,roll(s,5)+(random(s)<.33?5:0))][7]++
 if(off)j--
 }
 }
 }
 elapsed=5;plays=10
 }while(points[0]===points[1])
 return points
}
export function leaderboard(s){
 return s.splitStats.map(({row:r,team})=>({id:r[0],name:r[1],r,t:s.teams.find(t=>t.id===team)})).concat(Object.entries(s.book).flatMap(([id,rows])=>rows.filter(r=>r[5]).map(r=>({id:r[0],name:r[1],t:s.teams.find(t=>t.id===id),r})))).sort((a,b)=>b.r[6]/b.r[5]-a.r[6]/a.r[5])
}
function rebuild(s){
 let top=leaderboard(s)[0]
 if(top){s.leaders.unshift([s.year,top.id,top.name,top.r[5],top.r[6]]);s.leaders.length=Math.min(50,s.leaders.length)}
 if(!college(s)&&!s.draft)for(const a of s.draftAssets){
  if(a.used||!a.owner||a.owner===s.teamId)continue
  const target=s.teams.find(t=>t.id===a.owner)
  const candidate=s.pool.filter(p=>p.source==='draft'&&!p.draftOwner&&p.age>=18&&target&&quota({...s,teamId:target},register(s,target).map(r=>({nation:r[16]})).concat(p))).sort((x,y)=>y.rating-x.rating)[0]
  if(candidate){a.player=candidate.id;a.used=true;candidate.draftOwner=a.owner}
 }
 let market=s.pool.filter(p=>!p.foreignClub&&p.source!=='campus'&&p.age>=18&&(!college(s)||p.academic>=50)).sort((a,b)=>b.rating-a.rating)
 for(let t of standings(s).reverse()){
 let rows=register(s,t);delete t.spend
 if(t===me(s)){delete s.book[t.id];continue}
 let rebuild=t.w<t.l,weak=rows.reduce((a,b)=>a[4]<b[4]?a:b)
 for(let [j,p] of rows.entries()){
 let age=++p[3]
 const transferred=college(s)&&s.transfers.find(a=>a.id===p[0]&&a.team===t.id)
 if(transferred?transferred.eligible<=0:age>39||(college(s)&&age>22)||p===weak||market.some(q=>q.draftOwner===t.id)||rebuild&&age>32&&p[4]<72){
 // Recruitment must keep the opponent eligible under the same registration rules.
 let home={...s,teamId:t.id}
 let members=rows.map(r=>({nation:r[16]}))
 let idx=market.findIndex(q=>q.draftOwner===t.id&&quota(home,members.map((p,n)=>n===j?q:p)))
 if(idx<0)idx=market.findIndex(q=>!q.draftOwner&&(q.nation===t.nation||quota(home,members.map((p,n)=>n===j?q:p))))
 let hire=idx<0?null:market.splice(idx,1)[0]
 if(!hire)hire=player(s,j,56+roll(s,rebuild?17:12),t.nation,college(s)?18:20)
 let fresh=[hire.id,hire.name,hire.pos,hire.age,hire.rating,0,0,0,0,0,0,0,0,0,0,0,hire.nation]
 rows[j]=fresh
 if(j===0||p===weak)s.news.unshift([rebuild?'rebuild':'signed',t.name+' • '+hire.name])
 }else{
 p[4]=clamp(p[4]+(age<25?roll(s,rebuild?5:4):age>31?-roll(s,5):0),38,94)
 p[14]+=p[5];p[15]+=p[6];p.fill(0,5,14)
 }
 }
 rows.sort((a,b)=>b[4]-a[4]);t.pool=rows.map(r=>[r[0],r[1],r[2],0,r[3],0,r[16],r[4]])
 t.power=Math.round(sum(rows,p=>p[4])/rows.length);delete t.deals;delete t.tradeSize
 }
 s.news.length=Math.min(40,s.news.length)
 for(let a of s.alumni)if(a.pro&&s.year-a.year<16){
 if(a.year>=s.year)continue
 const l=a.pro.league||'US',t=list(l).find(t=>t.id===a.pro.team)
 const games=l==='US'?37+roll(s,46):Math.min(schedule(l).length,20+roll(s,16))
 const pts=Math.round(games*Math.max(2,(a.pro.rating-47)*(.35+random(s)*.42)))
 a.pro.gp+=games;a.pro.pts+=pts
 ;(a.seasons??=[]).push({year:s.year,league:l,team:t.id,teamName:t.name,gp:games,pts,reb:'—',ast:'—'})
 const b=s.passports[a.id]
 if(b){registerLine(b,s.year,l,t.id,games,pts,0,0);b.club=t.id;b.league=l}
 if(l==='US'&&s.year-a.year===2&&a.pro.rating<76){
  a.pro.league='ES';a.pro.team=club('ES',a.id%leagues.ES).id;a.dest='abroad'
  if(b){b.club=a.pro.team;b.league='ES';b.stops.push([s.year,s.day,'ES',a.pro.team,'abroad'])}
  mail(s,'abroad',a.name,'league')
 }
 }
}
function poolPlay(comp){
 let n=comp.field.length,ng=Math.max(1,Math.ceil(n/5))
 comp.groups=seq(ng,i=>comp.field.filter((_,j)=>j%ng===i).map(t=>({id:t.id,w:0,l:0,pf:0,pa:0})))
 comp.fixtures=[]
 for(let g of comp.groups){
 let a=g.map(t=>t.id);if(a.length%2)a.push(null)
 for(let r=0;r<a.length-1;r++){
 let next=comp.fixtures[r]??=[]
 for(let j=0;j<a.length/2;j++)if(a[j]&&a.at(-j-1))next.push([a[j],a.at(-j-1)])
 a.splice(1,0,a.pop())
 }
 }
}
function progress(s,comp,q,pp,won,scores){
 if(comp.local&&domesticRules.localRound(s,comp,pp,won,scores)){s.queue.unshift(q);return}
 if(comp.clubRoute)return advanceClub(s,comp,q,pp,won,scores)
 if(comp.federation&&q.kind==='national'){
  const stage=comp.stage
  nationalResult(s,comp,pp,won,scores)
  if(q.active&&stage!==comp.stage&&comp.stage==='finals')mail(s,'qualify',comp.finals.includes(s.nat)?'✓':'×','national')
  // Put a club interval between two-game windows instead of making one long block.
  if(comp.stage!=='finished'){
   const window=['pre','qualifying','second'].includes(stage)&&comp.round%2===0
   s.queue.splice(window&&s.role!=='national'?Math.min(2,s.queue.length):0,0,q)
  }
  return
 }
 let field=comp.field
 if(comp.opening){
  const played=new Set(comp.opening.flat()),advancing=new Set(won.map(t=>t.id))
  comp.field=field.filter(t=>!played.has(t.id)||advancing.has(t.id))
  delete comp.opening;comp.round++;s.queue.unshift(q);return
 }
 if(comp.confRound){
 let winners=new Set(won.map(t=>t.id))
 comp.confRound=comp.confRound.map(g=>g.filter((t,i)=>winners.has(t.id)||(s.conferenceSeason?i<g.length-2*confGames(g):i*2===g.length-1)))
 if(comp.confRound.some(g=>g.length>1))s.queue.unshift(q)
 else{let auto=comp.confRound.flat();if(auto.some(t=>t.id===s.teamId))mail(s,'confRound','✓','league');comp.field=auto;delete comp.confRound;collegeBracket(s,standings(s),auto)}
 return
 }
 if(comp.playIn){
 let x=comp.playIn
 if(!x.seventh){
 const losers=[0,1].map(i=>pp[i*2].find(t=>t.id!==won[i*2].id).id)
 comp.drawGroups={missed:x.divisions.flatMap(d=>d.slice(10).map(t=>t.id)),low:x.divisions.flatMap(d=>d.slice(8,10).map(t=>t.id)),losers}
 x.seventh=[won[0],won[2]];x.pairs=[0,1].map(i=>[pp[i*2].find(t=>t.id!==won[i*2].id),won[i*2+1]])}
 else{let a=x.divisions.map((d,i)=>[...d.slice(0,6),x.seventh[i],won[i]])
 comp.field=[...a[0].slice(0,4),...a[1],...a[0].slice(4)]
 delete comp.playIn}
 s.queue.unshift(q);return
 }
 if(comp.fixtures?.length){
 for(let [i,[a,b]] of pp.entries()){
 let [x,y]=scores[i]
 for(let t of comp.groups.flat())if(t.id===a.id||t.id===b.id){
 t.pf+=t.id===a.id?x:y;t.pa+=t.id===a.id?y:x;t[won[i].id===t.id?'w':'l']++
 }
 }
 comp.fixtures.shift()
 if(!comp.fixtures.length){
 let rate=t=>t.w/Math.max(1,t.w+t.l),sort=(a,b)=>rate(b)-rate(a)||(b.pf-b.pa)-(a.pf-a.pa)
 for(let g of comp.groups)g.sort(sort)
 let seeds=seq(5,i=>comp.groups.map(g=>g[i]).filter(Boolean).sort(sort)).flat().slice(0,comp.count)
 comp.field=seeds.map(r=>field.find(t=>t.id===r.id))
 if(q.active)mail(s,'qualify',comp.field.some(t=>t.id===(q.kind==='cup'?s.teamId:s.nat))?'✓':'×','league')
 }
 }else if(comp.series){
 for(let t of won)comp.wins[t.id]=(comp.wins[t.id]||0)+1
 if(comp.games.every(p=>p.some(t=>comp.wins[t.id]>=comp.target))){
 let victors=comp.games.map(p=>p.find(t=>comp.wins[t.id]>=comp.target))
 if(q.kind==='playoffs'&&s.l==='KR'){
  const eliminated=comp.games.flat().filter(t=>!victors.includes(t)).map(t=>t.id)
  ;(comp.eliminatedGroups??=[]).push(eliminated)
 }
 if(s.l==='US'&&victors.length>2){
 let half=victors.length/2
 victors=[...victors.slice(0,half/2),...victors.slice(half),...victors.slice(half/2,half)]
 }
 comp.field=[...field.slice(0,field.length-2*victors.length),...victors];comp.games=null;comp.round++
 }
 }else{comp.field=[...won,...field.slice(pp.length,field.length-pp.length)];comp.round++}
 if(comp.field.length>1)s.queue.splice(q.kind==='cup'?Math.min(comp.fixtures?.length?1:4,s.queue.length):0,0,q)
 else if(comp.local)domesticRules.recordLocalWinner(s,comp)
 else if(!comp.friendly)s.honours.push([q.kind,comp.c,comp.field[0].name])
}


// Management decisions persist in the career, never in view state.
export function scoutTerms(s,p,method='filmStudy',lead=-1){
 const a=employee(s,lead),local=p.nation===me(s).nation||a?.region===p.nation
 const deep=reportLevel(s,p)>0
 const days=3+Number(deep)-(method==='filmStudy'?Math.floor((employee(s,7)?.grade||0)/3):0)-Math.floor(((a?.grade||s.staff[0])-1)/2)-Math.floor(me(s).facilities.gym/3)
 const visit=method==='fieldStudy'
 return {days:Math.max(1,days+Number(visit)-Number(a?.region===p.nation)),fee:((local?15:20)+(visit?(local?10:20):method==='interview'?5:0))/1000}
}
export function watchList(s,slot){
 return s.pool.filter(p=>p.pos===slot&&p.age>=18&&p.source!=='draft'&&p.source!=='campus'&&(!college(s)||p.academic>=50))
 .sort((a,b)=>fit(s,b)-fit(s,a)||a.id-b.id).slice(0,3)
}
export function fit(s,p){
 const [lo,hi]=estimate(s,p),depth=eligible(s).filter(x=>x.pos===p.pos).length
 return Math.round((lo+hi)/2+Math.max(0,2-depth)*6-Math.min(12,p.salary/cap(s)*45))
}
const renewalDue=s=>s.day+Math.max(1,s.rounds-leagueDay(s))
function annotateNotice(s,o,p){
 const a=officer(s,'noticeLead')
 o.body=p.name;o.tab=s.reserve.includes(p)?'office':'roster'
 delete o.agent;delete o.warning
 if(!a)return
 const rate=proposedRate(p,a)
 o.agent=a.id;o.tab='office'
 o.body=a.name+' → '+p.name+' · +'+Math.round((rate-1)*1000)/10+'%'
 o.warning=rate>1+s.limit/100+1e-7?'limit':!renewable(s,p,p.salary*rate)?'overCap':''
}
function refreshRenewals(s){
 if(college(s))return
 const candidates=expiring(s),due=renewalDue(s),months=Math.ceil((s.rounds-leagueDay(s))*12/s.rounds)
 for(const o of s.mail)if(o.year===s.year&&(o.key==='renew'&&o.months||o.key==='renewOffers')){
  const p=candidates.find(p=>p.id===o.id)
  if(!p||o.key==='renewOffers'&&!p.review)o.closed=true
  else if(!o.closed)o.due=due
 }
 const threshold=months<=1?1:months<=3?3:months<=6?6:12
 for(const p of candidates){
  const marker=s.year+'-'+threshold
  if(p.notice===marker)continue
  p.notice=marker
  if(s.mail.some(o=>o.year===s.year&&o.key==='renew'&&o.id===p.id&&o.months===threshold&&!o.closed))continue
  const o=mail(s,'renew',p.name,'roster',due,p.id)
  o.months=threshold;annotateNotice(s,o,p)
 }
}
export function monitor(s){
 if(s.role==='national')return
 refreshRenewals(s)
 for(const p of s.roster){
  if(p.morale<45&&!p.talkDue&&!p.hurt){
   p.talkDue=s.day+4
   mail(s,'meeting',p.name,'roster',p.talkDue,p.id)
  }
  if(p.talkDue&&p.talkDue<=s.day){p.morale=clamp(p.morale-4);p.talkDue=0}
 }
 for(let i=0;i<5;i++){
  const available=eligible(s).filter(p=>p.pos===i).length
  if(available<2&&!s.vacancies.includes(i)){
   s.vacancies.push(i)
   let list=watchList(s,i)
   let x=mail(s,'vacancy',pos[i]+' · '+list.map(p=>p.name).join(' / '),'market',available?0:s.day+2,list[0]?.id)
   x.position=i
  }else if(available>=2&&s.vacancies.includes(i)){
   s.vacancies=s.vacancies.filter(j=>j!==i)
   for(let o of s.mail)if(o.position===i)o.closed=true
  }
 }
 if(s.day%8===1){
  let channels=college(s)?['school','portal','academy','college']:['freeAgent','draft','academy','abroad']
  let key=channels[Math.floor(s.day/8)%4]
  let best=s.pool.filter(p=>key==='abroad'?p.nation!==me(s).nation:p.source===key).sort((a,b)=>fit(s,b)-fit(s,a))[0]
  if(best)mail(s,key,pos[best.pos]+' · '+best.name+' · '+estimate(s,best).slice(0,2).join('–'),'market',0,best.id)
 }
}
export function talk(s,p,pledge){
 if(!p||s.live||!s.roster.includes(p)||p.hurt||p.trial||p.lastTalk===s.year+'-'+s.day)return false
 p.lastTalk=s.year+'-'+s.day
 if(p.cooldown>0)return false
 p.cooldown=10;p.talkDue=0
 p.morale=clamp(p.morale+(pledge?6:2))
 if(pledge)p.trial={left:3,seconds:0}
 for(let o of s.mail)if(o.id===p.id&&o.key==='meeting')o.closed=true
 mail(s,pledge?'pledgedMin':'meeting',p.name,'roster',0,p.id)
 return true
}
export function recover(s,p,fast=false){
 if(!p||s.live||!s.roster.includes(p)||p.hurt<1||p.treatment||cash(s)<(fast?.05:.025))return false
 ledger(s,fast?-.05:-.025,'medical')
 p.treatment=fast?'fast':'safe'
 if(fast)p.hurt=Math.max(0,p.hurt-1)
 if(!p.hurt)cleared(s,p)
 return true
}
function cleared(s,p){
 const r=p.injury,fit=r&&r.plan===recommended(r.site)
 p.ramp=p.treatment==='safe'?3:r&&!fit&&r.grade>1?2:1
 p.risk=p.treatment==='fast'?4+(r?.grade||0):r&&!fit&&r.grade>1?3:0
 if(r){p.priorInjury={...r,end:s.day,endYear:s.year,treatment:p.treatment};(p.medicalLog??=[]).unshift(p.priorInjury);p.medicalLog.length=Math.min(24,p.medicalLog.length);delete p.injury}
 p.treatment=null
 for(let o of s.mail)if(o.id===p.id&&o.key==='injury')o.closed=true
 mail(s,'return',p.name+' · '+pos[p.pos],'roster',0,p.id).preInjury=r?.minutes
}
function afterGame(s,p,x){
 if(p.ramp&&x.stat.sec){p.ramp--;if(!p.ramp)mail(s,'fullLoad',p.name,'tactics')}
 if(p.trial){
  p.trial.seconds+=x.stat.sec
  if(--p.trial.left===0){
   let kept=p.trial.seconds>=3*15*60
   p.morale=clamp(p.morale+(kept?9:-12));s.board=clamp(s.board+(kept?1:-2))
   mail(s,kept?'cheers':'doubts',p.name+' · '+(p.trial.seconds/180).toFixed(1)+' MIN','roster',0,p.id);delete p.trial
  }
 }
}

// All dollar figures are simulated millions. The brackets are game rules.
export function commitments(s,years=4){
 return seq(years,i=>{
  const active=s.roster.filter(p=>p.years>i&&(!p.newOff||i)&&p.contractType!=='twoWay')
  const base=sum(active,p=>p.newOff&&!i?0:annual(p,i)),dead=sum(s.guarantees||[],g=>(!g.from||g.from<=s.year+i)&&g.until>=s.year+i?g.fee:0)
  let tax=0
  if(s.l==='US'){
   tax=seasonTax(s.year+i,base+dead,s.taxYears.filter(Boolean).length>=3)
  }
  const ceiling=s.l==='US'?limits(s.year+i).cap:cap(s)
  return {year:s.year+i,base,dead,guaranteed:sum(active,p=>guaranteed(p,i)),tax,space:ceiling-base-dead,players:active.length}
 })
}
export function rights(s,p){
 const years=p.service||0
 return s.l==='US'&&years>=3?'bird':s.l==='US'&&p.pick&&years<4?'restricted':'renew'
}
export function legacyCost(s){return sum(s.guarantees,g=>(!g.from||g.from<=s.year)&&g.until>=s.year?g.fee:0)}
function shiftRecord(s,t,p,arrival){
 let rows=s.book[t.id]
 if(!rows)return
 let i=rows.findIndex(r=>r[0]===p.id)
 if(i<0)return
 const old=rows[i]
 if(old[5])s.splitStats.push({team:t.id,row:old})
 rows[i]=[arrival.id,arrival.name,arrival.pos,arrival.age,arrival.rating,0,0,0,0,0,0,0,0,0,0,0,arrival.nation]
}
function picksFor(s){return seq(Math.max(draftRules(s).rounds,s.picks),i=>({year:s.year,round:i+1,origin:s.teamId,owner:i<draftRules(s).rounds-s.picks?null:s.teamId,used:i<draftRules(s).rounds-s.picks}))}
export function deal(s,out,t,incoming,pick=0,protection=null){
 if(!permitted(s,'market')||college(s)||s.live||s.role==='national'||!s.teams.includes(t)||t===me(s)||!Number.isInteger(pick)||pick<0||pick>s.picks||leagueDay(s)>Math.floor(s.rounds*.7))return false
 if(!out.length||out.length!==incoming.length||out.length>3||new Set(out).size!==out.length||new Set(incoming).size!==incoming.length)return false
 if(out.some(p=>!s.roster.includes(p)||unavailable(p)||p.hurt||p.reserve)||incoming.some(j=>!Number.isInteger(j)||j<0||s.trades.includes(t.id+j)))return false
 const squadB=squad(t,s.l,s.year).players,take=incoming.map(j=>squadB[j])
 if(take.some(q=>!q||q.hurt||[...s.roster,...s.reserve].some(p=>p.id===q.id)))return false
 const opponent=squadB.map((x,j)=>({...x,salary:t.deals?.[j]?.salary??salary(s,x)}))
 if(s.l==='KR')normalizeKR(s,opponent)
 let costs=incoming.map(j=>opponent[j].salary),plus=sum(costs),minus=sum(out,p=>p.salary)
 const young=t.w<t.l||!t.w&&!t.l&&t.power<68
 const score=p=>p.rating+(30-p.age)*(young?.85:.3)+(young&&p.age<25?1:-.4)*(p.years||1)+(squadB.filter(x=>x.pos===p.pos).length<3?2:0)
 const future=protection!==null
 if(future&&pick===s.draftAssets.length&&s.l==='US')return false
 if(future&&(s.rightsBook.some(r=>r.origin===s.teamId&&r.round===1)||s.swapRight||s.draftAssets.some(x=>x.protection)||s.l!=='US'||![0,5,10].includes(protection)||s.encumbered.length||s.draftAssets.some(x=>x.roll)))return false
 const theirs=t.spend??cap(s)*.9
 const total=activePay(s.roster)+legacyCost(s)+reservedPay(s)
 if(out.some(p=>p.untilDay||p.contractType==='twoWay'))return false
 if(!s.sandbox&&sum(take,score)>sum(out,score)+pick*(young?8:6)+(future?(young?10:6)*(1-protection/30):0))return false
 if(!s.sandbox&&s.l==='US'&&(!usTrade(s.year,total,minus,plus,out.length,s.hardLimit??Infinity)||!usTrade(s.year,theirs,plus,minus,take.length)))return false
 if(!s.sandbox&&!['US','KR'].includes(s.l)&&Math.max(total-minus+plus,theirs+minus-plus)>cap(s)*(s.l==='JP'&&s.domesticEdition?1:1.12))return false
 take.forEach((p,i)=>p.salary=costs[i])
 const updated=s.roster.map(p=>out.includes(p)?take[out.indexOf(p)]:p)
 const opposite=opponent.map((p,j)=>incoming.includes(j)?out[incoming.indexOf(j)]:p)
 if(!krAllowed(s,updated,areas[1],s.roster)||!krAllowed(s,opposite,areas[1],opponent))return false
 if(!quota(s,updated)||!quota({...s,teamId:t.id},opposite))return false
 if(pick&&(s.rightsBook.some(a=>a.year===s.year)||s.l==='US'&&pick===s.picks&&(s.encumbered.length||s.rightsBook.some(a=>a.origin===s.teamId&&a.year===s.year+1&&a.round===1))))return false
 const assets=s.draftAssets.filter(a=>a.owner===s.teamId&&!a.used).slice(-pick)
 if(pick&&s.swapRight)return false
 if(pick&&(assets.length!==pick||assets.some(a=>a.protection)))return false
 for(const [i,q] of take.entries()){
  const p=out[i],j=incoming[i]
  q.salary=costs[i];q.minutes=p.minutes;q.start=p.start;q.close=p.close;q.service=0
  ;[p.no,q.no]=[q.no,p.no]
  track(s,q,s.teamId,s.l,'trade');track(s,p,t.id,s.l,'trade');shiftRecord(s,t,q,p);shiftRecord(s,me(s),p,q)
  s.trades.push(t.id+j);t.deals??={};t.deals[j]=p
  for(const o of s.mail)if(o.id===p.id)o.closed=true
 }
 t.spend=theirs+minus-plus
 if(future)s.encumbered.push({owner:t.id,year:s.year+1,round:1,protection,origin:s.teamId})
 if(pick)for(const a of assets)a.owner=t.id
 s.picks-=pick;s.roster=updated;numbers([...s.roster,...s.reserve])
 const details=out.map(p=>p.name).join(' + ')+' → '+take.map(p=>p.name).join(' + ')
 s.moves.unshift({year:s.year,day:s.day,team:t.id,details,pick})
 publicEvent(s,'tradeQ',details);mail(s,'trade',details,'roster');monitor(s);return true
}

export function recruit(s,p,action){
 if(!college(s)||s.live||!s.pool.includes(p)||p.age<18||p.rejected)return false
 const step=p.contact||0
 if(action!==step||step>=3||s.phase==='off'&&p.source==='portal'&&p.academic<50)return false
 let cost=[.005,.025,.05][step]
 if(cash(s)<cost||s.recruitSpent+cost>1)return false
 ledger(s,-cost,'recruit');s.recruitSpent+=cost;p.contact=step+1
 p.rival??=s.teams.filter(t=>t.id!==s.teamId)[p.id%(s.teams.length-1)].id
 p.interest=clamp(p.interest+[4,7,12][step]+Math.floor((employee(s,8)?.grade||0)/2))
 if(step===2){
  let competitor=s.teams.find(t=>t.id===p.rival)
  p.rejected=p.interest+s.fans*.12<competitor.power-5
  if(!p.rejected)p.committed=true
  mail(s,p.rejected?'declined':'verbal',p.name+' · '+competitor.name,'market',0,p.id)
 }
 return true
}
export function declare(s,p){
 if(!college(s)||s.live||!s.roster.includes(p)||p.eligible<=1||p.transferTo||p.newOff||p.reserve||s.phase!=='off')return false
 p.declared=!p.declared
 mail(s,p.declared?'declare':'withdraw',p.name,'roster',0,p.id);return true
}
function logYear(s,p){
 if(p.newOff)return
 p.seasons??=[]
 if(!p.seasons.some(r=>r.year===s.year&&r.team===s.teamId))
  p.seasons.push({year:s.year,league:s.l,team:s.teamId,teamName:me(s).name,splits:p.splits,gp:p.gp,pts:p.stat.pts,ast:p.stat.ast,reb:p.stat.orb+p.stat.drb})
}
export function graduates(s){
 return s.roster.filter(p=>!p.newOff&&!p.reserve&&p.age>=18&&(p.declared||p.eligible<=1&&!p.transferTo))
}
// Change jobs at the off-season boundary without creating a different save slot.
export function takeProJob(s,i){
 if(!college(s)||s.phase!=='off'||s.live||!Number.isInteger(i)||i<0||i>=leagues.US)return false
 const cohort=graduates(s)
 if(!cohort.length)return false
 const pro=create('US',i,'gm',s.sandbox,s.seed,s.nat)
 Object.assign(pro,{year:s.year,uid:s.uid,seed:s.seed,careerId:s.careerId,slot:s.slot,revision:s.revision,edition:s.edition,mods:s.mods,parentSupport:s.parentSupport,
  priorCampus:{id:s.teamId,name:me(s).name,history:s.history,alumni:s.alumni,reports:s.reports,students:cohort.map(p=>p.id)},msg:s.msg,mail:[],posts:s.posts,news:s.news})
 Object.assign(pro,{ticketHistory:s.ticketHistory,requests:s.requests,threshold:s.threshold,detail:s.detail.filter(l=>l!=='US'),youthLog:s.youthLog,assignments:s.assignments})
 for(const key of ['worldFinish','seniorHistory','ntPlan','ntTraining','hostApproval','easternGames'])if(s[key]!=null)pro[key]=structuredClone(s[key])
 pro.passports=structuredClone(s.passports);pro.fanBase=s.fanBase;pro.media=s.media;pro.bonds=s.bonds;pro.notebook=structuredClone(s.notebook);pro.reportLog=structuredClone(s.reportLog);pro.career.previous=s.teamId;pro.profile=s.profile;pro.transfers=s.transfers;pro.worldRanks=s.worldRanks;pro.internationalLog=s.internationalLog
 for(const p of [...pro.roster,...pro.reserve])p.age+=s.year-2026
 season(pro);delete pro.pathways;pro.prePathways=true;for(const p of pro.pool)delete p.path;pro.phase='off';pro.queue=[];pro.cups=[];pro.day=pro.rounds;pro.draftSlot=1+(i+pro.year)%leagues.US
 pro.pool=pro.pool.filter(p=>p.source!=='draft')
 for(const source of cohort){
  if([...pro.roster,...pro.reserve,...pro.pool].some(p=>p.id===source.id))continue
  const p=structuredClone(source);logYear(s,p);track(pro,p,s.teamId,'U','college')
  let stats=p.seasons.filter(r=>r.league==='U')
  p.campus={id:s.teamId,name:me(s).name,gp:sum(stats,r=>r.gp),pts:sum(stats,r=>r.pts)}
  p.games=p.campus.gp;p.ppg=+(p.campus.pts/Math.max(1,p.games)).toFixed(1)
  p.source='draft';p.salary=salary(pro,p)*.45;p.interest=85;p.error=0;p.red=false
  delete p.trial;delete p.no;delete p.declared
  pro.pool.unshift(p);pro.reports[p.id]={level:3,day:pro.day,year:pro.year,by:5}
 }
 if(!pro.pool.some(p=>p.source==='draft'))return false
 // Import actual opponents from the completed season, without inventing a second class.
 const taken=new Set([...pro.roster,...pro.reserve,...pro.pool].map(p=>p.id))
 const rivals=standings(s).filter(t=>t.id!==s.teamId)
 for(const t of rivals){
  const rows=s.book[t.id]?.filter(r=>r[3]>=19&&r[5]&&!taken.has(r[0])).sort((x,y)=>y[6]-x[6])||[]
  for(const row of rows.filter((r,i)=>i===0||r[3]>=22&&r[4]>=68)){
  const source=squad(t,'U',s.year).players.find(x=>x.id===row[0])
  if(!source)continue
  const p=structuredClone(source)
  p.source='draft';p.games=row[5];p.ppg=+(row[6]/row[5]).toFixed(1)
  p.campus={id:t.id,name:t.name,gp:row[5],pts:row[6]}
  p.seasons=[{year:s.year,league:'U',team:t.id,teamName:t.name,gp:row[5],pts:row[6],reb:row[7],ast:row[8]}]
  p.academic=60;p.salary=salary(pro,p)*.45;p.interest=66;p.error=roll(pro,17)-8
  pro.pool.push(p);taken.add(p.id);track(pro,p,t.id,'U','college')
  }
 }
 pro.mail=[];startDraft(pro);mail(pro,'draft',me(s).name+' → '+me(pro).name,'market')
 for(let key of Object.keys(s))delete s[key]
 Object.assign(s,pro)
 return true
}

export const annual=(p,i)=>+(p.salary*(1+(p.rate||0))**Math.max(0,i-(p.newOff?1:0))).toFixed(4)
export function guaranteed(p,i){
 if(i===undefined)return sum(seq(p.years),j=>guaranteed(p,j))
 return p.newOff&&!i?0:annual(p,i)*(p.option?.3:.6)
}
export function exercise(s,p){
 if(!permitted(s,'market')||s.live||!s.roster.includes(p)||!p.option||p.years!==1||college(s)||p.rfa)return false
 if(!renewable(s,p,p.salary))return false
 p.years++;p.option=false;mail(s,'exercise',p.name,'roster');return true
}
function expireTerms(s){
 s.pending=s.pending.filter(o=>o.due>s.day&&s.pool.some(p=>p.id===o.id))
 for(const p of s.roster.slice())if(p.untilDay&&p.untilDay<=s.day){
  s.roster.splice(s.roster.indexOf(p),1)
  Object.assign(p,{source:'freeAgent',salary:p.ask,games:p.gp,ppg:p.stat.pts/Math.max(1,p.gp),start:false,minutes:0,close:false})
  delete p.untilDay;s.pool.push(p);mail(s,'shortTerm',p.name,'market',0,p.id)
 }
}
function settlePicks(s){
 for(const r of s.rightsBook)if(r.origin===s.teamId&&r.year===s.year&&s.draftAssets[r.round-1])s.draftAssets[r.round-1].owner=r.owner
 const a=s.encumbered.find(x=>x.year===s.year)
 if(!a)return
 const asset=s.draftAssets[0]
 Object.assign(asset,a);s.encumbered=s.encumbered.filter(x=>x!==a);s.picks--
}
function lottery(s){
 const a=s.draftAssets[0]
 if(!a?.protection||s.draftSlot>a.protection||a.used)return
 s.encumbered.push({...a,year:s.year+1,roll:true,protection:0})
 a.owner=s.teamId;a.protected=true;s.picks++
 mail(s,'protection','#'+s.draftSlot+' → '+(s.year+1),'finance')
}
function student(p){
 p.scholar??=!p.reserve;p.nil??=+(Math.max(0,p.rating-59)*.007).toFixed(3)
 p.wait??=0
}
export function funding(s){
 const group=s.roster.filter(p=>p.scholar)
 return {count:group.length,school:sum(group,p=>p.salary),outside:sum(s.nilBook.filter(o=>o.year===s.year&&o.paid),o=>o.amount)/1e6}
}
export function transfer(s,p,retain){
 if(!college(s)||s.phase!=='off'||s.live||!s.roster.includes(p)||p.reserve||p.declared||p.eligible<=1||p.newOff||p.transferTo||p.retained===s.year)return false
 if(retain){
  if(!p.request||cash(s)<.03)return false
  ledger(s,-.03,'retain');p.retained=s.year;p.request=false;p.morale=clamp(p.morale+14)
 }else{
  const choices=s.teams.filter(t=>t.id!==s.teamId&&!s.roster.some(q=>q.transferTo===t.id))
  const target=choices[p.id%choices.length];p.transferTo=target.id;p.request=false
  mail(s,'portal',p.name+' → '+target.name,'league')
 }
 return true
}
export function combine(s,p){
 if(!college(s)||s.phase!=='off'||s.live||!s.roster.includes(p)||p.reserve||p.newOff||!p.declared&&p.eligible>1||p.combine?.year===s.year)return false
 const score=Math.round((p.speed+p.jump+p.handle+p.power+p.guard)/5)
 p.combine={year:s.year,score,bonus:clamp(Math.round((score-65)/3),-4,5)}
 mail(s,'combine',p.name+' · '+score,'roster',0,p.id);return true
}
const constructionKeys=['gym','clinic','arena']
export function constructionQuote(s,key){
 const level=me(s).facilities[key],cost=350000*level
 const fund=Math.min(cost,s.parentSupport.funds[key]||0)
 return {level,fund,due:cost-fund}
}
export function construct(s,key){
 if(!permitted(s,'budget')||!constructionKeys.includes(key)||s.live||s.builds.some(b=>b.key===key))return false
 const {level,fund,due}=constructionQuote(s,key)
 if(!Number.isInteger(level)||level<1||level>=6||me(s).budget<due&&due>0)return false
 if(hold(s,'facility',[key,level,fund],due/1e6,key))return false
 if(fund)s.parentSupport.funds[key]-=fund
 if(due)ledger(s,-due/1e6,key)
 s.builds.push({key,left:level*3,fund});return true
}
export function changeTeam(s,id){
 if(s.live||s.phase!=='off'||!s.profile.offers?.includes(id)||s.career.clubJob||s.role==='national')return false
 const previous=s.teamId
 if(s.profile.years[0])s.profile.years[0].destination=id
 rollover(s)
 if(s.upper){const old=me(s);old.pool=s.roster.map(compactPlayer);delete old.budget;delete old.facilities;s.second=s.teams;s.teams=s.upper;s.upper=null;s.teamId=id}
 const old=me(s),target=s.teams.find(t=>t.id===id)
 if(old!==target)old.pool=s.roster.map(compactPlayer)
 delete old.budget;delete old.facilities
 s.teamId=id;s.career.previous=previous;s.offers=[];s.bonds={};s.fanBase={local:50,core:50,results:50,trust:50,kept:0,broken:0,years:s.fanBase.years}
 target.facilities={gym:1,clinic:1,arena:1};target.budget=(s.sandbox?100000:s.l==='US'?95:15)*1e6
 s.roster=squad(target,s.l,s.year,true).players.map((p,j)=>initContract(s,p,j))
 s.reserve=s.roster.splice(13)
 const factor=Math.min(1,.88*cap(s)/payroll(s))
 for(const p of s.roster)p.salary=+(p.salary*factor).toFixed(3)
 normalizeKR(s,s.roster);s.taxYears=[];s.book={};s.ledger=[];s.builds=[];s.encumbered=[];s.guarantees=[];s.pickLog=[];s.directors={};s.staffTerms={};s.noticeLead=s.delegate=0;s.staff=s.trainingBase=[1,1,1]
 s.staff=s.staff.slice();s.board=65;s.fans=50;s.rank=standings(s).indexOf(target)+1;s.plan=plan()
 s.profile.until=s.year+2;s.mail=[];season(s);return true
}

// A background season has its own random stream and one scoring vector per club.
// A transferred scorer keeps his old points in the register, never on the replacement.
function startWorld(s){
 s.world={}
 if(s.role==='national')return
 const blocked=new Set([...s.roster,...s.reserve,...s.pool.filter(p=>!p.foreignClub)].map(p=>p.id))
 s.pool=s.pool.filter(p=>!p.foreignClub)
 for(const l of Object.keys(leagues)){
  if(l===s.l||l==='U')continue
  const teams=leagueTeams(s,l)
  s.world[l]={logs:[],seed:(s.year*977+teams.length*41+l.charCodeAt(0)*13+l.charCodeAt(1))>>>0,round:0,rows:teams.map(t=>[0,0,0,0,t.power,...seq(10,()=>0)])}
  if(college(s))continue
  for(let j=0;j<Math.min(3,teams.length);j++){
  const t=teams[(s.year+j)%teams.length]
  const p=s.replacements[t.id]||squad(t,l,s.year).players[6]
  if(!p||blocked.has(p.id)||p.age>39)continue
  blocked.add(p.id)
  const past=s.passports[p.id]
  if(past?.club&&past.club!==t.id)continue
  if(past)p.seasons=past.games.filter(x=>x[1]!=='N').map(([year,league,team,gp,pts,reb,ast])=>({year,league,team,teamName:team,gp,pts,reb,ast}))
  track(s,p,t.id,l,'abroad')
  s.pool.push({...p,source:'abroad',foreignClub:{id:t.id,name:t.name,league:l,slot:teams.indexOf(t)},salary:salary(s,p),interest:64,error:4,games:0,ppg:0})
  }
 }
}
function worldTeams(s,l){
 return leagueTeams(s,l).map(t=>s.replacements[t.id]?{...t,deals:{6:s.replacements[t.id]}}:t)
}
export function worldTable(s,l){
 const state=s.world[l]
 if(!state)return []
 return standings({teams:worldTeams(s,l).map((t,i)=>{
  const [w,loss,pf,pa]=state.rows[i]
  return {...t,i,w,l:loss,pf,pa}
 })})
}
function advanceWorld(s,round,only=''){
 for(const [l,g] of Object.entries(s.world||{})){
  if(only?l!==only:l===s.secondary)continue
  const rounds=only?s.extra.rounds:(cache[l]??=schedule(l))
  if(s.detail.includes(l)&&!g.rotation)g.rotation=worldTeams(s,l).map(t=>squad(t,l,s.year).players.slice(0,10).map(p=>p.rating))
  const end=only?round:Math.min(rounds.length,Math.floor(rounds.length*round/s.rounds))
  while(g.round<end)for(const [i,j] of rounds[g.round++]){
   if(!g.rows[i]||!g.rows[j])continue
   const a=g.rows[i],b=g.rows[j],pace=l==='US'?110:81
   let x=pace+a[4]-66+roll(g,31)-15,y=pace+b[4]-68+roll(g,31)-15
   if(s.detail.includes(l)){[x,y]=detailedScore(g,l,i,j);g.detailed=(g.detailed||0)+1}
   if(x===y)x++
   const seed=roll(g,4294967295)
   if(!g.logs){g.logs=[];g.start=g.round}
   g.logs.push([g.round,i,j,x,y,seed])
   for(const [r,forPts,against] of [[a,x,y],[b,y,x]]){
    r[+(against>forPts)]++;r[2]+=forPts;r[3]+=against
    const stats=boxLine(forPts,r===a?seed:seed^0x6db6db6d,l,r===a?i:j)
    while(r.length<15)r.push(0)
    for(let k=0;k<stats.length;k++)r[5+k]+=stats[k][0]
   }
  }
 }
 for(const p of s.pool)if(p.foreignClub){
  const t=p.foreignClub,r=s.world[t.league].rows[(t.slot??Number(t.id.slice(t.league.length)))]
  p.games=r[0]+r[1];p.ppg=+(r[11]/Math.max(1,p.games)).toFixed(1)
 }
}
function importPlayer(s,p){
 const t=p.foreignClub,g=s.world[t.league],i=(t.slot??Number(t.id.slice(t.league.length))),r=g.rows[i]
 const stat=foreignLog(s,t.league,i,6)
 const reserve=player(s,6,59,club(t.league,i).nation,20)
 s.replacements[t.id]=reserve;if(g.rotation)g.rotation[i][6]=reserve.rating
 ;(p.seasons??=[]).push({year:s.year,league:t.league,team:t.id,teamName:t.name,gp:r[0]+r[1],pts:r[11],ast:sum(stat,a=>a.ast),reb:sum(stat,a=>a.reb)})
 ;(g.splits??=[]).push({id:p.id,name:p.name,club:i,round:g.round,pts:r[11],gp:r[0]+r[1]})
 r[11]=0
 for(const c of s.cups.filter(c=>c.kind==='cup')){
  const entry=c.field.find(x=>x.id===t.id)
  if(entry)entry.deals={6:reserve}
  if(c.stats?.[t.id]){
   const rows=c.stats[t.id],j=rows.findIndex(x=>x[0]===p.id)
   if(j>=0){(c.departures??=[]).push(rows[j]);rows.splice(j,1);rows.push([reserve.id,reserve.name,reserve.pos,reserve.age,reserve.rating,0,0,0,0,0,0,0,0,0,0,0,reserve.nation])}
  }
 }
 delete p.foreignClub
}
function trackTransfers(s){
 for(const x of s.transfers){
  if(x.eligible<=0)continue
  const r=s.book[x.team]?.find(r=>r[0]===x.id)
  if(!r)continue
  x.seasons.push({year:s.year,team:x.team,league:'U',teamName:s.teams.find(t=>t.id===x.team).name,gp:r[5],pts:r[6],ast:r[8],reb:r[7]})
  if(s.passports[x.id])registerLine(s.passports[x.id],s.year,'U',x.team,r[5],r[6],r[7],r[8])
  if(--x.eligible>0)continue
  const l=r[4]>=69?'US':'ES',t=club(l,x.id%leagues[l])
  let pick=l==='US'?Math.min(60,Math.max(1,2*(94-r[4]))):null
  while(pick&&s.alumni.some(a=>a.year===s.year&&a.pro?.pick===pick))pick=pick%60+1
  if(s.passports[x.id]){const b=s.passports[x.id];b.stops.push([s.year,s.day,l,t.id,'draft']);b.club=t.id;b.league=l}
  s.alumni.unshift({year:s.year,id:x.id,name:x.name,gp:r[5],pts:r[6],seasons:x.seasons,observation:x.report,dest:l==='US'?'draft':'abroad',pro:{team:t.id,league:l,pick,gp:0,pts:0,rating:r[4]}})
 }
}

function normalizeKR(s,players){
 if(s.l!=='KR')return
 const b=limits(s.year),r=korean(players,areas[1])
 for(const p of players){
  const factor=p.nation==='KR'?b.domestic*.92/Math.max(r.domestic,.001):p.id===r.slot?b.asian/Math.max(r.asian,.001):Math.min(b.individual/Math.max(r.individual,.001),b.foreign/Math.max(.001,r.foreign))
  p.salary=Math.floor(p.salary*Math.min(1,factor)*10000)/10000
 }
}
function renewable(s,p,price){
 if(s.sandbox)return true
 // Reserve contracts must still fit on the active payroll if called up.
 const all=s.reserve.includes(p)?[...s.roster,p]:s.roster
 const updated=all.map(q=>q===p?{...p,salary:price,contractType:'standard'}:q)
 if(s.l==='KR')return krAllowed(s,updated,areas[1],s.roster)
 const total=activePay(updated)+legacyCost(s)
 if(s.l!=='US')return total<=cap(s)
 const b=limits(s.year)
 return total<=(s.hardLimit??Infinity)&&(total<=b.cap||rights(s,p)==='bird'||price<=p.salary*(p.service>=2?1.75:1.2))
}

// Reconstruct all ten lines from a per-game seed, with exact scoring and minutes.
function boxLine(points,seed,l,i){
 const count=Math.min(10,pack[l][i].p.length)
 const g={seed},lines=[]
 let left=points,minutes=(l==='US'?48:40)*5
 for(let j=0;j<count;j++){
  const n=count-j,pts=j===count-1?left:Math.min(left,Math.round(left/n*(.7+random(g)*.7)))
  const min=j===count-1?minutes:Math.min(minutes,Math.round(minutes/n*(j<5?1.12+random(g)*.15:.95+random(g)*.1)))
  const threes=roll(g,Math.floor(pts/3)+1),twos=Math.floor((pts-threes*3)/2),ft=pts-3*threes-2*twos
  lines.push([pts,roll(g,j%5>=3?14:7),roll(g,j%5<=1?10:5),min,twos+threes,twos+threes+roll(g,9),threes,ft])
  left-=pts;minutes-=min
 }
 return lines
}
export function foreignLog(s,l,i,j,departed=false){
 const g=s.world[l]
 if(!g||!g.rows[i]||!Number.isInteger(j)||j<0||j>=Math.min(10,pack[l][i].p.length))return []
 const split=j===6&&g.splits?.find(x=>x.club===i&&Number.isInteger(x.round))
 return (g.logs||[]).filter(([d,a,b])=>(a===i||b===i)&&(!split||(departed?d<=split.round:d>split.round))).map(([d,a,b,x,y,seed])=>{
  const [pts,reb,ast,min,fg,fga,tp,ft]=boxLine(i===a?x:y,i===a?seed:seed^0x6db6db6d,l,i)[j]
  return {d,opp:i===a?b:a,pf:i===a?x:y,pa:i===a?y:x,pts,reb,ast,min,fg,fga,tp,ft}
 })
}
export function nilOffer(s,p){
 if(!college(s)||!p||!p.scholar||p.reserve||p.newOff||!s.roster.includes(p))return null
 return s.nilBook.find(o=>o.year===s.year&&o.id===p.id)||{id:p.id,year:s.year,sponsor:p.id%arenas.length,amount:Math.max(500,Math.round(p.nil*1e6)),stage:'proposal'}
}
export function nilAction(s,p,action){
 const offer=nilOffer(s,p)
 if(!offer||s.live||s.phase!=='regular')return false
 if(action==='accept'&&offer.stage==='proposal'){
  offer.due=s.day+5;offer.stage=offer.amount>=600?'fileNIL':'appearance'
  s.nilBook.push(offer)
 }else if(action===offer.stage&&action==='fileNIL'){
  offer.filed=s.day;offer.stage='appearance';offer.due=s.day+5
 }else if(action===offer.stage&&action==='appearance'&&!p.hurt){
  p.fatigue=clamp(p.fatigue+5,0,90);offer.stage='receivable';offer.due=s.day+1
 }else return false
 for(const o of s.mail)if(o.id===p.id&&['fileNIL','appearance'].includes(o.key))o.closed=true
 if(['fileNIL','appearance'].includes(offer.stage))mail(s,offer.stage,p.name,'roster',offer.due,p.id)
 return true
}
function settleNIL(s,close=false){
 for(const o of s.nilBook){
  if(o.year!==s.year||o.paid||o.stage==='lapsed'||!close&&s.day<o.due)continue
  const p=s.roster.find(x=>x.id===o.id)
  if(!p)continue
  if(o.stage==='receivable'){
   o.paid=true;o.stage='nilPaid';p.nilIncome=(p.nilIncome||0)+o.amount;p.morale=clamp(p.morale+4)
  }else o.stage='lapsed'
  mail(s,o.stage,p.name+' · $'+o.amount,'roster',0,p.id)
 }
}
// Sports Empire v1. All intergame amounts are integer USD. Only the Court ledger uses millions.
const ownerClub=s=>s.role==='owner'&&s.career.mode==='owner'&&s.career.clubJob&&!college(s)
const prefix=s=>s.edition==='public'?'pub':'prv'
export function supportEligible(s,c,week){
 return !!(ownerClub(s)&&['public','private'].includes(s.edition)&&c&&typeof c.id==='string'&&c.id.length<=120&&c.id.startsWith('sc-'+prefix(s)+'-')&&
  c.game===s.gameId&&c.edition===s.edition&&c.mode===(s.sandbox?'sandbox':'player')&&
  c.status==='pending'&&c.clubId===s.teamId&&Number.isInteger(s.slot)&&c.slot===s.slot&&c.currency==='USD'&&
  Number.isSafeInteger(week)&&Number.isSafeInteger(c.issuedWeek)&&Number.isSafeInteger(c.expiresWeek)&&c.issuedWeek>=0&&c.issuedWeek<=week&&week<c.expiresWeek&&
  Number.isSafeInteger(c.amount)&&c.amount>=100000&&(c.purpose==='capital'||c.purpose==='sponsor'&&[2,3,4,5].includes(c.years)||
  c.purpose==='facility'&&typeof c.facilityKey==='string'&&c.facilityKey.length>0&&c.facilityKey.length<=60)&&
  !s.parentSupport.receipts.some(v=>v.id===c.id))
}
const terms=['id','seasonKey','game','edition','mode','slot','clubId','currency','purpose','amount','years','facilityKey','issuedWeek','expiresWeek','status']
export function currentSupport(s,feed,old,issuer){
 if(!old||!feed?.issuer||feed.format!=='lucid-support-coupons'||feed.version!==1||feed.edition!==s.edition||
   feed.issuer.runId!==issuer||!Array.isArray(feed.coupons))return
 const rows=feed.coupons.filter(c=>c?.id===old.id)
 if(rows.length===1&&terms.every(k=>rows[0][k]===old[k])&&supportEligible(s,rows[0],feed.issuer.week))return rows[0]
}
export const canClaim=(s,c)=>c.purpose!=='facility'||constructionKeys.includes(c.facilityKey)&&me(s).facilities[c.facilityKey]<6
function settleSponsors(s){
 for(const d of s.parentSupport.sponsors){
  if(d.team!==s.teamId||d.lastYear>=s.year||d.paidYears>=d.years)continue
  const amount=d.paidYears+1===d.years?d.total-d.paid:Math.floor(d.total/d.years)
  d.paidYears++;d.lastYear=s.year;d.paid+=amount
  ledger(s,amount/1e6,'groupSponsor')
  mail(s,'groupSponsor',d.company+' · '+d.paidYears+'/'+d.years+' · $'+amount,'finance')
 }
 s.parentSupport.sponsors=s.parentSupport.sponsors.filter(d=>d.paidYears<d.years||d.lastYear>=s.year-1)
}
export function paySupport(s,c,week,accept,company='Sports Empire',issuer=''){
 if(s.live||!supportEligible(s,c,week)||typeof accept!=='boolean'||accept&&!canClaim(s,c))return false
 const ps=s.parentSupport
 if(accept){
  if(c.purpose==='capital'){
   ps.capitalBasis+=c.amount
   ledger(s,c.amount/1e6,'capital')
  }else if(c.purpose==='facility'){
   ps.funds[c.facilityKey]=(ps.funds[c.facilityKey]||0)+c.amount
  }else{
   ps.sponsors.push({id:c.id,team:s.teamId,issuer:String(issuer).slice(0,80),company:String(company).replace(/[<>&]/g,'').slice(0,120),total:c.amount,years:c.years,paidYears:0,paid:0,lastYear:s.year-1})
   settleSponsors(s)
  }
 }
 ps.receipts.push({id:c.id,sourceRevision:s.revision,status:accept?'claimed':'declined',week,amount:c.amount,purpose:c.purpose,year:s.year,facilityKey:c.purpose==='facility'?c.facilityKey:undefined})
 return true
}
// The pre-2.4 revenue key was only used for undifferentiated support. Never pay it twice.
function postResult(book,key,dollars){
 if(['prepaid','passRefund','revenue','capital','dividend',...constructionKeys].includes(key))return
 book.net+=dollars
 if(dollars<0)book.costs-=dollars
}
function seasonBooks(s){
 let book=s.parentSupport.books
 if(book?.year!==s.year||book.team!==s.teamId){
  book=s.parentSupport.books={year:s.year,team:s.teamId,net:0,costs:0}
  for(const [y,,k,n] of s.ledger)if(y===s.year)postResult(book,k,Math.round(n*1e6))
 }
 return book
}
export function dividendQuote(s){
 const {net,costs}=seasonBooks(s),reserve=Math.ceil(costs/4),ps=s.parentSupport
 const eligible=ownerClub(s)&&!s.sandbox&&ps.receipts.some(r=>r.status==='claimed')&&
  ['public','private'].includes(s.edition)&&s.boardTrust?.stage!=='crisis'&&s.boardConfidence?.stage!=='crisis'&&!ps.dividends.some(d=>d.season===s.year)
 const amount=Math.floor(Math.min(net*.1,me(s).budget-reserve))
 return {net,reserve,amount:eligible&&Number.isSafeInteger(amount)&&amount>=10000?amount:0}
}
export function dividend(s){
 if(s.live||s.phase!=='off')return false
 const {amount}=dividendQuote(s)
 if(!amount)return false
 const list=s.parentSupport.dividends
 list.push({id:'dv-'+prefix(s)+'-'+s.careerId+'-'+s.year,kind:'dividend',sourceRevision:s.revision,amount,season:s.year,currency:'USD',edition:s.edition,game:s.gameId,mode:'player',clubId:s.teamId})
 if(list.length>60)list.shift()
 ledger(s,-amount/1e6,'dividend')
 mail(s,'dividend',s.year+' · $'+amount,'finance')
 return true
}

// Keep the displaced player's season line and the incoming contract together.
function signByRival(s,p){
 const start=roll(s,s.teams.length)
 for(let i=0;i<s.teams.length;i++){
  const t=s.teams[(start+i)%s.teams.length]
  if(t===me(s))continue
  const team=squad(t,s.l,s.year).players,op={...s,teamId:t.id}
  const slot=team.map((x,j)=>({x,j})).filter(({x,j})=>!t.deals?.[j]&&x.rating<=p.rating&&
   quota(op,team.map((q,k)=>k===j?p:q))).sort((a,b)=>a.x.rating-b.x.rating)[0]
  if(!slot)continue
  const {x,j}=slot,amount=(t.spend??cap(s)*.9)+p.salary-salary(s,x)
  if(!s.sandbox&&amount>cap(s))continue
  const prices=team.map(q=>({...q,salary:salary(s,q)}))
  if(s.l==='KR')normalizeKR(s,prices)
  if(!krAllowed(s,prices.map((q,k)=>k===j?p:q),areas[1],prices))continue
  register(s,t)
  track(s,p,t.id,s.l,'signed');shiftRecord(s,t,x,p)
  Object.assign(p,{start:x.start,minutes:x.minutes,close:x.close,no:x.no,years:2,stat:line(),gp:0,splits:{},contractType:'standard'})
  ;(t.deals??={})[j]=p;t.spend=amount
  archiveReport(s,p)
  s.pool.splice(s.pool.indexOf(p),1)
  s.scouts=s.scouts.filter(o=>o.id!==p.id)
  s.targets=s.targets.filter(id=>id!==p.id)
  s.pending=s.pending.filter(x=>x.id!==p.id)
  for(const m of s.mail)if(m.id===p.id)m.closed=true
  const old=s.splitStats.find(a=>a.team===t.id&&a.row[0]===x.id)?.row
  if(![...s.roster,...s.reserve,...s.pool].some(q=>q.id===x.id))
   s.pool.push({...x,source:'freeAgent',interest:48,salary:salary(s,x),error:0,games:old?.[5]||0,ppg:old?old[6]/old[5]:0})
  s.moves.unshift({year:s.year,day:s.day,team:t.id,player:p.id,details:p.name+' → '+t.name,pick:0})
  mail(s,'signed',p.name+' → '+t.name,'market',0,p.id);return true
 }
 return false
}

export function found(s,title,color){
 const t=me(s)
 if(s.day||s.year!==2026||s.live||college(s)||s.role==='national'||s.career.founded||
  !title.trim()||title.length>32||/[<>\u0000-\u001f]/.test(title)||!/^#[a-f0-9]{6}$/i.test(color)||
  s.teams.some(a=>a.name.toLowerCase()===title.trim().toLowerCase()))return false
 s.career.founded={id:t.id,previous:t.name,name:title.trim(),color}
 t.name=title.trim();t.color=color
 mail(s,'found',t.name,'home')
 return true
}
export function agenda(s){
 const fixtures=domestic(s)
 const i=s.teams.findIndex(t=>t.id===s.teamId)
 return s.queue.map((q,j)=>{
  const day=s.day+j
  if(q.kind==='league'){
   const pair=fixtures[q.d]?.find(a=>a.includes(i))
   return {day,kind:'regular',team:pair?s.teams[pair[0]===i?pair[1]:pair[0]]:null,home:pair?.[0]===i}
  }
  if(q.kind==='dual'){
   const pp=extraPair(s,q.d)
   return {day,kind:'dual',team:pp?.find(t=>t.id!==s.teamId),home:pp?.[0].id===s.teamId}
  }
  const c=s.cups[q.index]
  return {day,kind:c.local==='phCup'?'phStage'+c.stage:c.local==='domesticCup'?'domesticCup':q.kind==='cup'?cups[c.c]:q.kind==='national'?international[c.c]:'playoffs'}
 })
}
export function assess(s,p){
 if(s.live||!p||p.draftOwner||!s.pool.includes(p)||p.source!=='draft'||p.assessed===s.year||cash(s)<.025)return false
 p.assessed=s.year
 ledger(s,-.025,'draftSession')
 const score=Math.round((p.speed+p.handle+p.guard+p.power+p.jump)/5)
 p.workout={score,physical:clamp(Math.round((p.stamina+p.power)/2)-p.hurt*4),range:Math.max(1,Math.round(2*(93-score)))}
 completeReport(s,p,{method:'draftSession',fee:.025},Math.max(2,reportLevel(s,p)))
 s.scouts=s.scouts.filter(o=>o.id!==p.id)
 mail(s,'draftSession',p.name+' · '+score+' / #'+p.workout.range,'market',0,p.id)
 return true
}
export function decideRenewal(s,p,accept){
 const o=p?.review
 if(!o||typeof accept!=='boolean'||s.live||!s.approval||officer(s,'delegate')?.id!==o.agent||!expiring(s).includes(p)||o.year!==s.year||o.base!==p.salary)return false
 if(accept&&(o.rate>1+s.limit/100+1e-7||!renew(s,p,o.rate)))return false
 delegationLog(s,p,staffPool.find(a=>a.id===o.agent),accept?'approve':'passOffer',o.rate)
 delete p.review
 if(!accept)p.defer=s.year
 for(const m of s.mail)if(m.key==='renewOffers'&&m.id===p.id&&m.year===s.year&&!m.outcome){m.closed=true;m.outcome=accept?'mailDone':'refused'}
 return true
}

// Two rounds. The original club and the current owner are separate keys.
export function buySwap(s,t){
 if(!permitted(s,'market')||s.live||s.phase!=='regular'||s.l!=='US'||!s.teams.includes(t)||t===me(s)||s.swapRight||
  leagueDay(s)>Math.floor(s.rounds*.7)||s.draftAssets.some(a=>a.used||a.owner!==s.teamId||a.protection||a.roll)||s.encumbered.length||s.rightsBook.some(a=>a.year===s.year&&[t.id,s.teamId].includes(a.origin)))return false
 if(!s.sandbox&&t.power+4<me(s).power)return false
 s.swapRight={other:t.id,year:s.year}
 s.draftAssets[1].owner=t.id;s.picks--
 mail(s,'swapRight',t.name+' · R2','market');return true
}
export function startDraft(s){
 if(s.phase!=='off'||s.role==='national'||college(s)||s.live||s.draft)return false
 const rules=draftRules(s)
 if(!rules.rounds&&s.draftAssets.some(a=>a.owner&&a.owner!==s.teamId)){rules.rounds=s.draftAssets.length;rules.system='reverseDraw'}
 if(!rules.rounds){s.picks=0;for(const p of s.pool)if(p.source==='draft')p.source='freeAgent';return false}
 while(s.draftAssets.length<rules.rounds)s.draftAssets.push({year:s.year,owner:s.teamId,round:s.draftAssets.length+1,used:false})
 const rounds=intakeOrder(s,rules)
 lottery(s)
 const order=rounds.flatMap((clubs,n)=>clubs.map(t=>{
  const round=n+1
  const a=t===me(s)?s.draftAssets[round-1]:null
  return {year:s.year,origin:t.id,owner:a?a.owner:t.id,round,done:!!a?.used,player:a?.player??null}
 }))
 resolveRights(s,order)
 if(s.swapRight?.year===s.year){
  const i=order.findIndex(p=>p.origin===s.swapRight.other)
  const own=order[s.draftSlot-1]
  if(i>=0&&i<s.draftSlot-1&&own.owner===s.teamId&&!own.done){
   order[i].owner=s.teamId;own.owner=s.swapRight.other;s.swapRight.exercised=true
   s.draftAssets[0].swappedFrom=order[i].origin
  }
 }
 s.picks=order.filter(x=>x.owner===s.teamId&&!x.done).length
 const prospects=s.pool.filter(p=>p.source==='draft'&&p.age>=rules.age).length
 const g={seed:(s.year*881+s.uid)>>>0}
 for(let j=prospects;j<order.length+8;j++){
  const p=player(g,j,55+roll(g,15),me(s).nation,Math.max(19,rules.age)+roll(g,4),++s.uid)
  s.pool.push({...p,source:'draft',interest:80,error:roll(g,17)-8,salary:+(salary(s,p)*.38).toFixed(3),games:0,ppg:0,academic:60})
 }
 s.draft={year:s.year,order,cursor:0,...rules}
 mail(s,'draftRoom','#'+s.draftSlot+' · '+order.length,'market')
 return true
}
function draftRecord(s,p){
 const d=s.draft,row=d.order[d.cursor]
 row.done=true;row.player=p?.id??null;row.name=p?.name??null
 if(p)p.pick=d.cursor+1
 if(p)track(s,p,row.owner,s.l,'draft')
 const a=s.draftAssets[row.round-1]
 if(a&&(row.origin===s.teamId&&!a.swappedFrom||a.swappedFrom===row.origin)){
  a.used=true;a.player=p?.id;a.slot=d.cursor+1
 }
 if(row.owner===s.teamId)s.picks=Math.max(0,s.picks-1)
 d.cursor++
 if(s.l==='JP'&&d.cursor%s.teams.length===0){
  const passed=new Set(d.order.slice(d.cursor-s.teams.length,d.cursor).filter(r=>!r.player).map(r=>r.origin))
  const next=d.order.slice(d.cursor,d.cursor+s.teams.length).sort((a,b)=>Number(passed.has(b.origin))-Number(passed.has(a.origin)))
  d.order.splice(d.cursor,next.length,...next)
 }
}
export function draftAdvance(s,untilMine=false){
 if(!s.draft)startDraft(s)
 const d=s.draft
 if(!d||s.phase!=='off'||s.live||d.cursor>=d.order.length)return false
 const before=d.cursor
 while(d.cursor<d.order.length){
  const row=d.order[d.cursor]
  if(row.done||!row.owner){d.cursor++;continue}
  if(row.owner===s.teamId)break
  const t=s.teams.find(t=>t.id===row.owner)
  const roster=register(s,t),home={...s,teamId:t.id}
  const prior=s.pool.filter(p=>p.draftOwner===t.id)
  const value=p=>p.rating+(t.l>t.w?.55:.12)*(p.ceiling-p.rating)-roster.filter(r=>r[2]===p.pos).length*1.2-prior.filter(x=>x.pos===p.pos).length*4
  const candidates=s.pool.filter(p=>p.source==='draft'&&p.age>=(d.age||18)&&!p.draftOwner)
  const p=candidates.filter(p=>quota(home,[...roster.map(r=>({nation:r[16]})),...prior,p])).sort((a,b)=>value(b)-value(a)||a.id-b.id)[0]
  if(p)p.draftOwner=t.id
  draftRecord(s,p)
  if(!untilMine)break
 }
 return before!==d.cursor
}
export function passDraft(s,automatic=false){
 const d=s.draft
 if(!d||s.live||s.phase!=='off'||d.order[d.cursor]?.owner!==s.teamId||!automatic&&!permitted(s,'market'))return false
 if(automatic){
  const board=s.pool.filter(p=>p.source==='draft'&&!p.draftOwner).sort((a,b)=>Number(s.targets.includes(b.id))-Number(s.targets.includes(a.id))||fit(s,b)-fit(s,a))
  for(const p of board)if(sign(s,p,1,2,false,'standard',true)==='signed')return true
 }
 draftRecord(s,null);return true
}
function finishDraft(s){
 if(college(s)||s.role==='national')return
 startDraft(s)
 const d=s.draft
 if(!d)return
 while(d.cursor<d.order.length){
  const n=d.cursor
  draftAdvance(s,true)
  if(d.order[d.cursor]?.owner===s.teamId)passDraft(s,true)
  if(n===d.cursor)throw Error('Draft order')
 }
 s.draftHistory=[{year:s.year,order:d.order},...(s.draftHistory||[])].slice(0,12)
}

// A gives to B. In a three-club trade B gives to C and C gives to A.
function exchange(s,terms){
 const {give,peer,take,third,send,picks=0,protect=null}=terms
 const b=s.teams.find(t=>t.id===peer),c=s.teams.find(t=>t.id===third)
 if(!b||b===me(s)||third&&(!c||c===b||c===me(s))||!give.length||!take.length||
   give.length>3||take.length>3||new Set(give).size!==give.length||new Set(take).size!==take.length)return false
 const out=give.map(id=>s.roster.find(p=>p.id===id))
 if(out.some(p=>!p||unavailable(p)||p.hurt||p.reserve||p.untilDay||p.contractType==='twoWay'))return false
 const targets=squad(b,s.l,s.year).players
 const indices=take.map(id=>targets.findIndex(p=>p.id===id))
 if(indices.some(i=>i<0))return false
 if(!c&&give.length===take.length)return deal(s,out,b,indices,picks,protect)
 if(protect!==null||!Number.isInteger(picks)||picks<0||picks>s.picks||picks&&s.swapRight)return false
 if(picks&&s.rightsBook.some(a=>a.year===s.year))return false
 const assets=s.draftAssets.filter(a=>a.owner===s.teamId&&!a.used&&!a.protection).slice(-picks)
 if(picks&&assets.length!==picks)return false
 const clubs=c?[me(s),b,c]:[me(s),b],leaving=c?[give,take,[send]]:[give,take]
 const teams=clubs.map((t,i)=>{
  if(i===0)return s.roster
  const team=squad(t,s.l,s.year).players.map((p,j)=>({...p,salary:t.deals?.[j]?.salary??salary(s,p)}))
  if(s.l==='KR')normalizeKR(s,team)
  return team
 })
 const departing=teams.map((r,i)=>r.filter(p=>leaving[i].includes(p.id)))
 if(departing.some((r,i)=>r.length!==leaving[i].length||r.some(p=>p.hurt||p.reserve||p.untilDay||p.contractType==='twoWay')))return false
 const arrivals=departing.map((r,i)=>departing[(i+teams.length-1)%teams.length])
 const next=teams.map((r,i)=>r.filter(p=>!leaving[i].includes(p.id)).concat(arrivals[i]))
 const ids=next.flat().concat(s.reserve).map(p=>p.id)
 if(new Set(ids).size!==ids.length)return false
 const spending=[]
 for(const [i,t] of clubs.entries()){
  const before=teams[i],after=next[i],input=arrivals[i],output=departing[i]
  if(after.length<10||after.length>15||!quota({...s,teamId:t.id},after)||!krAllowed(s,after,areas[1],before))return false
  const pay=i?(t.spend??cap(s)*.9):activePay(before)+legacyCost(s)+reservedPay(s)
  const plus=activePay(input),minus=activePay(output)
  spending[i]=pay+plus-minus
  if(!s.sandbox){
   if(s.l==='US'&&!usTrade(s.year,pay,minus,plus,output.length,i?Infinity:s.hardLimit??Infinity))return false
   if(!['US','KR'].includes(s.l)&&spending[i]>cap(s)*(s.l==='JP'&&s.domesticEdition?1:1.12))return false
   const rebuilding=t.l>t.w||!t.w&&t.power<68
   const value=p=>Math.max(2,p.rating-54+(26-p.age)*(rebuilding?.75:.2)+
    (before.filter(q=>q.pos===p.pos).length<3?3:0)-p.salary/cap(s)*18)
   if(i&&sum(input,value)+(i===1?picks*8:0)<sum(output,value)-1)return false
  }
 }
 const details=clubs.map((t,i)=>t.name+' · '+departing[i].map(p=>p.name).join(' + ')).join(' → ')
 for(const [i,t] of clubs.entries()){
  const records=register(s,t)
  const released=records.filter(r=>leaving[i].includes(r[0]))
  for(const row of released)if(row[5])s.splitStats.push({team:t.id,row})
  s.book[t.id]=records.filter(r=>!leaving[i].includes(r[0]))
  for(const [j,p] of arrivals[i].entries()){
   track(s,p,t.id,s.l,'trade')
   const old=departing[i][j]
   p.minutes=old?.minutes||0;p.start=!!old?.start;p.close=!!old?.close
   s.book[t.id].push([p.id,p.name,p.pos,p.age,p.rating,0,0,0,0,0,0,0,0,0,0,0,p.nation])
  }
  if(i){
   t.spend=spending[i];t.deals=numbers(next[i]);t.tradeSize=t.deals.length
  }else{
   s.roster=next[0];numbers([...s.roster,...s.reserve])
   for(const x of s.mail)if(give.includes(x.id))x.closed=true
  }
 }
 for(const t of clubs.slice(1))for(const cup of s.cups.filter(cup=>cup.kind==='cup')){
  const record=cup.field.find(x=>x.id===t.id)
  if(record)Object.assign(record,{deals:t.deals,tradeSize:t.tradeSize})
 }
 if(picks)for(const a of assets)a.owner=b.id
 s.picks-=picks
 s.moves.unshift({year:s.year,day:s.day,team:b.id,details,pick:picks})
 publicEvent(s,'tradeQ',details);mail(s,'trade',details,'roster');monitor(s)
 return true
}
export function reservedPay(s,except){return sum(s.pending.filter(o=>o.id!==except&&o.due>s.day),o=>o.price)}
export function withdrawBid(s,id){
 if(s.live||!permitted(s,'market')||!s.pending.some(o=>o.id===id))return false
 s.pending=s.pending.filter(o=>o.id!==id)
 for(const m of s.mail)if(m.key==='counter'&&m.id===id&&!m.closed){m.closed=true;m.outcome='mailWithdrawn'}
 return true
}
export function proposeTrade(s,terms){
 if(s.live||s.role==='national'||college(s)||!permitted(s,'market')||s.phase!=='regular'||leagueDay(s)>Math.floor(s.rounds*.7))return false
 const stamp=o=>JSON.stringify([s.year,o.peer,o.third||'',o.send||0,[...o.give].sort(),[...o.take].sort(),o.picks||0,o.protect??null])
 const key=stamp(terms)
 s.bargains??=[]
 if(s.bargains.some(x=>x.key===key))return false
 const ids=terms.give.concat(terms.take,terms.third?[terms.send]:[])
 const names=[...s.roster,...s.teams.filter(t=>t.id===terms.peer||t.id===terms.third).flatMap(t=>squad(t,s.l,s.year).players)]
 if(!ids.every(id=>names.some(p=>p.id===id)))return false
 const record={key,year:s.year,day:s.day,terms:structuredClone(terms),details:ids.map(id=>names.find(p=>p.id===id).name).join(' · ')}
 if(exchange(s,terms))record.result='tradeDone'
 else{
  record.result='refused'
  for(let picks=(terms.picks||0)+1;picks<=s.picks;picks++){
   const counter={...terms,picks}
   if(exchange(structuredClone(s),counter)){
    record.result='counter';record.counter=counter;record.due=s.day+4
    mail(s,'counter',record.details+' · +'+picks,'trade',record.due)
    break
   }
  }
 }
 s.bargains.unshift(record);s.bargains.length=Math.min(80,s.bargains.length)
 return record.result
}
export function answerTrade(s,i,yes){
 const r=s.bargains?.[i]
 if(!r?.counter||r.closed||s.live||!permitted(s,'market')||s.day>=r.due||s.year!==r.year||s.phase!=='regular')return false
 if(!yes){r.closed=true;return true}
 const result=proposeTrade(s,r.counter)
 if(result)r.closed=true
 return result==='tradeDone'
}

export function releaseEmployee(s,k,expiry=false){
 const a=employee(s,k)
 if(!a||s.live||!expiry&&!permitted(s,'budget'))return false
 delete s.directors[k];delete s.staffTerms[k]
 if(s.delegate===k+1)s.delegate=0
 if(s.noticeLead===k+1)assignRenewals(s,'noticeLead',0)
 if(k<3)s.staff[k]=s.trainingBase[k]
 syncReviews(s)
 if(expiry)mail(s,'staffExpired',a.name,'office')
 return true
}
export function extendEmployee(s,k){
 const a=employee(s,k)
 if(!a||s.live||!permitted(s,'budget')||s.staffTerms[k]!==s.year||cash(s)<a.fee)return false
 if(hold(s,'extendStaff',[k,a.id],a.fee,a.name))return false
 ledger(s,-a.fee,'office');s.staffTerms[k]+=2
 mail(s,'renew',a.name+' · '+s.staffTerms[k],'office')
 return true
}
function workforce(s){
 for(const key in s.directors){
  const k=+key
  if(s.staffTerms[k]<s.year)releaseEmployee(s,k,true)
  else if(s.staffTerms[k]===s.year)mail(s,'staffDue',employee(s,k)?.name||'—','office')
 }
}
function delegationLog(s,p,a,decision,rate){
 if(!a)return
 s.approvals.unshift({year:s.year,day:s.day,player:p.id,name:p.name,agent:a.id,decision,rate})
 s.approvals.length=Math.min(s.approvals.length,100)
}
export function mediaTopic(s){
 if(s.question)return s.question
 if(!s.last||!s.results.length||s.spoke===s.results.length)return null
 return {key:s.roster.some(p=>p.hurt)?'injuryQ':Math.abs(s.last.score[0]-s.last.score[1])<=4?'closeGame':s.results[0][3]?'qWin':'qLose',text:s.results[0][1]+' '+s.results[0][2]}
}
function publicEvent(s,key,text){
 s.question={key,text,year:s.year,day:s.day}
}
function opinion(s,topic,key,delta,detail){
 const reaction=key==='pledge'?'fanWait':delta>0?(key==='demand'?'fanDrive':'fanTrust'):(key==='praise'?'fanExcuse':'fanConcern')
 s.posts.unshift([s.year,s.day,reaction,key]);s.posts.length=Math.min(40,s.posts.length)
 const groups=sentiment(s,key,delta,detail)
 s.media.unshift({groups,year:s.year,day:s.day,topic:topic.key,text:topic.text,key,detail,fans:s.fans,board:s.board,delta,reaction})
 s.media.length=Math.min(120,s.media.length)
}

// The season labeled 2026 ends with the 2027 player intake.
export function draftRules(s){
 const y=s.year+1
 const system=({US:'usDraw',KR:'krDraw',JP:y<=2027?'equalDraw':'jpDraw',CN:'cnDraw',PH:'reverseDraw',TW:'reverseDraw',TP:'reverseDraw',PR:'reverseDraw'})[s.l]||'openClass'
 const rounds=system==='openClass'?0:s.l==='PH'?4:['KR','JP','PR'].includes(s.l)?3:2
 return {system,rounds,years:s.l==='US'?7:rounds?3:0,age:s.l==='US'||s.l==='CN'?19:s.l==='PH'?21:18}
}
function intakeOrder(s,r=draftRules(s)){
 const clubs=standings(s).reverse(),pool=clubs.slice(),first=[]
 const seed={seed:(s.year*9017+s.seed)>>>0},post=s.cups.find(c=>c.kind==='playoffs'&&c.local!=='domesticCup')
 const ranked=ids=>clubs.filter(t=>ids.includes(t.id))
 function draw(weights,n){
  for(let j=0;j<n;j++){
   let x=roll(seed,sum(weights)),i=0
   while(i<weights.length-1&&x>=weights[i])x-=weights[i++]
   first.push(...pool.splice(i,1));weights.splice(i,1)
  }
 }
 if(r.system==='usDraw'){
  const prev=s.draftHistory||[]
  const barred=(t,i)=>i===0&&prev[0]?.order[0]?.origin===t.id||prev.length>=2&&prev.slice(0,2).every(h=>h.order.slice(0,5).some(o=>o.origin===t.id))
  const groups=post?.drawGroups
  if(groups){
   const eligible=[...ranked(groups.missed),...ranked(groups.low),...ranked(groups.losers)]
   if(eligible.length===16)pool.splice(0,clubs.length,...eligible,...clubs.filter(t=>!eligible.includes(t)))
  }
  const floor=pool.slice(0,3)
  const w=[2,2,2,3,3,3,3,3,3,3,2,2,2,2,1,1]
  draw(w,16)
  for(let i=0;i<5;i++)if(barred(first[i],i)){
   let j=first.findIndex((t,k)=>k>=5&&!barred(t,i))
   if(j>=5)[first[i],first[j]]=[first[j],first[i]]
  }
  for(let i=12;i<16;i++)if(floor.includes(first[i])){
   const j=first.findIndex((t,k)=>k>=5&&k<12&&!floor.includes(t))
   if(j>=5)[first[i],first[j]]=[first[j],first[i]]
  }
 }else if(r.system==='krDraw'){
  if(post?.eliminatedGroups?.length===3){
   const bracket=post.eliminatedGroups.flatMap(ranked).concat(ranked(post.field.map(t=>t.id)))
   if(bracket.length===6)pool.splice(0,10,...clubs.filter(t=>!bracket.includes(t)),...bracket)
  }
  draw([40,40,40,40,14,14,6,6],4)
  pool.splice(0,4,...ranked(pool.slice(0,4).map(t=>t.id)))
  draw([4,3,2,1],4)
 }else if(r.system==='equalDraw')draw(clubs.map(()=>1),clubs.length)
 else if(r.system==='jpDraw')draw(seq(clubs.length-8,i=>clubs.length-8-i),3)
 else if(r.system==='cnDraw')draw([25,21,17,13,10,7,5,2],3)
 first.push(...pool)
 s.draftSlot=first.indexOf(me(s))+1
 return seq(r.rounds,i=>i===0?first:['KR','JP'].includes(s.l)?i%2?[...first].reverse():first:clubs)
}
const sameRight=(a,b)=>a.origin===b.origin&&a.round===b.round&&a.year===b.year
function pickOwner(s,x){
 const held=s.rightsBook.find(r=>sameRight(x,r))
 if(held)return held.owner
 if(x.origin===s.teamId){
  if(x.year===s.year)return s.draftAssets[x.round-1]?.owner
  return s.encumbered.find(a=>a.year===x.year&&a.round===x.round)?.owner||x.origin
 }
 return x.origin
}
function conflict(s,x){
 if(s.swapRight?.year===x.year&&x.round===1&&[s.teamId,s.swapRight.other].includes(x.origin))return true
 if(x.origin===s.teamId&&x.round===1&&(s.encumbered.some(a=>a.year===x.year||a.protection&&a.year+1===x.year)||x.year===s.year+1&&s.draftAssets[0]?.protection))return true
 return s.rightsBook.some(a=>a.origin===x.origin&&a.round===x.round&&a.year<x.year&&a.year+a.protect.length>=x.year)
}
export function tradablePicks(s,id){
 const rules=draftRules(s),list=[]
 for(let offset=0;offset<rules.years;offset++){
  for(let round=1;round<=rules.rounds;round++){
   for(const origin of new Set([id,...s.rightsBook.filter(a=>a.owner===id).map(a=>a.origin)])){
    const r={origin,year:s.year+offset,round}
    if(pickOwner(s,r)===id&&!conflict(s,r))list.push(r)
   }
  }
 }
 return list
}
function convey(s,x){
 const rules=draftRules(s)
 if(!tradablePicks(s,x.from).some(a=>sameRight(a,x)))return false
 const existing=s.rightsBook.find(a=>sameRight(a,x)),terms=x.protect||[]
 if(!Array.isArray(terms)||terms.length>2||terms.some((n,i)=>![3,5,10].includes(n)||n>=s.teams.length||i&&n>=terms[i-1]))return false
 if(terms.length&&(existing||x.round!==1||x.year+terms.length>=s.year+rules.years))return false
 for(let i=1;i<=terms.length;i++){
  const r={...x,year:x.year+i}
  if(conflict(s,r)||pickOwner(s,r)!==x.origin)return false
 }
 if(existing&&x.to===x.origin)s.rightsBook.splice(s.rightsBook.indexOf(existing),1)
 else if(existing)existing.owner=x.to
 else s.rightsBook.push({origin:x.origin,round:x.round,year:x.year,owner:x.to,protect:terms.slice()})
 if(x.year===s.year&&x.origin===s.teamId)s.draftAssets[x.round-1].owner=x.to
 return true
}
function resolveRights(s,order){
 for(const r of s.rightsBook.filter(r=>r.year===s.year)){
  const i=order.findIndex(a=>sameRight(a,r));if(i<0)continue
  const row=order[i]
  if(r.protect[0]&&i<r.protect[0]){
   row.owner=r.origin;row.retained=true
   s.rightsBook.push({...r,year:r.year+1,protect:r.protect.slice(1)})
   mail(s,'protection',r.origin+' #'+(i+1)+' → '+(r.year+1),'trade')
  }else row.owner=r.owner
 }
 s.rightsBook=s.rightsBook.filter(r=>r.year>s.year)
}
export function packageRoster(s,t){
 if(t.id===s.teamId)return s.roster
 const players=squad(t,s.l,s.year).players.map((p,i)=>({...p,salary:t.deals?.[i]?.salary??salary(s,p)}))
 if(s.l==='KR')normalizeKR(s,players)
 return players
}
const clubCash=(s,t)=>t.id===s.teamId?cash(s):t.exchangeCash??cap(s)*.12
const priceOf=(p,r,rebuild)=>Math.max(2,p.rating-50+(27-p.age)*(rebuild?.85:.18)+(r.filter(a=>a.pos===p.pos).length<3?3:0))
function movePackage(s,legs,commit){
 if(legs.some(x=>!x||typeof x!=='object'))return 'ineligible'
 const ids=[...new Set(legs.flatMap(x=>[x.from,x.to]))]
 if(ids.length<2||!ids.includes(s.teamId)||legs.length>30||legs.some(x=>x.from===x.to))return 'ineligible'
 const clubs=ids.map(id=>s.teams.find(t=>t.id===id))
 if(clubs.some(t=>!t))return 'ineligible'
 const rows=clubs.map(t=>({t,before:packageRoster(s,t),take:[],give:[],value:0,paid:0,cash:0}))
 const copy={...s,rightsBook:structuredClone(s.rightsBook),draftAssets:structuredClone(s.draftAssets)}
 const used=new Set(),details=[]
 for(const x of legs){
  const a=rows[ids.indexOf(x.from)],b=rows[ids.indexOf(x.to)]
  let label
  if(x.kind==='player'){
   const p=a.before.find(p=>p.id===x.id)
   if(!p||used.has(x.id)||unavailable(p)||p.hurt||p.reserve||p.untilDay||p.contractType==='twoWay')return 'ineligible'
   used.add(p.id);a.give.push(p);b.take.push(p);label=p.name
   a.value-=priceOf(p,a.before,a.t.l>a.t.w);b.value+=priceOf(p,b.before,b.t.l>b.t.w)
  }else if(x.kind==='cash'){
   if(!Number.isFinite(x.amount)||x.amount<=0||x.amount>cap(s)*.15||Math.abs(x.amount*1e6-Math.round(x.amount*1e6))>1e-6)return 'overCap'
   a.paid+=x.amount;a.cash-=x.amount;b.cash+=x.amount
   const v=x.amount/cap(s)*70;a.value-=v;b.value+=v;label='$'+x.amount+'M'
  }else if(x.kind==='pick'){
   const key=[x.origin,x.year,x.round].join('/')
   if(used.has(key)||!convey(copy,x))return 'protection'
   used.add(key)
   const terms=copy.rightsBook.find(a=>sameRight(a,x))?.protect||[]
   const value=(x.round===1?13:5)/(1+(x.year-s.year)*.1)*(1-(terms[0]||0)/25)
   a.value-=value;b.value+=value;label=key+(terms.length?' ['+terms.join(' → ')+' → 0]':'')
  }else return 'ineligible'
  details.push(a.t.name+' → '+b.t.name+' · '+label)
 }
 for(const r of rows){
  const {t,before,take,give}=r,ours=t===me(s)
  if(!legs.some(x=>x.from===t.id)||!legs.some(x=>x.to===t.id))return 'ineligible'
  const after=before.filter(p=>!give.includes(p)).concat(take)
  r.after=after
  if(after.length<10||after.length>15||!quota({...s,teamId:t.id},after)||!krAllowed(s,after,areas[1],before))return 'quota'
  if(r.paid&&r.paid>clubCash(s,t)-(ours?reservedPay(s)*.1:0))return 'overCap'
  const pay=ours?activePay(before)+legacyCost(s)+reservedPay(s):t.spend??cap(s)*.9
  r.spend=pay+activePay(take)-activePay(give)
  if(!s.sandbox){
   if(s.l==='US'&&give.length+take.length&&!usTrade(s.year,pay,activePay(give),activePay(take),give.length,ours?s.hardLimit??Infinity:Infinity))return 'overCap'
   if(!['US','KR'].includes(s.l)&&r.spend>cap(s)*(s.l==='JP'&&s.domesticEdition?1:1.12))return 'overCap'
   if(!ours&&r.value< -1)return 'refused'
  }
  if(s.l==='US'&&legs.some(x=>x.from===t.id&&x.kind==='pick'&&x.round===1)){
   // A protected obligation can convey once. Only independent obligations can cost adjacent firsts.
   const locked=[]
   for(let y=s.year;y<s.year+7;y++){
    const incoming=copy.rightsBook.some(a=>a.owner===t.id&&a.year===y&&a.round===1&&!a.protect.length)
    if(incoming)continue
    const a=copy.rightsBook.find(a=>a.origin===t.id&&a.owner!==t.id&&a.round===1&&a.year<=y&&a.year+a.protect.length>=y)
    if(a||pickOwner(copy,{year:y,origin:t.id,round:1})!==t.id){
     if(locked[y-1]&&locked[y-1]!==a)return 'protection'
     locked[y]=a||true
    }
   }
  }
 }
 const all=rows.flatMap(r=>r.after).concat(s.reserve)
 if(new Set(all.map(p=>p.id)).size!==all.length)return 'ineligible'
 if(!commit)return 'tradeDone'
 if(hold(s,'trade',[legs],rows.find(r=>r.t===me(s)).paid,details.join(' / ')))return 'awaiting'
 s.rightsBook=copy.rightsBook;s.draftAssets=copy.draftAssets
 for(const r of rows){
  const {t,give,take,after}=r
  const old=register(s,t)
  for(const x of old)if(give.some(p=>p.id===x[0])&&x[5])s.splitStats.push({team:t.id,row:x})
  s.book[t.id]=old.filter(x=>!give.some(p=>p.id===x[0]))
  for(const [i,p] of take.entries()){
   p.minutes=give[i]?.minutes||0;p.start=!!give[i]?.start;p.close=!!give[i]?.close
   s.book[t.id].push([p.id,p.name,p.pos,p.age,p.rating,0,0,0,0,0,0,0,0,0,0,0,p.nation])
   track(s,p,t.id,s.l,'trade')
  }
  if(t===me(s)){
   for(const m of s.mail)if(give.some(p=>p.id===m.id))m.closed=true
   if(r.cash)ledger(s,r.cash,'trade')
   s.roster=after;numbers([...after,...s.reserve])
  }else{
   t.exchangeCash=clubCash(s,t)+r.cash;t.spend=r.spend;t.tradeSize=after.length;t.deals=numbers(after)
   for(const c of s.cups.filter(c=>c.kind==='cup')){const entry=c.field.find(a=>a.id===t.id);if(entry)Object.assign(entry,{tradeSize:t.tradeSize,deals:t.deals})}
  }
 }
 s.picks=s.draftAssets.filter(a=>a.owner===s.teamId&&!a.used).length+s.rightsBook.filter(a=>a.year===s.year&&a.owner===s.teamId&&a.origin!==s.teamId).length
 const desc=details.join(' / ')
 s.moves.unshift({year:s.year,day:s.day,team:ids.find(x=>x!==s.teamId),details:desc,pick:legs.filter(x=>x.kind==='pick').length})
 mail(s,'tradeDone',desc,'trade');publicEvent(s,'tradeQ',desc);syncReviews(s);monitor(s)
 return 'tradeDone'
}
export function packageDeal(s,legs,commit=true){
 if(!Array.isArray(legs)||!permitted(s,'market')||college(s)||s.live||s.phase!=='regular'||leagueDay(s)>Math.floor(s.rounds*.7))return 'ineligible'
 return movePackage(s,legs,commit)
}
export function solicit(s){
 if(!permitted(s,'market')||college(s)||s.live||s.phase!=='regular'||leagueDay(s)>Math.floor(s.rounds*.7))return
 const clubs=s.teams.filter(t=>t!==me(s))
 for(let j=0;j<clubs.length;j++){
  const t=clubs[(s.year+s.day+j)%clubs.length],roster=packageRoster(s,t)
  const need=pos.map((_,i)=>sum(roster.filter(p=>p.pos===i),p=>p.rating))
  const targets=s.roster.filter(p=>!p.hurt&&!p.reserve&&!s.offers.some(o=>o.year===s.year&&o.legs.some(x=>x.id===p.id)))
   .sort((a,b)=>need[a.pos]-need[b.pos]||b.rating-a.rating)
  for(const p of targets.slice(0,4)){
   const options=roster.filter(q=>!q.hurt&&q.rating<=p.rating+3).sort((a,b)=>Math.abs(a.rating-p.rating)-Math.abs(b.rating-p.rating))
   for(const q of options.slice(0,5)){
    const legs=[{kind:'player',from:s.teamId,to:t.id,id:p.id},{kind:'player',from:t.id,to:s.teamId,id:q.id}]
    if(p.rating-q.rating>=3)legs.push({kind:'cash',from:t.id,to:s.teamId,amount:+(cap(s)*.02).toFixed(3)})
    if(packageDeal(s,legs,false)!=='tradeDone')continue
    const o={uid:s.msg+1,year:s.year,day:s.day,due:s.day+4,legs,peer:t.id,details:t.name+' · '+p.name+' ⇄ '+q.name,result:'pendingBid'}
    s.offers.unshift(o);s.offers.length=Math.min(s.offers.length,60)
    mail(s,'aiOffer',o.details,'trade',o.due);return o
   }
  }
 }
}
export function decideOffer(s,id,accept){
 const o=s.offers.find(x=>x.uid===id)
 if(!o||s.live||o.result!=='pendingBid'||o.year!==s.year||o.due<=s.day||!permitted(s,'market'))return false
 const result=accept?packageDeal(s,o.legs):'refused'
 o.result=result
 const m=s.mail.find(m=>m.uid===id);if(m)m.closed=true
 return !accept||result==='tradeDone'
}

// Career register. A club season and a national campaign have independent totals.
export function track(s,p,id,league,event){
 const b=s.passports[p.id]??={name:p.name,nation:p.nation,pos:p.pos,stops:[],games:[],caps:0}
 b.rating=p.rating;b.age=p.age;b.year=s.year;b.nation=p.nation;b.pos=p.pos;b.caps=Math.max(b.caps,p.caps||0)
 if(p.campus&&!b.campus)b.campus={...p.campus,year:s.year}
 if(p.pathHistory?.length)b.path=p.pathHistory
 if(p.languages)b.languages=p.languages
 if(p.medicalLog)b.medical=p.medicalLog
 if(p.seasons)for(const r of p.seasons)if(!b.games.some(x=>x[0]===r.year&&x[1]===r.league&&x[2]===r.team))registerLine(b,r.year,r.league,r.team,r.gp,r.pts,r.reb,r.ast)
 if(id&&event!=='national'&&(b.club!==id||b.league!==league)){
  b.stops.push([s.year,s.day,league,id,event]);b.club=id;b.league=league
 }
 return b
}
function registerLine(b,y,l,t,gp,pts,reb,ast,additive=false){
 let r=b.games.find(x=>x[0]===y&&x[1]===l&&x[2]===t)
 if(!r)b.games.push(r=[y,l,t,0,0,0,0])
 const values=[gp,pts,reb,ast]
 for(let j=0;j<4;j++)if(Number.isFinite(values[j]))r[j+3]=additive?r[j+3]+values[j]:values[j]
}
function saveCampaign(s){
 for(const p of [...s.roster,...s.reserve])if(!p.reserve)track(s,p,s.teamId,s.l,'roster')
 for(const p of s.pool)if(p.foreignClub){
  const t=p.foreignClub,b=track(s,p,t.id,t.league,'abroad'),i=t.slot??+t.id.slice(t.league.length)
  const logs=foreignLog(s,t.league,i,6)
  registerLine(b,s.year,t.league,t.id,p.games,Math.round(s.world[t.league].rows[i][11]),sum(logs,x=>x.reb),sum(logs,x=>x.ast))
 }
 const rows=new Map()
 for(const [id,list] of Object.entries(s.book))for(const r of list){
  if(!r[5]||!s.passports[r[0]]&&college(s))continue
  const b=s.passports[r[0]]||track(s,{id:r[0],name:r[1],pos:r[2],age:r[3],rating:r[4],nation:r[16]},id,s.l,'roster')
  if(id!==s.teamId)track(s,{id:r[0],name:r[1],pos:r[2],age:r[3],rating:r[4],nation:r[16]},id,s.l,'roster')
  rows.set(id+'/'+r[0],[b,id,r.slice(5,9)])
 }
 for(const {team,row:r} of s.splitStats){
  const b=s.passports[r[0]]
  if(!b)continue
  const key=team+'/'+r[0],a=rows.get(key)||[b,team,[0,0,0,0]]
  for(let j=0;j<4;j++)a[2][j]+=r[j+5]
  rows.set(key,a)
 }
 for(const [b,id,row] of rows.values())registerLine(b,s.year,s.l,id,...row)
}
export function passport(s,p){
 const b=structuredClone(s.passports[p.id]||{stops:[],games:[],caps:0})
 for(const r of p.seasons||[])if(!b.games.some(x=>x[0]===r.year&&x[1]===r.league&&x[2]===r.team))registerLine(b,r.year,r.league,r.team,r.gp,r.pts,r.reb,r.ast)
 const campus=b.campus||p.campus
 if(campus&&!b.games.some(x=>x[2]===campus.id))registerLine(b,campus.year||s.year,'U',campus.id,campus.gp,campus.pts)
 if(s.roster.includes(p)&&p.gp&&!b.games.some(x=>x[0]===s.year&&x[2]===s.teamId)){
  const r=p.splits?.league
  registerLine(b,s.year,s.l,s.teamId,r?.gp||p.gp,r?.pts??p.stat.pts,r?.reb??p.stat.orb+p.stat.drb,r?.ast??p.stat.ast)
 }
 b.games.sort((a,b)=>b[0]-a[0]);return b
}
function nationalCandidates(s){
 if(!s.nat)return []
 const seen=new Map(),nation=s.nat
 const add=p=>{if((p.nation===nation||s.passports[p.id]?.federation===nation)&&!seen.has(p.id))seen.set(p.id,p)}
 for(const p of [...s.roster,...s.reserve])if(!p.reserve)add(p)
 if(s.role!=='national')for(const t of s.teams)if(t.id!==s.teamId&&t.deals)for(const p of Object.values(t.deals))if(p)add(p)
 for(const p of s.pool)if(!p.reserve)add(p)
 for(const [id,b] of Object.entries(s.passports))if(b.nation===nation&&b.club&&b.rating&&b.age+s.year-b.year<40&&!seen.has(+id)){
  const g={seed:(Number(id)||1)>>>0}
  add({...player(g,b.pos,b.rating,nation,b.age+s.year-b.year,+id),name:b.name,rating:b.rating})
 }
 for(const p of squad({id:nation,nation,power:72},'N',s.year).players)add(p)
 for(const [i,row] of (internationalPool[nation]||[]).slice(0,36).entries())if(!seen.has(row[0]))add(fromRecord({seed:row[0]>>>0},{power:70},row,i,s.year))
 const fit=[...seen.values()].filter(p=>ntEligible(s,p))
 for(let j=0;fit.length<12;j++){
  const id=900000000+nations.indexOf(nation)*10000+((s.year-2026)%20)*100+j
  const p=player({seed:id},j,58,nation,20+j%9,id)
  if(!seen.has(id)&&ntEligible(s,p))fit.push(p)
 }
 return fit
}
function logNational(s,x){
 const p=[...s.roster,...s.reserve,...s.pool].find(p=>p.id===x.id)
 const b=track(s,p||x,null,'N','national')
 const a=x.stat;b.caps++;b.lastCall=[s.year,s.day,s.nat]
 registerLine(b,s.year,'N',s.nat,1,a.pts,a.orb+a.drb,a.ast,true)
 b.federation=s.nat
 b.travel=Math.min(45,(b.travel||0)+8+Math.round(a.sec/180))
 // One travel day for return from an international window. This affects
 // club availability, not consecutive matches with the same national team.
 if(p)p.ntReturn=2
 if(a.pf>=5&&b.lastFoulOut===s.year){b.ntBan=s.day+2;b.banYear=s.year;if(p)p.ntReturn=3}
 b.lastFoulOut=a.pf>=5?s.year:0
 if(p){p.caps=b.caps;if(!s.roster.includes(p))p.fatigue=clamp(p.fatigue+b.travel)}
 else if((x.id+s.year+s.day)%47===0){b.injuryYear=s.year;b.until=s.day+4}
}
const languages={US:'en',U:'en',CA:'en',AU:'en',PH:'en',KR:'ko',JP:'ja',TW:'zh',TP:'zh',CN:'zh',ES:'es',AR:'es',PR:'es',BR:'pt',FR:'fr',DE:'de',IT:'it',GR:'el',TR:'tr',RS:'sr',REG:'sr',LT:'lt',IL:'he'}
export const language=s=>languages[s.l]||'en'
export function fluency(s,p){
 return p.languages?.[language(s)]??((languages[p.nation]||p.nation)===language(s)?100:25)
}
const bondKey=(a,b)=>[a.id,b.id].sort((a,b)=>a-b).join('/')
export const bond=(s,a,b)=>s.bonds[bondKey(a,b)]??(a.nation===b.nation?62:48)
function adjustBond(s,a,b,v){
 const k=bondKey(a,b),old=bond(s,a,b),n=clamp(old+v,0,100)
 s.bonds[k]=n
 if(old>=30&&n<30)mail(s,'conflict',a.name+' / '+b.name,'roster',s.day+5,a.id)
}
export function teamAction(s,p,q,type){
 if(s.live||!permitted(s,'bench')||!s.roster.includes(p)||p.supportDay===s.year+'/'+s.day)return false
 if(type==='language'){
  if(fluency(s,p)>=100)return false
  p.tutor=!p.tutor
 }else if(type==='mediate'){
  if(!s.roster.includes(q)||q===p)return false
  adjustBond(s,p,q,12);p.morale=clamp(p.morale+3);q.morale=clamp(q.morale+3)
 }else return false
 p.supportDay=s.year+'/'+s.day;return true
}
function lockerDay(s){
 for(const b of Object.values(s.passports))if(b.travel)b.travel=Math.max(0,b.travel-5)
 for(const p of s.roster){
  const peers=s.roster.filter(q=>p!==q),same=peers.some(q=>p.nation===q.nation)
  const f=fluency(s,p)
  if(f<100){
   ;(p.languages??={})[language(s)]=Math.min(100,f+(p.tutor?2:0)+(s.day%2===0?1:0)+(same||p.mentor?1:0))
   if(s.day%4===0&&f<45)p.morale=clamp(p.morale-1)
  }
  if(s.day%3===0)for(const q of peers)if(q.id>p.id){
   const paired=p.mentor===q.id||q.mentor===p.id
   const rivalry=p.pos===q.pos&&Math.abs(p.rating-q.rating)<6&&Math.min(p.morale,q.morale)<58
   adjustBond(s,p,q,paired?3:rivalry?-4:p.start&&q.start?1:0)
  }
  const avg=sum(peers,q=>bond(s,p,q))/Math.max(1,peers.length)
  p.chemistry=Math.round(.65*avg+.35*fluency(s,p))
  if(s.day%5===0)p.morale=clamp(p.morale+(avg>68?1:avg<40?-2:0))
 }
}
const sites=['ankle','knee','hamstring','wrist','back']
export function injury(s,p,site=sites[(Math.abs(Number(p.id)||0)+s.day)%5],grade=1){
 if(!sites.includes(site)||![1,2,3].includes(grade))return false
 const length=[3,6,4,2,5][sites.indexOf(site)]*grade
 p.hurt=length;p.treatment=null
 p.injury={site,grade,length,minutes:p.minutes,plan:'standard',phase:'rest',year:s.year,day:s.day}
 mail(s,'injury',p.name+' · '+length+' D','medical',s.day+2,p.id)
 return true
}
export function rehabPlan(s,p,plan){
 if(!s.roster.includes(p)||!p.injury||!p.hurt||s.live||!['standard','strength','mobility','skill'].includes(plan))return false
 p.injury.plan=plan;return true
}
export const recommended=site=>site==='wrist'?'skill':['ankle','back'].includes(site)?'mobility':'strength'
function rehabDay(s,p){
 const r=p.injury
 if(!r||!p.hurt)return
 const fraction=p.hurt/r.length
 r.phase=fraction>.7?'rest':fraction>.3?'rehabPhase':'return'
 if(r.plan===recommended(r.site)&&r.phase!=='rest'&&p.hurt>1&&s.day%3===0)p.hurt--
}
function sentiment(s,key,delta,detail){
 const f=s.fanBase
 const pledge=key==='pledge',won=key==='cheers',lost=key==='doubts'
 if(won)f.kept++
 if(lost)f.broken++
 const repeated=s.media.slice(0,3).filter(x=>x.key===key).length
 const accountable=/책임|잘못|responsib|my fault|責任|责任|culpa|schuld|faute/i.test(detail)
 const blame=/선수 탓|심판 탓|blame|referees|審判|裁判|árbitro|schiedsrichter|arbitre/i.test(detail)
 const trust=(won?6:lost?-9:pledge?-1:0)+(accountable?2:0)-(blame?4:0)-Math.max(0,repeated-1)
 f.trust=clamp(f.trust+trust)
 f.local=clamp(f.local+(key==='praise'?2:key==='demand'?-1:Math.sign(delta))+Math.sign(trust))
 f.core=clamp(f.core+(key==='demand'?2:pledge&&f.trust<40?-3:Math.sign(delta))+Math.round(trust/2))
 f.results=clamp(f.results+delta+(won?3:lost?-4:0)-repeated)
 return {local:f.local,core:f.core,results:f.results,trust:f.trust}
}
export const loyalty=s=>Math.round((s.fanBase.core+s.fanBase.local+s.fanBase.results+s.fanBase.trust)/4)

export function partnerName(d,feed){
 const i=feed?.issuer
 return i?.runId&&i.runId===d.issuer&&i.company?String(i.company).replace(/[<>&]/g,'').slice(0,120):d.company
}
export function activePartners(s,feed){
 if(!ownerClub(s))return []
 const live=feed?.edition===s.edition?feed:null
 return [...new Set(s.parentSupport.sponsors.filter(d=>d.team===s.teamId&&d.paidYears>0&&s.year<=d.lastYear+d.years-d.paidYears)
  .map(d=>partnerName(d,live)).filter(Boolean))]
}

// Optional leagues share the career calendar, but never draw from its random stream.
export function detailLeague(s,l){
 if(!Object.hasOwn(s.world,l)||s.live||s.secondary===l)return false
 if(s.detail.includes(l))s.detail=s.detail.filter(k=>k!==l)
 else s.detail.push(l)
 return true
}
function detailedScore(g,l,i,j){
 const teams=[i,j].map(k=>g.rotation[k])
 const points=[0,0],pace=(l==='US'?99:77)+roll(g,11)-5
 for(let k=0;k<2;k++){
  const def=sum(teams[1-k])/teams[1-k].length
  for(let n=0;n<pace;n++){
   const r=teams[k],att=r[roll(g,r.length)],edge=(att-def)*.003+(k?0:.012)
   if(random(g)<.13-edge)continue
   if(random(g)<.127){for(let z=0;z<2;z++)points[k]+=+(random(g)<.74+edge)}
   else{
    const three=random(g)<.39
    if(random(g)<(three?.35:.525)+edge)points[k]+=three?3:2
   }
  }
 }
 if(points[0]===points[1])points[roll(g,2)]+=2
 return points
}
function leagueTeams(s,l){
 const snapshot=s.circuitsByLeague[l]
 return snapshot?snapshot.teams.map(t=>({...t,w:0,l:0,pf:0,pa:0,pool:t.pool?.map(row=>{const r=row.slice();r[4]+=s.year-snapshot.year;return r})})):list(l)
}
export function takeLeague(s,l,i){
 if(s.live||s.phase!=='off'||s.role==='national'||s.career.clubJob||college(s)||!s.world[l]||!Number.isInteger(i))return false
 const teams=worldTeams(s,l),t=teams[i]
 if(!t)return false
 const rank=worldTable(s,l).findIndex(x=>x.i===i)+1
 const old=s.teamId,source=s.l,job=s.profile.years[0]
 for(const p of s.pool)archiveReport(s,p)
 const previous=s.circuitsByLeague[l]
 const recruits=squad(t,l,s.year,true).players
 for(let j=0;j<Math.min(10,recruits.length);j++){
  const p=recruits[j],log=foreignLog(s,l,i,j)
  const b=track(s,p,t.id,l,'abroad')
  registerLine(b,s.year,l,t.id,log.length,...['pts','reb','ast'].map(k=>sum(log,r=>r[k])))
 }
 rollover(s)
 const former=me(s)
 former.pool=[...s.roster,...s.reserve].map(compactPlayer)
 delete former.budget;delete former.facilities
 s.circuitsByLeague[source]={year:s.year,teams:s.upper||s.teams,second:s.upper?s.teams:s.second,pyramid:s.pyramid,rights:s.rightsBook}
 delete s.circuitsByLeague[l]
 if(job)job.destination=t.id
 s.career.previous=old;s.l=l;s.teamId=t.id;s.teams=teams;s.rank=rank
 s.upper=null;s.second=previous?.second||null;s.pyramid=!!previous?.pyramid
 s.rightsBook=previous?.rights||[];s.detail=s.detail.filter(k=>k!==l)
 if(!s.detail.includes(source))s.detail.push(source)
 for(const team of teams){
  if(team.pool)team.pool=team.pool.map(row=>{row=row.slice();row[4]++;return row})
  if(team.deals){team.pool=squad(team,l,s.year,true).players.map(compactPlayer);delete team.deals}
  delete s.replacements[team.id]
 }
 t.facilities={gym:1,clinic:1,arena:1};t.budget=(s.sandbox?100000:l==='US'?95:15)*1e6
 const used=new Set()
 s.roster=recruits.map((p,j)=>{
  p.age++
  if(p.age>39||used.has(p.id))p=player(s,j,62,t.nation,20)
  used.add(p.id);return initContract(s,p,j)
 })
 while(s.roster.length<13)s.roster.push(initContract(s,player(s,s.roster.length,62,t.nation,20),s.roster.length))
 s.reserve=s.roster.splice(13);delete t.pool
 const scale=Math.min(1,.88*cap(s)/payroll(s))
 for(const p of [...s.roster,...s.reserve])p.salary=+(p.salary*scale).toFixed(3)
 normalizeKR(s,s.roster);numbers([...s.roster,...s.reserve])
 Object.assign(s,{profile:{...s.profile,until:s.year+2},book:{},taxYears:[],ledger:[],builds:[],encumbered:[],guarantees:[],pickLog:[],directors:{},staffTerms:{},noticeLead:0,delegate:0,staff:[1,1,1],trainingBase:[1,1,1],board:65,fans:50,plan:plan(),mail:[],offers:[],bonds:{},pool:[],targets:[],reports:{},scouts:[],bargains:[],trades:[],captain:null,fanBase:{local:50,core:50,results:50,trust:50,kept:0,broken:0,years:s.fanBase.years}})
 season(s);mail(s,'takeLeague',source+' → '+l+' · '+t.name,'league')
 return true
}
const compactPlayer=p=>[p.id,p.name,p.pos,p.height,p.age,p.grade,p.nation,p.rating]
function homeAway(count){
 const ring=seq(count+count%2),n=ring.length
 const first=seq(n-1,d=>{
  const pairs=[]
  for(let j=0;j<n/2;j++){
   const a=ring[j],b=ring[n-1-j]
   if(a<count&&b<count)pairs.push((d+j)%2?[b,a]:[a,b])
  }
  ring.splice(1,0,ring.pop());return pairs
 })
 return first.concat(first.map(day=>day.map(([a,b])=>[b,a])))
}
// Domestic and cross-border places share one club, roster and salary ledger.
import {enterClubs,advanceClub,registerClub,saveClubYear,federation,localOpponents,localRound} from './club-routes.mjs'
export function cupRoster(s,index,id){
 return registerClub(s,s.cups[index],id)
}
export function cupReserve(s,index){
 const c=s.cups[index]
 if(!c?.clubRoute||c.c!==2||c.round||s.live||!c.offers.includes(s.teamId))return false
 c.opted=!c.opted
 return true
}
export function secondLeague(s){
 return s.secondary||federation(s,me(s))
}
export function dualRegister(s){
 const l=secondLeague(s)
 if(!l||s.day||s.phase!=='regular'||s.live)return false
 if(s.secondary){
  if(s.extra.local)return false
  s.queue=s.queue.filter(q=>q.kind!=='dual');s.secondary=null;delete s.extra
  return true
 }
 s.secondary=l
 const local=s.world[l]?null:localOpponents(s,me(s)).map(t=>({...t,w:0,l:0,pf:0,pa:0}))
 const n=local?.length??leagues[l],rounds=homeAway(n+1)
 if(!local&&!s.detail.includes(l))s.detail.push(l)
 s.extra={local,registered:s.roster.filter(p=>!p.reserve).map(p=>p.id).slice(0,15),filed:s.day,w:0,l:0,pf:0,pa:0,log:[],book:{},rounds}
 const base=s.queue.length
 rounds.forEach((_,d)=>s.queue.splice(Math.floor((d+1)*base/(rounds.length+1))+d,0,{kind:'dual',d}))
 return true
}
export function dualTable(s){
 if(!s.secondary)return []
 const {w,l,pf,pa}=s.extra
 return standings({teams:[...(s.extra.local||worldTable(s,s.secondary)),{...me(s),w,l,pf,pa}]})
}
function extraPair(s,d){
 const teams=s.extra.local||worldTeams(s,s.secondary),n=teams.length,pair=s.extra.rounds[d].find(a=>a.includes(n))
 return pair?.map(i=>i===n?me(s):teams[i])
}
function secondResult(s,d,pair,m){
 if(s.extra.local)return localRound(s,d,pair,m,me(s),addBox)
 advanceWorld(s,d+1,s.secondary)
 if(!pair||!m)return
 const {k,score}=m,opp=pair[1-k],i=worldTeams(s,s.secondary).findIndex(t=>t.id===opp.id)
 const a=s.extra,b=s.world[s.secondary],r=b.rows[i],x=score[k],y=score[1-k]
 a.w+=+(x>y);a.l+=+(y>x);a.pf+=x;a.pa+=y
 r[+(x>y)]++;r[2]+=y;r[3]+=x
 const seed=roll(b,4294967295)
 b.logs.push([d+1,k?i:-1,k?-1:i,...score,seed])
 const lines=boxLine(y,k?seed:seed^0x6db6db6d,s.secondary,i)
 lines.forEach(([pts],j)=>r[j+5]+=pts)
 a.log.push([s.day,opp.id,x,y])
 addBox({book:a.book,l:s.l,year:s.year},me(s),m.players[k])
}
export function openPyramid(s){
 return !college(s)&&s.l!=='REG'&&!draftRules(s).rounds&&s.role!=='national'
}
export function pyramidMode(s){
 if(!openPyramid(s)||s.live||s.day||s.upper||s.phase!=='regular'||s.second)return false
 s.pyramid=!s.pyramid
 return true
}
function secondClubs(s){
 return seq(8,i=>{
  const t={...club(s.l,i%leagues[s.l]),id:s.l+'B'+i,name:s.l+' II · '+(i+1),power:60+i}
  t.pool=seq(13,j=>compactPlayer(player(s,j,t.power,t.nation,20+roll(s,9))))
  return t
 })
}
function otherDivision(s){
 const teams=s.upper||s.second||secondClubs(s)
 for(const t of teams)Object.assign(t,{w:0,l:0,pf:0,pa:0})
 for(const pairs of homeAway(teams.length))for(const [i,j] of pairs){
  const a=teams[i],b=teams[j],[x,y]=ai(s,a,b)
  a.w+=+(x>y);b.w+=+(x<y);a.l+=+(x<y);b.l+=+(x>y)
  a.pf+=x;b.pf+=y;a.pa+=y;b.pa+=x
 }
 if(!s.upper)s.second=teams
 const up=standings({teams:s.upper?s.teams:teams})[0],down=standings({teams:s.upper||s.teams}).at(-1)
 const result={year:s.year,l:s.l,up:up.id,down:down.id,promoted:up.name,relegated:down.name}
 s.mobility.unshift(result)
 const job=s.profile.years[0]
 job.tier=s.upper?2:1
 job.move=s.teamId===up.id?'promoted':s.teamId===down.id?'relegated':''
 job.league=s.l
 s.profile.offers=s.upper?(s.career.clubJob?[]:s.upper.filter(t=>t!==down&&t.power<=61+s.profile.rep/5).slice(0,3).map(t=>t.id)):s.profile.offers.filter(id=>id!==down.id)
 if(job.move){
  job.rep=s.profile.rep=clamp(s.profile.rep+(job.move==='promoted'?9:-8))
  s.profile.until=Math.max(s.profile.until,s.year+1)
  mail(s,job.move,me(s).name,'league')
 }
}
function switchDivisions(s){
 const c=s.mobility[0]
 if(!s.pyramid||c?.year!==s.year||c.l!==s.l)return
 const top=s.upper||s.teams,lower=s.upper?s.teams:s.second
 const i=top.findIndex(t=>t.id===c.down),j=lower.findIndex(t=>t.id===c.up)
 if(i<0||j<0)throw Error('Division')
 ;[top[i],lower[j]]=[lower[j],top[i]]
 s.book={}
 if(top.some(t=>t.id===s.teamId)){s.teams=top;s.upper=null;s.second=lower}
 else{s.teams=lower;s.upper=top;s.second=null}
}

import {pathwayLog as assignedLog} from './pathways.mjs'
const members=s=>s.roster.concat(s.reserve)
export const unavailable=p=>!!(p.loan||p.juniorDuty||p.ntReturn)
export function sendDown(s,p,team,games){
 if(!permitted(s,'market')||college(s)||s.live||s.upper||s.phase!=='regular'||!s.pathways||!members(s).includes(p)||p.reserve||p.hurt||p.red||p.untilDay||p.age>24||unavailable(p)||!Number.isInteger(team)||team<0||team>7||![3,6,14].includes(games))return false
 const from=s.pathways.played.reserve
 if(from>=14||s.roster.includes(p)&&eligible(s).length<=8)return false
 const busy=[...s.pool,...members(s)].map(x=>x.loan||x.path).filter(r=>r?.key==='reserve'&&r.team===team)
 const slot=seq(10).findLast(j=>!busy.some(r=>r.slot===j))
 if(slot==null)return false
 p.loan={year:s.year,key:'reserve',team,slot,from,end:Math.min(14,from+games),log:[],day:s.day}
 track(s,p,'reserve-'+team,'II','sendDown')
 mail(s,'sendDown',p.name+' · #'+(team+1),'roster')
 return true
}
export function recall(s,p,auto=false){
 if(!p?.loan||!members(s).includes(p)||s.live||!auto&&!permitted(s,'market'))return false
 const a=p.loan
 s.assignments.unshift({...a,id:p.id,name:p.name,returned:s.day})
 delete p.loan
 const b=track(s,p,s.teamId,s.l,'recall')
 if(a.log.length)registerLine(b,s.year,'II','reserve-'+a.team,a.log.length,...['pts','reb','ast'].map(k=>sum(a.log,r=>r[k])),true)
 mail(s,'recall',p.name+' · '+a.log.length+' GP','roster')
 return true
}
function playerDay(s,close=false){
 for(const p of members(s))if(p.loan){
  const a=p.loan
  for(const row of assignedLog(s,{path:a}).filter(r=>r.d>a.from&&r.d<=a.end)){
   a.from=row.d
   if(p.hurt||p.juniorDuty)continue
   a.log.push(row);p.fatigue=clamp(p.fatigue+row.min/3,0,90)
   if(a.log.length%3===0&&p.rating<p.ceiling){
    p.rating++;for(const k of ['iq','pass','guard','finish'])p[k]=clamp(p[k]+1)
   }
  }
  if(close||a.from>=a.end||p.hurt)recall(s,p,true)
 }
}
export const youthCountry=s=>s.nat||me(s).nation
export function youthPool(s,age){
 const nation=youthCountry(s)
 return [...members(s),...s.pool].filter(p=>p.nation===nation&&p.age<age&&p.age>=15&&!p.reserve&&!p.hurt&&!p.red&&!p.loan&&!p.untilDay&&!p.draftOwner&&!p.foreignClub)
 .sort((a,b)=>b.rating-a.rating)
}
function youthStart(s){
 s.juniors=juniorCalendar(s)
}
function juniorCalendar(s){
 return [[18,4],[16,7],[20,10],[17,13],[19,16]].map(([age,day])=>({age,day,selected:[],nation:youthCountry(s)}))
}
export function youthPick(s,age,id){
 const c=s.juniors.find(c=>c.age===age)
 if(!c||s.live||s.phase!=='regular'||s.day>=c.day-1||!youthPool(s,age).some(p=>p.id===id))return false
 if(c.selected.includes(id))c.selected=c.selected.filter(x=>x!==id)
 else if(c.selected.length<12)c.selected.push(id)
 else return false
 return true
}
function youthDay(s,close=false){
 for(const c of s.juniors){
  if(c.winner)continue
  const {age,nation}=c
  if(!c.roster&&(s.day>=c.day-1||close)){
   const players=youthPool(s,age).filter(p=>!p.juniorDuty).sort((a,b)=>Number(c.selected.includes(b.id))-Number(c.selected.includes(a.id))).slice(0,12)
   c.roster=players.map(p=>p.id)
   for(const p of players)p.juniorDuty=age
   mail(s,'youthCup','U'+age+' · '+players.map(p=>p.name).join(', '),'league')
  }
  if(!close&&s.day<c.day)continue
  const g={seed:(s.year*3001+age*667+String(nation).charCodeAt(1))>>>0}
  const pool=nations.filter(n=>n!==nation)
  let field=[nation,...seq(7,()=>pool.splice(roll(g,pool.length),1)[0])]
  const real=[...members(s),...s.pool].filter(p=>c.roster.includes(p.id)&&!p.hurt&&p.juniorDuty===age)
  const squads=Object.fromEntries(field.map(n=>{
   const players=n===nation?real.map(p=>({...p})):[]
   while(players.length<12){
    // A cohort keeps its identity and develops as it moves to the next age band.
    const i=players.length,a=age-1-roll(g,2),born=s.year-a
    const stream={seed:(born*3623+nations.indexOf(n)*81719+i*751)>>>0}
    const p=player(stream,i,48+roll(stream,11)+2*(a-14),n,a,'J'+n+'-'+born+'-'+i)
    p.height-=Math.max(0,18-a)*2
    players.push(p)
   }
   players.sort((a,b)=>b.rating-a.rating).forEach((p,i)=>{p.start=p.close=i<5;p.minutes=i<5?28:12})
   return [n,{id:n,name:n,players}]
  }))
  c.results=[];c.box={};c.sheets=[]
  for(const {players} of Object.values(squads))for(const p of players){
   c.box[p.id]={id:p.id,name:p.name,nation:p.nation,age:p.age,pos:p.pos,rating:p.rating,start:p.start,gp:0,pts:0,reb:0,ast:0,sec:0,opp:0}
  }
  while(field.length>1){
   const winners=[]
   for(let i=0;i<field.length;i+=2){
    const pair=field.slice(i,i+2),m=finish(game(roll(g,4294967295),'N',pair.map(n=>squads[n])))
    c.results.push([...pair,...m.score]);winners.push(pair[winner(m)])
    c.sheets.push(m.players.map((team,k)=>{
     const strength=Math.round(sum(m.players[1-k].slice(0,5),p=>p.rating)/5)
     return team.map(({id,stat:t})=>{
      const r=c.box[id],reb=t.orb+t.drb
      if(t.sec){r.gp++;r.pts+=t.pts;r.reb+=reb;r.ast+=t.ast;r.sec+=t.sec;r.opp+=strength}
      return [id,t.sec,t.pts,reb,t.ast]
     })
    }))
   }
   field=winners
  }
  c.winner=field[0];c.year=s.year;c.played=s.day
  for(const p of [...members(s),...s.pool])if(p.juniorDuty===age){
   delete p.juniorDuty
   const r=c.box[p.id]
   if(!r)continue
   const b=track(s,p,null,null,'national')
   registerLine(b,s.year,'U'+age,nation,r.gp,r.pts,r.reb,r.ast)
   p.fatigue=clamp(p.fatigue+r.gp*7,0,90)
   if(r.gp>1)p.iq=clamp(p.iq+1)
  }
  s.youthLog.unshift(c);mail(s,'youthCup','U'+age+' · ★ '+c.winner,'league')
 }
}

// Season passes are paid in advance. Only earned revenue enters the owner's result.
export function passQuote(s,share=30,discount=15){
 if(![10,30,50,70].includes(share)||![5,15,25].includes(discount)||s.upper||s.role==='national')return null
 const i=s.teams.indexOf(me(s)),days=domestic(s).flatMap((day,d)=>day.some(([a])=>a===i)?[d]:[])
 const seats=(s.l==='US'?15000:college(s)?5500:7000)+me(s).facilities.arena*1000
 const ticket=15*Math.max(1,s.price)
 const demand=clamp((s.fans+loyalty(s)+discount*2-25*s.price)/160,.01,.85)
 const sold=Math.floor(seats*Math.min(demand,share/100)),unit=Math.round(ticket*days.length*(1-discount/100))
 return {team:s.teamId,year:s.year,seats,sold,unit,share,discount,days,total:unit*sold,earned:0,refund:0,played:[]}
}
export function sellPasses(s,share,discount){
 if(!permitted(s,'budget')||s.live||s.tickets||s.phase!=='regular'||leagueDay(s))return false
 const sale=passQuote(s,share,discount)
 if(!sale?.total)return false
 s.tickets=sale;ledger(s,sale.total/1e6,'prepaid')
 mail(s,'passes',sale.sold+' · $'+sale.total,'finance')
 return true
}
function recognize(s,d){
 const a=s.tickets
 if(!a||a.closed||!a.days.includes(d)||a.played.includes(d))return
 a.played.push(d)
 const earned=Math.floor(a.total*a.played.length/a.days.length)-a.earned
 a.earned+=earned
 ledger(s,-earned/1e6,'prepaid');ledger(s,earned/1e6,'passIncome')
}
function closePasses(s){
 const a=s.tickets
 if(!a||a.closed)return
 a.closed=true;a.refund=a.total-a.earned
 if(a.refund)ledger(s,-a.refund/1e6,'passRefund')
 s.ticketHistory.unshift({...a})
 mail(s,'passIncome',a.played.length+'/'+a.days.length+' · $'+a.earned,'finance')
}
export function staffUpgrade(s,k){
 if(!permitted(s,'budget')||s.live||![0,1,2].includes(k)||cash(s)<.2||s.staff[k]>=5)return false
 if(hold(s,'training',[k,s.staff[k]],.2))return false
 s.staff[k]++;s.trainingBase[k]=s.staff[k];ledger(s,-.2,'training');return true
}
const permission=new WeakMap()
function hold(s,key,args,value,label=''){
 const amount=Math.round(value*1e6),stamp=JSON.stringify([key,args,amount])
 const permit=permission.get(s)
 if(permit)return permit!==stamp
 if(!amount)return false
 const open=s.requests.filter(r=>r.status==='awaiting'&&r.team===s.teamId)
 if(open.some(r=>r.stamp===stamp))return true
 if(amount<s.threshold)return false
 const m=mail(s,'authorize',label+' · $'+amount,'finance',s.day+5)
 s.requests.unshift({id:m.uid,team:s.teamId,year:s.year,due:m.due,stamp,amount,key,label,args:structuredClone(args),status:'awaiting'})
 return true
}
function closeRequest(s,r,status){
 r.status=status;r.closed=s.day
 const m=s.mail.find(m=>m.uid===r.id)
 if(m){m.closed=true;m.key=status;m.read=false}
}
function expireRequests(s,all=false){
 for(const r of s.requests)if(r.status==='awaiting'&&(all||s.year!==r.year||s.day>r.due||s.teamId!==r.team))closeRequest(s,r,'lapsed')
}
export function decideExpense(s,id,accept){
 const r=s.requests.find(o=>o.id===id)
 if(!r||s.live||!permitted(s,'budget')||r.status!=='awaiting'||r.team!==s.teamId||r.year!==s.year||s.day>r.due)return false
 if(!accept){closeRequest(s,r,'refused');return true}
 const copy=structuredClone(s),[a,...rest]=r.args
 let ok=false
 permission.set(copy,r.stamp)
 try{
  if(r.key==='facility')ok=construct(copy,a)
  if(r.key==='training')ok=staffUpgrade(copy,a)
  if(r.key==='hire')ok=hire(copy,a)
  if(r.key==='extendStaff')ok=extendEmployee(copy,a)
  if(r.key==='waive')ok=waive(copy,copy.roster.find(p=>p.id===a))
  if(r.key==='contract')ok=sign(copy,copy.pool.find(p=>p.id===a),...rest)==='signed'
  if(r.key==='trade')ok=packageDeal(copy,a)==='tradeDone'
 }finally{permission.delete(copy)}
 if(ok){closeRequest(copy,copy.requests.find(o=>o.id===id),'approvedCost');Object.assign(s,copy)}
 else closeRequest(s,r,'lapsed')
 return ok
}
export function registerExtra(s,id){
 const a=s.extra
 if(!a||s.live||a.log.length||!members(s).some(p=>p.id===id&&!p.reserve))return false
 if(a.registered.includes(id)){
  if(a.registered.length<=10)return false
  a.registered=a.registered.filter(i=>i!==id)
 }else if(a.registered.length<15)a.registered.push(id)
 else return false
 a.filed=s.day
 return true
}

function domestic(s){
 if(s.upper)return homeAway(8)
 if(college(s)){
  if(!s.conferenceSeason)return cache['legacyU'+!!s.balanced]??=legacyCalendar('U',s.balanced)
  if(cache.campus?.year!==s.conferenceSeason)cache.campus={year:s.conferenceSeason,days:campusCalendar(s.conferenceSeason)}
  return cache.campus.days
 }
 return s.balanced?(cache[s.l]??=schedule(s.l)):(cache['old'+s.l]??=schedule(s.l,false))
}

// Return from the affiliate and, when requested, activate a reserve atomically.
export function activate(s,id,out){
 const copy=structuredClone(s),p=members(copy).find(x=>x.id===id)
 if(!p||!permitted(s,'market')||s.live||s.upper)return false
 if(p.loan&&!recall(copy,p))return false
 if(copy.reserve.includes(p)&&!swap(copy,id,out))return false
 if(!copy.roster.includes(p)||unavailable(p)||p.hurt||p.red)return false
 Object.assign(s,copy)
 return true
}
