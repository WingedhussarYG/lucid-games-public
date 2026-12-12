'use client';
// Set-by-set record of a series: result, time, kills, gold, objectives, bans and every player's line.
// The numbers are the ones the match model produced; the MVP is the highest contribution on the winning side.
import type {Result} from '@/lib/types';
import {hero} from '@/lib/heroes';
import {localiseText} from './language-provider';
const clock=(s:number)=>Math.floor(s/60)+':'+String(s%60).padStart(2,'0');
const k=(n:number)=>(n/1000).toFixed(1)+'k';
export function SetRecords({games,names,handle,open=false}:{games:Result['games'];names:[string,string];handle:(id:string)=>string;open?:boolean}){
 if(!games.length)return null;
 return <div className="set-records" data-set-records={games.length} style={{display:'grid',gap:10,textAlign:'left',width:'100%',marginTop:14}}>{games.map((g,i)=><details key={i} open={open||games.length===1} style={{border:'1px solid rgba(255,255,255,.14)',borderRadius:8,padding:'10px 12px',background:'rgba(10,14,20,.55)'}}>
  <summary style={{cursor:'pointer',fontSize:13,lineHeight:1.6}}>{[`${i+1}세트`,`승자 ${names[g.winner]}`,clock(g.seconds),`킬 ${g.kills[0]} : ${g.kills[1]}`,`골드 ${k(g.gold[0])} : ${k(g.gold[1])}`,...(g.towers?[`방어탑 ${g.towers[0]} : ${g.towers[1]}`]:[]),...(g.objectives?[`오브젝트 ${g.objectives[0]} : ${g.objectives[1]}`]:[]),`MVP ${handle(g.mvp)}`].map(part=>localiseText(part)).join(' · ')}</summary>
  {g.bans&&g.bans.length>0&&<p style={{fontSize:12,opacity:.75,margin:'8px 0 0'}}>{localiseText('밴')+': '+g.bans.map(id=>localiseText(hero(id)?.name||id)).join(', ')}</p>}
  {g.lines?<div style={{overflowX:'auto'}}><table style={{width:'100%',fontSize:12,borderCollapse:'collapse',marginTop:8}}><thead><tr style={{textAlign:'left',opacity:.7}}><th>팀</th><th>선수</th><th>챔피언</th><th>K / D / A</th><th>CS</th><th>골드</th><th>기여도</th></tr></thead><tbody>{g.lines.map(l=><tr key={l.player} data-mvp={l.player===g.mvp||undefined} style={{borderTop:'1px solid rgba(255,255,255,.08)',fontWeight:l.player===g.mvp?700:400}}><td>{names[l.side]}</td><td>{handle(l.player)+(l.player===g.mvp?' · MVP':'')}</td><td>{localiseText(hero(l.hero)?.name||l.hero)}</td><td>{`${l.k} / ${l.d} / ${l.a}`}</td><td>{l.cs}</td><td>{k(l.gold)}</td><td>{l.score.toFixed(1)}</td></tr>)}</tbody></table></div>
   :<p style={{fontSize:12,opacity:.75,margin:'8px 0 0'}}>{localiseText('챔피언')+': '+g.heroes.map(id=>localiseText(hero(id)?.name||id)).join(', ')}</p>}
 </details>)}<p style={{fontSize:12,opacity:.7,margin:0}}>기여도는 킬·어시스트·데스, 킬 관여율, 포지션 대비 골드로 계산하며 승리 팀에서 가장 높은 선수가 MVP입니다.</p></div>;
}
