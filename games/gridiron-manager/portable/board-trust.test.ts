// Board confidence adapter (American football): review calendar, Black Monday dismissal, unemployed flow, owner crisis,
// legacy saves, save round-trip. Results are written straight into the schedule (no match engine).
// Run: esbuild portable/board-trust.test.ts --bundle --platform=node --format=esm --alias:@=. | node --input-type=module
import fs from 'node:fs';
import path from 'node:path';
import {createGame,newSeason} from '../lib/game';
import {settleBoard,closeBoardSeason,boardTrustView,setBoardTrustDifficulty,boardBarred,boardClub,boardReviewDays,appointBoard} from '../lib/board-trust';
import {acceptJob,generateOffers} from '../lib/football-career';
import {futureAGL,futureCollege} from '../lib/football-season';
import {validateGame} from '../lib/saves';
import {boardAddDays} from '../lib/board-confidence';
import type {Game} from '../lib/football-types';
const root=process.env.GAME_ROOT||path.resolve(process.cwd());
const db=JSON.parse(fs.readFileSync(root+'/public/data/football.json','utf8'));
let fail=0;const check=(ok:boolean,msg:string)=>{if(!ok){fail++;console.log('FAIL',msg);}};
const canon=(x:unknown):string=>JSON.stringify(x,(_,v)=>v&&typeof v==='object'&&!Array.isArray(v)?Object.fromEntries(Object.entries(v).sort(([a],[b])=>a.localeCompare(b))):v);
// The strongest club of the league: the board expects a top finish, so a losing record is clearly below expectation.
const pick=(league:string)=>[...db.teams].filter((t:any)=>t.league===league&&t.playable).sort((a:any,b:any)=>b.strength-a.strength||a.id.localeCompare(b.id))[0].id;
const raw=(mode:'manager'|'owner',league='AGL')=>createGame(db,{manager:'테스트',team:pick(league),mode,title:'t'});
/** `settled`: a coach long past the appointment grace (the grace itself is checked in case 1). */
const make=(mode:'manager'|'owner',league='AGL',settled=true)=>{const g=raw(mode,league);if(settled)g.boardTrust!.graceUntil=g.day;return g;};
const regular=(g:Game,id:string)=>g.fixtures.filter(f=>f.stage==='regular'&&(f.home===id||f.away===id)).sort((a,b)=>a.date.localeCompare(b.date));
/** Next season's schedule without the engine-heavy rollover: same clubs, new dates. */
function rollover(g:Game){closeBoardSeason(g);g.history.push(...g.teams.filter(t=>t.playable).map(t=>({year:g.year,team:t.id,w:8,l:9,t:0,pf:0,pa:0})));g.year++;g.fixtures=[...futureAGL(g),...futureCollege(g)].sort((a,b)=>a.date.localeCompare(b.date));g.playoffs=[];g.day=`${g.year}-08-01`;settleBoard(g);}
/** Play one regular season day by day with a fixed winning rate; returns the stage after every review day. */
function play(g:Game,rate:number,trace:string[]){
 const id=g.career.job!,league=boardClub(g)!.league,own=regular(g,id).filter(f=>!f.done),rest=g.fixtures.filter(f=>f.stage==='regular'&&f.league===league&&f.home!==id&&f.away!==id&&!f.done).sort((a,b)=>a.date.localeCompare(b.date));
 let credit=0,at=0;const last=own.length?boardAddDays(own[own.length-1].date,1):g.day;
 const mark=()=>{const s=g.boardTrust!.stage;if(trace[trace.length-1]!==s)trace.push(s);};
 for(const f of own){
  if(g.career.job!==id)return;
  // Quiet days up to the game (review days fall between games).
  for(let d=g.day;d<f.date;d=boardAddDays(d,1)){g.day=d;settleBoard(g);mark();if(g.career.job!==id)return;}
  for(;at<rest.length&&rest[at].date<=f.date;at++){const o=rest[at],home=at%2===0;o.done=true;o.score=home?[24,17]:[17,24];o.winner=home?o.home:o.away;}
  g.day=f.date;credit+=rate;const win=credit>=1;if(win)credit-=1;
  f.done=true;f.score=(f.home===id)===win?[27,10]:[10,27];f.winner=win?id:f.home===id?f.away:f.home;
  settleBoard(g);mark();
 }
 if(g.career.job===id){g.day=last;settleBoard(g);mark();}
}
// 1. New career: standard difficulty, appointment grace, expectation, review calendar, save round-trip.
{const g=make('manager','AGL',false),b=g.boardTrust!,own=regular(g,g.career.job!),days=boardReviewDays(own);
 check(b.difficulty==='standard'&&b.stage==='stable'&&b.grace==='appointed'&&!!b.expectation,'new career starts stable with appointment grace');
 check(days.length===3&&days[0]===boardAddDays(own[5].date,1)&&days[1]===boardAddDays(own[11].date,1)&&days[2]===boardAddDays(own[own.length-1].date,1),'AGL reviews after games 6, 12 and on Black Monday: '+days.join(','));
 check(b.nextReview===days[0],'first review is planned after game 6');
 const back=validateGame(JSON.parse(JSON.stringify(g)));check(canon(back.boardTrust)===canon(g.boardTrust),'board state survives validateGame');
 const c=make('manager','CFB',false),cd=boardReviewDays(regular(c,c.career.job!));check(cd.length===2,'college reviews after game 6 and at the end: '+cd.join(','));}
