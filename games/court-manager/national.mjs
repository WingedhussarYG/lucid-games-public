// Senior competitions. Cups contain identifiers, draws and played scores so a saved
// qualifier resumes without drawing again or reassigning a country's berth.
const seq=(n,f)=>Array.from({length:n},(_,i)=>f(i))
const chunks=(a,n)=>seq(Math.ceil(a.length/n),i=>a.slice(i*n,i*n+n))
const unique=a=>[...new Set(a)]
const oceania=['AU','NZ']
const pools=['JM TT CR GT HN PY EC BO','IQ PS MN MY VN KW OM UZ','DK NO LU CH BG IE AL AM','KE CF DZ GA GM ET TZ LY ZW BW MG MZ'].map(x=>x.split(' '))
const finalSizes=[32,12,24,16,12,16,16]
const byRecord=(a,b)=>b.w/Math.max(1,b.w+b.l)-a.w/Math.max(1,a.w+a.l)||(b.pf-b.pa)-(a.pf-a.pa)||b.pf-a.pf
const table=(ids)=>ids.map(id=>({id,w:0,l:0,pf:0,pa:0}))
function score(rows,[a,b,x,y]){
 for(const r of rows){
  if(r.id!==a && r.id!==b)continue
  const home=r.id===a
  r.pf+=home?x:y;r.pa+=home?y:x
  r[home===(x>y)?'w':'l']++
 }
}
// FIBA-style tied-team mini table, then full-group differential, points, draw order.
function standings(g,results){
 const tied=new Map(),rank=new Map()
 for(const r of g){
  const k=r.w/Math.max(1,r.w+r.l)
  if(!tied.has(k))tied.set(k,[])
  tied.get(k).push(r.id)
 }
 for(const ids of tied.values()){
  const mini=table(ids)
  for(const v of results)if(ids.includes(v[0])&&ids.includes(v[1]))score(mini,v)
  for(const r of mini)rank.set(r.id,r)
 }
 g.sort((a,b)=>b.w/Math.max(1,b.w+b.l)-a.w/Math.max(1,a.w+a.l)||byRecord(rank.get(a.id),rank.get(b.id))||byRecord(a,b))
}
function draw(comp,ids){
 const a=ids.slice()
 for(let i=a.length-1;i>0;i--){
  comp.draw=(Math.imul(comp.draw,1664525)+1013904223)>>>0
  const j=comp.draw%(i+1);[a[i],a[j]]=[a[j],a[i]]
 }
 return a
}
function allTeams(comp,ids){
 comp.field=ids.map(id=>comp.teams[id])
}
function roundRobin(groups,repeat){
 const rounds=[]
 for(const ids of groups){
  const a=[...ids];if(a.length%2)a.push(null)
  for(let r=0;r<a.length-1;r++){
   const day=rounds[r]??=[]
   for(let j=0;j<a.length/2;j++){
    const pair=[a[j],a.at(-1-j)]
    if(!pair.includes(null))day.push((r+j)%2?pair.reverse():pair)
   }
   a.splice(1,0,a.pop())
  }
 }
 return repeat?[...rounds,...rounds.map(day=>day.map(([a,b])=>[b,a]))]:rounds
}
function stage(comp,name,ids,fixtures){
 comp.stage=name;comp.fixtures=fixtures
 comp.stages.push({name,entry:ids,results:[]})
 allTeams(comp,ids)
}
function groups(comp,name,rows,double=false){
 stage(comp,name,rows.flat(),roundRobin(rows,double))
 comp.groups=rows.map(table)
}
function carry(comp,name,homeAway){
 const prior=comp.stages.at(-1),a=comp.groups.map(g=>g.slice(0,homeAway?3:2).map(t=>t.id))
 const ids=chunks(a,2).map(pair=>pair.flat()),k=a[0].length
 const fixtures=seq(k,r=>ids.flatMap(row=>seq(k,j=>[row[j],row[k+(j+r)%k]])))
 if(homeAway)fixtures.push(...fixtures.map(day=>day.map(([a,b])=>[b,a])))
 stage(comp,name,ids.flat(),fixtures)
 comp.groups=ids.map(table)
 // Regional qualification keeps all first-round results. At the World Cup
 // itself only meetings between teams advancing together are retained.
 const next=comp.stages.at(-1)
 next.carried=prior.results.filter(([a,b])=>homeAway||ids.some(row=>row.includes(a)&&row.includes(b)))
 for(const v of next.carried)for(const g of comp.groups)score(g,v)
}
function knockout(comp,ids){
 const field=ids.length===1?[]:seq(ids.length/2,i=>[ids[i],ids.at(-1-i)])
 stage(comp,'knockout',ids,[field])
}
const ordered=(groups)=>seq(Math.max(...groups.map(g=>g.length)),i=>groups.map(g=>g[i]).filter(Boolean).sort(byRecord)).flat().map(t=>t.id)
const top=(g,n)=>ordered(g).slice(0,n)
function finals(comp,ids){
 comp.finals=ids.slice()
 groups(comp,'finals',chunks(draw(comp,ids),comp.c===2?6:4))
}
function games(comp,teams,name){
 const pots=teams.flatMap(ids=>[ids.filter((x,i)=>i%2===0),ids.filter((x,i)=>i%2===1)])
 groups(comp,name,pots)
}
function olympicPots(comp,teams,regions){
 const taken=new Set(),wc=comp.world
 function get(n,allowed){
  const chosen=wc.filter(id=>!taken.has(id)&&allowed.includes(id)).slice(0,n)
  chosen.forEach(id=>taken.add(id));return chosen
 }
 if(comp.host) taken.add(comp.host)
 comp.direct=[...get(2,regions[0]),...get(2,regions[2]),...get(1,regions[3]),...get(1,regions[1].filter(id=>!oceania.includes(id))),...get(1,oceania)]
 // A simulation can leave a region out of the previous finals. Allocate
 // unused places by final standings, never twice to one federation.
 comp.direct.push(...get((comp.host?7:8)-comp.direct.length,wc))
 comp.reserved=[...get(1,regions[3]),...get(1,regions[0]),...get(1,regions[1])]
 comp.fromWorld=[...comp.reserved,...get(19-comp.reserved.length,wc)]
 const eliminated=teams.filter(x=>!wc.includes(x)&&x!==comp.host)
 const pools=regions.map((zone,i)=>eliminated.filter(id=>zone.includes(id)).slice(0,i===2?16:6))
 comp.preliminary=[pools[0],pools[1],...chunks(pools[2],8),pools[3]]
 games(comp,comp.preliminary.map(ids=>draw(comp,ids)),'pre')
}
function worldGroups(comp){
 const byZone=comp.regions.map((zone,i)=>draw(comp,i===1?[...zone.slice(0,15),comp.playInWinner]:zone))
 groups(comp,'qualifying',byZone.flatMap(zone=>chunks(zone,4)),true)
 comp.qualifiedEntry=byZone.flat()
 comp.entry=comp.qualifiedEntry
}
function continentGroups(comp){
 const ids=[...comp.seeded,...top(comp.groups,8)]
 comp.qualifiedEntry=ids
 groups(comp,'qualifying',chunks(draw(comp,ids),4),true)
}
export function nationalSeason(s,areas,accents,roll){
 const year=s.year+1,cycle=(s.year-2026)%4
 // The game calendar is a season index. Future editions are simulated,
 // not claims about the host calendar or eligibility of a future event.
 const events=[[0],[1],[2,3,4,5],[]][cycle]
 // Edition-specific overrides take precedence over the fallback simulated cycle.
 const event=s.easternGames?.[year]
 if(event?event.teams>0:cycle===3)events.push(6)
 return events.map(c=>{
  const regions=areas.map(row=>row.slice()),ids=regions.flat()
  const comp={kind:'national',federation:1,c,year,count:finalSizes[c],round:0,stages:[],draw:roll(s,4294967295),teams:{},rule:'CM-27-'+c,projected:year>2029}
  const zone=[-1,-1,2,1,0,3,1][c]
  const nationIds=c<=1?ids:c===6?regions[1].filter(id=>![...oceania,'GU'].includes(id)):[...regions[zone],...pools[zone]]
  for(const id of nationIds)comp.teams[id]={id,name:id,nation:id,power:62+roll(s,16),color:accents[roll(s,accents.length)]}
  if(c===0){
   comp.regions=regions
   comp.host='QA'
   // One Asian spot is decided by the regional preliminary tournament.
   const playIn=regions[1].slice(15)
   groups(comp,'pre',[draw(comp,playIn)])
   comp.entry=ids
  }else if(c===1){
   comp.host=s.hostApproval?.[year]===false?null:year===2028?'US':regions[1][5]
   comp.provisional=year===2028&&s.hostApproval?.[year]==null
   const saved=s.worldFinish?.year===year-1?s.worldFinish:null
   // v2.6 saves have only the champion and no placings; keep that result,
   // deriving the remaining qualifying order once, with a visible flag.
   const winner=s.history?.find(h=>h.year===s.year-1)?.honours?.find(h=>h[0]==='national'&&h[1]===0)?.[2]
   const fallback=unique([...(ids.includes(winner)?[winner]:[]),...regions.flatMap((r,i)=>r.slice(0,[7,8,12,5][i])),...ids])
   comp.reconstructed=!saved
   const ranking=saved?.ranking||fallback
   comp.world=ranking.slice(0,32)
   olympicPots(comp,ranking,regions)
   comp.entry=unique([...comp.direct,...comp.host?[comp.host]:[],...comp.fromWorld,...comp.preliminary.flat()])
  }else if(c===6){
   comp.projected=true
   comp.count=[12,16].includes(event?.teams)?event.teams:[16,12][Math.floor((s.year-2026)/4)%2]
   comp.entry=nationIds
   groups(comp,'qualifying',chunks(draw(comp,nationIds),5))
  }else{
   const size=[0,0,32,24,16,20][c]
   comp.entry=nationIds
   comp.seeded=nationIds.slice(0,size-8)
   const draws=nationIds.slice(comp.seeded.length)
   // Initial American and African qualifying pools are geographically seeded.
   if(c===4||c===5)groups(comp,'pre',chunks(draws,Math.ceil(draws.length/4)).map(ids=>draw(comp,ids)))
   else groups(comp,'pre',chunks(draw(comp,draws),4))
  }
  const country=comp.teams[s.nat]
  comp.goal=country?.power>=74?Math.floor(comp.count/2):comp.count
  return comp
 })
}
function complete(comp,s,winner){
 comp.ranking=unique([winner,...comp.exits.flat()])
 comp.stage='finished';comp.fixtures=[]
 if(comp.entry.includes(s.nat)||comp.stages.some(stage=>stage.entry.includes(s.nat))){
  const rank=comp.ranking.indexOf(s.nat)
  comp.metGoal=rank>=0&&rank<comp.goal
  s.profile.rep=Math.max(0,Math.min(100,s.profile.rep+(comp.metGoal?3:-1)))
 }
 allTeams(comp,[winner])
 if(comp.c===0){
  const ranking=unique([...comp.ranking,...comp.outside])
  s.worldFinish={year:comp.year,ranking}
 }
 ;(s.seniorHistory??=[]).unshift({c:comp.c,year:comp.year,winner,rank:comp.ranking.indexOf(s.nat)+1,team:s.nat,goal:comp.goal,metGoal:comp.metGoal,stage:comp.stages.findLast(x=>x.entry.includes(s.nat))?.name,rule:comp.rule})
 s.honours.push(['national',comp.c,winner])
}
function place(comp,ids){
 const out=comp.seeds.filter(x=>!ids.includes(x))
 comp.exits=[out]
 knockout(comp,ids)
}
export function nationalResult(s,comp,pp,won,scores){
 const prior=comp.stages.at(-1)
 pp.forEach(([a,b],i)=>{
  const v=[a.id,b.id,...scores[i]];prior.results.push(v)
  if(!comp.stage.endsWith('KO')&&comp.stage!=='knockout')for(const g of comp.groups)score(g,v)
 })
 comp.round++;comp.fixtures.shift()
 if(comp.fixtures.length)return
 const phase=comp.stage,victors=won.map(t=>t.id)
 if(phase==='knockout'){
  const lost=prior.entry.filter(x=>!victors.includes(x))
  lost.sort((a,b)=>comp.seeds.indexOf(a)-comp.seeds.indexOf(b))
  comp.exits.unshift(lost)
  if(victors.length===1)return complete(comp,s,victors[0])
  return knockout(comp,victors)
 }
 if(phase.endsWith('KO')){
  const n=phase==='preKO'?5:4
  if(victors.length>n)return stage(comp,phase,victors,[chunks(victors,2)])
  if(phase==='preKO'){
   comp.preWinners=victors;comp.lastChance=draw(comp,[...comp.fromWorld,...victors])
   return games(comp,chunks(comp.lastChance,6),'lastChance')
  }
  comp.lastWinners=victors
  return finals(comp,[...comp.host?[comp.host]:[],...comp.direct,...victors])
 }
 const results=[...(prior.carried||[]),...prior.results]
 for(const g of comp.groups)standings(g,results)
 prior.groups=comp.groups
 if(comp.c===1&&(phase==='pre'||phase==='lastChance')){
  const pairs=chunks(comp.groups,2).flatMap(([a,b])=>[[a[0].id,b[1].id],[b[0].id,a[1].id]])
  return stage(comp,phase+'KO',pairs.flat(),[pairs])
 }
 if(phase==='pre'){
  if(comp.c===0){comp.playInWinner=comp.groups[0][0].id;return worldGroups(comp)}
  return continentGroups(comp)
 }
 if(phase==='qualifying'){
  if(comp.c===0)return carry(comp,'second',true)
  return finals(comp,top(comp.groups,comp.count))
 }
 if(phase==='second'){
  const groups=chunks(comp.groups,2)
  // Americas 7, Asia/Oceania 7 plus host, Europe 12, Africa 5.
  const picked=[...top(groups[0],7),comp.host,...ordered(groups[1]).filter(x=>x!==comp.host).slice(0,7),...top([...groups[2],...groups[3]],12),...top(groups[4],5)]
  comp.outside=unique([...ordered(comp.groups),...ordered(comp.stages[1].groups),...ordered(comp.stages[0].groups)]).filter(id=>!picked.includes(id))
  return finals(comp,picked)
 }
 if(phase==='finals'&&comp.c===0)return carry(comp,'last16',false)
 const current=ordered(comp.groups)
 comp.seeds=comp.c===0?unique([...current,...ordered(comp.stages.find(stage=>stage.name==='finals').groups)]):current
 place(comp,current.slice(0,comp.c===2?16:8))
}
