'use client';
import {useState} from 'react';
import {Button} from './ui/button';
import {Input} from './ui/input';
import {money,SPORTS,type State,type Action} from '@/lib/empire-game';
import {financeSnapshot,STAGE_RULES,distressStage,ownerShare,sellableClubs,clubSaleValue} from '@/lib/empire-finance';
import {GOV_RULES,GOV_STAGES,canChooseGovernance,governanceMode,voteSupport,offerCompany} from '@/lib/governance';
import {outlook,previewDecision,sportReport,objectiveReview,cashBuckets,reconciliation,OBJECTIVES,type DecisionKind,type HaltReason} from '@/lib/empire-outlook';

type Act=(a:Action)=>void;
const STAGE_NAMES=['정상','재무 약정 위반','채권단 관리(워크아웃)','회생 절차'];
const HALTS:Record<string,[string,string]>={
 'stage-1':['재무 약정 위반 단계에 들어갔습니다.','4주 연속 정상 지표를 회복하면 해소됩니다. 구단 이익 회수, 사업·주식 자산 매각, 대출 상환으로 지급능력과 부채 비중을 개선하세요.'],
 'stage-2':['채권단 관리(워크아웃)가 시작되었습니다.','기한 안에 채권단 상환 요구를 이행하세요. 구단 매각, 사업 자산 매각, 구단 이익 회수 뒤 대출을 상환합니다.'],
 'stage-3':['회생 절차가 시작되었습니다.','분기 점검마다 13주 누적 흑자와 지급능력을 유지하세요. 적자 구단 매각과 지출 축소가 필요합니다.'],
 'stage-0':['재무 위기 단계를 졸업했습니다.','제한이 풀렸습니다. 차입·인수·계열 지원을 다시 할 수 있습니다.'],
 liquidity:['본사 현금이 구단 지원 필요액보다 부족해졌습니다.','2주 이어지면 재무 약정 위반입니다. 구단 이익 회수, 자산 매각, 차입으로 현금을 확보하세요.'],
 equity:['자기자본이 마이너스가 되었습니다.','4주 이어지면 재무 약정 위반입니다. 부채를 줄이거나 적자 자산을 정리하세요.'],
 loss:['4주 연속 적자입니다.','대출 금리가 오릅니다. 적자 구단의 관람료·후원·운영 정책과 본사 비용을 점검하세요.'],
 runway:['보수적 전망으로 4주 안에 지급 여력이 바닥납니다.','그룹 재무의 자금 전망에서 부족 시점을 확인하고 이익 회수·차입·지출 축소 중에서 선택하세요.'],
 'contract-soon':['운영 계약이 4주 뒤 만료됩니다.','구단 경영실에서 계약을 갱신하거나, 만료 전에 운영 이익을 회수하세요.'],
 'contract-expired':['운영 계약이 만료되었습니다.','계약을 갱신하면 운영권과 주간 배분이 다시 시작됩니다.'],
 'gov-1':['이사회가 실적 미달을 경고했습니다.','분기 흑자와 주주 신임도 55 이상을 회복하면 경고가 해제됩니다.'],
 'gov-2':['이사회가 개선을 요구했습니다.','26주 안에 누적 흑자와 주주 신임도 40 이상을 달성해야 합니다.'],
 'gov-3':['행동주의 주주가 등장했습니다.','주주총회 전까지 분기 흑자와 신임도 50 이상을 회복하면 표 대결이 철회됩니다.'],
 'gov-4':['주주총회 표 대결이 공고되었습니다.','예상 지지율이 50% 이상이어야 합니다. 기업설명회와 흑자 전환으로 신임도를 올리세요.'],
 'gov-0':['주주 신임을 회복했습니다.','실적 경고가 해제되었습니다.'],
 'gov-dismissed':['주주총회에서 해임되었습니다.','다른 회사의 CEO 제안을 수락하거나 새 게임을 시작하세요.'],
 coupon:['지원 약정 상태가 바뀌었습니다.','매니저 게임 연동 화면에서 약정 이행·환불 내역을 확인하세요.'],
};
const pct=(n:number)=>(n*100).toFixed(1)+'%';
const signed=(n:number)=>(n>0?'+':'')+money(n);
const weeksLeft=(s:State,week?:number)=>Math.max(0,(week||0)-s.week);

function HaltNotice({s}:{s:State}){const h=s.halt;if(!h)return null;
 return <section className="halt-panel" role="status" data-section="halt"><b>{`자동 진행 중단 · W${h.from} → W${h.week} (요청 ${h.requested}주)`}</b>
  <ul>{h.reasons.map((r:HaltReason,i)=>{const t=HALTS[r.code];return t?<li key={i}><strong>{r.name?<em>{r.name}</em>:null} {t[0]}</strong><span>{t[1]}</span></li>:null;})}</ul></section>;}
