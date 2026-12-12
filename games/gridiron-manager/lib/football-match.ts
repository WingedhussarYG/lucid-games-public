import {snapHealth,commitSnapHealth} from './football-health';
import {captainEffects,captainFor} from './manager-features';
import {footballTactics} from './coaching-profiles';
import {recordClubResult} from './football-management';
import type {Fixture,Game,Match,Play,PlayCall,Player,Stats} from './football-types';
import {blankStats,clamp,hash,lineup,autoDepth,rand,readiness,teamOf,available} from './football-common';
import {situationOf,planCall,offensePackage,defensePackage,setUnits,coverageFor,unitStrength,predictability,recordSnap,recordTendencies,tallyOf,coverageEffect,type Situation} from './football-plan';
const playerCache=new WeakMap<Match,Map<string,Player>>();
const captainCache=new WeakMap<Match,(Player|undefined)[]>();
const other=(i:0|1)=>(1-i) as 0|1;
const ids=(m:Match)=>[m.home,m.away];
function box(m:Match,id:string):Stats{return m.box[id]??(m.box[id]=blankStats());}
function score(m:Match,side:0|1,points:number){m.score[side]+=points;const q=Math.max(0,m.quarter-1);while(m.quarters[side].length<=q)m.quarters[side].push(0);m.quarters[side][q]+=points;}
function done(m:Match){m.finished=true;m.clock.running=false;m.down=clamp(m.down,1,4);m.yard=clamp(m.yard,0,100);m.toGo=clamp(m.toGo,0,100);}
function newSeries(m:Match,yard:number){m.yard=clamp(yard,1,99);m.down=1;m.toGo=Math.min(10,100-m.yard);m.clockStopped=true;}
function finishDrive(m:Match,nextYard=25){
 const old=m.possession; m.otPossessions[old]+=m.quarter>4?1:0;
 if(m.quarter>4&&m.league==='CFB'){
  m.otHalf++;
  if(m.otHalf===2){if(m.score[0]!==m.score[1]){done(m);return;}m.otHalf=0;m.otRound++;m.quarter=4+m.otRound;m.otFirst=other(m.otFirst);if(m.otRound<=3)m.timeouts=[1,1];}
  m.possession=m.otHalf===0?m.otFirst:other(m.otFirst);m.phase='scrimmage';newSeries(m,m.otRound>=3?97:75);return;
 }
 if(m.quarter>4){
  if(m.otPossessions[0]&&m.otPossessions[1]&&m.score[0]!==m.score[1]){done(m);return;}
  if(m.otPossessions[m.otFirst]>=1&&m.score[0]===m.score[1])m.otSudden=true;
 }
 m.possession=other(old);newSeries(m,nextYard);m.phase='scrimmage';
}
function touchdown(m:Match,side:0|1){score(m,side,6);m.toGo=0;m.yard=clamp(m.yard,0,100);if(m.quarter>4&&(m.otSudden||side!==m.possession||m.league==='AGL'&&m.otPossessions[other(side)]>0&&m.score[side]>m.score[other(side)])){done(m);return;}m.tryTeam=side;m.possession=side;m.tryTwo=m.league==='CFB'&&m.otRound>=2;m.phase='try';m.clockStopped=true;}
function finishPeriod(m:Match){
 if(m.finished||m.seconds>0||m.phase==='try')return;
 if(m.quarter<=4){
  if(m.quarter===4){if(m.preseason||m.score[0]!==m.score[1]){done(m);return;}m.quarter=5;m.otRound=1;m.otFirst=rand(m)<.5?0:1;m.possession=m.otFirst;m.otPossessions=[0,0];m.otHalf=0;m.otSudden=false;m.timeouts=m.league==='CFB'?[1,1]:m.postseason?[3,3]:[2,2];m.seconds=m.league==='AGL'?(m.postseason?900:600):0;m.phase=m.league==='CFB'?'scrimmage':'kickoff';newSeries(m,m.league==='CFB'?75:35);return;}
  m.quarter++;m.seconds=900;if(m.quarter===3){m.possession=other(m.firstReceive);m.phase='kickoff';m.timeouts=[3,3];newSeries(m,m.league==='AGL'?35:25);}return;
 }
 if(m.league==='AGL'){if(!m.postseason){done(m);return;}m.quarter++;m.seconds=900;if((m.quarter-5)%2===0)m.timeouts=[3,3];}
}
export function createMatch(g:Game,f:Fixture,now=Date.now()):Match{
 const teams=[teamOf(g,f.home),teamOf(g,f.away)];for(const t of teams)if(t.id!==g.career.job||g.career.mode==='owner'){
 const head=t.id===g.teamId?g.office?.staff.find(p=>p.role==='manager'):undefined;t.tactics={...t.tactics,...footballTactics(head?.name||t.manager,head?.style)};
 const healthy=g.players.filter(p=>p.team===t.id&&available(p,g.day,g));
 if(healthy.filter(p=>p.pos==='WR').length<3&&t.tactics.style==='air'){t.tactics.offense='Singleback';t.tactics.style='balanced';}
 if(healthy.filter(p=>p.pos==='CB'||p.pos==='S').length<5)t.tactics.defense='4-3';
 if(healthy.length&&healthy.reduce((n,p)=>n+p.fitness,0)/healthy.length<65)t.tactics.tempo='normal';
 autoDepth(g,t.id);
 }const special=teams.map(t=>{const pool=g.players.filter(p=>p.team===t.id&&available(p,g.day,g));const pick=(pos:string)=>pool.filter(p=>p.pos===pos).sort((a,b)=>readiness(b)-readiness(a))[0]?.id??pool[0]?.id;if(!pool.length)throw Error('출전 가능한 선수가 없습니다.');return {k:pick('K'),p:pick('P'),returner:pick('RB')};}) as Match['special'];
 const seed=(hash(f.id)+g.seed)>>>0;const initial:Play={seq:0,kind:'ready',offense:0,start:35,end:35,yards:0,actor:special[0].returner,target:'',defender:'',label:'킥오프 준비',call:'auto',formation:'Shotgun',complete:false,clock:900,quarter:1};
 const ts=()=>({yards:0,firstDowns:0,turnovers:0,possession:0,third:0,thirdAtt:0,penalty:0,penaltyYds:0});
 const m:Match={fixture:f.id,home:f.home,away:f.away,league:f.league,postseason:!['regular','preseason'].includes(f.stage),preseason:f.stage==='preseason',quarter:1,seconds:900,possession:0,yard:f.league==='AGL'?35:25,down:1,toGo:10,score:[0,0],quarters:[[0,0,0,0],[0,0,0,0]],timeouts:[3,3],firstReceive:0,phase:'kickoff',tryTeam:0,tryTwo:false,sequence:0,seed,initialSeed:seed,finished:false,log:[],play:initial,box:{},lineups:teams.map(t=>lineup(g,t)) as Match['lineups'],defenses:teams.map(t=>lineup(g,t,true)) as Match['defenses'],special,ratings:teams.map(t=>t.strength) as [number,number],teamStats:[ts(),ts()],clock:{running:false,speed:4,at:now,carry:0},instruction:'auto',defensiveCall:'auto',restart:0,otPossessions:[0,0],otFirst:0,otRound:0,otHalf:0,otSudden:false,clockStopped:true,twoMinute:[false,false],injuries:[]};
 m.possession=rand(m)<.5?0:1;m.firstReceive=m.possession;return m;
}
export function chooseCall(g:Game,m:Match):PlayCall{
 const t=teamOf(g,ids(m)[m.possession]),tactics=t.tactics,diff=m.score[m.possession]-m.score[other(m.possession)];
 if(m.down===4){if(m.yard>=58&&(m.toGo>2||tactics.fourth==='safe')&&!(m.quarter===4&&m.seconds<150&&diff<-3))return 'fieldgoal';if(m.yard<60&&!(tactics.fourth==='aggressive'&&m.toGo<=3)&&!(m.quarter===4&&m.seconds<180&&diff<0))return 'punt';}
 if(m.quarter===4&&m.seconds<100&&diff>0&&m.timeouts[other(m.possession)]===0)return 'kneel';
 if((m.quarter===2||m.quarter===4)&&m.seconds<12&&m.yard>57)return 'fieldgoal';
 const passChance=tactics.style==='air'?.78:tactics.style==='ground'?.36:.58;
 const free=():PlayCall=>{if(rand(m)<passChance+(m.toGo>8&&m.down>=3?.2:0))return m.toGo>13?'deep':rand(m)<.2?'screen':rand(m)<.25?'deep':'short';return rand(m)<.65?'inside':'outside';};
 // AF-01: the situation plan (stored, or the coach's default for computer teams) decides most snaps
 return planCall(t,m,situationOf(m,m.possession),free);
}
export function stepPlay(g:Game,m:Match){
 if(m.finished)return;finishPeriod(m);if(m.finished)return;
 const initialPhase=m.phase;const offense=m.possession,defense=other(offense),tid=ids(m),team=teamOf(g,tid[offense]),defTeam=teamOf(g,tid[defense]);
 let map=playerCache.get(m);if(!map){map=new Map(g.players.filter(p=>p.team===m.home||p.team===m.away).map(p=>[p.id,p]));playerCache.set(m,map);}
 const commanded=tid[offense]===g.career.job&&g.career.mode==='manager';
 // AF-01/02: situation → call → personnel packages → the eleven on each side for this snap
 let situation:Situation|undefined,pkg:string|undefined,preCall:PlayCall|undefined;
 if(m.phase==='scrimmage'&&!(m.league==='CFB'&&m.otRound>=3)){situation=situationOf(m,offense);preCall=commanded&&m.instruction!=='auto'?m.instruction:chooseCall(g,m);if(!['punt','fieldgoal','kneel','spike'].includes(preCall)){const opk=offensePackage(team,situation,preCall),dpk=defensePackage(defTeam,situation,opk);setUnits(g,m,offense,opk,dpk);pkg=opk+'/'+dpk;}}
 const at=(id:string)=>map.get(id)!;const o=m.lineups[offense],d=m.defenses[defense],qb=at(o[5]),rb=at(o[6]),receivers=o.slice(7).map(at);const defender=at(d[Math.floor(rand(m)*d.length)]);
 const onside=m.phase==='kickoff'&&tid[defense]===g.career.job&&g.career.mode==='manager'&&m.instruction==='onside';
 let call=preCall??(commanded&&m.instruction!=='auto'?m.instruction:chooseCall(g,m));m.instruction='auto';
 const defenseCall=situation?coverageFor(g,m,defTeam,team,situation,tid[defense]===g.career.job&&g.career.mode==='manager'?m.defensiveCall:'auto'):tid[defense]===g.career.job&&m.defensiveCall!=='auto'?m.defensiveCall:defTeam.tactics.coverage;
 if(situation)recordSnap(m,offense,situation,call,defenseCall);
 const start=m.yard,down=m.down,oldSeconds=m.seconds,oldQuarter=m.quarter;let kind:Play['kind']='run',label='',gain=0,actor=rb.id,target='',complete=true,duration=6,stopped=false,intercepted=false;
 const average=(arr:string[])=>arr.reduce((s,id)=>s+(at(id)?.rating??60)*(.55+(at(id)?.fitness??90)/280+(at(id)?.sharpness??80)/900),0)/arr.length;
 const blocks=o.filter(id=>team.tactics.assignments?.[id]?.role==='block').length,pressure=d.filter(id=>defTeam.tactics.assignments?.[id]?.role==='rush').length,contain=d.filter(id=>defTeam.tactics.assignments?.[id]?.role==='contain').length;let captains=captainCache.get(m);if(!captains){const pool=[...map.values()];captains=tid.map(team=>captainFor(g,team,pool.filter(p=>p.team===team)));captainCache.set(m,captains);}const captainBoost=(side:number)=>captainEffects(g,tid[side],captains![side]?[captains![side]!]:[],[...m.lineups[side],...m.defenses[side],...Object.values(m.special[side])]).multiplier;const advantage=(average(o)*captainBoost(offense)-average(d)*captainBoost(defense))/100+(team.staff.manager-defTeam.staff.manager)/600+blocks*.008-pressure*.006;
 // AF-03: unit match-ups for this snap, and the edge a side earns by reading the other side's repetition
 const u=unitStrength(at,o,d),tl=tallyOf(m),read=predictability(tl[defense],false)*.35-predictability(tl[offense],true)*.35;
 const emit=(side=offense)=>{m.sequence++;const p:Play={seq:m.sequence,kind,offense:side,start,end:clamp(start+gain,0,100),yards:gain,actor,target,defender:defender.id,label,call,formation:team.tactics.offense,complete,clock:oldSeconds,quarter:oldQuarter,...(situation?{situation,cover:defenseCall}:{}),...(pkg?{pkg}:{})};m.play=p;m.log.push(p);if(m.log.length>300)m.log.shift();snapHealth(g,m,kind,side,initialPhase);};
 if(m.phase==='kickoff'){
  kind='kickoff';actor=m.special[offense].returner;call=onside?'onside':'auto';
  // A declared onside kick is available to the kicking team at any score in 2026.
  if(call==='onside'){if(rand(m)<.12){m.possession=defense;newSeries(m,45);label='온사이드 킥 회수 성공';}else{newSeries(m,55);label='온사이드 킥 회수 실패';}gain=m.yard-start;}
  else if(rand(m)<(m.league==='AGL'?.3:.58)){newSeries(m,m.league==='AGL'?35:25);label=`킥오프 터치백 · ${m.yard}야드에서 공격`;gain=m.yard-start;duration=0;}
  else{const returnYds=rand(m)<.012?100:clamp(Math.floor(18+rand(m)*24+advantage*12),5,99);newSeries(m,returnYds);gain=m.yard-start;box(m,actor).returnYds+=returnYds;label=`킥 리턴 · 자기 진영 ${returnYds}야드`;duration=7;if(returnYds===100){box(m,actor).returnTD++;touchdown(m,offense);kind='touchdown';label='킥 리턴 터치다운!';}}
  if(kind!=='touchdown')m.phase='scrimmage';m.clockStopped=true;if(!(m.league==='CFB'&&m.quarter>4))m.seconds=Math.max(0,m.seconds-duration);emit();finishPeriod(m);return;
 }
 if(m.phase==='try'){
  const side=m.tryTeam,k=at(m.special[side].k),two=m.tryTwo||call==='two'||(m.quarter>=4&&[2,5,8].includes(m.score[other(side)]-m.score[side]));
  actor=two?m.lineups[side][5]:k.id;kind=two?'two':'pat';const success=rand(m)<(two?.47+advantage*.2:.87+k.skill/1000);if(success)score(m,side,two?2:1);if(!two){box(m,actor).xpAtt++;if(success)box(m,actor).xp++;}label=`${two?'2점 컨버전':'추가점 킥'} ${success?'성공':'실패'}`;complete=success;
  emit(side);m.possession=side;if(m.league==='CFB'&&m.quarter>4){finishDrive(m);return;}finishDrive(m,m.league==='AGL'?35:25);if(!m.finished)m.phase='kickoff';finishPeriod(m);return;
 }
 if(m.league==='CFB'&&m.otRound>=3){kind='two';call=rand(m)<.55?'short':'inside';actor=qb.id;const success=rand(m)<.47+advantage*.2;if(success)score(m,offense,2);label=`${m.otRound}차 연장 2점 시도 ${success?'성공':'실패'}`;complete=success;gain=success?3:0;emit();finishDrive(m);return;}
 // Huddle time is charged only while the game clock is running.
 let runoff=m.clockStopped?0:team.tactics.tempo==='hurry'?9:team.tactics.tempo==='chew'?39:26+Math.floor(rand(m)*9);
 if(m.quarter===4&&m.seconds<120&&m.score[defense]<m.score[offense]&&m.timeouts[defense]>0&&!m.clockStopped){m.timeouts[defense]--;runoff=0;}
 if(m.league==='CFB'&&m.quarter>4)runoff=0;
 if(runoff>=m.seconds&&!(m.league==='CFB'&&m.quarter>4)){m.seconds=0;finishPeriod(m);return;}
 if((m.quarter===2||m.quarter===4)&&!m.twoMinute[m.quarter===2?0:1]&&m.seconds>120&&m.seconds-runoff<=120){m.twoMinute[m.quarter===2?0:1]=true;m.seconds=120;m.clockStopped=true;return;}
 if(down===3)m.teamStats[offense].thirdAtt++;

 const foul=rand(m);
 if(foul<.065){kind='penalty';const defensive=foul>.037;const dpi=defensive&&rand(m)<.32;const yards=defensive?(dpi?(m.league==='CFB'?15:Math.floor(8+rand(m)*25)):5):(rand(m)<.6?10:5);const penalty=Math.min(yards,(defensive?100-m.yard:m.yard)/2);gain=defensive?penalty:-penalty;m.yard+=gain;m.toGo-=gain;const penalized=defensive?defense:offense;m.teamStats[penalized].penalty++;m.teamStats[penalized].penaltyYds+=Math.round(penalty);label=defensive?(dpi?'수비 패스 인터피어런스':'오프사이드'):(yards===10?'공격 홀딩 / 패스 인터피어런스':'폴스 스타트');label+=` · ${penalty}야드`;if(dpi||m.toGo<=0){m.down=1;m.toGo=Math.min(10,100-m.yard);}duration=0;stopped=true;if(down===3)m.teamStats[offense].thirdAtt--;}
 else if(call==='punt'){
  kind='punt';actor=m.special[offense].p;const distance=Math.floor(34+at(actor).skill*.12+rand(m)*15);gain=distance;box(m,actor).punts++;box(m,actor).puntYds+=distance;const spot=start+distance;const returnYds=spot<100?Math.floor(rand(m)*12):0;box(m,m.special[defense].returner).returnYds+=returnYds;label=`${distance}야드 펀트${spot>=100?' · 터치백':` · 리턴 ${returnYds}야드`}`;finishDrive(m,spot>=100?20:100-spot+returnYds);stopped=true;duration=9;
 }else if(call==='fieldgoal'){
  kind='fieldgoal';actor=m.special[offense].k;const distance=117-start,skill=at(actor).skill;box(m,actor).fgAtt++;complete=rand(m)<clamp(.98-(distance-25)*.012+(skill-75)*.004,.025,.99);if(complete){score(m,offense,3);box(m,actor).fg++;}label=`${distance}야드 필드골 ${complete?'성공':'실패'}`;if(m.quarter>4&&m.otSudden&&complete)done(m);else{finishDrive(m,complete?(m.league==='AGL'?35:25):Math.max(20,100-start+(m.league==='AGL'?7:0)));if(complete&&!m.finished&&!(m.league==='CFB'&&m.quarter>4))m.phase='kickoff';}stopped=true;duration=5;
 }else if(call==='spike'){kind='spike';actor=qb.id;box(m,actor).passAtt++;m.down++;complete=false;label='스파이크 · 시계 정지';duration=2;stopped=true;if(m.down>4)finishDrive(m,100-m.yard);}
 else{
  const passing=['short','deep','screen'].includes(call);const weights=receivers.map(p=>{const a=team.tactics.assignments?.[p.id];return (a?.usage??2)*(a?.role==='block'?.25:a?.role===call?1.7:1);});let ticket=rand(m)*weights.reduce((a,b)=>a+b,0),receiver=receivers[receivers.length-1];for(let i=0;i<receivers.length;i++){ticket-=weights[i];if(ticket<=0){receiver=receivers[i];break;}}
  if(call==='kneel'){kind='kneel';actor=qb.id;gain=-1;box(m,actor).rushAtt++;box(m,actor).rushYds-- ;label='니 다운';}
  else if(passing){actor=qb.id;target=receiver.id;duration=call==='deep'?8:6;
   if(rand(m)<clamp(.062+coverageEffect(defenseCall,call,u).sack+(u.rush-u.prot)*.0045+pressure*.005-blocks*.005-advantage*.05-read*.1-(call==='screen'?.03:0),.012,.22)){kind='sack';gain=-Math.floor(3+rand(m)*7);box(m,defender.id).sacks++;if(m.league==='CFB'){box(m,qb.id).rushAtt++;box(m,qb.id).rushYds+=gain;}label=`${defender.name} 색 · ${gain}야드`;}
   else{box(m,qb.id).passAtt++;box(m,receiver.id).targets++;const risk=team.tactics.assignments?.[qb.id]?.aggression==='safe'?.75:team.tactics.assignments?.[qb.id]?.aggression==='aggressive'?1.25:1;const pickChance=.022*risk+(call==='deep'?.025:0)-advantage*.035+(defenseCall==='zone'?.008:0)+(u.cover-u.recv)*.0006+(defenseCall==='man'&&call==='deep'?-u.speedGap*.0008:0)-read*.03;
    const fx=coverageEffect(defenseCall,call,u),cov=fx.cmp;const matchup=(u.recv-u.cover)*.006+cov-(u.dbs-5)*.025+read*.4;
    if(rand(m)<pickChance){intercepted=true;kind='interception';box(m,qb.id).interceptions++;box(m,defender.id).defInt++;m.teamStats[offense].turnovers++;gain=Math.min(100-start,Math.floor(5+rand(m)*25));label=`${defender.name} 인터셉트`;const returned=rand(m)<.055?start+gain:Math.floor(rand(m)*15);box(m,defender.id).returnYds+=returned;if(returned>=start+gain){box(m,defender.id).returnTD++;actor=defender.id;kind='touchdown';label+=' · 수비 터치다운!';touchdown(m,defense);}else finishDrive(m,start+gain>=100&&returned===0?20:Math.max(1,100-start-gain+returned));stopped=true;}
    else if(rand(m)>(call==='deep'?.42:call==='screen'?.82:.66)+advantage*.55+(qb.skill-75)/250+matchup){kind='incomplete';complete=false;gain=0;label=`${qb.name} → ${receiver.name} 패스 실패`;stopped=true;}
    else{kind='pass';gain=Math.floor((call==='deep'?15+rand(m)*25:call==='screen'?-2+rand(m)*13:3+rand(m)*14)+advantage*15+fx.gain+(u.recv-u.cover)*.08);if(rand(m)<(team.tactics.assignments?.[receiver.id]?.aggression==='safe'?.02:team.tactics.assignments?.[receiver.id]?.aggression==='aggressive'?.08:.05))gain+=Math.floor(rand(m)*35);gain=Math.min(gain,100-start);box(m,qb.id).passCmp++;box(m,qb.id).passYds+=gain;box(m,receiver.id).receptions++;box(m,receiver.id).recYds+=gain;label=`${qb.name} → ${receiver.name} · ${gain}야드`;if(rand(m)<.17)stopped=true;}
   }
  }else{kind='run';actor=rb.id;gain=Math.floor(-3+rand(m)*12+advantage*15+(call==='outside'?(rb.speed-75)/14-contain*.25:0)+(u.runBlock-u.runDef)*.14+(6-u.box)*1.1+(defenseCall==='blitz'?(rand(m)<.45?-4:1.5):defenseCall==='zone'?.7:0)+read*6);if(rand(m)<.065)gain+=Math.floor(8+rand(m)*32);gain=Math.min(gain,100-start);box(m,rb.id).rushAtt++;box(m,rb.id).rushYds+=gain;label=`${rb.name} ${call==='outside'?'바깥쪽':'중앙'} 러시 · ${gain}야드`;duration=5+Math.floor(rand(m)*5);if(rand(m)<.08)stopped=true;}
  if(!intercepted){
   const gained=kind==='incomplete'?0:gain;m.yard+=gained;m.toGo-=gained;m.teamStats[offense].yards+=gained;box(m,defender.id).tackles+=kind==='incomplete'?0:1;
   if(m.yard>=100){m.teamStats[offense].firstDowns++;if(down===3)m.teamStats[offense].third++;kind='touchdown';label+=' · 터치다운!';if(passing){box(m,qb.id).passTD++;box(m,receiver.id).recTD++;}else box(m,actor).rushTD++;touchdown(m,offense);}
   else if(m.yard<=0){kind='safety';label='세이프티 · 수비팀 2점';score(m,defense,2);if(m.quarter>4)done(m);else{finishDrive(m,m.league==='AGL'?35:25);m.phase='kickoff';}stopped=true;}
   else if(kind!=='incomplete'&&kind!=='kneel'&&rand(m)<.012*(team.tactics.assignments?.[passing?receiver.id:actor]?.aggression==='safe'?.6:team.tactics.assignments?.[passing?receiver.id:actor]?.aggression==='aggressive'?1.5:1)){kind='fumble';box(m,passing?receiver.id:actor).fumbles++;m.teamStats[offense].turnovers++;label+=' · 펌블, 수비 회수';finishDrive(m,100-m.yard);stopped=true;}
   else if(m.toGo<=0){m.teamStats[offense].firstDowns++;if(down===3)m.teamStats[offense].third++;m.down=1;m.toGo=Math.min(10,100-m.yard);if(m.league==='CFB'&&(m.quarter===2||m.quarter===4)&&m.seconds<=120)stopped=true;label+=' · 퍼스트 다운';}
   else{m.down++;if(m.down>4){label+=' · 다운 소진, 공격권 전환';finishDrive(m,100-m.yard);stopped=true;}}
  }
 }
 if(!(m.league==='CFB'&&oldQuarter>4)){const cost=runoff+duration;m.seconds=Math.max(0,m.seconds-cost);m.teamStats[offense].possession+=Math.min(oldSeconds,cost);}
 if((oldQuarter===2||oldQuarter===4)&&oldSeconds>120&&m.seconds<=120){m.twoMinute[oldQuarter===2?0:1]=true;stopped=true;}
 m.clockStopped=stopped||m.possession!==offense||m.phase!=='scrimmage';

 emit();finishPeriod(m);
}
export function finishMatch(g:Game,m:Match){let steps=0;while(!m.finished&&steps++<5000)stepPlay(g,m);if(!m.finished)throw Error('경기를 완료하지 못했습니다. 저장을 다시 불러오세요.');}
import {reviewMatch} from './combine';
export function commitResult(g:Game,m:Match){
 const f=g.fixtures.find(f=>f.id===m.fixture);
 // Idempotent: a repeated confirm (double click, replay after a crash) must not apply stats, health or the record twice.
 if(!f||f.done){if(g.match?.fixture===m.fixture){g.match=null;g.checkpoint=null;}return;}
 if(!m.finished)throw Error('경기가 종료되지 않았습니다.');f.done=true;f.score=[...m.score];f.winner=m.score[0]===m.score[1]?'':m.score[0]>m.score[1]?m.home:m.away;f.quarters=structuredClone(m.quarters);
 // Only the managed match retains a full box score; season stats are retained for everyone.
 if(g.career.job===m.home||g.career.job===m.away)f.box=structuredClone(m.box);
 reviewMatch(g,m);
 for(const p of g.players){const s=m.box[p.id];if(!s)continue;s.games=1;if(!m.preseason)for(const k of Object.keys(s) as (keyof Stats)[]){p.stats[k]+=s[k];p.careerStats[k]+=s[k];}p.fitness=clamp(p.fitness-Math.min(30,s.snaps*.27));p.sharpness=clamp(p.sharpness+Math.min(16,s.snaps*.25));p.conditionDay=g.day;}
 commitSnapHealth(g,m);
 const job=g.career.job;if(job&&(f.home===job||f.away===job)){const current=g.career.history.findLast(h=>h.team===job&&!h.to);if(current&&!m.preseason){if(!f.winner)current.t++;else if(f.winner===job)current.w++;else current.l++;}g.career.reputation=clamp(g.career.reputation+(f.winner===job?1:-.4));}
 recordTendencies(g,m);recordClubResult(g,f);g.match=null;g.checkpoint=null;g.round++;
}