// 2. Losing club: observe → vote → ultimatum → dismissed; in-season ultimatum is judged at the end of the regular season.
{const g=make('manager');const club=g.career.job!,trace=[g.boardTrust!.stage];
 play(g,.2,trace);const first=trace.join('>');
 check(g.career.job===club,'no dismissal in the first losing season: '+first);
 if(g.career.job){rollover(g);play(g,.2,trace);}
 check(trace.join('>')==='stable>observe>vote>ultimatum>dismissed','stage order '+trace.join('>'));
 check(g.career.job===null,'dismissed coach has no job');
 const log=g.boardTrust!.log,set=log.find(e=>e.type==='ultimatum-set'),out=log.find(e=>e.type==='dismissed');
 check(!!set&&!!out&&set.day<out.day,'ultimatum announced before dismissal');
 if(set&&out){const own=regular(g,club),end=own[own.length-1].date;
  check(String(set.data!.deadline)===boardAddDays(end,1),'ultimatum deadline is Black Monday: '+set.data!.deadline);
  check(Number(set.data!.matches)===own.filter(f=>f.date>set.day).length,'ultimatum covers the rest of the regular season: '+set.data!.matches);
  check(out.day>=end&&out.day<=boardAddDays(end,1),'dismissal falls at the end of the regular season: '+out.day+' / last game '+end);}
 check(g.career.history.every(h=>h.to!==null),'job history closed');
 check(g.offers.length>=2&&g.offers.every(o=>o.team!==club),'offers from other clubs wait: '+g.offers.length);
 check(boardBarred(g,club),'dismissing club is barred');generateOffers(g);check(g.offers.every(o=>o.team!==club),'offer refresh skips the barred club');
 check(g.news.some(n=>n.text.includes('최후통첩을 보냈습니다')&&/\d+승 이상/.test(n.text)),'ultimatum news in wins');
 check(g.news.some(n=>n.text.includes('경질되었습니다')),'dismissal news');
 check(boardTrustView(g)?.stage==='dismissed','dismissed view is shown while unemployed');
 const offer=g.offers[0];acceptJob(g,offer.team);
 check(g.boardTrust!.stage==='stable'&&g.boardTrust!.club===offer.team&&g.boardTrust!.grace==='appointed'&&!!g.boardTrust!.barred,'new job starts a fresh board and keeps the bar');
 validateGame(JSON.parse(JSON.stringify(g)));}
// 3. Winning club stays stable; settle is idempotent; every result counted once.
{const g=make('manager'),trace=[g.boardTrust!.stage];play(g,.7,trace);check(trace.join('>')==='stable','winning club stays stable: '+trace.join('>'));
 const before=JSON.stringify(g.boardTrust);settleBoard(g);settleBoard(g);check(before===JSON.stringify(g.boardTrust),'settle twice changes nothing');
 check(g.boardTrust!.seasonPlayed===regular(g,g.career.job!).length,'every result counted once');
 check(g.boardTrust!.nextReview==='9999-12-31'&&boardTrustView(g)!.nextReview==='','no review is planned in the off-season');}
// 4. Difficulty off never escalates.
{const g=make('manager');setBoardTrustDifficulty(g,'off');const trace=[g.boardTrust!.stage];play(g,.1,trace);rollover(g);play(g,.1,trace);check(trace.join('>')==='stable'&&g.career.job!==null,'off never escalates');}
// 5. Owner: no dismissal, crisis stage.
{const g=make('owner'),club=g.career.job!,trace=[g.boardTrust!.stage];play(g,.2,trace);rollover(g);play(g,.2,trace);
 check(trace.join('>')==='stable>observe>vote>ultimatum>crisis','owner ends in crisis: '+trace.join('>'));check(g.career.job===club,'owner keeps the club');}
// 6. Old save without the field: 90-day grace, announced.
{const g=make('manager','AGL',false);delete g.boardTrust;g.day='2026-10-01';settleBoard(g);const b=g.boardTrust!;
 check(b.grace==='legacy'&&b.graceUntil===boardAddDays('2026-10-01',90)&&b.stage==='stable','legacy save gets 90 days');
 check(g.news.some(n=>n.text.includes('제도가 적용되었습니다')),'legacy notice');}
// 7. Champion protection at the season close.
{const g=make('manager'),trace=[g.boardTrust!.stage];play(g,.45,trace);const t=boardClub(g)!;g.playoffs=[{league:t.league,stage:9,seeds:[],champion:t.id} as any];g.day=`${g.year+1}-07-31`;closeBoardSeason(g);
 const b=g.boardTrust!;check(b.grace==='trophy'&&b.stage==='stable'&&b.graceUntil>g.day,'champion is protected: '+b.grace+' '+b.stage);}
console.log(fail?`FAILED ${fail}`:'board-trust adapter: ALL OK');process.exit(fail?1:0);