function StageBanner({s}:{s:State}){const d=s.finance?.distress;if(!d||s.sandbox)return null;const b=financeSnapshot(s);
 return <div className="financial-warning stage-banner" role="alert" data-stage={d.stage}><b>{`${STAGE_NAMES[d.stage]} · 위기 단계 ${d.stage}/4`}</b>
  {d.stage===1&&<p>{`신규 차입·인수·신규 투자·계열 지원이 정지되었습니다. 정상 지표 ${d.cure}/4주 연속이면 해소됩니다. 해소 기한까지 ${weeksLeft(s,d.deadline)}주.`}</p>}
  {d.stage===2&&<p>{`재량 지출이 통제되고 금리가 동결되었습니다. 채권단 상환 요구 ${money(d.repaid||0)} / ${money(d.repayTarget||0)} 이행, 상환 기한까지 ${weeksLeft(s,d.repayDue)}주, 졸업 기한까지 ${weeksLeft(s,d.deadline)}주.`}</p>}
  {d.stage===3&&<p>{`52주 경영 계획을 이행 중입니다. 다음 분기 점검까지 ${weeksLeft(s,d.nextCheck)}주, 미이행 ${d.misses||0}/2회, 계획 종료까지 ${weeksLeft(s,d.deadline)}주.`}</p>}
  <p>{`지급 여력 ${money(b.liquidity)}, 자기자본 ${money(b.equity)}, 부채 비중 ${pct(b.debtRatio)}. 그룹 재무에서 단계별 조건과 제한을 확인하세요.`}</p></div>;}
function GovernanceChoice({busy,act}:{busy:boolean;act:Act}){
 return <section className="panel padded governance-choice" data-section="governance-choice"><h2>지배구조 선택</h2><p className="muted mt">새 게임을 시작할 때 한 번만 고릅니다. 고르지 않고 첫 주를 진행하면 지배주주로 시작합니다.</p>
  <div className="solvency-rules two"><div><b>지배주주</b><p>회사를 직접 소유합니다. 해임은 없으며, 재무 위기 단계를 거쳐 청산되는 경우에만 회사를 잃습니다.</p><Button disabled={busy} onClick={()=>act({type:'governance',value:'owner'})}>지배주주로 시작</Button></div>
  <div><b>전문경영인 CEO</b><p>주주가 분기마다 실적을 평가합니다. 신임도가 떨어지면 실적 경고, 이사회 개선 요구, 행동주의 주주, 주주총회 표 대결을 거쳐 해임될 수 있습니다.</p><Button variant="outline" disabled={busy} onClick={()=>act({type:'governance',value:'ceo'})}>전문경영인 CEO로 시작</Button></div></div></section>;}
function GovernanceBanner({s}:{s:State}){const g=s.governance;if(!g||g.mode!=='ceo'||!g.stage||g.dismissed||s.sandbox)return null;
 return <div className="financial-warning" role="status" data-governance={g.stage}><b>{`주주 신임 · ${GOV_STAGES[g.stage]}`}</b><p>{`주주 신임도 ${g.trust}/100. 그룹 재무에서 주주 평가 내역과 기한을 확인하세요.`}</p></div>;}

export function FinancialStatus({s,onReset,busy,act}:{s:State;onReset:()=>void;busy:boolean;act?:Act}){
 if(s.sandbox)return null;const f=s.finance!,over=f.gameOver,b=financeSnapshot(s),out=s.governance?.dismissed;
 if(over)return <section className="bankruptcy-panel" role="alert"><span className="eyebrow">GAME OVER · WEEK {over.week}</span><h2>파산 · 기업 경영 종료</h2><p>{over.reason}</p><p>종료 시 자산 {money(over.assets)} · 부채 {money(over.liabilities)} · 자기자본 {money(over.equity)}</p><p>기록을 확인하거나 새 게임을 시작하세요. 이전에 연결했던 원본 세이브도 다시 연동할 수 있습니다.</p><Button disabled={busy} onClick={onReset}>새 게임 시작</Button></section>;
 if(out)return <section className="bankruptcy-panel" role="alert" data-section="dismissed"><span className="eyebrow">DISMISSED · WEEK {out.week}</span><h2>CEO 해임</h2><p>{out.reason}</p><p>{`회사는 남지만 경영권을 잃었습니다. ${offerCompany(s)}에서 CEO 자리를 제안했습니다. 가용 자금 $110M, 차입금 $30M, 주주 신임도 50으로 1주차부터 다시 시작합니다.`}</p><div className="row"><Button disabled={busy||!act} onClick={()=>act?.({type:'ceoOffer'})}>CEO 제안 수락</Button><Button variant="outline" disabled={busy} onClick={onReset}>새 게임 시작</Button></div></section>;
 const warn=!f.distress&&(b.liquidity<0||b.equity<0||f.lossWeeks>=4);
 return <>{act&&canChooseGovernance(s)&&<GovernanceChoice busy={busy} act={act}/>}<HaltNotice s={s}/><StageBanner s={s}/><GovernanceBanner s={s}/>
  {warn&&<div className="financial-warning" role="status"><b>재무 경고</b><p>{`지급불능 ${f.liquidityWeeks}/2주 · 자본잠식 ${f.insolvencyWeeks}/4주 · 연속 적자 ${f.lossWeeks}주. 기준에 닿으면 재무 약정 위반 단계가 시작됩니다. 그룹 재무에서 단계별 조건을 확인하세요.`}</p></div>}</>;
}

