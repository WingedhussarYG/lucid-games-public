import type {Game,Fixture} from './game';
import type {Competition} from './world-types';
import type {CupRule} from './cup-rules';
import {competitionTable} from './world';
const results=(g:Game,c:Competition,phase:string)=>(g.schedules[c.id]||[]).flat().filter(f=>f.phase===phase&&f.decider&&f.winner);
const tables=(g:Game,c:Competition)=>c.groups.map(ids=>competitionTable(g,c.id).filter(r=>ids.includes(r.team.id)));
const ranked=(rows:ReturnType<typeof competitionTable>)=>[...rows].sort((a,b)=>b.points/Math.max(1,b.played)-a.points/Math.max(1,a.played)||(b.gf-b.ga)/Math.max(1,b.played)-(a.gf-a.ga)/Math.max(1,a.played)||a.team.id.localeCompare(b.team.id));
function ties(g:Game,c:Competition,ids:string[],phase:string,dates:string[]){c.phase=phase;g.schedules[c.id].push(...dates.map((date,leg)=>Array.from({length:ids.length/2},(_,i):Fixture=>({id:`${c.id}:${c.season}:${phase}:${leg}:${i}`,competition:c.id,phase,h:leg?ids[i]:ids[ids.length-1-i],a:leg?ids[ids.length-1-i]:ids[i],hg:null,ag:null,date,counts:false,tie:`${c.id}:${c.season}:${phase}:${i}`,leg:leg+1,...(leg?{decider:'extra' as const}:{}),scheduleSource:'game'}))));}
type Finalize=(g:Game,r:CupRule,year:number,ids:string[])=>unknown;
export function ensureGoldCup(g:Game,r:CupRule,year:number,finalize:Finalize){
 let main=g.world!.competitions[r.id];if(main&&main.season===year&&main.phase!=='qualification-wait')return main;
 if(!main||main.season!==year){main={id:r.id,league:r.id,name:r.name,season:year,start:`${year}-${r.start}`,end:`${year}-${r.finish}`,renewal:`${year+1}-01-01`,format:r.kind,phase:'qualification-wait',teams:[],groups:[],seeds:[],regularRounds:0,tableFrom:0,complete:false,champion:null,promoted:[],relegated:[],promotionDone:true,category:'national'};g.world!.competitions[r.id]=main;g.schedules[r.id]=[];}
 const a=g.world!.competitions['nafc.nations.A'],b=g.world!.competitions['nafc.nations.B'],cc=g.world!.competitions['nafc.nations.C'];
 if(!a||!b||!cc||[a,b,cc].some(c=>c.season!==year-1||g.schedules[c.id].flat().some(f=>f.phase==='groups'&&f.hg===null)))return main;
 const id='qual:nafc.gold';let q=g.world!.competitions[id];
 if(!q||q.season!==year){if(q)g.world!.archive.push({competition:id,name:q.name,year:q.season,champion:null,ranking:q.incoming||[],promoted:[],relegated:[]});const at=tables(g,a),bt=tables(g,b),ct=tables(g,cc),playin=[...at.flatMap(t=>t.slice(4).map(x=>x.team.id)),...ct.map(t=>t[0].team.id),ranked(ct.map(t=>t[1]))[0].team.id];
  q={...main,id,league:id,name:'대륙선수권 진출 플레이인·예선',parent:r.id,format:'gold-qualification',phase:'gold-playin',teams:[...new Set([...a.teams,...b.teams,...playin])],seeds:bt.map(t=>t[0].team.id),challengers:[...at.flatMap(t=>t.slice(2,4).map(x=>x.team.id)),...ranked(bt.map(t=>t[1])).slice(0,2).map(x=>x.team.id)],start:`${year-1}-11-21`,end:`${year}-03-30`,drawNote:'국가대항리그 성적 → 플레이인 4팀 → 14팀 최종 예선의 7개 출전권. 2027 사우디 초청. 이후 미확정 초청권은 B리그 차순위 1팀에 배정하는 게임 규정입니다. 세부 경기일은 게임 배정입니다.'};
  const guest=year===2027?'NT:KSA':ranked(bt.flatMap(t=>t.slice(1))).find(x=>!q!.challengers!.includes(x.team.id))!.team.id;q.seeds.push(guest);q.teams=[...new Set([...q.teams,guest])];g.world!.competitions[id]=q;g.schedules[id]=[];ties(g,q,playin,'gold-playin',[`${year-1}-11-21`,`${year-1}-11-28`]);
 }
 if(q.complete)return main;if(g.schedules[id].flat().some(f=>f.hg===null))return main;
 if(q.phase==='gold-playin'){const quarter=results(g,a,'quarter');if(quarter.length!==4)return main;const direct=[...q.seeds,...quarter.map(f=>f.winner!)];q.seeds=direct;main.teams=direct;ties(g,q,[...quarter.map(f=>f.winner===f.h?f.a:f.h),...q.challengers!,...results(g,q,'gold-playin').map(f=>f.winner!)],'gold-prelim',[`${year}-03-23`,`${year}-03-30`]);return main;}
 const ids=[...q.seeds,...results(g,q,'gold-prelim').map(f=>f.winner!)];if(ids.length===16&&new Set(ids).size===16){q.complete=true;q.incoming=ids;finalize(g,r,year,ids);}return g.world!.competitions[r.id];
}
