// Governance chosen at the start of a game. 'owner' (controlling shareholder): nobody can remove the player; the only
// way to lose the company is insolvency. 'ceo' (professional chief executive): shareholders judge every quarter and can
// remove the player: performance warning -> board demand -> activist shareholder -> proxy fight -> dismissal.
// A save without this field is an owner game.
import type {State} from './empire-game';
import {financeSnapshot,distressStage} from './empire-finance';
export const GOV_RULES={start:60,quarter:13,grace:26,warn:50,clear:55,demand:40,activist:30,demandWeeks:26,activistWeeks:26,noticeWeeks:4,pass:50,surviveTrust:45,irCost:1e6,irGain:3,irEvery:13,offerCash:110e6,offerDebt:30e6};
export type GovStage=0|1|2|3|4;
export type Review={week:number;profit:number;delta:number;trust:number};
export type Governance={mode:'owner'|'ceo';chosen?:boolean;start:number;trust:number;stage:GovStage;since:number;deadline?:number;voteWeek?:number;lossQuarters:number;seenDistress?:number;lastIR?:number;reviews:Review[];lastVote?:{week:number;support:number;won:boolean};dismissed?:{week:number;reason:string;support?:number};career?:{company:string;weeks:number;reason:string}[]};
export const GOV_STAGES=['정상','실적 미달 경고','이사회 개선 요구','행동주의 주주 등장','주주총회 표 대결'];
export const governanceMode=(s:State)=>s.sandbox?'owner':(s.governance?.mode??'owner');
export const canChooseGovernance=(s:State)=>!s.sandbox&&s.week===1&&!s.governance?.chosen&&!s.clubs.length;
export function chooseGovernance(s:State,value:unknown){
 if(value!=='owner'&&value!=='ceo')throw Error('지배구조를 선택하세요.');if(!canChooseGovernance(s))throw Error('지배구조는 새 게임을 시작할 때만 선택할 수 있습니다.');
 s.governance={mode:value,chosen:true,start:s.week,trust:GOV_RULES.start,stage:0,since:s.week,lossQuarters:0,reviews:[],...(s.governance?.career?{career:s.governance.career}:{})};
 s.reports.unshift({week:s.week,text:value==='ceo'?'지배구조 · 전문경영인 CEO로 취임했습니다. 주주 신임도 60에서 시작하며, 취임 26주 동안은 실적 평가가 유예됩니다.':'지배구조 · 지배주주로 시작합니다. 해임은 없으며 파산 위험만 관리하면 됩니다.'});
}
const clamp=(n:number)=>Math.max(0,Math.min(100,Math.round(n)));
const say=(s:State,text:string)=>s.reports.unshift({week:s.week,text});
function move(s:State,g:Governance,stage:GovStage,text:string){g.stage=stage;g.since=s.week;delete g.deadline;delete g.voteWeek;
 if(stage===2)g.deadline=s.week+GOV_RULES.demandWeeks;if(stage===3)g.voteWeek=s.week+GOV_RULES.activistWeeks;say(s,text);}
// Votes for the chief executive at the meeting, 0..100. The same formula gives the forecast shown before the vote (roll 0).
export function voteSupport(s:State,roll=0){const g=s.governance!;const good=g.reviews.slice(0,4).filter(r=>r.profit>0).length;
 return clamp(g.trust+6*good-8*distressStage(s)+roll);}