function StageRules({s,busy,act}:{s:State;busy:boolean;act:Act}){
 const f=s.finance!,stage=distressStage(s),clubs=sellableClubs(s);
 return <section className="panel padded mt" data-section="stage-rules"><h2>{s.sandbox?'샌드박스 · 파산 판정 제외':'재무 위기 단계와 청산 규칙'}</h2><p className="muted mt">기준에 닿아도 바로 끝나지 않습니다. 약정 위반, 채권단 관리, 회생 절차를 차례로 거치며 앞의 세 단계는 회복할 수 있습니다. 주간 결산에서 판정합니다.</p>
  <div className="club-numbers support-numbers"><span>현재 단계<b>{STAGE_NAMES[stage]}</b></span><span>지급불능 주수<b>{f.liquidityWeeks}</b></span><span>자본잠식 주수<b>{f.insolvencyWeeks}</b></span><span>연속 적자 주수<b>{f.lossWeeks}</b></span><span>지배 지분<b>{(ownerShare(s)*100).toFixed(0)}%</b></span></div>
  <div className="solvency-rules stages">
   <div className={stage===1?'current':''}><b>1단계: 재무 약정 위반</b><p>진입: 지급불능 2주, 자본잠식 4주, 8주 연속 적자와 부채 비중 65% 이상, 또는 부채 비중 80% 이상.</p><p>제한: 신규 차입, 구단 인수, 신규 사업과 주식 매수, 계열 지원과 지원 약정 체결 정지.</p><p>해소: 지급 여력과 자기자본이 플러스이고 부채 비중 75% 미만인 주가 4주 연속. 기한 12주.</p></div>
   <div className={stage===2?'current':''}><b>2단계: 채권단 관리(워크아웃)</b><p>진입: 지급불능 4주, 자본잠식 8주, 12주 연속 적자와 부채 비중 85% 이상, 또는 1단계 기한 초과.</p><p>제한: 1단계에 더해 시설, 홍보, 연구, 제휴, 마케팅 지출 통제. 금리는 동결되고 대기 중인 지원 약정은 회수됩니다.</p><p>졸업: 12주 안에 진입 시 차입금의 25% 상환, 그리고 정상 지표 4주 연속. 기한 26주.</p></div>
   <div className={stage===3?'current':''}><b>3단계: 회생 절차</b><p>진입: 상환 요구 미이행, 워크아웃 기한 초과, 지급불능 8주 또는 자본잠식 16주.</p><p>조치: 차입금 30% 출자전환(지배 지분 30% 희석, 이후 흑자 주의 일부를 소수주주에게 배당), 보유 구단의 절반까지 평가액 70%에 강제 매각, 부족분은 신규 운영자금 조달.</p><p>종결: 52주 계획 동안 13주마다 누적 흑자와 지급 여력을 점검합니다. 2분기 연속 이행하고 부채 비중 50% 미만이면 조기 종결.</p></div>
   <div><b>4단계: 청산</b><p>회생 절차 중 지급불능 4주, 자본잠식 8주, 분기 점검 2회 미이행, 또는 계획 종료 시 미회복이면 청산되어 게임이 끝납니다.</p></div>
  </div>
  {!s.sandbox&&<><h3 className="mt">보유 구단 매각</h3><p className="muted">지분과 운영권을 평가액의 90%에 매각합니다. 구단 보유 현금 중 그룹 몫은 그대로 받습니다. 연동 구단과 만료된 계약은 매각할 수 없습니다.</p>
   <div className="sale-list">{clubs.length?clubs.map(c=><div key={c.id} className="support-row" data-sale={c.id}><small><b>{c.name}</b> {`예상 매각 대금 ${money(clubSaleValue(c,STAGE_RULES.sale.voluntary))}`}</small><Button variant="outline" disabled={busy} onClick={()=>{if(window.confirm(c.name+' — '+money(clubSaleValue(c,STAGE_RULES.sale.voluntary))))act({type:'sellClub',id:c.id});}}>매각</Button></div>):<p className="fine-note">매각할 수 있는 보유 구단이 없습니다.</p>}</div></>}
  {!s.sandbox&&<div className="row mt"><Button variant="outline" disabled={busy} onClick={()=>act({type:'autoStop',value:s.autoStop==='off'?'on':'off'})}>{s.autoStop==='off'?'사전 경고 자동 중단 켜기':'사전 경고 자동 중단 끄기'}</Button><span className="muted">여러 주를 진행할 때 현금 부족 전망, 운영 계약 만료 4주 전, 지원 약정 상태 변화에서 멈춥니다. 단계 변경과 첫 재무 경고에서는 항상 멈춥니다.</span></div>}
 </section>;}

