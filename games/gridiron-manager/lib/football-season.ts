import type {Fixture,Game,League,Playoff,Team} from './football-types';
import {addDays,hash,rand,teamOf} from './football-common';
export function record(g:Game,id:string,conferenceOnly=false){let w=0,l=0,t=0,pf=0,pa=0,cw=0,cl=0;const team=teamOf(g,id);for(const f of g.fixtures){if(!f.done||!f.score||f.stage!=='regular'||f.home!==id&&f.away!==id)continue;const home=f.home===id,opp=teamOf(g,home?f.away:f.home),same=opp.conference===team.conference&&f.conferenceGame!==false;if(conferenceOnly&&!same)continue;const a=f.score[home?0:1],b=f.score[home?1:0];pf+=a;pa+=b;if(a>b){w++;if(same)cw++;}else if(a<b){l++;if(same)cl++;}else t++;}return {w,l,t,pf,pa,cw,cl,pct:(w+t*.5)/Math.max(1,w+l+t)};}
export function rankTeams(g:Game,teams:Team[],conferenceOnly=false){const rec=new Map(teams.map(t=>[t.id,record(g,t.id,conferenceOnly)]));return [...teams].sort((a,b)=>{const x=rec.get(a.id)!,y=rec.get(b.id)!;if(x.pct!==y.pct)return y.pct-x.pct;const head=g.fixtures.filter(f=>f.done&&f.stage==='regular'&&(!conferenceOnly||f.conferenceGame!==false)&&(f.home===a.id&&f.away===b.id||f.home===b.id&&f.away===a.id));const h=head.reduce((s,f)=>s+(f.winner===a.id?1:f.winner===b.id?-1:0),0);if(h)return -h;const strength=(id:string)=>g.fixtures.filter(f=>f.done&&f.stage==='regular'&&(f.home===id||f.away===id)).reduce((s,f)=>s+record(g,f.home===id?f.away:f.home).pct,0);return y.cw/Math.max(1,y.cw+y.cl)-x.cw/Math.max(1,x.cw+x.cl)||strength(b.id)-strength(a.id)||(y.pf-y.pa)-(x.pf-x.pa)||hash(a.id)-hash(b.id);});}
export function collegeRanking(g:Game){return g.teams.filter(t=>t.league==='CFB'&&t.playable).map(team=>{const r=record(g,team.id);const schedule=g.fixtures.filter(f=>f.done&&['regular','conference'].includes(f.stage)&&(f.home===team.id||f.away===team.id));const sos=schedule.reduce((sum,f)=>sum+record(g,f.home===team.id?f.away:f.home).pct,0)/Math.max(1,schedule.length);const champion=schedule.some(f=>f.stage==='conference'&&f.winner===team.id);return {team,r,score:r.pct*75+r.w*1.3+sos*19+Math.min(10,(r.pf-r.pa)/40)+(champion?5:0)};}).sort((a,b)=>b.score-a.score||a.team.id.localeCompare(b.team.id));}
export function nextFixture(g:Game){return g.fixtures.filter(f=>!f.done&&(f.home===g.career.job||f.away===g.career.job)).sort((a,b)=>a.date.localeCompare(b.date)||a.id.localeCompare(b.id))[0];}
function dateOn(year:number,month:number,day:number,weekday:number){let d=`${year}-${String(month).padStart(2,'0')}-${String(day).padStart(2,'0')}`;while(new Date(d).getUTCDay()!==weekday)d=addDays(d,1);return d;}
export const seasonDate={aglOpen:(y:number)=>dateOn(y,9,7,4),collegeOpen:(y:number)=>dateOn(y,8,24,6),draft:(y:number)=>y===2027?'2027-04-29':dateOn(y,4,22,4)};
function addFixture(g:Game,home:string,away:string,stage:Fixture['stage'],date:string,index=0){const league=teamOf(g,home).league;const f:Fixture={id:`${g.year}-${league}-${stage}-${home}-${away}-${index}`,date,week:19,home,away,league,stage,done:false,actual:false};if(!g.fixtures.some(x=>x.id===f.id))g.fixtures.push(f);}
function winners(g:Game,league:League,stage:Fixture['stage']){const fs=g.fixtures.filter(f=>f.league===league&&f.stage===stage);return fs.length&&fs.every(f=>f.done)?fs.map(f=>f.winner!).filter(Boolean):null;}
function trophy(g:Game,p:Playoff,id:string,name:string){p.champion=id;p.stage=99;if(!g.trophies.some(t=>t.year===g.year&&t.name===name))g.trophies.push({year:g.year,team:id,name});}
export function progressPostseason(g:Game){
 const pac=g.teams.filter(t=>t.playable&&t.conference==='Coast-12');const flexDay=dateOn(g.year,11,22,6);
 const pacGames=g.fixtures.filter(f=>f.stage==='regular'&&!f.flex&&pac.some(t=>t.id===f.home)&&pac.some(t=>t.id===f.away));
 if(pac.length===8&&g.day>=addDays(flexDay,-6)&&pacGames.length===28&&pacGames.every(f=>f.done)&&!g.fixtures.some(f=>f.flex)){
  const ranked=rankTeams(g,pac,true);
  // Flex pairings alternate venues each season.
  const order=[...pac].sort((x,y)=>x.id.localeCompare(y.id)),pairs=[0,1,2,3].map(i=>[order[i],order[i+4]] as const).filter((p):p is readonly [typeof pac[number],typeof pac[number]]=>!!p[0]&&!!p[1]);
  pairs.forEach(([a,b],i)=>{const home=g.year%2===0?a:b,away=g.year%2===0?b:a;addFixture(g,home.id,away.id,'regular',flexDay,900+i);const f=g.fixtures.at(-1)!;f.flex=true;f.conferenceGame=false;f.week=14;});
  addFixture(g,ranked[0].id,ranked[1].id,'conference',addDays(dateOn(g.year,12,1,6),-1));
 }

 for(const league of ['CFB','AGL'] as League[]){const regular=g.fixtures.filter(f=>f.league===league&&f.stage==='regular');if(!regular.length)continue;let p=g.playoffs.find(p=>p.league===league);
  if(league==='CFB'){
   // Conference title games precede the annual Army–Navy game.
   const titleDay=addDays(dateOn(g.year,12,1,6),0);const preTitle=regular.filter(f=>f.date<titleDay);
   if(!p&&preTitle.every(f=>f.done)&&g.day>=titleDay){p={league,stage:0,seeds:[],champion:null};g.playoffs.push(p);for(const conf of [...new Set(g.teams.filter(t=>t.league==='CFB'&&t.playable&&t.conference!=='Independent').map(t=>t.conference))]){let teams=rankTeams(g,g.teams.filter(t=>t.league==='CFB'&&t.playable&&t.conference===conf),true);if(conf==='Sun Coast'){const east=teams.find(t=>t.division==='East'),west=teams.find(t=>t.division==='West');if(east&&west)teams=[east,west];}if(teams.length>1&&!g.fixtures.some(f=>f.stage==='conference'&&teams.some(t=>t.id===f.home)))addFixture(g,teams[0].id,teams[1].id,'conference',titleDay);}}
   if(!p||p.champion)continue;
   if(p.stage===0&&winners(g,'CFB','conference')){
    const ranks=collegeRanking(g).map(r=>r.team.id),champions=winners(g,'CFB','conference')!,power=['ASC','Lakes Ten','Plains 12','DSC'];const auto=power.map(c=>champions.find(id=>teamOf(g,id).conference===c)).filter(Boolean) as string[];
    const group=ranks.find(id=>!power.includes(teamOf(g,id).conference)&&teamOf(g,id).conference!=='Independent');if(group)auto.push(group);
    const notre=ranks.find(id=>teamOf(g,id).conference==='Independent');if(notre&&ranks.indexOf(notre)<12)auto.push(notre);
    const field=[...new Set(auto)];for(const id of ranks)if(field.length<12&&!field.includes(id))field.push(id);field.sort((a,b)=>ranks.indexOf(a)-ranks.indexOf(b));p.seeds=[field];p.stage=1;
    const first=g.year===2026?'2026-12-18':dateOn(g.year,12,17,5);[[4,11],[7,8],[5,10],[6,9]].forEach(([a,b],i)=>addFixture(g,field[a],field[b],'cfp1',addDays(first,i?1:0),i));
    const bowlTeams=ranks.filter(id=>!field.includes(id)&&record(g,id).w>=6);for(let i=0;i+1<bowlTeams.length;i+=2)addFixture(g,bowlTeams[i],bowlTeams[i+1],'bowl',addDays(`${g.year}-12-15`,Math.floor(i/2)%17),i);
   }
   const seed=p.seeds[0]??[];
   if(p.stage===1){const w=winners(g,'CFB','cfp1');if(w){p.stage=2;const win=(a:number,b:number)=>w.find(id=>id===seed[a]||id===seed[b])!;[[seed[0],win(7,8)],[seed[3],win(4,11)],[seed[1],win(6,9)],[seed[2],win(5,10)]].forEach(([a,b],i)=>addFixture(g,a,b,'cfp2',i===0?`${g.year}-12-30`:`${g.year+1}-01-01`,i));}}
   if(p.stage===2){const w=winners(g,'CFB','cfp2');if(w){p.stage=3;addFixture(g,w[0],w[1],'cfp3',`${g.year+1}-01-14`,0);addFixture(g,w[2],w[3],'cfp3',`${g.year+1}-01-15`,1);}}
   if(p.stage===3){const w=winners(g,'CFB','cfp3');if(w){p.stage=4;addFixture(g,w[0],w[1],'cfp4',`${g.year+1}-01-25`);}}
   if(p.stage===4){const w=winners(g,'CFB','cfp4');if(w)trophy(g,p,w[0],'CCP 내셔널 챔피언');}
  }else{
   if(!p&&regular.every(f=>f.done)){p={league,stage:1,seeds:[],champion:null};g.playoffs.push(p);for(const conf of ['ATC','NVC']){const teams=g.teams.filter(t=>t.league==='AGL'&&t.conference===conf),divisions=[...new Set(teams.map(t=>t.division))];const champs=divisions.map(d=>rankTeams(g,teams.filter(t=>t.division===d))[0]);const ranked=rankTeams(g,champs).concat(rankTeams(g,teams.filter(t=>!champs.includes(t))).slice(0,3));p.seeds.push(ranked.map(t=>t.id));const day=addDays(regular.map(f=>f.date).sort().at(-1)!,6);[[1,6],[2,5],[3,4]].forEach(([a,b],i)=>addFixture(g,ranked[a].id,ranked[b].id,'wildcard',addDays(day,i%2),i));}}
   if(!p||p.champion)continue;
   if(p.stage===1){const w=winners(g,'AGL','wildcard');if(w){p.stage=2;const day=addDays(g.fixtures.filter(f=>f.stage==='wildcard').map(f=>f.date).sort().at(-1)!,6);p.seeds.forEach((s,i)=>{const alive=[s[0],...w.filter(id=>s.includes(id))].sort((a,b)=>s.indexOf(a)-s.indexOf(b));addFixture(g,alive[0],alive[3],'divisional',day,i*2);addFixture(g,alive[1],alive[2],'divisional',addDays(day,1),i*2+1);});}}
   if(p.stage===2){const w=winners(g,'AGL','divisional');if(w){p.stage=3;const day=addDays(g.fixtures.filter(f=>f.stage==='divisional').map(f=>f.date).sort().at(-1)!,7);p.seeds.forEach((s,i)=>{const alive=w.filter(id=>s.includes(id)).sort((a,b)=>s.indexOf(a)-s.indexOf(b));addFixture(g,alive[0],alive[1],'championship',day,i);});}}
   if(p.stage===3){const w=winners(g,'AGL','championship');if(w){p.stage=4;addFixture(g,w[0],w[1],'crownbowl',addDays(g.fixtures.filter(f=>f.stage==='championship').map(f=>f.date).sort().at(-1)!,14));}}
   if(p.stage===4){const w=winners(g,'AGL','crownbowl');if(w)trophy(g,p,w[0],'크라운볼');}
  }
 }
}
/** Future seasons preserve the AGL 6+4+4+2+1 opponent formula and one bye in 18 weeks. */
export function futureAGL(g:Game):Fixture[]{
 const teams=g.teams.filter(t=>t.league==='AGL'),confs=['ATC','NVC'],divs=confs.map(c=>[...new Set(teams.filter(t=>t.conference===c).map(t=>t.division))].sort());
 const slots=divs.map(ds=>ds.map(d=>rankTeams(g,teams.filter(t=>t.division===d)).map(t=>t.id)));const rounds:[string,string][][]=[];const year=g.year;
 // Six divisional rounds, all teams are covered exactly once in each round.
 for(const pairs of [[[0,3],[1,2]],[[0,2],[3,1]],[[0,1],[2,3]]])for(let leg=0;leg<2;leg++){const games:[string,string][]=[];for(const cf of slots)for(const d of cf)for(const [a,b] of pairs)games.push(leg?[d[b],d[a]]:[d[a],d[b]]);rounds.push(games);}
 const matchings=[[[0,1],[2,3]],[[0,2],[1,3]],[[0,3],[1,2]]],rotation=(year-2026)%3;
 for(let k=0;k<4;k++){const games:[string,string][]=[];for(let c=0;c<2;c++)for(const [a,b] of matchings[rotation])for(let r=0;r<4;r++){const x=slots[c][a][r],y=slots[c][b][(r+k)%4];games.push((k+year)%2?[x,y]:[y,x]);}rounds.push(games);}
 const cross=(year-2026)%4;for(let k=0;k<4;k++){const games:[string,string][]=[];for(let d=0;d<4;d++)for(let r=0;r<4;r++){const a=slots[0][d][r],b=slots[1][(d+cross)%4][(r+k)%4];games.push(k%2?[a,b]:[b,a]);}rounds.push(games);}
 const remaining=[...matchings[(rotation+1)%3],...matchings[(rotation+2)%3]];
 const cycle=[0];while(cycle.length<4){const at=cycle.at(-1)!;const edge=remaining.find(([a,b])=>(a===at&&!cycle.includes(b))||(b===at&&!cycle.includes(a)))!;cycle.push(edge[0]===at?edge[1]:edge[0]);}
 for(let off=0;off<2;off++){const games:[string,string][]=[];for(let c=0;c<2;c++)for(const [a,b] of matchings[(rotation+off+1)%3])for(let r=0;r<4;r++){const aHome=cycle[(cycle.indexOf(a)+1)%4]===b;games.push(aHome?[slots[c][a][r],slots[c][b][r]]:[slots[c][b][r],slots[c][a][r]]);}rounds.push(games);}
 const last:[string,string][]=[];for(let d=0;d<4;d++)for(let r=0;r<4;r++){const a=slots[0][d][r],b=slots[1][(d+cross+1)%4][r];last.push(year%2===0?[a,b]:[b,a]);}rounds.push(last);
 // Split one full round across weeks 8/9, giving every team one bye.
 const ordered=[...rounds.slice(0,7),rounds[7].slice(0,8),rounds[7].slice(8),...rounds.slice(8)];const start=addDays(seasonDate.aglOpen(year),3);
 return ordered.flatMap((games,w)=>games.map(([home,away],i)=>({id:`${year}-AGL-${w+1}-${i}`,date:addDays(start,w*7),week:w+1,home,away,league:'AGL' as const,stage:'regular' as const,done:false,actual:false})));
}
export function futureCollege(g:Game):Fixture[]{
 // Reuse conference-compatible opponent pairings from the career's actual first season.
 const college=g.fixtures.filter(f=>f.league==='CFB'&&f.stage==='regular'&&!f.flex);const start=seasonDate.collegeOpen(g.year),oldStart=college.map(f=>f.date).sort()[0];return college.map((f,i)=>({...f,id:`${g.year}-CFB-${i}`,date:addDays(start,Math.max(0,Math.round((Date.parse(f.date)-Date.parse(oldStart))/604800000))*7),home:f.away,away:f.home,done:false,score:undefined,winner:undefined,box:undefined,quarters:undefined,actual:false}));
}
