// Board confidence adapter: stage order, announced dismissal, unemployed flow, owner crisis, legacy saves, save round-trip.
// Results are written straight into the schedule (no match engine), so the test runs in seconds.
// Run: esbuild portable/board-trust.test.ts --bundle --platform=node --format=esm --alias:@=. | node --input-type=module
import fs from 'node:fs';
import path from 'node:path';
import {createGame} from '../lib/game';
import {settleBoard,closeBoardSeason,boardTrustView,setBoardTrustDifficulty,boardBarred,boardClub} from '../lib/board-trust';
import {acceptJob} from '../lib/career';
import {validateGame} from '../lib/saves';
import {boardAddDays} from '../lib/board-confidence';
import type {Game} from '../lib/baseball-types';
const root=process.env.GAME_ROOT||path.resolve(process.cwd());
const db=JSON.parse(fs.readFileSync(root+'/public/data/baseball.json','utf8'));
let fail=0;const check=(ok:boolean,msg:string)=>{if(!ok){fail++;console.log('FAIL',msg);}};
const canon=(x:unknown):string=>JSON.stringify(x,(_,v)=>v&&typeof v==='object'&&!Array.isArray(v)?Object.fromEntries(Object.entries(v).sort(([a],[b])=>a.localeCompare(b))):v);
/** `settled`: a manager long past the appointment grace (the grace itself is checked in case 1). */
const make=(mode:'manager'|'owner',settled=true,index=0)=>{const g=raw(mode,index);if(settled)g.boardTrust!.graceUntil=g.day;return g;};
const raw=(mode:'manager'|'owner',index=0)=>createGame(db,{manager:'테스트',title:'t',teamId:db.teams[index].id,mode,sandbox:false,job:'club',nation:'KOR',wealth:2,ownerStyle:'대기업 오너'} as any,4242);
/** Play the club's regular season day by day with a fixed winning rate; returns the stages seen in order. */
function play(g:Game,rate:(n:number)=>number,until?:(g:Game)=>boolean){
 const id=g.career.clubJob!,stages:string[]=[g.boardTrust!.stage],own=g.fixtures.filter(f=>f.stage==='정규시즌'&&(f.home===id||f.away===id)&&!f.done).sort((a,b)=>a.date.localeCompare(b.date));
 const league=g.teams.find(t=>t.id===id)!.league,rest=g.fixtures.filter(f=>f.stage==='정규시즌'&&f.league===league&&f.home!==id&&f.away!==id&&!f.done).sort((a,b)=>a.date.localeCompare(b.date));
 let n=0,credit=0,at=0;
 for(const f of own){
  if(g.career.clubJob!==id)break;
  // The other clubs split their games, so the table is a real one.
  for(;at<rest.length&&rest[at].date<=f.date;at++){const o=rest[at],home=at%2===0;o.done=true;o.score=home?[4,3]:[3,4];o.winner=home?o.home:o.away;}
  g.day=f.date;credit+=rate(n++);const win=credit>=1;if(win)credit-=1;
  f.done=true;f.score=(f.home===id)===win?[5,2]:[2,5];f.winner=win?id:f.home===id?f.away:f.home;
  settleBoard(g);const s=g.boardTrust!.stage;if(stages[stages.length-1]!==s)stages.push(s);
  if(until?.(g))break;
 }
 return stages;
}
// 1. New career: standard difficulty, appointment grace, expectation set, save round-trip keeps the state.
{const g=make('manager',false);const b=g.boardTrust!;
 check(!!b&&b.difficulty==='standard'&&b.stage==='stable'&&b.grace==='appointed','new career starts stable with appointment grace');
 check(!!b.expectation&&b.expectation.rank>=1,'expectation set');
 const back=validateGame(JSON.parse(JSON.stringify(g)));check(canon(back.boardTrust)===canon(g.boardTrust),'board state survives validateGame');}
