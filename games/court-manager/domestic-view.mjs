import {profile,ranked} from './domestic.mjs'

export function domesticTitle(c,T){
 const title=T(c.local==='phCup'?'phStage'+c.stage:c.local==='domesticCup'?'domesticCup':'playoffs')
 return title+' · '+(c.gate?T('domGate'):c.field.length===2?T('domFinal'):c.field.length+' '+T('team'))+
  (c.target&&!c.gate?' · BO'+(2*c.target-1):'')
}
export function domesticView(s,{T,table,line,name,panel,cap,esc}){
 if(!s.domesticEdition||s.role==='national'||s.l==='U'||s.upper)return ''
 const p=profile(s.l)
 const map=new Map(s.teams.map(t=>[t.id,t]))
 const club=id=>map.has(id)?name(map.get(id)):esc(String(id))
 let out=line(T('domEntry'),p.entries+' / '+s.teams.length)+(p.gate?line(T('domGate'),s.l==='US'?'7–10 × 2':(p.entries-3)+'–'+p.entries):'')
 out+=line(T('domSeries'),p.targets.map(n=>'BO'+(2*n-1)).reverse().join(' → '))+'<p>'+T('domRuleNote')+'</p>'
 if(p.cup)out+=line(T('domesticCup'),T('domHalf'))
 if(s.l==='JP'){
  out+=line(T('domDistrict'),'3 + 3 + 2')+line(T('cap'),'$'+cap(s)+'M')
  const review=s.history?.find(h=>h.licence?.team===s.teamId)?.licence
  if(review)out+=line(T('domLicence')+' '+review.year,['funds','facility','ceiling'].map(k=>T('dom'+k)+(review[k]?' ✓':' ×')).join(' · '))
 }
 for(const [i,rows] of (s.stages||[]).entries()){
  const winner=s.localEvents.find(e=>e.stage===i+1)?.winner
  out+='<details'+(!winner&&Object.keys(rows).length?' open':'')+'><summary>'+T('phStage'+(i+1))+' · '+(11*i+1)+'–'+(11*i+11)+(winner?' · ★ '+club(winner):'')+'</summary>'+
   table(['#','team','W','L','±'],ranked(s,rows).map((t,j)=>{const r=rows[t.id];return [j+1,name(t),r?.w||0,r?.l||0,r?r.pf-r.pa:0]}))+'</details>'
 }
 for(const e of s.localEvents){
  const c=s.cups.find(x=>x.local&&s.localEvents[x.event]===e)
  if(!c)continue
  out+='<details'+(e.winner?'':' open')+'><summary>'+T(e.kind==='phCup'?'phStage'+e.stage:e.kind==='title'?'playoffs':e.kind)+(e.winner?' · ★ '+club(e.winner):'')+'</summary>'+
   '<p>'+e.seeds.map((id,i)=>(i+1)+' '+club(id)).join(' · ')+'</p>'+
   table(['D','team','','team'],e.games.map(([d,round,a,b,x,y])=>[d,club(a),x+' – '+y,club(b)]))+'</details>'
 }
 return panel(T('domFormat'),out)
}
