import type {Game,Team,Fixture,LeagueId,Playoffs,Series,Tournament} from './baseball-types';
import {addDays,random,pct} from './rules';

export function roundRobin(ids:string[]):[string,string][][]{
 const a=[...ids];if(a.length%2)a.push('BYE');const rounds:[string,string][][]=[];
 for(let r=0;r<a.length-1;r++){const pairs:[string,string][]=[];for(let i=0;i<a.length/2;i++)if(a[i]!=='BYE'&&a[a.length-1-i]!=='BYE')pairs.push(r%2?[a[a.length-1-i],a[i]]:[a[i],a[a.length-1-i]]);rounds.push(pairs);a.splice(1,0,a.pop()!);}return rounds;
}
function dates(year:number,league:LeagueId,count:number){let d=`${year}-${league==='GLB'?'03-26':league==='JDL'?'03-27':'03-28'}`;const out:string[]=[];while(out.length<count){const wd=new Date(d+'T12:00:00Z').getUTCDay();const rest=league==='TDL'?(wd===1||wd===4):wd===1;if(!rest&&!(d.slice(5)>='07-10'&&d.slice(5)<='07-14'))out.push(d);d=addDays(d,1);if(league==='TDL'&&out.length===60&&d<`${year}-07-04`)d=`${year}-07-04`;}return out;}
// All supported leagues open with an even number of clubs and a full round.
export function firstLeagueGameDate(year:number,league:LeagueId){return dates(year,league,1)[0];}
export function makeSchedule(teams:Team[],year:number,glbTemplate?:{date:string;home:string;away:string;id?:string}[]):Fixture[]{
 const fixtures:Fixture[]=[];let count=0;
 const push=(league:LeagueId,date:string,home:string,away:string,half:1|2=1)=>fixtures.push({id:`${year}_${league}_${count++}`,date,home,away,league,stage:'정규시즌',half,done:false});
 for(const league of ['KDL','TDL','JDL','GLB'] as LeagueId[]){const clubs=teams.filter(t=>t.league===league);let rounds:[string,string][][]=[];
  if(league==='KDL'||league==='TDL'){
   const base=roundRobin(clubs.map(t=>t.id)),cycles=league==='KDL'?[3,3,3,3,2,2]:[3,3,3,3,3,3,3,3];let c=0;
   for(const len of cycles){for(const round of base)for(let n=0;n<len;n++)rounds.push(round.map(([a,b])=>c%2?[b,a]:[a,b]));c++;}
  }else if(league==='JDL'){
   const cl=clubs.filter(t=>t.division==='CL').map(t=>t.id),pl=clubs.filter(t=>t.division==='PL').map(t=>t.id);const r1=roundRobin(cl),r2=roundRobin(pl);
   for(let c=0;c<9;c++)for(let r=0;r<5;r++)for(let n=0;n<(c===8?1:3);n++)rounds.push([...r1[r],...r2[r]].map(([a,b])=>c%2?[b,a]:[a,b]));
   const inter:[string,string][][]=[];for(let r=0;r<6;r++)for(let n=0;n<3;n++)inter.push(cl.map((id,i)=>r%2?[pl[(i+r)%6],id]:[id,pl[(i+r)%6]]));rounds.splice(50,0,...inter);
  }else if(glbTemplate?.length){for(const f of glbTemplate)push(league,`${year}${f.date.slice(4)}`,f.home,f.away);continue;}
  else{
   // Exact 52/62/48 opponent matrix. Greedy daily matching permits rest days.
   const al=clubs.filter(t=>t.division.startsWith('AL')),nl=clubs.filter(t=>t.division.startsWith('NL'));
   const weights=new Map<string,number>();const remaining=new Map<string,number>();
   for(let i=0;i<clubs.length;i++)for(let j=i+1;j<clubs.length;j++){const a=clubs[i],b=clubs[j];let n=3;
    if(a.division===b.division)n=13;else if(a.division.slice(0,2)===b.division.slice(0,2)){const divs=[...new Set(clubs.filter(t=>t.division.startsWith(a.division.slice(0,2))).map(t=>t.division))].sort();const ai=clubs.filter(t=>t.division===a.division).indexOf(a),bi=clubs.filter(t=>t.division===b.division).indexOf(b);n=ai===bi?7:6;if(divs.length!==3)throw Error('GLB 지구 구성을 확인하세요.');}else if(al.indexOf(a)>=0&&al.indexOf(a)===nl.indexOf(b)||nl.indexOf(a)>=0&&nl.indexOf(a)===al.indexOf(b))n=6;
    weights.set(a.id+'|'+b.id,n);remaining.set(a.id,(remaining.get(a.id)||0)+n);remaining.set(b.id,(remaining.get(b.id)||0)+n);
   }
   while([...weights.values()].some(n=>n>0)){const used=new Set<string>(),pairs:[string,string][]=[];const edges=[...weights].filter(([,n])=>n>0).sort((a,b)=>(remaining.get(b[0].split('|')[0])!+remaining.get(b[0].split('|')[1])!)*100+b[1]-(remaining.get(a[0].split('|')[0])!+remaining.get(a[0].split('|')[1])!)*100-a[1]);for(const [key,n]of edges){const [a,b]=key.split('|');if(used.has(a)||used.has(b))continue;used.add(a);used.add(b);pairs.push(n%2?[a,b]:[b,a]);weights.set(key,n-1);remaining.set(a,remaining.get(a)!-1);remaining.set(b,remaining.get(b)!-1);}rounds.push(pairs);}
  }
  const ds=dates(year,league,rounds.length);rounds.forEach((r,i)=>r.forEach(([h,a])=>push(league,ds[i],h,a,league==='TDL'&&i>=60?2:1)));
 }return fixtures.sort((a,b)=>a.date.localeCompare(b.date)||a.id.localeCompare(b.id));
}
export type Standing={team:string;w:number;l:number;t:number;rs:number;ra:number;pct:number;gp:number};
export function standings(g:Game,league:LeagueId|'NAT',filter?:{half?:number;ids?:string[];tournament?:string;stage?:string;group?:string}){
 const ids=filter?.ids||g.teams.filter(t=>t.league===league).map(t=>t.id);const map=new Map(ids.map(team=>[team,{team,w:0,l:0,t:0,rs:0,ra:0,pct:0,gp:0}]));
 const games=g.fixtures.filter(f=>f.done&&f.league===league&&(!filter?.ids||ids.includes(f.home)&&ids.includes(f.away))&&(league==='NAT'||f.stage==='정규시즌')&&(!filter?.half||f.half===filter.half)&&(!filter?.tournament||f.tournament===filter.tournament)&&(!filter?.stage||f.stage===filter.stage)&&(!filter?.group||f.group===filter.group));
 for(const f of games){if(!f.score)continue;for(const [id,x,y]of [[f.home,f.score[0],f.score[1]],[f.away,f.score[1],f.score[0]]] as [string,number,number][]){const r=map.get(id);if(!r)continue;r.gp++;r.rs+=x;r.ra+=y;if(x>y)r.w++;else if(x<y)r.l++;else r.t++;r.pct=r.w/Math.max(1,r.w+r.l);}}
 return [...map.values()].sort((a,b)=>b.pct-a.pct||headToHead(b.team,a.team,games)||((b.rs-b.ra)-(a.rs-a.ra))||b.rs-a.rs||a.team.localeCompare(b.team));
}
function headToHead(a:string,b:string,fs:Fixture[]){return fs.filter(f=>[f.home,f.away].includes(a)&&[f.home,f.away].includes(b)).reduce((sum,f)=>sum+(f.winner===a?1:f.winner===b?-1:0),0);}
function series(p:Playoffs,label:string,home:string,away:string,target:number,maxGames:number,advantage=false):Series{const s:Series={id:`${p.league}_PS_${p.stage}_${p.series.length}`,league:p.league,label,home,away,wins:[advantage?1:0,0],target,maxGames,played:0,winner:null,advantage};p.series.push(s);return s;}
function queueSeries(g:Game,s:Series,date:string){if(s.winner||g.fixtures.some(f=>f.series===s.id&&!f.done))return;let h=s.home,a=s.away;const n=s.played;
 const allHome=s.label.includes('와일드카드')||s.label.includes('CS');const flip=!allHome&&(s.target===3?(n===2||n===3):(n>=2&&n<=4));if(flip)[h,a]=[a,h];g.fixtures.push({id:`${g.year}_${s.id}_${n}`,date,home:h,away:a,league:s.league,stage:s.label,half:2,series:s.id,done:false});}
