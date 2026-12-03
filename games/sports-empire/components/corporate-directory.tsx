'use client';
import {localiseText} from './language-provider';
import {CORPORATIONS,CORPORATE_REGIONS,CORPORATE_SECTORS,CORPORATE_NATIONS,CORPORATE_PERSONALITIES,type Corporation} from '@/lib/corporations';
import {ALLIANCE_TYPES} from '@/lib/enterprise';
import {money,SPORTS,type Sport} from '@/lib/empire-game';

export type CorporateFilter={region:string;nation:string;sector:string;personality:string;query:string};
export const defaultCorporateFilter:CorporateFilter={region:'all',nation:'all',sector:'all',personality:'all',query:''};
export function filterCorporations(filter:CorporateFilter){const q=filter.query.trim().toLocaleLowerCase();return CORPORATIONS.filter(c=>(filter.region==='all'||c.region===filter.region)&&(filter.nation==='all'||c.nation===filter.nation)&&(filter.sector==='all'||c.sectors.includes(filter.sector)||c.sector===filter.sector)&&(filter.personality==='all'||c.personality===filter.personality)&&[c.name,c.owner,c.motif,c.specialty,CORPORATE_NATIONS[c.nation]].join(' ').toLocaleLowerCase().includes(q));}
export function CorporateFilters({value,onChange,count}:{value:CorporateFilter;onChange:(v:CorporateFilter)=>void;count:number}){
 const countries=[...new Set(CORPORATIONS.filter(c=>value.region==='all'||c.region===value.region).map(c=>c.nation))];
 const set=(key:keyof CorporateFilter,next:string)=>onChange({...value,[key]:next,...(key==='region'?{nation:'all'}:{})});
 return <section className="panel padded mb-4" aria-label="기업 검색과 분류"><div className="enterprise-toolbar">
  <label>기업·인물 검색<input value={value.query} onChange={e=>set('query',e.target.value)} placeholder="기업명·소유주·사업 분야"/></label>
  <label>지역<select value={value.region} onChange={e=>set('region',e.target.value)}><option value="all">모든 지역</option>{Object.entries(CORPORATE_REGIONS).map(([key,label])=><option key={key} value={key}>{label}</option>)}</select></label>
  <label>국가<select value={value.nation} onChange={e=>set('nation',e.target.value)}><option value="all">모든 국가</option>{countries.map(key=><option key={key} value={key}>{CORPORATE_NATIONS[key]}</option>)}</select></label>
  <label>진출 업종<select value={value.sector} onChange={e=>set('sector',e.target.value)}><option value="all">모든 업종</option>{Object.entries(CORPORATE_SECTORS).map(([key,label])=><option key={key} value={key}>{label}</option>)}</select></label>
  <label>AI 성향<select value={value.personality} onChange={e=>set('personality',e.target.value)}><option value="all">모든 성향</option>{Object.entries(CORPORATE_PERSONALITIES).map(([key,p])=><option key={key} value={key}>{localiseText(p.name)}</option>)}</select></label>
 </div><p aria-live="polite">표시 기업 {count} / {CORPORATIONS.length}개</p><p className="small">독자 창작 가상 기업입니다. 기업명·소유주·재무 수치·AI 성향은 게임 설정이며, 성향은 국적과 별개로 기업마다 다릅니다.</p>{!count&&<p>조건에 맞는 기업이 없습니다. 검색어나 필터를 변경하세요.</p>}</section>;
}
export function CorporateIdentity({company:c,price}:{company:Corporation;price:number}){
 const p=CORPORATE_PERSONALITIES[c.personality];
 return <><p>{CORPORATE_NATIONS[c.nation]} · {CORPORATE_SECTORS[c.sector]} · 규모 {c.scale}/5</p><span className="badge">{localiseText(p.name)}</span><p>{c.specialty}</p><details className="my-3 text-sm"><summary className="cursor-pointer">기업 데이터·AI 성향</summary><p className="mt-2">{c.motif}</p><p>{p.description}</p><dl>
 <div><dt>소유주</dt><dd>{c.owner}</dd></div><div><dt>연간 기준 매출</dt><dd>{money(c.annualRevenue)}</dd></div><div><dt>기준 영업이익률</dt><dd>{(c.operatingMargin*100).toFixed(1)}%</dd></div><div><dt>시가총액</dt><dd>{money(c.marketCap*price/c.initialPrice)}</dd></div><div><dt>연 배당률</dt><dd>{(c.dividend*100).toFixed(1)}%</dd></div><div><dt>주가 변동 성향</dt><dd>{c.volatility>=.06?'높음':c.volatility<=.035?'낮음':'보통'}</dd></div><div><dt>초기 자본 대비 현금 유보 목표</dt><dd>{Math.round(c.reserve*100)}%</dd></div>
 </dl><p>주요 활동 시장: {c.markets.map(n=>CORPORATE_NATIONS[n]||n).join(' · ')}</p><p>선호 종목: {c.sports.map(s=>SPORTS[s as Sport]||s).join(' · ')}</p><p>특화 제휴: {ALLIANCE_TYPES.find(a=>a.id===c.preferredAlliance)?.name} · 기준 매출 +{Math.round(c.dealBonus*100)}%. 플레이어 국적이 활동 시장에 포함되면 +4%가 추가됩니다.</p></details></>;
}
