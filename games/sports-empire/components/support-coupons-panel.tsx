'use client';
import {useState} from 'react';
import {Button} from './ui/button';
import {Input} from './ui/input';
import {money,type State,type Action,type Link} from '@/lib/empire-game';
import {GAMES} from '@/lib/empire-protocol';
import {couponQuote,facilityChoices,COUPON_RULES,type Coupon,type CouponPurpose} from '@/lib/support-coupons';
import {couponEscrow} from '@/lib/empire-finance';
import {supportAllocation} from '@/lib/empire-outlook';

type Act=(a:Action)=>void;
const PURPOSES:[CouponPurpose,string,string][]=[['capital','구단주 출자','구단 게임이 구단주 투자금으로 한 번에 반영합니다.'],['sponsor','계열사 스폰서 계약','여러 해에 걸쳐 해마다 같은 금액이 스폰서 수입으로 들어갑니다.'],['facility','시설 건설 지원','경기장·훈련장·유소년 시설 건설비로만 쓰입니다.']];
const STATUS:Record<string,string>={pending:'수령 대기',claimed:'수령 완료',declined:'수령 거절 · 환불',expired:'기한 만료 · 환불',refunded:'회수 · 환불'};
const REASONS:Record<string,string>={cancelled:'발행 취소',unlinked:'연결 해제',crisis:'채권단 회수',declined:'구단 게임에서 거절',expired:'52주 경과'};
const ALLOC:Record<string,string>={flagged:'연결 확인 전까지 일시 중지',off:'지원 끔',coupon:'이번 시즌은 쿠폰으로 지원',paid:'이번 시즌 지급 완료',crisis:'재무 경고·위기 단계라 지원 정지',streak:'2시즌 연속 흑자 미달',reserve:'현금 보유 기준 미달',profit:'최근 1년 손익이 흑자가 아님',cap:'구단별 상한(원본 잔고의 20%)까지 배정',share:'지원 재원을 대상 구단 수로 나눈 몫'};
const FRESH:Record<string,string>={fresh:'최신',aging:'1주 이상 지남',stale:'30일 이상 지남',flagged:'확인 필요',unknown:'날짜 없음'};
const FACILITY:Record<string,string>={stadium:'경기장',training:'훈련장',youth:'유소년 시설'};
const gameName=(id:string)=>GAMES.find(g=>g.id===id)?.name||id;
const cur=(c:{currency:string;amount:number})=>c.currency+' '+c.amount.toLocaleString('en-US');

function IssueRow({s,l,busy,act}:{s:State;l:Link;busy:boolean;act:Act}){
 const q=couponQuote(s,l),[purpose,setPurpose]=useState<CouponPurpose>('capital'),[amount,setAmount]=useState(''),[years,setYears]=useState(3),keys=facilityChoices(l),[facility,setFacility]=useState(keys[0]);
 const value=amount.trim()?Math.round(Number(amount)*1e6):q.max,valid=!q.why&&Number.isSafeInteger(value)&&value>=COUPON_RULES.minAmount&&value<=q.max;
 return <div className="coupon-issue" data-coupon-issue={l.id}><div><b>{l.snapshot.name}</b><small>{`${gameName(l.game)} · 슬롯 ${l.snapshot.slot} · 발행 상한 ${money(q.max)}`}</small>{q.why?<p className="career-warning">{q.why}</p>:<p className="career-note">{PURPOSES.find(p=>p[0]===purpose)![2]}</p>}</div>
  <div className="row"><select disabled={busy||!!q.why} value={purpose} onChange={e=>setPurpose(e.target.value as CouponPurpose)} aria-label="지원 용도">{PURPOSES.map(([id,label])=><option key={id} value={id}>{label}</option>)}</select>
   {purpose==='sponsor'&&<select disabled={busy||!!q.why} value={years} onChange={e=>setYears(Number(e.target.value))} aria-label="계약 기간">{COUPON_RULES.sponsorYears.map(y=><option key={y} value={y}>{y}년 분할</option>)}</select>}
   {purpose==='facility'&&<select disabled={busy||!!q.why} value={facility} onChange={e=>setFacility(e.target.value)} aria-label="지원 시설">{keys.map(k=><option key={k} value={k}>{FACILITY[k]||k}</option>)}</select>}
   <Input type="number" min={0.1} step={0.1} disabled={busy||!!q.why} value={amount} placeholder={(q.max/1e6).toFixed(1)} onChange={e=>setAmount(e.target.value)} aria-label="금액 (백만)"/>
   <Button disabled={busy||!valid} onClick={()=>act({type:'coupon',command:'issue',id:l.id,purpose,amount:value,...(purpose==='sponsor'?{years}:{}),...(purpose==='facility'?{facilityKey:facility}:{})})}>쿠폰 발행</Button></div></div>;}
