import {recordCash} from './accounting';
import {youthPitchAllowance,YOUTH_PITCH_LIMITS,type YouthPitchRule} from './youth-pitching';
import {captainEffects,captainFor} from './manager-features';
import {recordFixture} from './world';
import type {Game,Match,Fixture,Player,Runner,Animation,Stats,Position} from './baseball-types';
import {ZERO,random,clamp,rule,isPitcher,overall,daysBetween} from './rules';
import {roster,readyStarter,repairLineup,canPitch,registrationIssues,maintainAIRoster,emergencyLineup,userManaged} from './roster';

import {performance,recordAppearance} from './training';
import {ensureNationalRoster} from './national';
import {matchAudit} from './box-audit';
import {chooseReliever,bullpenPlan,relieverBlock,reliefSituation,ROLE_LABEL} from './bullpen';
import {gameDayLineup,facingHand,pinchHitter,defensiveMoves} from './lineup-plan';
import {notePlateAppearance,commitSplits,snap} from './split-records';

export const offense=(m:Match)=>m.bottom?0:1;
export const defense=(m:Match)=>m.bottom?1:0;
const stat=(m:Match,id:string)=>m.box[id]||(m.box[id]=ZERO());
const inningKey=(m:Match)=>m.inning*2+(m.bottom?1:0);
export function createMatch(g:Game,f:Fixture,now=Date.now(),delegate=false):Match{
 const h=g.teams.find(t=>t.id===f.home)!,a=g.teams.find(t=>t.id===f.away)!;const tour=g.tournaments.find(t=>t.id===f.tournament);const wdc=tour?.kind==='WDC';const postseason=f.stage!=='정규시즌';
 if(tour)for(const t of [h,a])ensureNationalRoster(g,tour,t.id);
 for(const t of [h,a]){const kept=userManaged(g,t.id)?structuredClone(t.lineup):null;maintainAIRoster(g,t.id,delegate);repairLineup(g,t.id);if(kept&&t.league!=='NAT'&&kept.positions.length===9&&new Set(kept.order).size===9&&kept.order.every(id=>g.players.some(p=>p.id===id&&p.team===t.id))){t.lineup.order=kept.order.slice();t.lineup.positions=kept.positions.slice();}if(t.id!==g.career.clubJob&&t.id!==g.career.nationalJob)emergencyLineup(g,t.id);if(new Set(t.lineup.order).size!==9||t.lineup.order.some(id=>!id))throw Error(`${t.name}의 타자 9명을 확보하세요.`);const problems=registrationIssues(g,t.id);if(problems.length&&[g.career.clubJob,g.career.nationalJob].includes(t.id))throw Error(problems[0]);}
 const pitchRule=tour&&['U12','U15','U18'].includes(tour.kind)?tour.kind as YouthPitchRule:undefined;const limit=pitchRule?YOUTH_PITCH_LIMITS[pitchRule][4]:wdc?(f.stage==='조별리그'?65:f.stage==='8강'?80:95):0;const hp=readyStarter(g,h.id,limit,pitchRule),ap=readyStarter(g,a.id,limit,pitchRule);
 const dh=tour?.kind==='U12'?false:f.league!=='JDL'||h.division==='PL'||g.year>=2027;const day=[gameDayLineup(g,h,roster(g,h.id),facingHand(ap,ap)),gameDayLineup(g,a,roster(g,a.id),facingHand(hp,hp))];
 for(const [i,t] of [[0,h],[1,a]] as [number,typeof h][]){const d=day[i];if(d&&userManaged(g,t.id))t.lineup.dayNote={date:g.day,fixture:f.id,plan:d.plan,changes:d.changes};}
 const positions:[Position[],Position[]]=[day[0]?.positions.slice()||h.lineup.positions.slice(),day[1]?.positions.slice()||a.lineup.positions.slice()];const orders:[string[],string[]]=[day[0]?.order.slice()||h.lineup.order.slice(),day[1]?.order.slice()||a.lineup.order.slice()];
 if(!dh){for(const [i,p]of [[0,hp],[1,ap]] as [number,Player][]){const idx=positions[i].indexOf('DH');orders[i][idx<0?8:idx]=p.id;positions[i][idx<0?8:idx]='SP';}}
 const seed=(g.seed+g.fixtures.indexOf(f)*7919)>>>0;
 return {...(pitchRule?{pitchRule}:{}),regulationInnings:tour?.regulationInnings??9,fixture:f.id,home:h.id,away:a.id,scope:f.league==='NAT'?'national':'club',inning:1,bottom:false,outs:0,balls:0,strikes:0,bases:[null,null,null],score:[0,0],hits:[0,0],errors:[0,0],innings:[[],[0]],orders,positions,next:[0,0],pitchers:[hp.id,ap.id],used:[[...orders[0],hp.id],[...orders[1],ap.id]],pitchCounts:{[hp.id]:0,[ap.id]:0},faced:{[hp.id]:0,[ap.id]:0},entered:{[hp.id]:2,[ap.id]:3},box:{},seed,initialSeed:seed,sequence:0,finished:false,log:['플레이볼!',...[h,a].filter(t=>userManaged(g,t.id)&&t.lineup.starterNote?.date===g.day&&t.lineup.starterNote.reason).map(t=>`선발 변경 · ${t.lineup.starterNote!.reason}`),...[h,a].flatMap((t,i)=>userManaged(g,t.id)?(day[i]?.changes||[]).map(c=>`라인업 예외 · ${g.players.find(p=>p.id===c.planned)?.name||c.planned} → ${g.players.find(p=>p.id===c.used)?.name||c.used} · ${c.reason}`):[])],animation:{kind:'ready',batter:orders[1][0],field:1,startBases:[null,null,null],paths:[],stamp:0,label:'플레이볼'},dh,extraLimit:f.league==='NAT'?0:f.league==='KDL'&&postseason?15:rule(f.league).extra,ghost:f.league==='GLB'&&!postseason?1:f.league==='NAT'?(wdc?1:2):0,threeBatters:f.league==='GLB'||wdc,pitchLimit:limit,mercyFrom:tour?.kind==='U12'?4:tour?.kind==='APDC'?7:5,mercy:!!tour&&(wdc?f.stage==='조별리그':f.stage!=='결승'&&f.stage!=='4강'),decision:{winner:'',loser:''},leadPitcher:'',clock:{running:false,speed:4,at:now,carry:0},instruction:'normal',restart:0};
}
type MatchContext={source:Player[];day:string;players:Map<string,Player>;rosters:Map<string,Player[]>;captains:Map<string,Player|undefined>};
const contexts=new WeakMap<Match,MatchContext>();
function matchContext(g:Game,m:Match):MatchContext{
 let c=contexts.get(m);
 if(!c||c.source!==g.players||c.players.size!==g.players.length||c.day!==g.day){c={source:g.players,day:g.day,players:new Map(g.players.map(p=>[p.id,p])),rosters:new Map(),captains:new Map()};contexts.set(m,c);}
 return c;
}
function matchRoster(g:Game,m:Match,team:string){const c=matchContext(g,m);let ps=c.rosters.get(team);if(!ps){ps=roster(g,team);c.rosters.set(team,ps);}return ps;}
function end(m:Match){m.finished=true;m.clock.running=false;m.log.push(m.score[0]===m.score[1]?`${m.inning}회 종료 · 무승부`:`경기 종료 · ${m.score[1]} : ${m.score[0]}`);}
function halfEnd(m:Match){
 if(!m.bottom&&m.inning>=(m.regulationInnings??9)&&m.score[0]>m.score[1]){end(m);return;}
 if(m.bottom&&m.inning>=(m.regulationInnings??9)&&(m.score[0]!==m.score[1]||m.extraLimit>0&&m.inning>=m.extraLimit)){end(m);return;}
 if(m.mercy&&m.inning>=(m.mercyFrom??5)){const margin=Math.abs(m.score[0]-m.score[1]);if((m.regulationInnings===6?margin>=15||m.inning>=5&&margin>=10:m.regulationInnings===7?margin>=10:margin>=15||m.inning>=7&&margin>=10)&&((!m.bottom&&m.score[0]>m.score[1])||m.bottom)){end(m);return;}}
 if(m.bottom){m.inning++;m.bottom=false;}else m.bottom=true;m.outs=0;m.balls=0;m.strikes=0;m.bases=[null,null,null];m.instruction='normal';m.innings[offense(m)][m.inning-1]=0;
 if(m.inning>(m.regulationInnings??9)&&m.ghost){const bat=offense(m);m.bases[1]={id:m.orders[bat][(m.next[bat]+8)%9],pitcher:m.pitchers[defense(m)],earned:false};if(m.ghost===2)m.bases[0]={id:m.orders[bat][(m.next[bat]+7)%9],pitcher:m.pitchers[defense(m)],earned:false};m.log.push(`${m.inning}회${m.bottom?'말':'초'} · 승부치기 주자 배치`);}
}
function run(m:Match,r:Runner,batter:string,rbi=true){const side=offense(m);m.score[side]++;m.innings[side][m.inning-1]=(m.innings[side][m.inning-1]||0)+1;stat(m,r.id).r++;if(rbi)stat(m,batter).rbi++;if(r.earned)stat(m,r.pitcher).er++;if(m.score[side]===m.score[1-side]+1)m.decision={winner:m.pitchers[side],loser:r.pitcher};if(m.score[0]===m.score[1])m.decision={winner:'',loser:''};}
function path(m:Match,r:Runner,from:number,to:number,out=false){m.animation.paths.push({id:r.id,from,to,out});}
function scored(m:Match,r:Runner,from:number,batter:string,rbi=true){path(m,r,from,4);run(m,r,batter,rbi);}
function walkoff(m:Match){return m.bottom&&m.inning>=(m.regulationInnings??9)&&m.score[0]>m.score[1];}
export function resolvePlateAppearance(m:Match,kind:Animation['kind'],batter:Player,pitcher:Player,context?:Game){const before=snap(m.box[batter.id]);resolvePA(m,kind,batter,pitcher,context);notePlateAppearance(m,batter,pitcher,before,snap(m.box[batter.id]));}
function resolvePA(m:Match,kind:Animation['kind'],batter:Player,pitcher:Player,context?:Game){
 const side=offense(m),def=defense(m),bs=stat(m,batter.id),ps=stat(m,pitcher.id);bs.pa++;m.faced[pitcher.id]=(m.faced[pitcher.id]||0)+1;const br:Runner={id:batter.id,pitcher:pitcher.id,earned:kind!=='error'};let label='';
 if(kind==='walk'){
  bs.bb++;ps.bba++;label='볼넷';if(m.bases[0]){if(m.bases[1]){if(m.bases[2])scored(m,m.bases[2],3,batter.id);path(m,m.bases[1],2,3);m.bases[2]=m.bases[1];}path(m,m.bases[0],1,2);m.bases[1]=m.bases[0];}m.bases[0]=br;path(m,br,0,1);
 }else if(['single','double','triple','homer','error'].includes(kind)){
  bs.ab++;const n=kind==='homer'?4:kind==='triple'?3:kind==='double'?2:1;label=kind==='homer'?'홈런!':kind==='error'?'수비 실책':n===3?'3루타':n===2?'2루타':'안타';if(kind==='error')m.errors[def]++;else{bs.h++;ps.ha++;m.hits[side]++;if(n===4)bs.hr++;}
  const before=m.bases.slice();m.bases=[null,null,null];let winning=false;
  for(let i=2;i>=0;i--){const r=before[i];if(!r)continue;let to=Math.min(4,i+1+n);const speed=context?.players.find(p=>p.id===r.id)?.speed??55;if(n===1&&kind!=='error'&&i===1&&random(m)<.32+speed/190)to=4;if(n===1&&i===0&&random(m)<speed/160)to=3;if(to<4&&m.bases[to-1])to--;if(kind==='error')r.earned=false;if(winning){m.bases[i]=r;continue;}if(to>=4){scored(m,r,i+1,batter.id,kind!=='error');winning=walkoff(m)&&kind!=='homer';}else{m.bases[to-1]=r;path(m,r,i+1,to);}}
  if(n===4)scored(m,br,0,batter.id);else{m.bases[n-1]=br;path(m,br,0,n);}
 }else{
  const oldOuts=m.outs;let outs=1;label=kind==='strike'?'삼진':kind==='fly'?'뜬공 아웃':kind==='doubleplay'?'병살타':kind==='sacrifice'?'희생번트':'땅볼 아웃';
  if(kind==='strike'){bs.so++;ps.ks++;}if(kind==='doubleplay'&&m.bases[0]&&oldOuts<2){path(m,m.bases[0],1,2,true);m.bases[0]=null;outs=2;}
  const sacFly=kind==='fly'&&oldOuts<2&&m.bases[2]&&random(m)<.6;if(kind!=='sacrifice'&&!sacFly)bs.ab++;
  m.outs+=outs;ps.outs+=outs;path(m,br,0,kind==='strike'?0:1,true);
  if(m.outs<3){if(sacFly&&m.bases[2]){scored(m,m.bases[2],3,batter.id);m.bases[2]=null;label='희생플라이';}if(kind==='sacrifice'){for(let i=2;i>=0;i--){const r=m.bases[i];if(!r)continue;m.bases[i]=null;if(i===2)scored(m,r,3,batter.id);else{m.bases[i+1]=r;path(m,r,i+1,i+2);}}}}
 }
 m.animation.kind=kind;m.animation.label=`${batter.name} · ${label}`;m.log.push(`${m.inning}${m.bottom?'말':'초'} ${m.animation.label}`);m.next[side]=(m.next[side]+1)%9;m.balls=0;m.strikes=0;m.instruction='normal';if(walkoff(m))end(m);else if(m.outs>=3)halfEnd(m);
}
export function pitchingChange(g:Game,m:Match,team:string,id:string,automatic=false,reason=''){if(![m.home,m.away].includes(team))throw Error('경기 중인 팀이 아닙니다.');const side:0|1=m.home===team?0:1;const p=matchRoster(g,m,team).find(p=>p.id===id&&(isPitcher(p)||p.secondary.includes('SP')));if(!p||m.used[side].includes(id)&&!p.secondary.includes('SP'))throw Error('등판 가능한 새 투수를 선택하세요.');if(m.pitchers[side]===id||Object.hasOwn(m.pitchCounts,id))throw Error('이미 등판한 투수는 재등판할 수 없습니다.');if(!canPitch(g,p,m.pitchLimit,m.pitchRule))throw Error('대회 의무 휴식일을 충족하지 못했습니다.');
 const block=automatic?'':relieverBlock(g,p);if(block&&reliefPool(g,m,team).some(x=>x.id!==p.id&&!relieverBlock(g,x)))throw Error(`${p.name} 사용 불가 · ${block}`);
 const old=m.pitchers[side];const battingNow=side===offense(m);const boundary=battingNow||m.outs===0&&m.balls===0&&m.strikes===0&&m.entered[old]!==inningKey(m);if(!boundary&&(m.faced[old]||0)<(m.threeBatters?3:1)&&!automatic)throw Error(m.threeBatters?'최소 세 타자를 상대하거나 이닝을 마쳐야 교체할 수 있습니다.':'최소 한 타자를 상대해야 교체할 수 있습니다.');
 if(!m.dh){const index=m.orders[side].indexOf(old);if(index>=0)m.orders[side][index]=id;else{const pi=m.positions[side].findIndex(pos=>pos==='SP'||pos==='RP');if(pi>=0)m.orders[side][pi]=id;}}
 const t=g.teams.find(t=>t.id===team)!,role=bullpenPlan(g,t,reliefPool(g,m,team).concat(p)).role.get(id)||'long';
 m.pitchers[side]=id;m.used[side].push(id);m.pitchCounts[id]=0;m.faced[id]=0;m.entered[id]=inningKey(m);m.log.push(`투수 교체 · ${p.name} (${ROLE_LABEL[role]})${reason?` · ${reason}`:''}`);(m.relief??=[]).push({side,id,role,inning:m.inning,reason:reason.slice(0,200)});
}
export function battingChange(g:Game,m:Match,team:string,id:string,index:number,pinchRunner=false){const side=m.home===team?0:m.away===team?1:-1;if(side<0||side!==offense(m))throw Error('우리 팀 공격 때 교체할 수 있습니다.');const p=matchRoster(g,m,team).find(p=>p.id===id&&!isPitcher(p));if(!p||m.used[side].includes(id))throw Error('아직 출전하지 않은 타자를 선택하세요.');if(!pinchRunner&&index!==m.next[side])throw Error('현재 타석의 타자만 대타로 교체할 수 있습니다.');const old=m.orders[side][index];const runner=m.bases.find(r=>r?.id===old);if(pinchRunner&&!runner)throw Error('해당 타자는 주자가 아닙니다.');m.orders[side][index]=id;m.used[side].push(id);if(runner)runner.id=id;m.log.push(`${pinchRunner?'대주자':'대타'} · ${p.name}`);if(!pinchRunner)(m.ph??=[]).push(id);(m.moves??=[]).push({side,inning:m.inning,kind:pinchRunner?'pr':'ph',id,out:old,reason:''});}
// Defensive substitution at the start of a fielding half (bench rules in lineup-plan.ts).
export function fieldingChange(g:Game,m:Match,team:string,id:string,index:number,reason:string){const side=m.home===team?0:m.away===team?1:-1;if(side<0||side!==defense(m))throw Error('수비 때 교체할 수 있습니다.');const p=matchRoster(g,m,team).find(p=>p.id===id&&!isPitcher(p));if(!p||m.used[side].includes(id))throw Error('아직 출전하지 않은 야수를 선택하세요.');const pos=m.positions[side][index];if(pos==='SP'||pos==='RP')throw Error('투수 자리는 투수 교체로 바꿉니다.');const old=m.orders[side][index];m.orders[side][index]=id;m.used[side].push(id);m.log.push(`수비 교체 · ${p.name} (${pos}) · ${reason}`);void old;}
function reliefPool(g:Game,m:Match,team:string){return matchRoster(g,m,team).filter(p=>(isPitcher(p)||p.secondary.includes('SP'))&&!Object.hasOwn(m.pitchCounts,p.id)&&canPitch(g,p,m.pitchLimit,m.pitchRule));}
function benchEngine(g:Game,m:Match){return {roster:(team:string)=>matchRoster(g,m,team),player:(id:string)=>matchContext(g,m).players.get(id),batting:(team:string,id:string,index:number)=>{battingChange(g,m,team,id,index);m.moves!.pop();m.ph!.pop();},fielding:(team:string,id:string,index:number,reason:string)=>fieldingChange(g,m,team,id,index,reason),relieve:(team:string)=>{const side=m.home===team?0:1,t=g.teams.find(t=>t.id===team)!,c=chooseReliever(g,m,side,t,reliefPool(g,m,team));if(c)pitchingChange(g,m,team,c.id,true,c.reason||'투수 타석 대타 후 교체');}};}
function autoPitcher(g:Game,m:Match){const side=defense(m),id=m.pitchers[side],p=matchContext(g,m).players.get(id)!;const team=g.teams.find(t=>t.id===(side===0?m.home:m.away))!;const count=m.pitchCounts[id]||0;const limit=Math.round((isPitcher(p)&&p.pos==='RP'?27:62+p.stamina*.48)+(team.lineup.strategy.hook==='late'?15:team.lineup.strategy.hook==='early'?-15:0)-p.fatigue*.4);
 if(m.balls||m.strikes)return;const mandatory=m.pitchLimit>0&&count>=(m.pitchRule?youthPitchAllowance(p,g.day,m.pitchRule):m.pitchLimit);const boundary=m.outs===0&&m.entered[id]!==inningKey(m);if(!mandatory&&roleEntry(g,m,side,team,count,boundary))return;if(!mandatory&&count<limit)return;if(!mandatory&&!boundary&&(m.faced[id]||0)<(m.threeBatters?3:1))return;
 const c=chooseReliever(g,m,side,team,reliefPool(g,m,team.id));if(c)pitchingChange(g,m,team.id,c.id,true,c.reason);
}
// Late leads: the closer (and, after a long start, the setup man) comes in at the start of an inning.
function roleEntry(g:Game,m:Match,side:0|1,team:import('./baseball-types').Team,count:number,boundary:boolean){
 if(!boundary||m.balls||m.strikes)return false;const want=reliefSituation(m,side),id=m.pitchers[side];if(want!=='closer'&&want!=='setup')return false;
 const pool=reliefPool(g,m,team.id),plan=bullpenPlan(g,team,pool.concat(matchContext(g,m).players.get(id)!)),mine=plan.role.get(id);
 if(want==='closer'?mine==='closer':mine==='closer'||mine==='setup'||count<85)return false;
 const target=(want==='closer'?[plan.closer]:plan.setup).map(x=>pool.find(p=>p.id===x)).find(p=>p&&!relieverBlock(g,p));if(!target)return false;
 pitchingChange(g,m,team.id,target.id,true,`${ROLE_LABEL[want]} 상황`);return true;
}
// The roster stores fielding and control, not measured pop times. Use these as
// proxies for the catcher's release and the pitcher's ability to hold the runner.
export function stealChance(speed:number,fielding=65,control=65){
 return clamp(.35+speed/140-(fielding-65)*.0035-(control-65)*.002,.22,.94);
}
export function pitch(g:Game,m:Match){
 if(m.finished)return;{const e=benchEngine(g,m);defensiveMoves(g,m,defense(m),inningKey(m),e);autoPitcher(g,m);pinchHitter(g,m,offense(m),e);}const side=offense(m),def=defense(m);const batter=matchContext(g,m).players.get(m.orders[side][m.next[side]]),pitcher=matchContext(g,m).players.get(m.pitchers[def]);if(!batter||!pitcher)throw Error('경기 선수 명단이 올바르지 않습니다.');const team=g.teams.find(t=>t.id===(side===0?m.home:m.away))!;
 m.sequence++;m.animation={bottom:m.bottom,kind:'ready',batter:batter.id,field:Math.floor(random(m)*7)+2,startBases:m.bases.map(r=>r?.id||null),paths:[],stamp:m.sequence,label:''};
 const running=team.lineup.strategy.running;if(m.instruction==='normal'&&m.bases[0]&&!m.bases[1]&&m.outs<2&&random(m)<(running==='aggressive'?.03:running==='careful'?.002:.009))m.instruction='steal';
 if(m.instruction==='steal'&&m.bases[0]&&!m.bases[1]){const r=m.bases[0],runner=matchContext(g,m).players.get(r.id)!;m.bases[0]=null;const catcher=matchContext(g,m).players.get(m.orders[def][m.positions[def].indexOf('C')]);if(random(m)<stealChance(runner.speed,catcher?.fielding,pitcher.control)){m.bases[1]=r;stat(m,r.id).sb++;path(m,r,1,2);m.animation.kind='steal';m.animation.label=runner.name+' · 2루 도루 성공';}else{m.outs++;stat(m,pitcher.id).outs++;path(m,r,1,2,true);m.animation.kind='caught';m.animation.label=runner.name+' · 도루 저지';}m.instruction='normal';m.log.push(m.animation.label);if(m.outs>=3)halfEnd(m);return;}
 m.pitchCounts[pitcher.id]=(m.pitchCounts[pitcher.id]||0)+1;const fatigue=Math.max(0,(m.pitchCounts[pitcher.id]-(pitcher.pos==='RP'?23:50+pitcher.stamina*.45))*.5)+pitcher.fatigue*.22;const throwing=pitcher.throws==='S'?(batter.bats==='L'?'L':'R'):pitcher.throws;const platoon=batter.bats==='S'||batter.bats!==throwing?3:-2;const boost=(side:number)=>{const team=[m.home,m.away][side],context=matchContext(g,m);if(!context.captains.has(team))context.captains.set(team,captainFor(g,team,matchRoster(g,m,team)));const captain=context.captains.get(team);return captainEffects(g,team,captain?[captain]:[],[...m.orders[side],m.pitchers[side]]).multiplier;};const stuff=pitcher.stuff*performance(pitcher)*boost(def)-fatigue;const contact=batter.contact*performance(batter)*boost(side)+platoon-(isPitcher(batter)?28:0);const approach=team.lineup.strategy.approach;
 const r=random(m);const ball=clamp(.33+(batter.eye*performance(batter)-pitcher.control*performance(pitcher)+fatigue)/480+(approach==='patient'?.025:0),.22,.48);const strike=clamp(.29+(stuff-contact)/420+(approach==='power'?.025:0),.18,.43);
 if(r<ball){m.balls++;m.animation.kind='ball';m.animation.label='볼';if(m.balls>=4)resolvePlateAppearance(m,'walk',batter,pitcher,g);}
 else if(r<ball+strike){m.strikes++;m.animation.kind='strike';m.animation.label='스트라이크';if(m.strikes>=3)resolvePlateAppearance(m,'strike',batter,pitcher,g);}
 else if(r<ball+strike+.16){m.animation.kind='foul';m.animation.label='파울';if(m.strikes<2)m.strikes++;else if(m.instruction==='bunt')resolvePlateAppearance(m,'strike',batter,pitcher,g);}
 else{let kind:Animation['kind'];const x=random(m);if(m.instruction==='bunt'&&m.outs<2&&m.bases.some(Boolean))kind=x<.76?'sacrifice':'ground';else{const fielders=m.orders[def].map((id,i)=>{const p=matchContext(g,m).players.get(id)!;return p.fielding*performance(p)-(p.pos===m.positions[def][i]||p.secondary.includes(m.positions[def][i])?0:22);});const fieldQuality=fielders.reduce((sum,v)=>sum+v,0)/fielders.length;const hit=clamp(.285+(contact-stuff)/310+(65-fieldQuality)/1300,.13,.5),hr=clamp(.055+(batter.power*performance(batter)-stuff)/500+(approach==='power'?.018:0),.01,.16);if(x<hr)kind='homer';else if(x<hit){const h=random(m);kind=h<.24?'double':h<.26?'triple':'single';}else if(x<hit+.006+(100-fieldQuality)/3200)kind='error';else if(x<.65)kind=m.bases[0]&&m.outs<2&&random(m)<.4?'doubleplay':'ground';else kind='fly';}resolvePlateAppearance(m,kind,batter,pitcher,g);}
 if(m.log.length>140)m.log=m.log.slice(-140);
}
export function finishMatch(g:Game,m:Match){for(let i=0;i<15000&&!m.finished;i++)pitch(g,m);if(!m.finished)throw Error('경기가 매우 길어졌습니다. 계속 진행 후 완료하세요.');return m;}
// background: another club's game run by the same engine. It records the result and every box-score line but
// leaves the user's desk alone (no news line, no round count, no gate entry).
// A fixture that is already final is never applied twice (retry, refresh, resume): the stale match is dropped.
// Keep the original fixture, player and career objects alive for the engine's caches.
// Journal only settlement fields, never the entire season for every background match.
export function commitResult(g:Game,m:Match,background=false){
 const f=g.fixtures.find(x=>x.id===m.fixture);
 if(!f||f.done||!m.finished)return postResult(g,m,background);
 const pool=matchContext(g,m).players;
 const journal=[...new Set([...m.used.flat(),...Object.keys(m.box)])].map(id=>{
  const p=pool.get(id)!;if(!p)return;
  const old={...p,stats:{...p.stats},careerStats:{...p.careerStats}};
  if(p.pitchUsage)old.pitchUsage=p.pitchUsage.map(x=>({...x}));
  return ()=>restore(p,old);
 });
 function restore<T extends object>(dst:T,src:T){
  for(const k of Object.keys(dst))if(!(k in src))Reflect.deleteProperty(dst,k);
  Object.assign(dst,src);
 }
 const before={...f},seed=g.seed,world=g.world,records=world?.records,box=structuredClone(m.box);
 const clubs=[f.home,f.away].map(id=>[id,structuredClone(records?.[id])] as const);
 const history=g.career.history.map(r=>({...r}));
 const gate=background?undefined:structuredClone({office:g.office,features:g.managerFeatures,news:g.news,budget:g.teams.find(x=>x.id===f.home)?.budget});
 try{return postResult(g,m,background);}
 catch(error){
  restore(f,before);g.seed=seed;m.box=box;
  for(const undo of journal)undo?.();
  if(records)for(const [id,value] of clubs){if(value)records[id]=value;else delete records[id];}
  if(!world)delete g.world;
  g.career.history.forEach((r,i)=>restore(r,history[i]));
  if(gate){const home=g.teams.find(x=>x.id===f.home);if(home&&gate.budget!==undefined)home.budget=gate.budget;g.news=gate.news;g.office=gate.office;g.managerFeatures=gate.features;}
  throw error;
 }
}
function postResult(g:Game,m:Match,background=false){const f=g.fixtures.find(f=>f.id===m.fixture)!;if(f.done){if(g.match?.fixture===f.id){g.match=null;g.checkpoint=null;}return;}if(!m.finished)throw Error('아직 경기가 끝나지 않았습니다.');f.done=true;f.score=[...m.score];f.innings=structuredClone(m.innings);f.winner=m.score[0]===m.score[1]?undefined:m.score[0]>m.score[1]?m.home:m.away;
 recordFixture(g,f);if(f.winner&&m.decision.winner&&m.decision.loser){let win=m.decision.winner;const ws=stat(m,win);if(ws.outs<((m.regulationInnings??9)<9?12:15)&&[m.used[0][9],m.used[1][9]].includes(win)){const mates=m.used[m.used[0].includes(win)?0:1],candidates=Object.keys(m.pitchCounts).filter(id=>mates.includes(id)&&id!==win).sort((a,b)=>stat(m,b).outs-stat(m,a).outs);if(candidates[0])win=candidates[0];}stat(m,win).w++;stat(m,m.decision.loser).l++;const side=m.home===f.winner?0:1,closer=m.pitchers[side];if(closer!==win&&(Math.abs(m.score[0]-m.score[1])<=3||stat(m,closer).outs>=9))stat(m,closer).sv++;}
 {const players=matchContext(g,m).players;for(const id of new Set([...m.used.flat(),...Object.keys(m.box)])){const p=players.get(id);if(!p)continue;const box=m.box[id];if(box)for(const key of Object.keys(box) as (keyof Stats)[]){if(f.league!=='NAT')p.stats[key]+=box[key];p.careerStats[key]+=box[key];}if(f.league!=='NAT')commitSplits(g,m,p,g.year);recordAppearance(p,f.date,m.pitchCounts[id]||0,box?.pa||0);}}
 for(const rec of g.career.history.filter(r=>r.to===null&&[f.home,f.away].includes(r.team))){if(!f.winner)rec.t++;else if(f.winner===rec.team)rec.w++;else rec.l++;}
 matchAudit.hook?.(m);g.seed=m.seed;if(background)return;
 const home=g.teams.find(t=>t.id===f.home)!;const gate=(f.league==='GLB'?230000:f.league==='JDL'?125000:f.league==='NAT'?0:60000)*(1+(home.facilities.stadium-1)*.12);home.budget+=gate;recordCash(g,gate,'tickets','홈 경기 입장 수입',true,home.id);g.news.unshift({date:g.day,text:`${g.teams.find(t=>t.id===f.away)!.short} ${m.score[1]} : ${m.score[0]} ${home.short} · ${f.stage}`});g.news=g.news.slice(0,80);g.seed=m.seed;g.round++;g.match=null;g.checkpoint=null;
}
