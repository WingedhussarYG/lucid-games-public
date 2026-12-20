// Competition IDs and calendar order are shared by the two data packs.
// 2026 opening invitations are fixed. Future allocations are game rules,
// using last year's table, club IDs (not display names), and annual draws.
const range=n=>Array.from({length:n},(_,i)=>i)
const europe=['ES','DE','FR','IT','GR','TR','LT','RS','IL','REG']
const east=['KR','JP','CN','PH','TW','TP']
const americas=['BR','AR','PR']
const regionEU=['RS','ME','SI','HR','BA','MK','SK','AT','RO']
const license='ES0 ES2 ES3 GR8 GR9 IT6 TR0 TR6 FR8 LT9 IL13 DE1'.split(' ')
const cycle='ES1 IT15 IL7 REG0 REG2 REG3'.split(' ')
const union='IT1 IT10 FR7 TR1 TR14 DE5 DE11 GR1 LT3 IL6 REG1 REG6 TR7 DE13 IT3 DE4 LT4 ES13 GR0 FR9 REG13 REG7'.split(' ')
const regions={0:'clubLicense',1:'clubInvite',2:'clubDirect',3:'clubDirect',4:'clubAllocation',5:'clubDirect',6:'clubDirect'}
const code=(id,year)=>[...id].reduce((v,c)=>Math.imul(v^c.charCodeAt(0),16777619)>>>0,year>>>0)
function background(n,i,year,origin='local'){
 const id=origin+'-'+n+'-'+i
 return {id,nation:n,name:n+' '+['Wings','Wolves','Waves','Foxes','Rovers','Bears','Guard','Frost'][i%8],league:origin,power:60+code(id,year)%17,color:['#b34636','#1a6579','#564683'][i%3],w:0,l:0,pf:0,pa:0}
}
// Unmanaged countries play a compact league. Keep enough information to
// reproduce the table that supplied each seed without a second copy of a squad.
function external(n,year,origin='local'){
 const field=range(8).map(i=>background(n,i,year,origin))
 for(const home of field)for(const away of field)if(home!==away){
  const seed=code(home.id+'/'+away.id,year)
  const a=home.power+5+seed%21,b=away.power+3+(seed>>>12)%21
  const x=a===b?a+2:a
  home.w+=+(x>b);away.w+=+(b>x);home.l+=+(x<b);away.l+=+(b<x)
  home.pf+=x;home.pa+=b;away.pf+=b;away.pa+=x
 }
 return field.sort((a,b)=>b.w-a.w+b.pf-b.pa-(a.pf-a.pa)||a.id.localeCompare(b.id))
}
export function federation(s,t){
 if(s.role==='national'||s.upper||!t)return ''
 if(s.l==='REG')return t.nation
 if(s.l!=='RS'||!regionEU.includes(t.nation)||t.nation!=='RS'||!s.world?.REG)return ''
 // Domestic finalists enter the regional invitation pool. The first season
 // starts from existing seeded slots. No unrelated league can enter.
 const rank=s.clubSeats?.rank??s.rank
 return rank<=4&&rank>0?'REG':''
}
export function localOpponents(s,t){
 const clubs=s.teams.filter(x=>x.id!==t.id&&x.nation===t.nation)
 return [...clubs,...range(Math.max(0,7-clubs.length)).map(i=>background(t.nation,i,s.year))]
}
export function regionalScore(row,opp,a,b){
 row.w+=+(a>b);row.l+=+(a<b);row.pf+=a;row.pa+=b
 opp.w+=+(b>a);opp.l+=+(b<a);opp.pf+=b;opp.pa+=a
}
export function localRound(s,d,pair,m,club,addBox){
 const a=s.extra,teams=a.local
 for(const [i,j] of a.rounds[d]){
  if(i===teams.length||j===teams.length)continue
  const h=teams[i],v=teams[j],seed=code(h.id+'/'+v.id,s.year)
  const x=h.power+5+seed%21,y=v.power+3+(seed>>>12)%21
  regionalScore(h,v,x===y?x+1:x,y)
 }
 if(!pair||!m)return
 const {k,score}=m,t=pair[1-k],r=teams.find(x=>x.id===t.id)
 regionalScore(a,r,score[k],score[1-k])
 a.log.push([s.day,t.id,score[k],score[1-k]])
 addBox({book:a.book,l:s.l,year:s.year},club,m.players[k])
}
function sortBySeason(s,l,teams){
 const last=s.clubTables?.[l],old=s.worldRanks?.[l]
 const ids=last??(old?old.map(i=>teams[i]?.id):[])
 const key=t=>ids.includes(t.id)?ids.indexOf(t.id):ids.length+teams.indexOf(t)
 const rows=teams.slice().sort((a,b)=>key(a)-key(b))
 if(l===s.l&&!last&&s.rank>0){
  const i=rows.findIndex(t=>t.id===s.teamId)
  if(i!==-1)rows.splice(s.rank-1,0,rows.splice(i,1)[0])
 }
 return rows
}
function roster(s,all){
 const rankings={},pool={},seen=new Set()
 for(const [l,teams] of Object.entries(all)){
  const order=sortBySeason(s,l,teams)
  rankings[l]=order
  order.forEach((t,i)=>{
   pool[t.id]={...t,seed:i+1}
   // Payroll, facilities and domestic statistics stay on the parent team.
   const e=pool[t.id];delete e.facilities;delete e.budget;e.w=e.l=e.pf=e.pa=0
  })
 }
 const choose=(ids,n,route)=>[...new Set(ids)].map(id=>pool[id]).filter(t=>t&&!seen.has(t.id)).slice(0,n).map(t=>{
  seen.add(t.id);return {...t,route}
 })
 const rank=(ls,score)=>ls.flatMap(l=>rankings[l].map(t=>pool[t.id]))
 .sort((a,b)=>score(a)-score(b)||code(a.id,s.year)-code(b.id,s.year)).map(t=>t.id)
 return {choose,rank,rankings}
}
function drawEurope(s,r){
 const order=r.rank(europe,t=>t.seed)
 const wild=r.rank(europe,t=>t.seed*6-t.power)
 const a=r.choose(license,12,'clubLicense')
 a.push(...r.choose(s.year===2026?cycle:[...cycle.filter(id=>order.includes(id)&&s.year<=2028),...order],18-a.length,'clubInvite'))
 a.push(...r.choose(s.year===2026?['FR12','TR2',...wild]:wild,20-a.length,'clubWild'))
 const b=r.choose(union.filter(()=>s.year<=2030),22,'clubLicense')
 b.push(...r.choose(wild,Math.min(6,32-b.length),'clubWild'))
 b.push(...r.choose(order,32-b.length,'clubDirect'))
 const c=r.choose(order,29,'clubDirect'),q=r.choose(order,24,'clubPrelim')
 // A reserve application is valid only before the first qualifying game.
 const offers=q.slice(0,21).map(t=>t.id)
 const d=r.choose(order,30,'clubDirect')
 return [
  {c:0,field:a},{c:1,field:b},{c:2,field:[...q,...c],qualifiers:q.map(t=>t.id),offers,standby:d},
  {c:3,field:d,parallel:q,offers}
 ]
}
function bgSeed(n,year,route,source='local',index=0){
 return {...external(n,year-1,source)[index],seed:index+1,route}
}
function drawAsia(s,r){
 const byId=id=>r.rankings[id.replace(/\d+$/,'')].find(t=>t.id===id)
 const at=(l,k=0,route='clubDirect')=>({...r.rankings[l][k],route,seed:k+1})
 const annual=(id,l,k)=>s.year===2026&&byId(id)?{...byId(id),route:'clubAllocation'}:at(l,k,'clubAllocation')
 const third=(s.year-2026)%3
 const field=[
  annual('JP2','JP',0),annual('KR1','KR',0),bgSeed('PH',s.year,'clubAllocation','island'),
  annual('KR4','KR',1),bgSeed('MO',s.year,'clubAllocation'),bgSeed('HK',s.year,'clubAllocation'),
  annual('TP3',third===1?'TW':'TP',0),annual('TP1','TP',1),annual('JP15','JP',1),
  bgSeed('MN',s.year,'clubAllocation'),annual('JP12','JP',2),annual('TP2',third===2?'TW':'TP',2)
 ]
 const direct=['KR','JP','CN','PH'].map(l=>at(l))
 const eastQ=[at('TW',0,'clubEast'),at('TP',0,'clubEast'),...['MN','HK','MO','ID','TH','MY'].map(n=>bgSeed(n,s.year,'clubEast'))]
 const westQ=['LB','IR','JO','SA','QA','BH','KW','AE'].map(n=>bgSeed(n,s.year,'clubWest'))
 return [{c:4,field},{c:5,field:[...eastQ,...westQ,...direct],qualifiers:[...eastQ,...westQ].map(t=>t.id)}]
}
function drawAmericas(s,r){
 const places={BR:3,AR:3,PR:1}
 const field=americas.flatMap(l=>r.rankings[l].slice(0,places[l]).map((t,i)=>({...t,route:'clubDirect',seed:i+1})))
 return [{c:6,field:field.concat(['MX','UY','CL','CO','PA'].map(n=>bgSeed(n,s.year,'clubDirect')))}]
}
function divisions(field,n){
 return range(n).map(i=>field.filter((_,j)=>j%n===i))
}
function roundRobin(g,twice){
 const a=g.map(t=>t.id)
 if(a.length%2)a.push(null)
 const games=range(a.length-1).map(d=>{
  const pairs=[]
  for(let i=0;i<a.length/2;i++)if(a[i]&&a.at(-i-1)){
   const pair=[a[i],a.at(-i-1)]
   pairs.push((i===0?d:i)%2?pair.reverse():pair)
  }
  a.splice(1,0,a.pop())
  return pairs
 })
 return twice?games.concat(games.map(day=>day.map(([a,b])=>[b,a]))):games
}
function groups(cup){
 const groupCount=[1,4,8,12,3,2,4][cup.c]
 cup.stage='clubGroups'
 cup.main=cup.field.map(t=>t.id)
 cup.groups=divisions(cup.field,groupCount).map(g=>g.map(({id})=>({id,w:0,l:0,pf:0,pa:0})))
 cup.fixtures=[]
 for(const g of cup.groups)roundRobin(g,cup.c!==5).forEach((p,i)=>(cup.fixtures[i]??=[]).push(...p))
}
function preliminary(cup){
 const ids=cup.qualifiers
 cup.stage='clubPrelim'
 const field=cup.field.filter(t=>ids.includes(t.id))
 const stride=cup.c===2?8:4
 cup.fixtures=[[]]
 for(let i=0;i<field.length;i+=stride)for(let k=0;k<stride/2;k++)
  cup.fixtures[0].push([field[i+k].id,field[i+stride-k-1].id])
}
function start(s,draw,day,route){
 const {c,field}=draw
 const own=field.find(t=>t.id===s.teamId)
 const cup={...draw,kind:'cup',clubRoute:1,year:s.year,count:[8,16,16,16,6,4,8][c],round:0,entry:field.map(t=>t.id),
  registered:s.roster.filter(t=>!t.reserve).slice(0,15).map(p=>p.id),route:route||own.route,seed:own.seed}
 if(cup.offers)cup.opted=cup.offers.includes(s.teamId)
 if(draw.qualifiers)preliminary(cup);else groups(cup)
 const index=s.cups.push(cup)-1
 s.queue.splice(day,0,{kind:'cup',index,active:true})
 return cup
}
// A career simulates its own club's international competitions in detail.
// For the reserve tournament, play uninvolved qualifying brackets in the background.
function reserveField(s,candidates,offers,direct,winners=[]){
 const passed=winners.length?winners:range(3).map(i=>{
  let g=candidates.slice(i*8,i*8+8)
  while(g.length>1)g=range(g.length/2).map(j=>{
   const a=g[j],b=g.at(-j-1),n=code(a.id+b.id,s.year)
   return a.power+n%21>=b.power+(n>>8&255)%21?a:b
  })
  return g[0].id
 })
 const rejected=candidates.filter(t=>offers.includes(t.id)&&!passed.includes(t.id)).map(t=>({...t,route:'clubReserve'}))
 return [...rejected,...direct].slice(0,48)
}
export function enterClubs(s,all){
 s.clubSeats=null
 if(s.role==='national'||s.l==='U'||s.upper)return
 const r=roster(s,all),rank=r.rankings[s.l].findIndex(t=>t.id===s.teamId)+1
 const draws=europe.includes(s.l)?drawEurope(s,r):east.includes(s.l)?drawAsia(s,r):americas.includes(s.l)?drawAmericas(s,r):[]
 s.clubSeats={year:s.year,rank,rights:draws.map(d=>d.c)}
 for(let draw of draws){
  if(draw.parallel){
   if(draw.parallel.some(t=>t.id===s.teamId))continue
   const {parallel,offers,field}=draw
   draw={c:3,field:reserveField(s,parallel,offers,field)}
  }
  if(draw.field.some(t=>t.id===s.teamId))start(s,draw,draw.c===4?3:draw.c===5?8:2)
 }
}
function winnersBracket(cup,rows){
 const n=rows.length,size=n-2**Math.floor(Math.log2(n-1)),skip=n-2*size
 cup.stage='clubFinals'
 cup.field=rows
 cup.pairs=range(size).map(i=>[rows[skip+i].id,rows[n-i-1].id])
 cup.need=cup.c===1||cup.c===6&&n===8?2:cup.c===0&&n===8?3:1
 cup.wins={};cup.fixtures=[cup.pairs]
}
function elimination(cup,won){
 for(const t of won)cup.wins[t.id]=(cup.wins[t.id]||0)+1
 const done=id=>cup.wins[id]>=cup.need
 const pending=cup.pairs.filter(([i,j])=>!done(i)&&!done(j))
 if(pending.length){
  cup.fixtures=[pending.map(([a,b])=>{
   const played=(cup.wins[a]||0)+(cup.wins[b]||0)
   return (cup.need===2?played===1:played===2||played===3)?[b,a]:[a,b]
  })]
  return
 }
 const entered=new Set(cup.pairs.flat())
 const next=cup.field.filter(t=>!entered.has(t.id)||done(t.id))
 if(next.length>1)return winnersBracket(cup,next)
 cup.field=next;cup.stage='clubComplete';cup.fixtures=[]
}
function stageResults(cup,pp,scores){
 const rows=new Map(cup.groups.flat().map(r=>[r.id,r]))
 pp.forEach(([a,b],i)=>regionalScore(rows.get(a.id),rows.get(b.id),...scores[i]))
 cup.fixtures.shift()
 if(cup.fixtures.length)return
 const sort=(a,b)=>b.w-a.w||(b.pf-b.pa)-(a.pf-a.pa)||b.pf-a.pf||a.id.localeCompare(b.id)
 for(const g of cup.groups)g.sort(sort)
 const seeds=range(cup.groups[0].length).flatMap(i=>cup.groups.map(g=>g[i]).filter(Boolean).sort(sort))
 winnersBracket(cup,seeds.slice(0,cup.count).map(r=>cup.field.find(t=>t.id===r.id)))
}
export function advanceClub(s,cup,q,pp,won,scores){
 const c=cup.c
 if(pp.some(p=>p.some(t=>t.id===s.teamId)))cup.played=(cup.played||0)+1
 if(cup.stage==='clubPrelim'){
  const remaining=won.map(t=>t.id)
  if(remaining.length>(c===2?3:4)){
   cup.fixtures=[range(won.length/2).map(i=>remaining.slice(i*2,i*2+2))]
  }else{
   const qualifiers=cup.field.filter(t=>cup.qualifiers.includes(t.id))
   cup.preWinners=remaining
   if(c===2&&cup.opted&&!remaining.includes(s.teamId)){
    const field=reserveField(s,qualifiers,cup.offers,cup.standby,remaining)
    if(field.some(t=>t.id===s.teamId))start(s,{c:3,field},Math.min(3,s.queue.length),'clubReserve')
   }
   cup.field=[...cup.field.filter(t=>!cup.qualifiers.includes(t.id)),...won]
   delete cup.standby
   groups(cup)
  }
 }else if(cup.stage==='clubGroups')stageResults(cup,pp,scores)
 else elimination(cup,won)
 cup.round++
 if(cup.field.length>1)s.queue.splice(Math.min(cup.stage==='clubFinals'?2:1,s.queue.length),0,q)
 else s.honours.push(['cup',c,cup.field[0].name])
}
export function registerClub(s,cup,id){
 if(!cup?.clubRoute||s.live||cup.stage==='clubComplete'||!s.roster.some(p=>p.id===id&&!p.reserve))return false
 const ids=cup.registered.filter(i=>s.roster.some(p=>p.id===i&&!p.reserve))
 if(ids.includes(id)){
  if(ids.length<=10)return false
  cup.registered=ids.filter(i=>i!==id)
 }else if(ids.length<15)cup.registered=[...ids,id]
 else return false
 return true
}
export function saveClubYear(s,ids){
 s.clubTables=ids
 const entries=s.cups.filter(c=>c.clubRoute).map(c=>({
  c:c.c,route:c.route,year:s.year,team:s.teamId,seed:c.seed,played:c.played||0,winner:c.field[0]?.name,
  lines:(c.stats?.[s.teamId]||[]).filter(r=>r[5]).map(r=>[r[0],r[1],...r.slice(5,9)])
 }))
 s.clubHistory=[...entries,...(s.clubHistory||[])].slice(0,40)
}
