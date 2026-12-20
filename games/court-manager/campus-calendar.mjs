// US college regular season. A shared draw for active and background careers.
// Each team has 30 games, and sits out three of the 33 calendar dates.
import {seq} from './match.mjs'
import {pack} from './pack.mjs'

// Each stride coprime to the odd group size forms one directed cycle. Put
// alternate edges on two dates, and its closing edge on a shared bye date.
function cycles(teams,steps){
 const n=teams.length, spill=[],used=new Set(),out=[]
 for(const step of steps){
  const start=teams.findIndex((t,i)=>!used.has(t)&&!used.has(teams[(i+n-step)%n]))
  if(start<0)throw Error('No open college date')
  const ring=seq(n,i=>teams[(start+step*i)%n])
  spill.push([ring.at(-1),ring[0]]);used.add(ring.at(-1));used.add(ring[0])
  for(let p=0;p<2;p++)out.push(seq((n-1)/2,j=>[ring[2*j+p],ring[2*j+p+1]]))
 }
 return [...out,spill]
}
function regular(group){
 const n=group.length,ring=[...group],dates=[]
 if(n%2)ring.push(null)
 for(let d=1;d<ring.length;d++){
  const pairs=[]
  for(let i=0;i<ring.length/2;i++){
   const a=ring[i],b=ring.at(-1-i)
   if(a!==null&&b!==null)pairs.push([a,b])
  }
  dates.push(pairs);ring.splice(1,0,ring.pop())
 }
 // Every school plays every conference opponent before the return leg.
 // 11- and 13-team groups need only 8 and 6 return games per team.
 if(n===11||n===13)dates.push(...cycles(group,seq((19-n)/2,i=>i+1)))
 else dates.push(...dates.slice(0,Math.min(18-n+1,dates.length)).map(d=>d.map(([a,b])=>[b,a])))
 return dates
}
export function campusCalendar(year=2026,balanced=true){
 const groups=new Map()
 pack.U.forEach(({c},i)=>{
  if(!groups.has(c))groups.set(c,[])
  groups.get(c).push(i)
 })
 const season=year-2026
 const schools=[...groups.values()].sort((a,b)=>a.length-b.length)
 for(const g of schools)g.push(...g.splice(0,((season%g.length)+g.length)%g.length))
 // Distances exceed even the largest 54-school block sharing the extra
 // non-conference rounds below, and are coprime to the 365-school field.
 const opening=cycles(schools.flat(),[57,76,94,117,141,164])
 const out=seq(33,d=>opening[d]||[])
 for(const size of [8,9]){
  const small=schools.filter(g=>g.length===size)
  for(let d=0;d<(size===8?4:2);d++){
   for(let j=d%2;j<small.length;j+=2){
    const other=small[(j+1)%small.length]
    small[j].forEach((id,k)=>out[13+d].push([id,other[(k+(d>>1))%size]]))
   }
  }
 }
 for(const group of schools){
  const dates=regular(group)
  if(balanced)balanceHome(dates,pack.U.length)
  dates.forEach((pairs,i)=>out[out.length-dates.length+i].push(...pairs))
 }
 return out
}

// Reverse return fixtures and orient the unmatched games along Euler trails.
// Opponents and dates stay fixed, including the short college schedule.
export function balanceHome(rounds,n){
 const edges=new Map(),graph=seq(n+1,()=>[])
 for(const day of rounds)for(const p of day){
  const key=Math.min(...p)*n+Math.max(...p),first=edges.get(key)
  if(first){p[0]=first[1];p[1]=first[0];edges.delete(key)}
  else edges.set(key,p)
 }
 function connect(p){
  const edge={p}
  for(const i of p)graph[i].push(edge)
 }
 for(const p of edges.values())connect(p)
 for(let i=0;i<n;i++)if(graph[i].length%2)connect([i,n])
 for(let i=0;i<=n;i++){
  let a=i
  while(graph[a].length){
   const e=graph[a].pop()
   if(e.used)continue
   e.used=true
   if(e.p[0]!==a)e.p.reverse()
   a=e.p[1]
  }
 }
 return rounds
}