function GovernancePanel({s,busy,act}:{s:State;busy:boolean;act:Act}){
 if(s.sandbox)return null;const g=s.governance,ceo=governanceMode(s)==='ceo';
 return <section className="panel padded mt" data-section="governance"><h2>{`지배구조 · ${ceo?'전문경영인 CEO':'지배주주'}`}</h2>
  {!ceo||!g?<p className="muted mt">지배주주는 해임되지 않습니다. 회사를 잃는 경우는 재무 위기 단계를 거친 청산뿐입니다. 이전 버전에서 시작한 게임은 지배주주로 이어집니다.</p>:<>
   <div className="club-numbers support-numbers"><span>주주 신임도<b>{g.trust} / 100</b></span><span>현재 상태<b>{GOV_STAGES[g.stage]}</b></span><span>다음 분기 평가까지 남은 주<b>{GOV_RULES.quarter-((s.week-g.start)%GOV_RULES.quarter)}</b></span><span>표 대결 예상 지지율<b>{voteSupport(s)}%</b></span></div>
   <p className="muted">13주마다 평가합니다. 흑자 +5(자기자본의 1% 이상이면 +8), 소폭 적자 −4, 큰 적자 −9, 재무 위기 단계마다 −4. 취임 26주 동안은 감점이 없습니다.</p>
   <div className="solvency-rules stages"><div className={g.stage===1?'current':''}><b>실적 미달 경고</b><p>신임도 50 미만 또는 2분기 연속 적자. 신임도 55 이상과 흑자 분기로 해제.</p></div><div className={g.stage===2?'current':''}><b>이사회 개선 요구</b><p>신임도 40 미만 또는 3분기 연속 적자. 26주 안에 누적 흑자와 신임도 40 이상.</p></div><div className={g.stage===3?'current':''}><b>행동주의 주주 등장</b><p>개선 요구 실패 또는 신임도 30 미만. 26주 뒤 주주총회. 흑자 분기와 신임도 50 이상이면 철회.</p></div><div className={g.stage===4?'current':''}><b>주주총회 표 대결과 해임</b><p>지지율 = 신임도 + 최근 4분기 흑자 분기당 6 − 재무 위기 단계당 8 ± 5. 50% 미만이면 해임됩니다.</p></div></div>
   {!!g.reviews.length&&<div className="finance-breakdown">{g.reviews.slice(0,4).map(r=><span key={r.week}>{`W${r.week} 분기 평가: 13주 손익 ${signed(r.profit)}, 신임도 ${r.delta>=0?'+':''}${r.delta} → ${r.trust}`}</span>)}</div>}
   {!!g.career?.length&&<p className="fine-note">{`이전 경력: ${g.career.map(c=>c.company+' '+c.weeks+'W').join(', ')}`}</p>}
   <div className="row mt"><Button disabled={busy||(g.lastIR!==undefined&&s.week-g.lastIR<GOV_RULES.irEvery)||s.cash<GOV_RULES.irCost} onClick={()=>act({type:'investorRelations'})}>기업설명회 개최 ($1M)</Button><span className="muted">주주 신임도 +3. 13주에 한 번 열 수 있습니다.</span></div></>}
 </section>;}

