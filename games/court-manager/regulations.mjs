// Historical base year, then an explicit in-game projection. Amounts in USD millions.
export const fx=1400
export function limits(year){
 const growth=1.03**Math.min(25,Math.max(0,year-2026))
 const amount=n=>+(n*growth).toFixed(3)
 return {year,cap:amount(164.961),tax:amount(200.428),first:amount(209.015),second:amount(221.686),
  standard:amount(15.044),taxpayer:amount(6.064),room:amount(9.366),
  domestic:3000/fx,foreign:1,individual:.7,asian:.26}
}
export const activePay=players=>players.reduce((v,p)=>v+(p.contractType==='twoWay'||p.reserve?0:p.salary),0)
export function usOffer(s,base,price,draft,type,years){
 const b=limits(s.year),total=base+(type==='twoWay'?0:price)
 if(total>(s.hardLimit??Infinity))return null
 if(type==='twoWay'||draft||total<=b.cap)return {}
 const choices=s.exception?[s.exception]:s.mle?[]:base<=b.cap?['room','standard']:['standard','taxpayer']
 for(const key of choices){
  const ceiling=key==='standard'?b.first:b.second
  if(total>ceiling||price+(s.usedException||0)>b[key]+1e-7||years>(key==='taxpayer'?2:3))continue
  return {exception:key,mle:true,hardLimit:Math.min(s.hardLimit??Infinity,ceiling),usedException:(s.usedException||0)+price}
 }
 return null
}
export function usTrade(year,base,outgoing,incoming,count,hard=Infinity){
 const b=limits(year),after=base-outgoing+incoming
 if(after>hard||after>b.second&&count>1)return false
 if(after<=b.cap)return true
 if(after>b.first||base>b.first)return incoming<=outgoing+1e-6
 const max=outgoing<=7.5?outgoing*2+.25:outgoing<=29?outgoing+7.5:outgoing*1.25+.25
 return incoming<=max+1e-6
}
export function korean(players,asia){
 const a={domestic:0,foreign:0,individual:0,asian:0,imports:0,slot:null}
 const list=players.filter(p=>!p.reserve&&p.nation!=='KR')
 const special=list.filter(p=>asia.includes(p.nation)).sort((p,q)=>p.salary-q.salary)[0]
 for(const p of players){
  if(p.reserve)continue
  if(p.nation==='KR')a.domestic+=p.salary
  else if(p===special){a.slot=p.id;a.asian=p.salary}
  else{a.imports++;a.foreign+=p.salary;a.individual=Math.max(a.individual,p.salary)}
 }
 return a
}
export function krAllowed(s,players,asia,old=[]){
 if(s.sandbox||s.l!=='KR')return true
 const b=limits(s.year),now=korean(players,asia),prior=korean(old,asia)
 return now.imports<=2&&['domestic','individual','foreign','asian'].every(k=>now[k]<=Math.max(b[k],prior[k])+1e-6)
}
export function seasonTax(year,pay,repeat){
 const b=limits(year),step=b.cap*.035
 let excess=Math.max(0,pay-b.tax),tax=0
 for(let i=0;excess>0;i++){
  const rate=([1,1.25,3.5,4.75][i]??(4.75+(i-3)*.5))+(repeat?2:0)
  tax+=Math.min(step,excess)*rate;excess-=step
 }
 return tax
}
