// Season profiles are game rules. Series lengths are wins required, from final backwards.
const formats={
 US:[16,4,4,4,4], KR:[6,4,3,3], JP:[8,3,2,2], CN:[12,4,3,3,2], PH:[8,4,4,2],
 TW:[4,4,4], TP:[3,4,3], AU:[6,3,2], ES:[8,3,3,2], DE:[10,3,3,3],
 FR:[8,3,3,2], IT:[8,3,3,3], GR:[8,3,2,2], TR:[8,3,3,2], LT:[8,3,2,2],
 RS:[8,2,2,2], IL:[8,2,2,3], BR:[16,3,3,3,2], AR:[12,4,3,3,3],
 PR:[8,4,4,4], REG:[8,3,2,2]
}
const knockout=new Set(['KR','JP','CN','ES','DE','FR','IT','GR','TR','LT','RS','IL','BR','AR'])
export function profile(l){
 const [entries,...targets]=formats[l]||[0]
 return {entries,targets,gate:l==='AU'||l==='DE'||l==='US',cup:knockout.has(l)}
}
export function resetDomestic(s){
 s.domesticEdition=27
 s.localEvents=[]
 s.localH2H={}
 s.stages=s.l==='PH'?[{}, {}, {}]:null
}
export function trackDomestic(s,d,a,b,x,y){
 if(!s.domesticEdition||s.upper||s.l==='U')return
 const winner=x>y?a:b,loser=x>y?b:a
 const log=s.localH2H[winner.id]??={}
 log[loser.id]=(log[loser.id]||0)+1
 if(!s.stages)return
 const group=s.stages[Math.floor(d/11)]
 for(const [t,pf,pa] of [[a,x,y],[b,y,x]]){
  const row=group[t.id]??={w:0,l:0,pf:0,pa:0}
  row.w+=+(pf>pa);row.l+=+(pf<pa);row.pf+=pf;row.pa+=pa
 }
}
const rate=t=>t.w/Math.max(1,t.w+t.l)
export function ranked(s,stats){
 const table=s.teams.map((t,i)=>({t,i,row:stats?(stats[t.id]||{w:0,l:0,pf:0,pa:0}):t}))
 const groups=new Map()
 for(const v of table){
  const g=rate(v.row)
  if(!groups.has(g))groups.set(g,[])
  groups.get(g).push(v)
 }
 // Use a mini-table instead of a non-transitive direct pair comparator.
 for(const tied of groups.values())for(const v of tied){
  v.h2h=stats?0:tied.reduce((total,w)=>total+(s.localH2H?.[v.t.id]?.[w.t.id]||0)-(s.localH2H?.[w.t.id]?.[v.t.id]||0),0)
 }
 return table.sort((a,b)=>rate(b.row)-rate(a.row)||b.h2h-a.h2h||
  (b.row.pf-b.row.pa)-(a.row.pf-a.row.pa)||b.row.pf-a.row.pf||a.i-b.i).map(r=>r.t)
}
function select(s,table,n){
 if(s.l!=='JP')return table.slice(0,n)
 // Pack IDs are shared between editions. Preserve the two 13-team districts after sorting.
 const first=new Set(s.teams.slice(0,Math.ceil(s.teams.length/2)).map(t=>t.id))
 const guaranteed=[true,false].flatMap(east=>table.filter(t=>first.has(t.id)===east).slice(0,3))
 return [...table.filter(t=>guaranteed.includes(t)),...table.filter(t=>!guaranteed.includes(t)).slice(0,2)]
}
export function createDraw(s,table,kind,stage=0){
 const p=profile(s.l),cup=kind==='domesticCup'
 const field=cup?table.slice(0,8):select(s,table,p.entries)
 const saved={year:s.year,kind,stage,seeds:field.map(t=>t.id),games:[]}
 const event=s.localEvents.push(saved)-1
 const draw={kind:'playoffs',c:stage,local:kind,stage,event,field,count:field.length,round:0,series:true,targets:cup?[1,1,1]:p.targets}
 if(!cup&&p.gate&&s.l!=='US'){
  const [a,b,c,d]=field.slice(-4)
  draw.gate={games:[[a,b],[c,d]],seeds:field.slice(0,-4)}
 }
 return draw
}
export function openDraw(s,table,kind,stage=0){
 const c=createDraw(s,table,kind,stage)
 const index=s.cups.push(c)-1
 s.queue.unshift({index,kind:c.kind,active:c.field.some(t=>t.id===s.teamId)})
}
export function checkpoint(s,d){
 if(!s.domesticEdition||s.upper||s.l==='U'||s.role==='national')return
 const day=d+1
 if(s.l==='PH'&&(day===11||day===22))openDraw(s,ranked(s,s.stages[day/11-1]),'phCup',day/11)
 if(profile(s.l).cup&&day===Math.floor(s.rounds/2))openDraw(s,ranked(s),'domesticCup')
}
export function nationalFinals(s,st){
 if(s.l==='PH')openDraw(s,ranked(s,s.stages[2]),'phCup',3)
 else openDraw(s,st,'title')
}
export function winnersRequired(comp){
 const n=comp.field.length
 return comp.targets[Math.ceil(Math.log2(n))-1]||1
}
export function homeGame(pair,wins,target){
 const count=(wins[pair[0].id]||0)+(wins[pair[1].id]||0)
 return (target===2?count===1:[2,3,5].includes(count))?[...pair].reverse():pair
}
export function localRound(s,c,pp,won,scores){
 const reg=s.localEvents[c.event]
 for(const [i,pair] of pp.entries()){
  reg.games.push([s.day,c.gate?-1:c.round,pair[0].id,pair[1].id,...scores[i]])
 }
 if(!c.gate)return false
 const g=c.gate
 if(!g.direct){
  g.direct=won[0]
  g.games=[[pp[0].find(t=>t.id!==won[0].id),won[1]]]
 }else{
  c.field=[...g.seeds,g.direct,won[0]]
  c.count=c.field.length
  delete c.gate
 }
 return true
}
export function recordLocalWinner(s,c){
 const e=s.localEvents[c.event],t=c.field[0]
 e.winner=t.id;e.name=t.name
 const honour=c.local==='domesticCup'?'domesticCup':'playoffs'
 s.honours.push([honour,c.stage,t.name])
}
export function jpReview(s,pay,cap){
 const t=s.teams.find(t=>t.id===s.teamId)
 const funds=t.budget>=0,facility=(t.facilities?.arena||0)>=1,ceiling=pay<=cap+1e-6
 return {year:s.year,team:s.teamId,funds,facility,ceiling,ok:funds&&facility&&ceiling}
}