const KINDS:[DecisionKind,string][]=[['acquire','구단 인수·사업 투자'],['loan','차입'],['repay','대출 상환'],['coupon','지원 약정 체결'],['clubSupport','구단 운영자금 지원'],['withdraw','구단 이익 회수']];
const RISKS:Record<string,string>={stage:'재무 위기 단계에서는 이 결정이 제한될 수 있습니다.',runway:'이 결정 뒤 4주 안에 지급 여력이 바닥날 전망입니다.',covenant:'부채 비중이 80% 이상이 되어 재무 약정 위반에 해당합니다.',ratio:'부채 비중이 75% 이상입니다. 약정 위반 해소 기준을 넘습니다.'};
const runwayText=(n:number|null)=>n===null?'52주 이상':`${n}주`;
// SE-02 · CM-07: cash outlook of headquarters and clubs, what is certain and what is estimated, and what a decision does.
const BECOMES:Record<string,string>={asset:'현금이 구단·사업 자산으로 바뀝니다. 그룹 순자산은 그대로입니다.',reserve:'현금이 약정 대기금으로 옮겨집니다. 구단 게임에서 약정 이행을 수령하면 그룹을 떠나고, 약정 거절·만료되면 돌아옵니다.',club:'본사 현금이 구단 현금으로 옮겨집니다. 구단 몫(지분 반영)은 그룹 안에 남습니다.',hq:'구단에 쌓인 이익이 본사 현금으로 옮겨집니다. 그룹 전체 현금은 그대로입니다.',debt:'현금과 차입금이 함께 늘어납니다. 이자가 확정 지급에 더해집니다.',debtDown:'현금과 차입금이 함께 줄어듭니다. 이자가 줄어듭니다.'};
export function OutlookPanel({s}:{s:State}){
 const o=outlook(s),[kind,setKind]=useState<DecisionKind>('acquire'),[amount,setAmount]=useState('20'),p=previewDecision(s,kind,Number(amount)*1e6),rows=[['보수',o.scenarios.conservative],['기준',o.scenarios.base],['낙관',o.scenarios.optimistic]] as const;
 const KIND_LABEL={fixed:'확정 일정',conditional:'조건부 일정',reserved:'예약 자금'},bk=cashBuckets(s,13),rc=reconciliation(s);
 return <section className="panel padded mt" data-section="outlook"><h2>자금 전망과 결정 영향</h2><p className="muted mt">최근 26주 평균으로 본사와 구단의 현금을 따로 전망합니다. 보수·낙관은 변동 수입을 ±30%로 본 값이며, 구단 이익은 회수하기 전까지 구단에 남습니다.</p>
  <h3 className="mt">{`앞으로 ${bk.weeks}주 자금 구분`}</h3>
  <div className="finance-breakdown" data-buckets="13"><span>현금 · 그룹 가용 자금<b>{money(bk.cash)}</b></span><span>예약 · 약정 대기금<b>{money(bk.reserved)}</b></span><span>확정 지급 · 본사 운영비와 이자<b>{signed(-bk.running)}</b></span>{bk.dated>0&&<span>확정 지급 · 기한이 정해진 상환<b>{signed(-bk.dated)}</b></span>}<span>구단 지원 필요액 · 지금 부족분<b>{signed(-bk.shortfall)}</b></span><span>확정분만 반영한 남는 현금<b className={bk.committedFree<0?'negative':''}>{money(bk.committedFree)}</b></span><span>추정 수입 · 사업 이익(보수~낙관)<b>{signed(bk.estimated.low)} ~ {signed(bk.estimated.high)}</b></span>{bk.refunds>0&&<span>기한 안 이행 수령이 없으면 돌아올 약정 대기금<b>{money(bk.refunds)}</b></span>}{bk.conditional!==0&&<span>조건부 · 공동 의결 결과에 따름(미반영)<b>{money(bk.conditional)}</b></span>}</div>
  <p className="fine-note">확정 지급은 지금의 차입금·운영비 기준입니다. 추정 수입은 최근 실적의 평균이며 보장되지 않습니다. 구단 이익은 회수할 때만 본사 현금이 되고, 만료된 운영 계약이나 아직 없는 계약은 계산에 넣지 않습니다.</p>
  <div className="finance-breakdown"><span>{`본사 주간 고정 흐름 · 사업 ${signed(o.flow.enterprise)} · 운영비 ${signed(-o.flow.overhead)} · 이자 ${signed(-o.flow.interest)}`}<b>{signed(o.flow.net)}</b></span><span>모기업 배당 수령 누계 · 구단 게임의 시즌 결산<b>{money(s.dividends?.total||0)}</b></span><span>구단 합계 주간 평균 손익 · 구단에 귀속<b>{signed(o.clubFlow)}</b></span><span>지금 회수할 수 있는 구단 이익<b>{money(o.recoverable)}</b></span>{o.error!==null&&<span>{`지난 ${o.log.length}주 본사 현금 예측과 실제의 평균 차이 · 결정에 따른 지출 포함`}<b>{money(o.error)}</b></span>}</div>
  <div className="outlook-table"><table><thead><tr><th>시나리오</th>{o.scenarios.base.points.map(x=><th key={x.week}>{'W'+x.week}</th>)}<th>지급 여력 소진</th></tr></thead><tbody>{rows.map(([label,r])=><tr key={label}><td>{label}</td>{r.points.map(x=><td key={x.week} className={x.liquidity<0?'negative':''}>{money(x.liquidity)}</td>)}<td className={r.runway!==null?'negative':''}>{runwayText(r.runway)}</td></tr>)}</tbody></table></div>
  <h3 className="mt">본사·구단 현금 대사 · 기준 시나리오</h3><p className="muted">그룹 순현금 = 본사 현금 + 구단 현금(지분 반영) + 약정 대기금 − 구단 지원 필요액. 본사와 구단 사이의 지원·회수는 두 줄을 서로 반대로 움직일 뿐 합계는 바꾸지 않습니다.</p>
  <div className="outlook-table" data-reconcile={rc.gap}><table><thead><tr><th>구분</th><th>현재</th>{rc.cols.map(c=><th key={c.week}>{'W'+c.week}</th>)}</tr></thead><tbody>
   {([['본사 현금','hq'],['구단 현금 · 지분 반영','clubs'],['약정 대기금','reserve'],['구단 지원 필요액','shortfall'],['그룹 순현금','net']] as const).map(([label,key])=><tr key={key} className={key==='net'?'total-row':''}><td>{key==='net'?<b>{label}</b>:label}</td>{[rc.now,...rc.cols].map((c,i)=><td key={i} className={(key==='shortfall'?c[key]>0:c[key]<0)?'negative':''}>{key==='shortfall'&&c[key]?signed(-c[key]):money(c[key])}</td>)}</tr>)}
  </tbody></table></div>
  {rc.gap>0&&<p className="career-warning">{`전망과 대사표의 지급 여력이 ${money(rc.gap)} 다릅니다.`}</p>}
  {!!o.clubs.length&&<div className="outlook-table"><table><thead><tr><th>구단</th><th>보유 현금</th><th>주간 평균 손익</th><th>회수 가능</th><th>운영 계약</th></tr></thead><tbody>{o.clubs.map(c=><tr key={c.id}><td><b>{c.name}</b></td><td className={c.treasury<0?'negative':''}>{money(c.treasury)}</td><td className={c.avg<0?'negative':''}>{signed(c.avg)}</td><td>{money(c.recoverable)}</td><td>{c.expires?(c.weeksLeft>0?`${c.weeksLeft}주 남음`:'만료'):'기한 없음'}</td></tr>)}</tbody></table></div>}
  {!!o.planned.length&&<div className="finance-breakdown">{o.planned.map((e,i)=><span key={i}>{'W'+e.week} · {KIND_LABEL[e.kind]} · {e.club?<><em>{e.club}</em> </>:null}{e.label}<b>{e.amount?signed(e.amount):'—'}</b></span>)}</div>}
  <h3 className="mt">결정 영향 미리보기</h3><div className="row preview-form"><select value={kind} onChange={e=>setKind(e.target.value as DecisionKind)} aria-label="결정 종류">{KINDS.map(([id,label])=><option key={id} value={id}>{label}</option>)}</select><Input type="number" min={0} step={1} value={amount} onChange={e=>setAmount(e.target.value)} aria-label="금액 (백만 달러)"/><span className="muted">백만 달러</span></div>
  {kind==='withdraw'&&p.asked>p.amount&&<p className="career-note">{`회수할 수 있는 구단 이익은 ${money(p.recoverable)}까지입니다.`}</p>}
  <div className="finance-breakdown" data-preview={kind}><span>본사 현금<b>{money(p.split.hq[0])} → {money(p.split.hq[1])}</b></span><span>구단 현금 · 지분 반영<b>{money(p.split.clubs[0])} → {money(p.split.clubs[1])}</b></span><span>약정 대기금<b>{money(p.split.reserve[0])} → {money(p.split.reserve[1])}</b></span><span>13주 뒤 본사 현금 · 기준 시나리오<b>{money(p.split.hq13[0])} → {money(p.split.hq13[1])}</b></span><span>지급 여력<b>{money(financeSnapshot(s).liquidity)} → {money(p.liquidity)}</b></span><span>차입금 · 다음 주 이자<b>{money(p.debt)} · {money(p.interest)}</b></span><span>부채 / 자산<b>{pct(financeSnapshot(s).debtRatio)} → {pct(p.debtRatio)}</b></span><span>지급 여력 소진 전망 · 기준 시나리오<b>{runwayText(p.runwayBefore)} → {runwayText(p.runwayAfter)}</b></span></div>
  <p className="fine-note">{BECOMES[p.split.becomes]}</p>
  {!p.affordable&&<p className="career-warning">현재 자금이나 차입 한도로는 실행할 수 없는 금액입니다.</p>}{p.risk&&<p className="career-warning">{RISKS[p.risk]}</p>}
 </section>;}