function CouponRow({c,busy,act,week}:{c:Coupon;busy:boolean;act:Act;week:number}){
 const parts=[gameName(c.game),PURPOSES.find(p=>p[0]===c.purpose)?.[1]||'',c.years?c.years+'년 분할':'',c.facilityKey?FACILITY[c.facilityKey]||c.facilityKey:'',cur(c),'W'+c.issuedWeek+' 발행',STATUS[c.status],c.status==='pending'?'만료까지 '+Math.max(0,c.expiresWeek-week)+'주':c.se?.reason?REASONS[c.se.reason]:''].filter(Boolean);
 return <div className="support-row" data-coupon={c.id} data-status={c.status}><small><b>{c.clubName}</b> {parts.join(' · ')}</small>{c.status==='pending'&&<Button variant="outline" disabled={busy} onClick={()=>act({type:'coupon',command:'cancel',id:c.id})}>발행 취소</Button>}</div>;}
// SE-04: why each linked club gets what it gets from the internal support, and which save (date, revision) it was computed from.
export function SupportAllocationPanel({s}:{s:State}){const al=supportAllocation(s);return <section className="panel mt" data-section="support-allocation"><div className="panel-heading"><h2>내부 지원 배분과 스냅샷 신선도</h2><span className="badge">스포츠 엠파이어 내부 장부</span></div>
  <p className="career-note">자동 지원은 스포츠 엠파이어 장부 안에서만 계산됩니다. 구단별 배정액과 그 이유, 그리고 계산에 쓰는 원본 세이브 정보가 언제 것인지 보여 줍니다.</p>
  <div className="outlook-table padded-table"><table><thead><tr><th>구단</th><th>이번 시즌 배정</th><th>배정 이유</th><th>효율</th><th>세이브 시점</th><th>가져온 날</th><th>판본</th></tr></thead><tbody>{al.rows.map(r=><tr key={r.id} data-fresh={r.fresh.level}><td><b>{r.name}</b></td><td>{money(r.amount)}</td><td>{ALLOC[r.reason]}</td><td>{(r.efficiency*100).toFixed(0)}%</td><td className={r.fresh.level==='stale'||r.fresh.level==='flagged'?'negative':''}>{[r.fresh.day||'—',FRESH[r.fresh.level],r.fresh.age!==null?`${r.fresh.age}일 전 저장`:''].filter(Boolean).join(' · ')}</td><td>{r.fresh.syncAge===null?'—':r.fresh.syncAge===0?'오늘':`${r.fresh.syncAge}일 전`}</td><td>{r.fresh.revision} · {r.fresh.origin==='file'?'파일':r.fresh.origin==='device'?'기기 세이브':'이전 연결'}</td></tr>)}</tbody></table></div>
  <p className="career-note">30일 이상 지난 정보는 원본 게임에서 저장하거나 새 통합 세이브 파일을 가져오면 갱신됩니다. 오래된 정보는 구단별 상한(원본 잔고 기준) 계산에 그대로 쓰입니다.</p></section>;}
export function SupportCouponPanel({s,busy,act}:{s:State;busy:boolean;act:Act}){
 if(!s.links.length)return null;const list=s.coupons?.list||[];
 return <><section className="panel mt" data-section="support-coupons"><div className="panel-heading"><h2>지원 쿠폰</h2><span className="badge">{`지원 대기금 ${money(couponEscrow(s))}`}</span></div>
  <p className="career-note">쿠폰은 실제 구단 게임에 돈이 들어가는 지원입니다. 발행하면 금액이 그룹 현금에서 지원 대기금으로 빠지고, 구단 게임에서 수령하면 그 게임이 자기 세이브에 반영합니다. 52주 안에 수령하지 않거나 거절하면 환불됩니다. 발행 조건은 내부 지원과 같고(2시즌 연속 흑자, 현금 6개월분 보유), 구단마다 시즌에 한 번이며, 쿠폰을 발행한 시즌에는 내부 자동 지원이 나가지 않습니다.</p>
  <p className="career-warning">발행한 쿠폰은 연결된 구단 게임의 구단주 화면 '모기업 지원'에서 수령하거나 거절합니다. 수령하기 전까지는 대기 상태로 남으며 언제든 발행을 취소해 환불받을 수 있습니다. 취소해도 같은 시즌에는 다시 발행할 수 없습니다.</p>
  {s.links.map(l=><IssueRow key={l.id} s={s} l={l} busy={busy} act={act}/>)}
  <div className="coupon-list">{list.length?list.map(c=><CouponRow key={c.id} c={c} busy={busy} act={act} week={s.week}/>):<p className="career-note">발행한 쿠폰이 없습니다.</p>}</div></section><SupportAllocationPanel s={s}/></>;
}
