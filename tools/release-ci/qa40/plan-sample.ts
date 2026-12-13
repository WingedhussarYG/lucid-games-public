// AF-01..04: situational plans, personnel packages and rotation, protection / rush / coverage match-ups and
// opponent tendency reports. Run: esbuild portable/game-plan.test.ts --bundle --platform=node --format=esm --alias:@=. | node --input-type=module
import fs from 'node:fs';
import path from 'node:path';
import {createGame} from '../lib/game';
import {createMatch,finishMatch,stepPlay,commitResult} from '../lib/football-match';
import {situationOf,planFor,offenseRoles,scoutingReport,applyCounterPlan,predictability,blankTally,tendencyOf,type Situation} from '../lib/football-plan';
import type {Game,Match,Player} from '../lib/football-types';
const root=process.env.GAME_ROOT||path.resolve(process.cwd());
const db=JSON.parse(fs.readFileSync(root+'/public/data/football.json','utf8'));
let fail=0;const check=(ok:boolean,msg:string)=>{if(!ok){fail++;console.log('FAIL',msg);}else console.log('ok  ',msg);};
const pro=db.teams.filter((t:any)=>t.league!=='CFB'&&t.playable);
const fresh=()=>{const g=createGame(db,{manager:'테스트',team:pro[0].id,mode:'manager',title:'t'});g.career.job=pro[0].id;g.seed=20261213;return g;};
const fixture=(g:Game,home:string,away:string,i:number)=>({id:`plan-${i}`,date:g.day,week:1,home,away,league:g.teams.find(t=>t.id===home)!.league,stage:'regular',done:false,actual:false}) as any;
const tm=(g:Game,id:string)=>g.teams.find(t=>t.id===id)!;

// AF-01 situations
{const g=fresh(),m=createMatch(g,fixture(g,pro[0].id,pro[1].id,0),0);const at=(o:Partial<Match>)=>{Object.assign(m,{quarter:1,seconds:600,down:1,toGo:10,yard:40,score:[0,0]},o);return situationOf(m,0);};
 check(at({})==='early','1st & 10 is an early down');check(at({down:3,toGo:1})==='short','3rd & 1 is short yardage');check(at({down:3,toGo:9})==='long','3rd & 9 is long');
 check(at({yard:85})==='redzone','inside the 20 is the red zone');check(at({quarter:2,seconds:90})==='twoMinute','last two minutes of the half');
 check(at({quarter:4,seconds:200,score:[17,10]})==='protect','late lead');check(at({quarter:4,seconds:400,score:[3,17]})==='comeback','late deficit');}

// AF-01 plans are followed by the user's team and by a computer team in the same way
function callShare(g:Game,team:string,s:Situation,call:string,matches=192){let n=0,hit=0;
 for(let i=0;i<matches;i++){const other=pro[(i+3)%pro.length].id===team?pro[(i+4)%pro.length].id:pro[(i+3)%pro.length].id;g.seed=(20261213+Math.imul(0x9e3779b9,Math.floor(i/24)))>>>0;
  const m=createMatch(g,fixture(g,i%2?team:other,i%2?other:team,100+i),0);
  for(let k=0;k<500&&!m.finished;k++){stepPlay(g,m);const p=m.play;if(p.situation===s&&p.offense===(m.home===team?0:1)&&p.pkg){n++;if(p.call===call)hit++;}}}
 return {n,share:n?hit/n:0};}
{const g=fresh(),me=pro[0].id,ai=pro[1].id;
 for(const id of [me,ai])tm(g,id).tactics.plan={version:1,situations:{short:{call:'outside',offense:'21',coverage:'auto',defense:'auto'},long:{call:'screen',offense:'auto',coverage:'auto',defense:'auto'}}};
 const u1=callShare(g,me,'short','outside'),u2=callShare(g,me,'long','screen'),a1=callShare(g,ai,'short','outside'),a2=callShare(g,ai,'long','screen');
 check(Math.min(u1.n,u2.n,a1.n,a2.n)>=120,'at least 120 relevant plays per case');
 console.log('     plan shares',{u1,u2,a1,a2});
 check(u1.share>.55&&u2.share>.55,'user plan calls are used in their situations');
 check(a1.share>.55&&a2.share>.55,'a computer team with the same plan behaves the same way');
 check(planFor({...tm(g,pro[2].id),tactics:{...tm(g,pro[2].id).tactics,plan:undefined,style:'ground'}} as any,'short').call==='inside','teams without a plan use their coach style (ground → inside run on short yardage)');}

// AF-02 packages and rotation
{const g=fresh(),me=pro[0].id;tm(g,me).tactics.plan={version:1,situations:{early:{call:'auto',offense:'12',coverage:'auto',defense:'auto'},long:{call:'auto',offense:'10',coverage:'auto',defense:'auto'}}};
 const m=createMatch(g,fixture(g,me,pro[5].id,200),0);const byId=new Map(g.players.map(p=>[p.id,p]));let checked=0,wrong=0;const before=new Map(g.players.map(p=>[p.id,p.fitness]));
 for(let k=0;k<600&&!m.finished;k++){stepPlay(g,m);const p=m.play;if(!p.pkg||p.offense!==0)continue;const pk=p.pkg.split('/')[0] as any;const want=offenseRoles(pk,tm(g,me).tactics.offense).filter(x=>x==='TE'||x==='WR').sort().join();const got=m.lineups[0].slice(6).map(id=>byId.get(id)!.pos).filter(x=>x==='TE'||x==='WR').sort().join();checked++;if(want!==got)wrong++;}
 check(checked>20&&wrong/checked<.05,`package personnel on the field (${checked} snaps, ${wrong} mismatches)`);
 const pk=m.tally![0].pkg;check(pk[1]>0&&pk[4]>0,'both planned packages (12 and 10) were used');
 const team=(pos:string)=>g.players.filter(p=>p.team===me&&p.pos===pos).map(p=>m.box[p.id]?.snaps||0).sort((a,b)=>b-a);
 const rb=team('RB'),dl=team('DL');check(rb[0]>0&&rb[1]>0&&rb[0]<m.tally![0].snaps,'running backs rotate');check(dl.filter(x=>x>0).length>=5,'defensive linemen rotate');check(m.tally![0].subs>0,'substitutions are recorded');
 finishMatch(g,m);g.match=m;g.fixtures.push(fixture(g,me,pro[5].id,200));commitResult(g,m);
 const sample=g.players.filter(p=>p.team===me&&m.box[p.id]?.snaps).slice(0,25);
 check(sample.every(p=>Math.abs(p.fitness-Math.max(0,Math.min(100,before.get(p.id)!-Math.min(30,m.box[p.id].snaps*.27))))<1e-9),'fitness after the match follows the recorded snaps');}

