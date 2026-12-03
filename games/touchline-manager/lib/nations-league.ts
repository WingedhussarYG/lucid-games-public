import {type Game,type Fixture,schedule} from './game';
import {type Competition} from './world-types';
import {competitionTable} from './world';
import {trophy} from './records';
const INITIAL:Record<string,string[][]>={
 'eufc.nations.A':['FRA ITA BEL TUR','GER NED SBA GRE','ESP CRO ENG CZE','POR DEN NOR WAL'].map(s=>s.split(' ')),
 'eufc.nations.B':['SCO SUI SVN MKD','HUN UKR GEO NIR','ISR AUT IRL XKX','POL BIH ROM SWE'].map(s=>s.split(' ')),
 'eufc.nations.C':['ALB FIN BLR SMR','MTG ARM CYP LVA','KAZ SVK FRO MDA','ISL BUL EST LUX'].map(s=>s.split(' ')),
 'eufc.nations.D':['GIB MLT AND','LTU AZE LIE'].map(s=>s.split(' ')),
 'nafc.nations.A':['CRC HAI TRI CUW NCA DOM','HON JAM GUA SUR MTQ SLV'].map(s=>s.split(' ')),
 'nafc.nations.B':['GUY PUR DMA CAY','GLP BER LCA BRB','CUB GRN SKN BOE','GUF VIN BLZ SXM'].map(s=>s.split(' ')),
 'nafc.nations.C':['MSR TCA VGB','ATG ARU AIA','SMA BAH USV'].map(s=>s.split(' '))
};
const topSeeds=['MEX','USA','CAN','PAN'].map(c=>'NT:'+c);
const add=(d:string,n:number)=>new Date(Date.parse(d)+n*86400000).toISOString().slice(0,10);
export const isNationsLeague=(id:string)=>/^(eufc|nafc)\.nations\./.test(id);
export function nationsLeagueDescription(id:string,year:number){if(id.startsWith('eufc.'))return {source:'',note:year===2026?'2026/27 조 편성 · A/B/C 각 16팀, D 6팀. A조 상위 2팀 8강 홈·원정, 6월 결선. 2028/29의 A/B/C 각 18팀 체제로 이어지는 승강 플레이오프 적용.':'2028/29부터 A/B/C 각 18팀·3개 조. 5팀과 각 1경기+같은 포트 상대와 1경기 추가(홈3/원정3). 게임 규정: 조별 상위 2팀+3위 상위 2팀 8강, 조 최하위와 하위 리그 조 1위 교체, 5위-하위 조 2위 승강전. 세부 차기 추첨·승강 배정은 잠정입니다.'};return {source:'',note:'A 16팀: 상위 4팀 8강 직행, 나머지 12팀 2개 조에서 4경기(홈2/원정2). B 16팀 4개 조, C 9팀 3개 조. 3월 각 리그 결선 · 리그 간 승강 적용. 대륙선수권 자격 심사에 성적 반영.'};}
function put(g:Game,c:Competition,rounds:Fixture[][],phase:string,dates:string[],counts=false){const offset=g.schedules[c.id].length;g.schedules[c.id].push(...rounds.map((r,i)=>r.map((f,j)=>({...f,id:`${c.id}:${c.season}:${phase}:${offset+i}:${j}`,competition:c.id,date:dates[i]||add(dates[0],i*3),phase,counts}))));}
function ko(g:Game,c:Competition,pairs:string[][],phase:string,dates:string[]){put(g,c,dates.map((_,leg)=>pairs.map(([h,a],i)=>({h:dates.length===2&&!leg?a:h,a:dates.length===2&&!leg?h:a,hg:null,ag:null,tie:`${c.id}:${c.season}:${phase}:${i}`,leg:leg+1,...(leg===dates.length-1?{decider:'extra' as const}:{})}))),phase,dates);c.phase=phase;}
const pairs=(ids:string[])=>Array.from({length:Math.floor(ids.length/2)},(_,i)=>[ids[i],ids[ids.length-1-i]]);
function ranks(g:Game,c:Competition){const all=competitionTable(g,c.id);return c.groups.map(ids=>all.filter(r=>ids.includes(r.team.id)));}
const winners=(g:Game,c:Competition,phase=c.phase)=>g.schedules[c.id].flat().filter(f=>f.phase===phase&&f.decider).map(f=>f.winner||(f.pens?(f.pens[0]>f.pens[1]?f.h:f.a):f.hg!>f.ag!?f.h:f.a));
function memberLists(g:Game,base:string){const list:Record<string,string[]>={};for(const tier of ['A','B','C','D']){const c=g.world!.competitions[`${base}.${tier}`];if(!c)continue;list[tier]=[...c.teams];}for(const tier of Object.keys(list)){const c=g.world!.competitions[`${base}.${tier}`]!;const up=String.fromCharCode(tier.charCodeAt(0)-1),down=String.fromCharCode(tier.charCodeAt(0)+1);for(const id of c.promoted){list[tier]=list[tier].filter(x=>x!==id);(list[up]||=[]).push(id);}for(const id of c.relegated){list[tier]=list[tier].filter(x=>x!==id);(list[down]||=[]).push(id);}}
 for(const tier of ['A','B']){const c=g.world!.competitions[`${base}.${tier}`];if(!c)continue;for(const f of g.schedules[c.id].flat().filter(f=>f.phase==='promotion'&&f.decider)){const higher=f.h,lower=f.a;if(f.winner===lower){const down=String.fromCharCode(tier.charCodeAt(0)+1);list[tier]=list[tier].filter(id=>id!==higher);list[tier].push(lower);list[down]=list[down].filter(id=>id!==lower);list[down].push(higher);}}}
 if(base==='eufc.nations'&&list.D){list.C.push(...list.D);delete list.D;}
 return Object.fromEntries(Object.entries(list).map(([k,v])=>[k,[...new Set(v)]]));}