// 2. Losing club: observe → vote → ultimatum → dismissed, one step at a time, each announced in the news first.
{const g=make('manager');const club=g.career.clubJob!;
 const stages=play(g,()=>.2);
 check(stages.join('>')==='stable>observe>vote>ultimatum>dismissed','stage order '+stages.join('>'));
 check(g.career.clubJob===null,'dismissed manager has no club job');
 check(g.career.history.some(r=>r.team===club&&r.role==='club'&&r.to!==null),'job history closed');
 check(g.offers.filter(o=>o.role==='club').length>=2&&g.offers.every(o=>o.team!==club),'offers from other clubs wait');
 check(boardBarred(g,club),'dismissing club is barred');
 let threw=false;try{acceptJob(g,club,'club');}catch{threw=true;}check(threw,'cannot re-apply to the dismissing club');
 const log=g.boardTrust!.log.map(e=>e.type+(e.to?':'+e.to:''));
 const iu=log.indexOf('ultimatum-set'),idd=log.indexOf('dismissed');check(iu>=0&&idd>iu&&log.indexOf('ultimatum-failed')>iu,'ultimatum announced before dismissal: '+log.join(','));
 const u=g.boardTrust!.log.find(e=>e.type==='ultimatum-set')!;check(Number(u.data!.matches)>=20&&String(u.data!.deadline)>u.day,'ultimatum has matches and deadline');
 check(g.news.some(n=>n.text.includes('최후통첩을 보냈습니다')&&/\d+승 이상/.test(n.text)),'ultimatum news in wins');
 check(g.news.some(n=>n.text.includes('경질되었습니다')),'dismissal news');
 check(boardTrustView(g)?.stage==='dismissed','dismissed view is shown while unemployed');
 // New job: fresh board with appointment grace.
 const offer=g.offers.find(o=>o.role==='club')!;acceptJob(g,offer.team,'club');
 check(g.boardTrust!.stage==='stable'&&g.boardTrust!.club===offer.team&&g.boardTrust!.grace==='appointed'&&!!g.boardTrust!.barred,'new job starts a fresh board and keeps the bar');
 validateGame(JSON.parse(JSON.stringify(g)));}
// 3. Winning club never leaves stable; settle is idempotent.
{const g=make('manager');const stages=play(g,()=>.6);check(stages.join('>')==='stable','winning club stays stable: '+stages.join('>'));
 const before=JSON.stringify(g.boardTrust);settleBoard(g);settleBoard(g);check(before===JSON.stringify(g.boardTrust),'settle twice changes nothing');
 check(g.boardTrust!.seasonPlayed===g.fixtures.filter(f=>f.stage==='정규시즌'&&f.done&&[f.home,f.away].includes(g.career.clubJob!)).length,'every result counted once');}
// 4. Ultimatum met: back to observe with a reprieve.
{const g=make('manager');const stages=play(g,n=>g.boardTrust!.stage==='ultimatum'?.85:.2,x=>x.boardTrust!.log.some(e=>e.type==='ultimatum-met'));
 check(stages.join('>')==='stable>observe>vote>ultimatum>observe','ultimatum met returns to observe: '+stages.join('>'));check(g.career.clubJob!==null,'manager keeps the job');}
// 5. Difficulty off: number moves, stage never does. Lenient takes longer than strict.
{const g=make('manager');setBoardTrustDifficulty(g,'off');const stages=play(g,()=>.2);check(stages.join('>')==='stable'&&g.career.clubJob!==null,'off never escalates');check(g.boardTrust!.score<50,'off still scores');}
{const count=(d:'lenient'|'strict')=>{const g=make('manager');setBoardTrustDifficulty(g,d);play(g,()=>.2);return g.boardTrust!.stage==='dismissed'?g.boardTrust!.played:999;};
 const s=count('strict'),l=count('lenient');check(s<l,'strict dismisses earlier than lenient: '+s+' vs '+l);}
// 6. Owner: no dismissal, crisis stage with a sanction.
{const g=make('owner');const club=boardClub(g)!;const stages=play(g,()=>.2);
 check(stages.join('>')==='stable>observe>vote>ultimatum>crisis','owner ends in crisis: '+stages.join('>'));check(g.career.clubJob===club.id,'owner keeps the club');
 check(g.news.some(n=>n.text.includes('재정 위기 단계에 들어갔습니다')),'crisis news');}
// 7. Old save without the field: 90-day grace, announced.
{const g=make('manager',false);delete g.boardTrust;g.day='2026-06-01';settleBoard(g);const b=g.boardTrust!;
 check(b.grace==='legacy'&&b.graceUntil===boardAddDays('2026-06-01',90)&&b.stage==='stable','legacy save gets 90 days');
 check(g.news.some(n=>n.text.includes('제도가 적용되었습니다')),'legacy notice');
 const view=(()=>{const h=make('manager');delete h.boardTrust;return boardTrustView(h);})();check(!!view&&!view.stored,'legacy preview before the first step');}
// 8. Champion protection at the season close.
{const g=make('manager');play(g,()=>.45);const t=boardClub(g)!;g.playoffs=[{league:t.league as any,stage:9,seeds:[],series:[],champion:t.id}];g.day=g.year+'-11-10';closeBoardSeason(g);
 const b=g.boardTrust!;check(b.grace==='trophy'&&b.stage==='stable'&&b.graceUntil>g.day,'champion is protected: '+b.grace+' '+b.stage);}
console.log(fail?`FAILED ${fail}`:'board-trust adapter: ALL OK');process.exit(fail?1:0);