// Once a week after the settlement. `roll` is a number in [0,1) from the game's own random sequence.
export function settleGovernance(s:State,roll:()=>number){
 const g=s.governance;if(s.sandbox||!g||g.mode!=='ceo'||g.dismissed||s.finance?.gameOver)return;const R=GOV_RULES;
 const distress=distressStage(s);if(distress>(g.seenDistress||0)){g.trust=clamp(g.trust-8);say(s,`주주 신임도 −8 · ${['','재무 약정 위반','채권단 관리','회생 절차'][distress]} 진입 (현재 ${g.trust})`);}g.seenDistress=distress;
 const tenure=s.week-g.start,review=tenure>0&&tenure%R.quarter===0;
 if(review){const profit=s.history.slice(-R.quarter).reduce((n,h)=>n+h.profit,0),equity=Math.max(1,financeSnapshot(s).equity);
  let delta=profit>0?5+(profit>=equity*.01?3:0):profit>=-equity*.005?-4:-9;delta-=4*distress;if(tenure<=R.grace)delta=Math.max(0,delta);
  g.trust=clamp(g.trust+delta);g.lossQuarters=profit<0&&tenure>R.grace?g.lossQuarters+1:profit<0?g.lossQuarters:0;
  g.reviews.unshift({week:s.week,profit,delta,trust:g.trust});g.reviews=g.reviews.slice(0,12);
  say(s,`분기 주주 평가 · 13주 손익 ${profit>=0?'+':'−'}$${(Math.abs(profit)/1e6).toFixed(2)}M · 신임도 ${delta>=0?'+':''}${delta} → ${g.trust}`);
  if(g.stage===0&&(g.trust<R.warn||g.lossQuarters>=2))move(s,g,1,'실적 미달 경고 · 이사회가 실적 부진을 공식 경고했습니다. 신임도 55 이상과 흑자 분기를 회복하세요.');
  else if(g.stage===1&&g.trust>=R.clear&&g.lossQuarters===0)move(s,g,0,'실적 경고 해제 · 주주 신임을 회복했습니다.');
  else if(g.stage===1&&(g.trust<R.demand||g.lossQuarters>=3))move(s,g,2,`이사회 개선 요구 · 26주 안에 누적 흑자와 신임도 40 이상을 달성해야 합니다. 실패하면 행동주의 주주가 개입합니다.`);
  else if(g.stage===3&&g.trust>=R.warn&&profit>0)move(s,g,1,'행동주의 주주 철수 · 실적 회복으로 표 대결 요구가 철회되었습니다.');
 }
 if(g.stage===2){const due=s.week>=(g.deadline||0);
  if(g.trust<R.activist||due&&(s.history.slice(-R.demandWeeks).reduce((n,h)=>n+h.profit,0)<=0||g.trust<R.demand))move(s,g,3,`행동주의 주주 등장 · 지분을 확보한 주주가 경영진 교체를 요구합니다. W${s.week+R.activistWeeks} 주주총회에서 표 대결이 열립니다.`);
  else if(due){g.trust=clamp(g.trust+5);move(s,g,1,'이사회 개선 요구 이행 · 26주 누적 흑자를 달성했습니다.');}
 }
 if(g.stage===3&&g.voteWeek&&s.week>=g.voteWeek-R.noticeWeeks){const vote=g.voteWeek;g.stage=4;g.since=s.week;g.voteWeek=vote;say(s,`주주총회 소집 공고 · W${vote} 표 대결. 현재 예상 지지율 ${voteSupport(s)}% (과반 50% 필요).`);}
 if(g.stage===4&&g.voteWeek&&s.week>=g.voteWeek){const support=voteSupport(s,Math.round((roll()-.5)*10)),won=support>=R.pass;g.lastVote={week:s.week,support,won};
  if(won){g.trust=Math.max(g.trust,R.surviveTrust);g.lossQuarters=0;move(s,g,1,`주주총회 표 대결 승리 · 지지율 ${support}%. 경영권을 방어했습니다.`);}
  else{g.dismissed={week:s.week,reason:`주주총회 표 대결 패배 · 지지율 ${support}% (과반 미달)`,support};say(s,`CEO 해임 — 주주총회 표 대결 패배 · 지지율 ${support}%. 다른 회사의 CEO 제안을 수락하거나 새 게임을 시작할 수 있습니다.`);}
 }
}
export function investorRelations(s:State,pay:(label:string,amount:number)=>void){
 const g=s.governance;if(!g||g.mode!=='ceo')throw Error('전문경영인 CEO 모드에서만 사용할 수 있습니다.');
 if(g.lastIR!==undefined&&s.week-g.lastIR<GOV_RULES.irEvery)throw Error('기업설명회는 13주에 한 번 열 수 있습니다.');
 pay('주주 대상 기업설명회(IR)',GOV_RULES.irCost);g.trust=clamp(g.trust+GOV_RULES.irGain);g.lastIR=s.week;say(s,`기업설명회 개최 · 주주 신임도 +${GOV_RULES.irGain} → ${g.trust}`);
}
// After a dismissal the career continues at another company: a smaller, indebted group that needs a new chief executive.
export const OFFER_COMPANIES=['노던 크라운 스포츠','블루 메리디안 홀딩스','이스트게이트 스포츠 그룹','실버 하버 엔터프라이즈'];
export const offerCompany=(s:State)=>OFFER_COMPANIES[(s.seed+(s.governance?.career?.length||0))%OFFER_COMPANIES.length];
export function acceptOffer(s:State,fresh:State):State{
 const g=s.governance;if(!g?.dismissed)throw Error('수락할 CEO 제안이 없습니다.');const R=GOV_RULES,company=offerCompany(s);
 const career=[...(g.career||[]),{company:s.name,weeks:g.dismissed.week-g.start,reason:g.dismissed.reason}].slice(-10);
 fresh.name=company;fresh.cash=R.offerCash;fresh.debt=R.offerDebt;fresh.reputation=Math.max(5,Math.min(fresh.reputation,s.reputation-10));fresh.seed=(s.seed^(s.week*2654435761))>>>0;
 fresh.history=[{week:1,cash:fresh.cash,profit:0}];
 fresh.governance={mode:'ceo',chosen:true,start:1,trust:50,stage:0,since:1,lossQuarters:0,reviews:[],career};
 fresh.reports=[{week:1,text:`${company}의 신임 CEO로 취임했습니다. 가용 자금 $110M · 기존 차입금 $30M · 주주 신임도 50. 취임 26주 동안은 실적 평가가 유예됩니다.`}];
 return fresh;
}