export function ensureNationsLeagues(g:Game,target:string):Game{
 const year=Number(target.slice(0,4)),season=year%2===0?year:year-1;if(season<2026)return g;
 for(const base of ['eufc.nations','nafc.nations']){
  const old=g.world!.competitions[base+'.A'];if(old?.season===season)continue;if(old&&!Object.values(g.world!.competitions).filter(c=>c.id.startsWith(base)).every(c=>c.complete))continue;
  const members=old?memberLists(g,base):base==='eufc.nations'&&season>2026?Object.fromEntries(['A','B','C'].map((tier,i)=>[tier,Object.entries(INITIAL).filter(([id])=>id.startsWith(base)).flatMap(([,gr])=>gr.flat().map(code=>'NT:'+code)).slice(i*18,(i+1)*18)])):undefined;
  if(base==='eufc.nations'&&season>2026){const d=g.world!.competitions[base+'.D'];if(d){g.world!.archive.push({competition:d.id,name:d.name,year:d.season,champion:null,ranking:d.teams,promoted:d.teams,relegated:[]});delete g.world!.competitions[d.id];delete g.schedules[d.id];}}
  for(const tier of base==='eufc.nations'?(season===2026?['A','B','C','D']:['A','B','C']):['A','B','C']){
   const id=base+'.'+tier,previous=g.world!.competitions[id];if(previous)g.world!.archive.push({competition:id,name:previous.name,year:previous.season,champion:previous.champion,ranking:competitionTable(g,id).map(r=>r.team.id),promoted:previous.promoted,relegated:previous.relegated});
   let groups=INITIAL[id].map(row=>row.map(code=>'NT:'+code));let seeds=id==='nafc.nations.A'?topSeeds:[];
   if(members){let ids=members[tier]||[];if(base==='nafc.nations'&&tier==='A'){seeds=ids.slice(0,4);ids=ids.slice(4);}const n=base==='eufc.nations'&&season>2026?3:groups.length;groups=Array.from({length:n},()=>[] as string[]);ids.forEach((id,i)=>groups[i%n].push(id));}
   const c:Competition={id,league:id,name:(base==='eufc.nations'?'EUFC':'NAFC')+' 국가대항리그 '+tier,season,start:`${season}-09-24`,end:`${season+1}-${base==='eufc.nations'?'06-13':'03-28'}`,renewal:`${season+2}-07-01`,format:'nations',phase:'groups',teams:[...groups.flat(),...seeds],groups,seeds,regularRounds:6,tableFrom:0,complete:false,champion:null,promoted:[],relegated:[],promotionDone:true,category:'national'};
   g.world!.competitions[id]=c;g.schedules[id]=[];let rounds:Fixture[][]=[];
   for(const [i,group]of groups.entries()){let rs=base==='eufc.nations'&&season>2026?sixMatchRounds(group):schedule(group);if(id==='nafc.nations.A'){const edges:Fixture[][]=[];const matches=schedule(group).slice(0,5);rs=matches.slice(0,4); // Orient the 4-regular graph into exactly two home and two away games.
    const fs=rs.flat(),unused=new Set(fs.map((_,i)=>i));while(unused.size){let at=fs[[...unused][0]].h;for(;;){const ix=[...unused].find(i=>fs[i].h===at||fs[i].a===at);if(ix===undefined)break;const f=fs[ix],next=f.h===at?f.a:f.h;fs[ix]={...f,h:at,a:next};unused.delete(ix);at=next;}}let cursor=0;rs=rs.map(row=>row.map(()=>fs[cursor++]));}
    rs.forEach((row,j)=>(rounds[j]||=[]).push(...row.map(f=>({...f,group:String(i)}))));}
   put(g,c,rounds,'groups',['09-24','09-28','10-02','10-06','11-13','11-17'].map(d=>`${season}-${d}`),true);
  }
 }
 return g;
}
export function advanceNationsLeague(g:Game,c:Competition):Game{
 if(c.complete||g.schedules[c.id].flat().some(f=>f.hg===null))return g;const nafc=c.id.startsWith('nafc.'),tier=c.id.slice(-1),year=c.season+1,table=ranks(g,c);
 if(c.phase==='groups'){
  if(nafc){if(tier==='A'){c.relegated=table.flatMap(t=>t.slice(-2).map(r=>r.team.id));const groups=table.map(t=>t.slice(0,2).map(r=>r.team.id));ko(g,c,c.seeds.map((id,i)=>[id,[...groups[0],...groups[1]].reverse()[i]]),'quarter',[`${c.season}-11-13`,`${c.season}-11-17`]);return g;}c.promoted=table.map(t=>t[0].team.id);if(tier==='B')c.relegated=table.map(t=>t.at(-1)!.team.id);else{const best=table.map(t=>t[1]).sort((a,b)=>b.points-a.points||(b.gf-b.ga)-(a.gf-a.ga))[0];c.promoted.push(best.team.id);}ko(g,c,pairs(c.promoted),'semi',[`${year}-03-25`]);return g;}
  const all=competitionTable(g,c.id),sortIds=(ids:string[])=>all.filter(r=>ids.includes(r.team.id)).map(r=>r.team.id);
  if(tier==='D'){c.complete=true;return g;}
  if(tier!=='A')c.promoted=table.map(t=>t[0].team.id);
  if(c.season===2026&&tier==='A'){const thirds=sortIds(table.map(t=>t[2].team.id)),fourths=sortIds(table.map(t=>t[3].team.id));c.relegated=fourths.slice(-2);c.challengers=[...thirds.slice(-2),...fourths.slice(0,2)];}
  else if(c.season===2026&&tier==='B')c.challengers=table.map(t=>t[3].team.id);
  else if(c.season>2026&&tier!=='C'){c.relegated=table.map(t=>t.at(-1)!.team.id);c.challengers=table.map(t=>t.at(-2)!.team.id);}
  const lower=g.world!.competitions[c.id.slice(0,-1)+String.fromCharCode(tier.charCodeAt(0)+1)];if(c.challengers&&lower){if(g.schedules[lower.id].flat().some(f=>f.phase==='groups'&&f.hg===null))return g;const runners=ranks(g,lower).map(t=>t[1].team.id);const phase=c.phase;ko(g,c,c.challengers.map((id,i)=>[id,runners[i]]),'promotion',[`${year}-03-25`,`${year}-03-30`]);c.phase=phase;}
  if(tier==='A'){const selected=[...table.flatMap(t=>t.slice(0,2).map(r=>r.team.id)),...(c.season>2026?sortIds(table.map(t=>t[2].team.id)).slice(0,2):[])];ko(g,c,pairs(selected),'quarter',[`${year}-03-25`,`${year}-03-30`]);}else{c.phase='promotion';if(!c.challengers)c.complete=true;}return g;
 }
 if(c.phase==='promotion'){c.complete=true;return g;}
 const win=winners(g,c);
 if(c.phase==='quarter'){ko(g,c,pairs(win),'semi',[`${year}-${nafc?'03-25':'06-09'}`]);return g;}
 if(c.phase==='semi'){const losers=g.schedules[c.id].flat().filter(f=>f.phase==='semi'&&f.decider).map(f=>f.winner===f.h?f.a:f.h);put(g,c,[[{h:losers[0],a:losers[1],hg:null,ag:null,decider:'extra',neutral:true}]],'third-place',[c.end]);ko(g,c,[win],'final',[c.end]);return g;}
 if(c.phase==='final'){c.champion=win[0];c.complete=true;return trophy(g,c.champion,c.id,c.name,c.season);}return g;
}