const GOALS:Record<string,string>={contend:'우승 도전',rebuild:'재건',growth:'성장',cash:'현금 창출'};
const VERDICTS:Record<string,string>={early:'평가 전',onTrack:'순항',mixed:'보통 수준',behind:'미달'};
const RISK_NOTES:Record<string,string>={concentration:'이 종목에 그룹 구단 가치의 절반 이상이 몰려 있습니다.',shortfall:'현금이 마이너스인 구단이 있습니다.',expiry:'26주 안에 끝나는 운영 계약이 있습니다.',seasonal:'수입의 절반 이상이 한 분기에 몰립니다. 비시즌 현금을 남겨 두세요.',loss:'주간 평균 손익이 적자입니다.'};
import {ticketExperiment,type Objective} from '@/lib/empire-outlook';
import {linkedOwnership} from '@/lib/enterprise';
function GoalReview({c,act,busy}:{c:State['clubs'][number];act:Act;busy:boolean}){
 const [goal,setGoal]=useState<Objective>(c.objective?.goal||'rebuild'),[weeks,setWeeks]=useState<13|26|52>(26);
 const m=c.mandate;
 return <details style={{width:'100%',padding:'8px 0'}}><summary>목표 협의 · 입장료 시뮬레이션</summary>
 {!m?.accepted&&<><select aria-label="우선 목표" value={goal} onChange={e=>setGoal(e.target.value as Objective)}>{OBJECTIVES.map(k=><option key={k} value={k}>{GOALS[k]}</option>)}</select>
 <select aria-label="기한" value={weeks} onChange={e=>setWeeks(Number(e.target.value) as 13|26|52)}>{[13,26,52].map(n=><option key={n} value={n}>{n}주</option>)}</select>
 <button disabled={busy} onClick={()=>act({type:'reviseGoal',id:c.id,value:goal,weeks})}>제안</button></>}
 {m&&<p>{GOALS[m.first.goal]} → {GOALS[m.revision.goal]} · {m.accepted?'기한 '+(m.revision.week+m.accepted)+'주차 · 분기 검토 '+(m.revision.week+13)+'주차':(['proposed','counter'] as const).map((a,i)=><button key={a} disabled={busy} onClick={()=>act({type:'reviseGoal',id:c.id,value:m.revision.goal,weeks:m.weeks as 13|26|52,accept:a})}>{i?'구단안':'본사안'} {i?m.counter:m.weeks}주 채택</button>)}</p>}
 {c.reviews?.map(x=><p key={x.revision.week}>{x.check?.week}주 · {GOALS[x.first.goal]} {x.check?.before}% → {GOALS[x.revision.goal]} {x.check?.after}% · 지원 증감 {money(x.check?.extra||0)}</p>)}
 <p>가격별 추정 · 최근 유료 경기 {ticketExperiment(c,0).n}건 · 관중 실적이 없으면 팬 수로 추산합니다.</p>
 {[-10,0,10].map(k=>{const t=ticketExperiment(c,k);return <p key={k}>{money(t.price)} · 관중 {t.next} → {t.later} · 입장 수입 {money(t.gate)} · 13경기 {money(t.quarter)}</p>;})}
 </details>;
}
export function SportReport({s,busy,act}:{s:State;busy:boolean;act:Act}){
 const r=sportReport(s),clubs=s.clubs.filter(c=>!linkedOwnership(s,c)&&r.rows.some(x=>x.sport===c.sport));if(!r.rows.length)return null;
 return <section className="panel padded mt" data-section="sport-report"><h2>종목별 경영 보고</h2><p className="muted mt">종목마다 투자한 돈, 돌아오는 속도, 몰린 위험을 비교합니다. 회수 기간은 투입액(인수 + 지원 − 회수)을 현재 주간 그룹 손익으로 나눈 값입니다. </p><p className="muted">{`종목 집중도 ${r.hhi} (10000이면 한 종목에 전부)`}</p>
  <div className="outlook-table"><table><thead><tr><th>종목</th><th>구단</th><th>투입액</th><th>평가액 비중</th><th>주간 그룹 손익</th><th>최근 52주</th><th>회수 기간</th><th>경영 목표</th><th>목표 달성도</th></tr></thead><tbody>{r.rows.map(x=><tr key={x.sport}><td>{SPORTS[x.sport]}</td><td>{x.clubs}</td><td>{money(x.invested+x.support-x.returned)}</td><td>{pct(x.share)}</td><td className={x.weekly<0?'negative':''}>{signed(x.weekly)}</td><td className={x.year<0?'negative':''}>{signed(x.year)}</td><td>{x.payback===null?'회수 불가':x.payback===0?'회수 완료':`${x.payback}주`}</td><td>{Object.keys(x.goals).length?OBJECTIVES.filter(g=>x.goals[g]).map(g=>`${GOALS[g]} ${x.goals[g]}`).join(' · '):'목표 없음'}</td><td>{x.progress===null?'평가 전':`${x.progress}%`}</td></tr>)}</tbody></table></div>
  {r.rows.filter(x=>x.risks.length).map(x=><p key={x.sport} className="fine-note"><b>{SPORTS[x.sport]}</b> · {x.risks.map(k=>RISK_NOTES[k]).join(' ')}</p>)}
  <h3 className="mt">구단별 경영 목표</h3><p className="muted">목표는 평가 기준만 정합니다. 경기 결과나 수입을 바꾸지 않으며, 정한 주부터의 변화로 평가합니다.</p>
  <div className="sale-list">{clubs.map(c=>{const v=objectiveReview(c,s.week);return <div key={c.id} className="support-row" data-objective={c.id}><small><b>{c.name}</b>{' · '+(v?[GOALS[v.goal],`${v.weeks}주째`,`달성도 ${v.progress}%`,VERDICTS[v.verdict]].join(' · '):'목표 없음')}</small><select disabled={busy||!!c.mandate?.accepted} value={c.objective?.goal||'none'} onChange={e=>act({type:'clubObjective',id:c.id,value:e.target.value as 'none'})} aria-label="경영 목표"><option value="none">목표 없음</option>{OBJECTIVES.map(g=><option key={g} value={g}>{GOALS[g]}</option>)}</select><GoalReview c={c} act={act} busy={busy}/></div>;})}</div>
 </section>;}

