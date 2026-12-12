// BB-05: left/right splits, pinch-hit results and bullpen-role lines, taken only from the plate appearances and box
// lines the engine actually recorded, plus the review built from them. Nothing here is estimated: a split with few
// plate appearances is shown with a small-sample mark instead of being extrapolated.
import type {Game,Match,Player,Stats,BullpenRole,PlayerSplits} from './baseball-types';
import {facingHand} from './lineup-plan';
import {isPitcher} from './rules';

/** Per match and player: batting vs LHP (0-5) and RHP (6-11), pitching vs LHB (12-17) and RHB (18-23), pinch-hit (24-29); each [pa,ab,h,hr,bb,so]. */
const KEYS=['pa','ab','h','hr','bb','so'] as const,WIDTH=30;
export const SMALL_PA=30,SMALL_OUTS=30;
const line=(m:Match,id:string)=>{const s=m.split??={};return s[id]??=Array(WIDTH).fill(0);};
export type PaSnapshot={pa:number;ab:number;h:number;hr:number;bb:number;so:number};
export const snap=(s:Stats|undefined):PaSnapshot=>({pa:s?.pa||0,ab:s?.ab||0,h:s?.h||0,hr:s?.hr||0,bb:s?.bb||0,so:s?.so||0});
/** Called once per completed plate appearance with the batter's box line before and after it. */
export function notePlateAppearance(m:Match,batter:Player,pitcher:Player,before:PaSnapshot,after:PaSnapshot){
 const diff=KEYS.map(k=>after[k]-before[k]);if(!diff[0])return;
 const hand=facingHand(pitcher,batter),side=batter.bats==='S'?(hand==='L'?'R':'L'):batter.bats==='L'?'L':'R';
 const b=line(m,batter.id),p=line(m,pitcher.id),bo=hand==='L'?0:6,po=side==='L'?12:18;
 diff.forEach((v,i)=>{b[bo+i]+=v;p[po+i]+=v;});
 const ph=m.ph?.indexOf(batter.id)??-1;if(ph>=0){diff.forEach((v,i)=>{b[24+i]+=v;});m.ph!.splice(ph,1);}
}
const add=(into:number[]|undefined,from:number[],at:number,n:number)=>{if(!from.slice(at,at+n).some(Boolean))return into;const out=into?.length===n?into:Array(n).fill(0);for(let i=0;i<n;i++)out[i]+=from[at+i];return out;};
/** Folds one committed game into the player's season splits (called exactly once per game by commitResult). */
export function commitSplits(g:Game,m:Match,p:Player,year:number){
 const raw=m.split?.[p.id],role=m.relief?.find(r=>r.id===p.id)?.role,box=m.box[p.id];if(!raw&&!role)return;
 let s:PlayerSplits=p.splits?.year===year?p.splits:{year};
 if(raw){const b=add(s.b,raw,0,12),q=add(s.p,raw,12,12),ph=add(s.ph,raw,24,6);s={...s,...(b?{b}:{}),...(q?{p:q}:{}),...(ph?{ph}:{})};}
 if(role){const r={...(s.r||{})},old=r[role]||[0,0,0];r[role]=[old[0]+1,old[1]+(box?.outs||0),old[2]+(box?.er||0)];s={...s,r};}
 p.splits=s;
}
export type SplitLine={pa:number;ab:number;h:number;hr:number;bb:number;so:number;avg:number;obp:number;small:boolean};
export const splitLine=(a:number[]|undefined,at=0):SplitLine=>{const v=KEYS.map((_,i)=>a?.[at+i]||0),[pa,ab,h,hr,bb,so]=v;return {pa,ab,h,hr,bb,so,avg:ab?h/ab:0,obp:pa?(h+bb)/pa:0,small:pa<SMALL_PA};};
export const rate=(n:number)=>n.toFixed(3).replace(/^0/,'');
export type Review={batters:{p:Player;vsL:SplitLine;vsR:SplitLine;ph:SplitLine}[];relievers:{p:Player;role:BullpenRole;games:number;outs:number;er:number;era:number;small:boolean}[];notes:{kind:string;text:string;values:(string|number)[]}[]};
/** The review of how the club was used this season, with the evidence for each note. */
export function seasonReview(g:Game,team:string):Review{
 const ps=g.players.filter(p=>p.team===team&&p.splits?.year===g.year);
 const batters=ps.filter(p=>!isPitcher(p)&&p.splits?.b).map(p=>({p,vsL:splitLine(p.splits!.b,0),vsR:splitLine(p.splits!.b,6),ph:splitLine(p.splits!.ph)})).sort((a,b)=>b.vsL.pa+b.vsR.pa-a.vsL.pa-a.vsR.pa);
 const relievers=ps.flatMap(p=>Object.entries(p.splits?.r||{}).map(([role,[games,outs,er]])=>({p,role:role as BullpenRole,games,outs,er,era:outs?er*27/outs:0,small:outs<SMALL_OUTS}))).sort((a,b)=>b.games-a.games);
 const notes:Review['notes']=[];
 for(const b of batters){if(b.vsL.small||b.vsR.small)continue;const gap=b.vsR.obp-b.vsL.obp;
  if(gap>=.06)notes.push({kind:'platoon-left',text:'{0} · 좌투수 상대 출루율 {1} ({2}타석) / 우투수 상대 {3} ({4}타석) · 좌완 선발 상대 라인업에서 제외를 검토할 근거',values:[b.p.name,rate(b.vsL.obp),b.vsL.pa,rate(b.vsR.obp),b.vsR.pa]});
  else if(gap<=-.06)notes.push({kind:'platoon-right',text:'{0} · 좌투수 상대 출루율 {1} ({2}타석) / 우투수 상대 {3} ({4}타석) · 좌완 선발 상대 기용을 늘릴 근거',values:[b.p.name,rate(b.vsL.obp),b.vsL.pa,rate(b.vsR.obp),b.vsR.pa]});}
 const ph=batters.reduce((n,b)=>({pa:n.pa+b.ph.pa,h:n.h+b.ph.h,bb:n.bb+b.ph.bb}),{pa:0,h:0,bb:0});
 if(ph.pa)notes.push({kind:'pinch',text:ph.pa<SMALL_PA?'대타 {0}타석 · 안타 {1} · 볼넷 {2} · 표본이 작아 판단을 미룹니다':'대타 {0}타석 · 안타 {1} · 볼넷 {2} · 출루율 {3}',values:[ph.pa,ph.h,ph.bb,rate(ph.pa?(ph.h+ph.bb)/ph.pa:0)]});
 for(const r of relievers.filter(r=>r.role==='closer'||r.role==='setup')){
  if(r.small)continue;if(r.era>=5)notes.push({kind:'pen',text:'{0} · {1} {2}경기 평균자책 {3} · 역할 조정을 검토할 근거',values:[r.p.name,r.role==='closer'?'마무리':'셋업',r.games,r.era.toFixed(2)]});
 }
 return {batters,relievers,notes};
}
