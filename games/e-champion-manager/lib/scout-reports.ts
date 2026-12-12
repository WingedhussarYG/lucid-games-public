// Backlog SC-01 (observation reports + full-information setting) and SC-02 (report-based search, recommendation and
// judgement). Shared by the five club games; no imports. Copy to <game>/lib/scout-reports.ts.
//
// Rules
// - The true ability stays in the game state and is never changed by observing (no "observing raises ability").
// - A report is a stored record: observation day, scope, observer, observation count, the estimate ranges and a
//   confidence. Opening a report again never re-rolls it; only a NEW observation (a new call to observe()) changes it.
// - The error is deterministic: hash(seed, player, club, observation count). The same save gives the same report.
// - More observations and a better observer narrow the range; an old report keeps its numbers but shows its age.
// - In 'reports' mode every screen that ranks, prices or recommends players of OTHER clubs must use known(), which
//   returns the report estimate (or nothing) — never the true value. 'full' keeps the old complete-information play.

export type InfoMode='full'|'reports';
export type Scope='video'|'live'|'full';
export type Range=[number,number];
export type ScoutReport={player:string;club:string;observer:string;day:string;scope:Scope;n:number;
 current:Range;potential:Range;mid:{current:number;potential:number};confidence:number;
 attrs?:Record<string,Range>};
export type ReportBook={v:1;mode:InfoMode;reports:Record<string,ScoutReport>};
export type Truth={current:number;potential:number;attrs?:Record<string,number>};
export const SCOPE_LABEL:Record<Scope,string>={video:'영상 분석',live:'경기 관찰',full:'집중 관찰'};
export const SCOPE_DAYS:Record<Scope,number>={video:1,live:3,full:7};
export const MODE_LABEL:Record<InfoMode,string>={full:'완전 정보',reports:'관찰 보고서 기반'};
const SCOPE_WIDTH:Record<Scope,number>={video:16,live:11,full:7};

export const emptyReports=(mode:InfoMode='full'):ReportBook=>({v:1,mode,reports:{}});
const key=(club:string,player:string)=>club+'|'+player;
function hash(s:string){let h=2166136261;for(let i=0;i<s.length;i++){h^=s.charCodeAt(i);h=Math.imul(h,16777619);}return h>>>0;}
/** Deterministic noise in [-1, 1]. */
const noise=(s:string)=>hash(s)/4294967295*2-1;
const clamp=(n:number,a=1,b=100)=>Math.max(a,Math.min(b,n));
const r1=(n:number)=>Math.round(n*10)/10;

/** Width of the 80% range for a scope, observer skill (0-100) and number of observations. */
export function rangeWidth(scope:Scope,skill:number,n:number){return SCOPE_WIDTH[scope]*(1.25-clamp(skill,0,100)/200)/Math.sqrt(Math.max(1,n));}

/** Make (or refine) the report of `club` on `player`. Call only when an observation really happens. */
export function observe(book:ReportBook|undefined,i:{club:string;player:string;observer:string;skill:number;day:string;scope:Scope;seed:string|number},truth:Truth):ReportBook{
 const b:ReportBook=book?{...book,reports:{...book.reports}}:emptyReports('reports');
 const prev=b.reports[key(i.club,i.player)],n=(prev?.n||0)+(i.scope==='full'?3:i.scope==='live'?2:1);
 const scope:Scope=prev&&SCOPE_WIDTH[prev.scope]<SCOPE_WIDTH[i.scope]?prev.scope:i.scope,w=rangeWidth(scope,i.skill,n),tag=`${i.seed}|${i.club}|${i.player}|${n}`;
 // Bias shrinks with observations; it is the same for current and potential so the two stay consistent.
 const bias=noise(tag+'|b')*w*.6,spread=Math.max(1,w/2);
 const cur=clamp(truth.current+bias),pot=clamp(Math.max(cur,truth.potential+bias+noise(tag+'|p')*w*.4));
 const attrs=truth.attrs?Object.fromEntries(Object.entries(truth.attrs).map(([k,v])=>{const c=clamp(v+bias+noise(tag+'|'+k)*w*.5);return [k,[r1(clamp(c-spread*1.2)),r1(clamp(c+spread*1.2))] as Range];})):undefined;
 const report:ScoutReport={player:i.player,club:i.club,observer:i.observer,day:i.day,scope,n,
  current:[Math.round(clamp(cur-spread)),Math.round(clamp(cur+spread))],potential:[Math.round(clamp(pot-spread*1.3)),Math.round(clamp(pot+spread*1.3))],
  mid:{current:Math.round(cur),potential:Math.round(pot)},confidence:Math.round(clamp(100-w*4,5,98)),...(attrs?{attrs}:{})};
 b.reports[key(i.club,i.player)]=report;return b;
}
export const reportOf=(book:ReportBook|undefined,club:string,player:string)=>book?.reports[key(club,player)];
/** Age of a report in days and a display confidence that falls with age (the stored report is unchanged). */
export function reportAge(r:ScoutReport,today:string){const days=Math.max(0,Math.round((Date.parse(today)-Date.parse(r.day))/86400000));return {days,confidence:Math.round(r.confidence*Math.max(.4,1-days/730)),stale:days>180};}

export type Known={source:'true'|'report'|'none';current?:number;potential?:number;range?:Range;potentialRange?:Range;confidence?:number;day?:string};
/** What `club` knows about a player. Own players and 'full' mode give the true values; otherwise the report or nothing. */
export function known(book:ReportBook|undefined,club:string,p:{id:string;owner:string},truth:Truth):Known{
 if(!book||book.mode==='full'||p.owner===club)return {source:'true',current:truth.current,potential:truth.potential};
 const r=reportOf(book,club,p.id);if(!r)return {source:'none'};
 return {source:'report',current:r.mid.current,potential:r.mid.potential,range:r.current,potentialRange:r.potential,confidence:r.confidence,day:r.day};
}
/** Sort key built only from what is known: unknown players go last, then by estimate (current+potential weighting). */
export function knownScore(k:Known,weight={current:1,potential:0}){if(k.source==='none')return -Infinity;return (k.current||0)*weight.current+(k.potential||0)*weight.potential;}
/** Fair price range from a report: the game's valuation of the estimate, widened by the uncertainty. */
export function priceRange(k:Known,price:(rating:number)=>number):[number,number]|undefined{
 if(k.source==='none')return;if(k.source==='true'||!k.range)return [price(k.current!),price(k.current!)];
 return [price(k.range[0]),price(k.range[1])];
}
/** Recommendation from a report: 'sign' / 'monitor' / 'pass' against the role's current best, with the reason. */
export function recommend(k:Known,best:number):{verdict:'sign'|'monitor'|'pass'|'scout';reason:string}{
 if(k.source==='none')return {verdict:'scout',reason:'관찰 보고서가 없습니다.'};
 const lo=k.range?k.range[0]:k.current!,hi=k.range?k.range[1]:k.current!;
 if(lo>=best+2)return {verdict:'sign',reason:'낮게 봐도 현재 주전보다 낫습니다.'};
 if(hi>=best+2||(k.potential||0)>=best+5)return {verdict:'monitor',reason:'범위가 넓거나 성장 여지가 있어 추가 관찰이 필요합니다.'};
 return {verdict:'pass',reason:'높게 봐도 현재 주전을 넘기 어렵습니다.'};
}
export const VERDICT_LABEL={sign:'영입 추천',monitor:'추가 관찰',pass:'보류',scout:'관찰 필요'} as const;