export function FinancePanel({s,busy,act,onReset}:{s:State;busy:boolean;act:Act;onReset:()=>void}){
 const b=financeSnapshot(s);
 return <><div className="overview-grid"><section className="panel padded"><h2>자본과 부채</h2><div className="finance-breakdown"><span>초기 납입자본<b>$160M</b></span><span>평가 자산 합계<b>{money(b.assets)}</b></span><span>차입금·부족 자금 합계<b>{money(b.liabilities)}</b></span><span>자기자본 · 자산 − 부채<b className={b.equity<0?'negative':''}>{money(b.equity)}</b></span><span>부채 / 자산<b>{pct(b.debtRatio)}</b></span><span>구단 보유 현금 · 지분 반영<b>{money(b.clubCash)}</b></span><span>구단 지원 필요액 · 책임 비율 반영<b>{money(b.clubShortfall)}</b></span><span>약정 대기금(이행 수령 전 지원 약정)<b>{money(b.escrow)}</b></span></div><p className="fine-note">차입은 자금과 부채를 함께 늘립니다. 인수·주식·사업 투자는 현금을 자산으로 바꾸며, 운영 손실은 자기자본을 줄입니다. 부채 정보가 없는 외부 연동 구단은 평가액을 제외하고 수령한 배당만 반영합니다.</p></section>
 <section className="panel padded"><h2>그룹 운영 대출</h2><strong className="large-number">{money(s.debt)} <small>/ {money(b.creditLimit)}</small></strong><p className="muted">한도는 자기자본의 50% + $20M, 최대 $500M입니다. 자본잠식 시와 재무 위기 단계에서는 신규 대출을 중단합니다. 기존 대출을 줄이거나 수익을 확보하면 차입 여력이 회복됩니다.</p><div className="finance-breakdown"><span>주간 이율 / 단순 연 환산<b>{(b.weeklyRate*100).toFixed(3)}% / {(b.weeklyRate*5200).toFixed(1)}%</b></span><span>다음 주 예상 이자<b>{money(b.interest)}</b></span><span>본사 주간 운영비<b>{money(100000+s.clubs.length*25000)}</b></span><span>최근 주간 순손익<b>{money(s.history.at(-1)?.profit||0)}</b></span></div><p className="muted">부채 비중 45%·65% 및 4주 이상 연속 적자에 따라 금리가 상승합니다. 구단 영업이익은 구단에 남으므로 필요한 금액을 경영실에서 회수하세요.</p><div className="row mt"><Button disabled={busy||!s.sandbox&&b.loanAmount<=0} onClick={()=>act({type:'loan'})}>{money(s.sandbox?20e6:b.loanAmount)} 차입</Button><Button variant="outline" disabled={busy||!s.debt||!s.sandbox&&s.cash<Math.min(s.debt,20e6)} onClick={()=>act({type:'repay'})}>최대 $20M 상환</Button></div></section></div>
 <StageRules s={s} busy={busy} act={act}/><GovernancePanel s={s} busy={busy} act={act}/>{!s.sandbox&&<OutlookPanel s={s}/>}<SportReport s={s} busy={busy} act={act}/>
 <section className="panel padded mt"><div className="row"><Button variant="outline" disabled={busy} onClick={onReset}>게임 초기화 · 새 게임</Button><span className="muted">현재 모드만 초기화합니다. 기존 매니저 세이브는 다시 연결할 수 있습니다.</span></div></section></>;
}