/** Three two-team pots. Repeat only the same-pot opponent; home/away is exactly 3/3. */
export function sixMatchRounds(ids:string[]):Fixture[][]{
 if(ids.length!==6)throw Error('EUFC 2028 조별 참가 수 오류');
 const rounds=schedule(ids).slice(0,5),same=Array.from({length:3},(_,i)=>[ids[i*2],ids[i*2+1]]);
 rounds.push(same.map(([h,a])=>({h,a,hg:null,ag:null})));
 const fs=rounds.flat(),repeated=new Set<number>();for(const [h,a]of same){const ix=fs.findIndex(f=>[f.h,f.a].includes(h)&&[f.h,f.a].includes(a)),second=fs.findLastIndex(f=>[f.h,f.a].includes(h)&&[f.h,f.a].includes(a));fs[ix]={...fs[ix],h,a};fs[second]={...fs[second],h:a,a:h};repeated.add(ix);repeated.add(second);}
 const unused=new Set(fs.map((_,i)=>i).filter(i=>!repeated.has(i)));while(unused.size){let at=fs[[...unused][0]].h;for(;;){const ix=[...unused].find(i=>fs[i].h===at||fs[i].a===at);if(ix===undefined)break;const f=fs[ix],next=f.h===at?f.a:f.h;fs[ix]={...f,h:at,a:next};unused.delete(ix);at=next;}}
 let cursor=0;return rounds.map(row=>row.map(()=>fs[cursor++]));
}
export function repairFutureNations(g:Game){
 for(const c of Object.values(g.world!.competitions)){
  if(!c.id.startsWith('eufc.nations.')||c.season<2028||c.teams.length!==18||c.groups.length===3||(g.schedules[c.id]||[]).flat().some(f=>f.hg!==null))continue;
  c.groups=Array.from({length:3},(_,i)=>c.teams.filter((_,j)=>j%3===i));c.phase='groups';c.complete=false;c.champion=null;c.promoted=[];c.relegated=[];c.challengers=undefined;c.seeds=[];
  const rounds:Fixture[][]=[];c.groups.forEach((ids,i)=>sixMatchRounds(ids).forEach((row,j)=>(rounds[j]||=[]).push(...row.map(f=>({...f,group:String(i)})))));g.schedules[c.id]=[];put(g,c,rounds,'groups',['09-24','09-28','10-02','10-06','11-13','11-17'].map(d=>`${c.season}-${d}`),true);
 }
 return g;
}