// AF-03 match-ups: unit strength and coverage choice change the expected result; no coverage is best against every call
function snapEV(g:Game,call:any,coverage:'zone'|'man'|'blitz',n:number,offense=pro[0].id,defense=pro[1].id){
 tm(g,defense).tactics.plan={version:1,situations:{early:{call:'auto',offense:'auto',coverage,defense:'auto'}}};
 const m=createMatch(g,fixture(g,offense,defense,300),0);let total=0,sacks=0,passes=0,cmp=0;
 for(let i=0;i<n;i++){Object.assign(m,{quarter:1,seconds:600,down:1,toGo:10,yard:30,phase:'scrimmage',possession:0,finished:false,score:[0,0],instruction:call});const y=m.yard;stepPlay(g,m);const p=m.play;
  if(p.kind==='penalty')continue;let v=p.kind==='interception'||p.kind==='fumble'?-45:p.end-p.start;if(p.kind==='touchdown')v=70;total+=v;if(p.kind==='sack')sacks++;if(['pass','incomplete','interception'].includes(p.kind)||p.kind==='touchdown'&&p.target){passes++;if(p.complete&&p.kind!=='interception')cmp++;}void y;}
 return {ev:total/n,sack:sacks/n,cmp:passes?cmp/passes:0};}
{const g=fresh();const calls=['inside','short','deep','screen'],covers=['zone','man','blitz'] as const;const grid:Record<string,number>={};
 for(const c of calls)for(const v of covers)grid[c+'/'+v]=snapEV(g,c,v,1600).ev;
 console.log('     EV yards/snap',Object.fromEntries(Object.entries(grid).map(([k,v])=>[k,+v.toFixed(2)])));
 const bestCover=calls.map(c=>covers.reduce((a,b)=>grid[c+'/'+a]<=grid[c+'/'+b]?a:b));check(new Set(bestCover).size>1,`the best coverage depends on the call (${bestCover.join(',')})`);
 const bestCall=covers.map(v=>calls.reduce((a,b)=>grid[a+'/'+v]>=grid[b+'/'+v]?a:b));check(new Set(bestCall).size>1,`the best call depends on the coverage (${bestCall.join(',')})`);
 // a stronger offensive line gives up fewer sacks against the same pass rush
 const base=snapEV(g,'short','blitz',2000).sack;for(const p of g.players.filter(p=>p.team===pro[0].id&&['OT','OG','C'].includes(p.pos))){p.rating=Math.min(99,p.rating+18);p.power=Math.min(99,p.power+18);}
 const strong=snapEV(g,'short','blitz',2000).sack;check(strong<base*.8,`protection matters: sack rate ${base.toFixed(3)} → ${strong.toFixed(3)} with a stronger line`);
 const cbBase=snapEV(g,'short','man',2000).cmp;for(const p of g.players.filter(p=>p.team===pro[1].id&&['CB','S'].includes(p.pos))){p.rating=Math.min(99,p.rating+18);p.speed=Math.min(99,p.speed+18);}
 const cbStrong=snapEV(g,'short','man',2000).cmp;check(cbStrong<cbBase-.03,`coverage matters: completion ${cbBase.toFixed(3)} → ${cbStrong.toFixed(3)} against better backs`);
 const t=blankTally();t.def[2]=30;check(predictability(t,false)>0.3,'a defence that only blitzes is read by the offence');}

// AF-04 tendency reports from recorded plays, linked to the plan
{const g=fresh(),me=pro[0].id,opp=pro[7].id;for(let i=0;i<3;i++){const f=fixture(g,i%2?me:opp,i%2?opp:me,400+i);g.fixtures.push(f);const m=createMatch(g,f,0);finishMatch(g,m);g.match=m;commitResult(g,m);}
 const r=scoutingReport(tendencyOf(g,opp));check(!!r&&r.games===3,'a report is built from the opponent\'s recorded matches');
 const early=r!.lines.find(l=>l.situation==='early')!;check(early.plays>20&&Math.abs(early.run+early.short+early.deep+early.screen-100)<=3,'early-down shares come from real plays');
 const fake={...r!,lines:r!.lines.map(l=>l.situation==='short'?{...l,counter:'man' as const,run:70}:l)};const changed=applyCounterPlan(tm(g,me),fake);check(changed>0&&tm(g,me).tactics.plan?.situations.short?.coverage==='man','the suggested answer can be written into the plan');
 check(!scoutingReport(tendencyOf(g,pro[20].id)),'no report without recorded plays');}
console.log(fail?`game-plan: ${fail} FAILED`:'game-plan: ALL OK');if(fail)process.exitCode=1;
void ({} as Player);