export function progressPlayoffs(g:Game){
 for(const lid of ['GLB','KDL','JDL','TDL'] as LeagueId[]){const reg=g.fixtures.filter(f=>f.league===lid&&f.stage==='정규시즌');if(!reg.length||reg.some(f=>!f.done))continue;let p=g.playoffs.find(p=>p.league===lid);
  if(!p){const rows=standings(g,lid);p={league:lid,stage:0,seeds:[],series:[],champion:null};g.playoffs.push(p);
   if(lid==='GLB')for(const conf of ['AL','NL']){const confIds=g.teams.filter(t=>t.division.startsWith(conf)).map(t=>t.id),ranking=rows.filter(r=>confIds.includes(r.team)),winners=['East','Central','West'].map(div=>ranking.find(r=>g.teams.find(t=>t.id===r.team)!.division===conf+' '+div)!).sort((a,b)=>b.pct-a.pct||b.w-a.w).map(r=>r.team);p.seeds.push([...winners,...ranking.filter(r=>!winners.includes(r.team)).slice(0,3).map(r=>r.team)]);}
   else if(lid==='JDL')for(const conf of ['CL','PL'])p.seeds.push(rows.filter(r=>g.teams.find(t=>t.id===r.team)?.division===conf).slice(0,3).map(r=>r.team));
   else p.seeds=[rows.map(r=>r.team)];
   if(lid==='GLB')p.seeds.forEach((s,i)=>{series(p!,(i?'NL':'AL')+' 와일드카드',s[2],s[5],2,3);series(p!,(i?'NL':'AL')+' 와일드카드',s[3],s[4],2,3);});
   if(lid==='KDL')series(p!,'와일드카드',p.seeds[0][3],p.seeds[0][4],2,2,true);
   if(lid==='JDL')p.seeds.forEach((s,i)=>series(p!,(i?'PL':'CL')+' CS 퍼스트',s[1],s[2],2,3));
   if(lid==='TDL'){const a=standings(g,lid,{half:1})[0].team,b=standings(g,lid,{half:2})[0].team;const seed=p.seeds[0];if(a===b){p.seeds=[[a,...seed.filter(id=>id!==a)]];series(p!,'플레이오프',p.seeds[0][1],p.seeds[0][2],3,5);}else{const high=seed.indexOf(a)<seed.indexOf(b)?a:b,low=high===a?b:a;p.seeds=[[high,low,...seed.filter(id=>id!==a&&id!==b)]];series(p!,'플레이오프',low,p.seeds[0][2],3,4,true);}}
  }
  if(p.champion)continue;let current=p.series.filter(s=>s.id.includes(`_PS_${p!.stage}_`));
  for(const s of current){const played=g.fixtures.filter(f=>f.series===s.id&&f.done);s.played=played.length;s.wins=[s.advantage?1:0,0];for(const f of played){if(f.winner===s.home)s.wins[0]++;if(f.winner===s.away)s.wins[1]++;}if(s.wins[0]>=s.target)s.winner=s.home;else if(s.wins[1]>=s.target)s.winner=s.away;else if(lid==='KDL'&&s.label==='와일드카드'&&played.some(f=>!f.winner))s.winner=s.home;else if(s.played>=s.maxGames&&(s.label.includes('CS')||s.label==='와일드카드'))s.winner=s.wins[0]>=s.wins[1]?s.home:s.away;}
  if(current.length&&current.every(s=>s.winner)){const winners=current.map(s=>s.winner!);p.stage++;
   if(lid==='GLB'){if(p.stage===1)p.seeds.forEach((seed,i)=>{series(p!,(i?'NL':'AL')+' 디비전시리즈',seed[0],winners[i*2+1],3,5);series(p!,(i?'NL':'AL')+' 디비전시리즈',seed[1],winners[i*2],3,5);});else if(p.stage===2){for(let i=0;i<2;i++){let a=winners[i*2],b=winners[i*2+1];if(p.seeds[i].indexOf(a)>p.seeds[i].indexOf(b))[a,b]=[b,a];series(p!,(i?'NL':'AL')+' 챔피언십',a,b,4,7);}}else if(p.stage===3){let[a,b]=winners;const rows=standings(g,lid);if(rows.findIndex(r=>r.team===a)>rows.findIndex(r=>r.team===b))[a,b]=[b,a];series(p!,'그랜드시리즈',a,b,4,7);}else p.champion=winners[0];}
   if(lid==='KDL'){if(p.stage<4)series(p!,['','준플레이오프','플레이오프','코리아 파이널'][p.stage],p.seeds[0][3-p.stage],winners[0],p.stage===3?4:3,p.stage===3?7:5);else p.champion=winners[0];}
   if(lid==='JDL'){if(p.stage===1)p.seeds.forEach((seed,i)=>series(p!,(i?'PL':'CL')+' CS 파이널',seed[0],winners[i],4,6,true));else if(p.stage===2)series(p!,'재팬 파이널',winners[g.year%2],winners[(g.year+1)%2],4,7);else p.champion=winners[0];}
   if(lid==='TDL'){if(p.stage===1){const both=standings(g,lid,{half:1})[0].team===standings(g,lid,{half:2})[0].team;series(p!,'타이완 시리즈',p.seeds[0][0],winners[0],4,both?6:7,both);}else p.champion=winners[0];}
   if(p.champion){g.trophies.push({year:g.year,team:p.champion,name:lid==='GLB'?'그랜드시리즈':lid==='KDL'?'코리아 파이널':lid==='JDL'?'재팬 파이널':'타이완 시리즈'});continue;}
   current=p.series.filter(s=>s.id.includes(`_PS_${p!.stage}_`));
  }
  for(const s of current)queueSeries(g,s,addDays(g.day,s.played===0?2:1));
 }
 g.fixtures.sort((a,b)=>a.date.localeCompare(b.date)||a.id.localeCompare(b.id));
}
