// Background competitions are read-only. Their fixtures never advance the career RNG.
import {seq,roll,sum,clamp} from './match.mjs'
import {pack} from './pack.mjs'
import {campusCalendar} from './campus-calendar.mjs'
const tiers=['academy','school','reserve','college','junior','campus']
const cache=new Map()
export function circuits(s){return s.l==='U'?tiers.slice(0,-1):tiers}
export function pathwayTeam(key,i){
 if(key==='campus')return pack.U[i]
 return {id:key+'-'+i,name:'#'+String(i+1).padStart(2,'0')}
}
// The calendar marker is deliberately absent on saves from earlier versions.
// Recomputing their partially played draw would rewrite past scouting reports.
function circuit(key,s){
 if(key==='campus'&&s.pathways?.conferenceSeason){
  const year=s.pathways.conferenceSeason
  const saved=cache.get('campus27')
  if(saved?.year===year)return saved
  const n=pack.U.length,byTeam=seq(n,()=>[])
  const rounds=campusCalendar(year).map((day,d)=>day.map(([i,k])=>{
   const fixture=[d+1,i,k]
   byTeam[i].push(fixture);byTeam[k].push(fixture)
   return fixture
  }))
  const value={year,n,days:rounds.length,byTeam,rounds}
  cache.set('campus27',value)
  return value
 }
 if(cache.has(key))return cache.get(key)
 const n=key==='campus'?pack.U.length:8,days=key==='campus'?30:14
 const ring=seq(n+n%2),byTeam=seq(n,()=>[]),rounds=seq(days,d=>{
  const pairs=[]
  for(let j=0;j<ring.length/2;j++){
   let i=ring[j],k=ring[ring.length-1-j]
   if(i>=n||k>=n)continue
   if((j+(d%(ring.length-1))+Math.floor(d/(ring.length-1)))%2)[i,k]=[k,i]
   const fixture=[d+1,i,k]
   pairs.push(fixture);byTeam[i].push(fixture);byTeam[k].push(fixture)
  }
  ring.splice(1,0,ring.pop())
  return pairs
 })
 const value={n,days,byTeam,rounds}
 cache.set(key,value);return value
}
function score(seed,key,[d,i,k]){
 const g={seed:(seed+Math.imul(1+tiers.indexOf(key),2654435761)+Math.imul(d,735191)+Math.imul(i,134123)+k*71)>>>0}
 const base=key==='academy'?59:key==='campus'?70:67
 const pts=t=>base+(t*41%17)-8+roll(g,31)-15
 const a=pts(i)+2,b=pts(k)
 return [a===b?a+2:a,b,g.seed]
}
export function pathwayTable(s,key){
 if(!s.pathways||!circuits(s).includes(key))return []
 const {n,rounds}=circuit(key,s),rows=seq(n,i=>({i,w:0,l:0,pf:0,pa:0}))
 for(const pairs of rounds.slice(0,s.pathways.played[key]))for(const f of pairs){
  const [,i,k]=f,[a,b]=score(s.pathways.seed,key,f)
  for(const [r,x,y] of [[rows[i],a,b],[rows[k],b,a]]){
   r[x>y?'w':'l']++;r.pf+=x;r.pa+=y
  }
 }
 return rows.sort((a,b)=>b.w/Math.max(1,b.w+b.l)-a.w/Math.max(1,a.w+a.l)||(b.pf-b.pa)-(a.pf-a.pa)||a.i-b.i)
}
export function pathwayLog(s,p){
 const path=p?.path
 if(!path||!s.pathways||path.year!==s.year||!circuits(s).includes(path.key))return []
 const {key,team,slot}=path
 return circuit(key,s).byTeam[team].filter(([d])=>d<=s.pathways.played[key]).map(f=>{
  const [d,i,k]=f,[a,b,seed]=score(s.pathways.seed,key,f),home=i===team
  const pf=home?a:b,pa=home?b:a
  // Up to ten prospect slots share the same points and minutes budget per team.
  const g={seed:home?seed:seed^0x6db6db6d}
  let left=pf,time=200
  for(let j=0;j<10;j++){
   const pts=j===9?left:Math.min(left,Math.round(left/(10-j)*(.5+roll(g,101)/100)))
   const min=j===9?time:Math.min(time,Math.round(time/(10-j)*(.8+roll(g,41)/100)))
   if(j===slot)return {d,opp:home?k:i,pf,pa,min,pts,reb:roll(g,12),ast:roll(g,8)}
   left-=pts;time-=min
  }
 })
}
export function sealPath(s,p){
 if(!p.path)return
 const {key,team,year}=p.path,log=pathwayLog(s,p)
 if(log.length){
  const t=pathwayTeam(key,team)
  ;(p.pathHistory??=[]).push({key,team,year,gp:log.length,pts:sum(log,x=>x.pts),reb:sum(log,x=>x.reb),ast:sum(log,x=>x.ast),id:t.id})
 }
 delete p.path
}
export function startPaths(s){
 if(s.role==='national')return
 const played={},seed=(s.year*541+Number(s.seed))>>>0
 for(const key of circuits(s))played[key]=0
 s.pathways={seed,year:s.year,played,conferenceSeason:s.year}
 const slots={}
 for(const p of s.pool){
  const key=p.source==='draft'?'campus':p.source==='portal'?'junior':p.source
  if(!circuits(s).includes(key)||p.source==='freeAgent')continue
  const {n}=circuit(key,s)
  let team=key==='campus'?Number(p.campus?.id?.slice(1)):p.id%n
  if(!Number.isInteger(team)||team<0||team>=n)team=p.id%n
  let tries=0
  while(slots[key+team]>=10&&tries++<n)team=(team+1)%n
  if(slots[key+team]>=10)continue
  const slot=slots[key+team]||0;slots[key+team]=slot+1
  p.path={key,team,slot,year:s.year}
  if(key==='campus'){
   const t=pack.U[team];p.campus={id:t.id,name:t.name,gp:0,pts:0}
  }
  p.games=0;p.ppg=0
 }
}
export function advancePaths(s,day){
 if(!s.pathways||s.role==='national')return
 const changed=new Set()
 for(const key of circuits(s)){
  const next=Math.min(circuit(key,s).days,Math.floor(circuit(key,s).days*day/s.rounds))
  if(next<=s.pathways.played[key])continue
  s.pathways.played[key]=next;changed.add(key)
 }
 for(const p of s.pool)if(p.path&&changed.has(p.path.key)){
  const log=pathwayLog(s,p),pts=sum(log,x=>x.pts)
  p.games=log.length;p.ppg=+(pts/Math.max(1,p.games)).toFixed(1)
  if(p.path.key==='campus')Object.assign(p.campus,{gp:p.games,pts})
 }
}
export function promoteYouth(s){
 const carry=[]
 if(!s.pathways||s.pathways.year!==s.year-1)return carry
 for(const p of s.pool){
  if(!p.youthTrack||p.age>=18&&(!p.collegeBound||p.age>=19))continue
  const next=structuredClone(p)
  sealPath({...s,year:s.year-1},next)
  next.age++
  const growth=Math.min(1+Number(p.games>=10)+Number(p.ppg>=8),Math.max(0,p.ceiling-p.rating))
  next.rating+=growth
  for(const k of ['pass','catch','guard','handle','finish','rim'])next[k]=clamp(next[k]+growth)
  next.source=next.age<17?'academy':next.age===17?'school':next.collegeBound?(next.age===18?'campus':'draft'):'school'
  if(next.source==='campus'||next.source==='draft'){
   const t=pack.U[p.id%pack.U.length]
   next.campus={id:t.id,name:t.name,gp:0,pts:0}
  }
  carry.push(next)
 }
 return carry
}
