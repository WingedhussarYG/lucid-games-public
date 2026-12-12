'use client';
// Draft and between-set tools of the match room (ES-03 role assignment, ES-05 AI reasons, ES-07 set review).
import {localiseText} from './language-provider';
import {ROLES,ROLE_NAMES,hero} from '@/lib/heroes';
import {HeroIcon} from './game-ui';
import {pickRoles,assignRole,canPlay,draftErrors,masteryOf,setReview,failurePoint,execution} from '@/lib/draft-plan';
import {clone} from '@/lib/engine';
import type {Battle,GameState,Player,Role,Tactics} from '@/lib/types';
import {toast} from 'sonner';
import './draft-tools.css';

const STYLE:Record<Tactics['style'],string>={balanced:'균형',aggressive:'초반 압박',scaling:'후반 성장',split:'사이드 운영'};
const MOMENT:Record<string,string>={fight:'한타 패배',warden:'오브젝트 내줌',titan:'대형 오브젝트 내줌'};
const name=(id?:string)=>id?localiseText(hero(id)?.name||id):'';
const mmss=(t:number)=>Math.floor(t/60)+':'+String(t%60).padStart(2,'0');

/** One side of the draft in role order. On the user's side each champion can be moved to another role it can play;
 * a champion already on that role takes the vacated one. */
export function DraftSide({game,battle,side,players,editable,setBattle}:{game:GameState;battle:Battle;side:number;players:Player[];editable:boolean;setBattle:(b:Battle)=>void}){
 const picks=side===0?battle.draft.home:battle.draft.away,roles=pickRoles(battle,side),relaxed=!!battle.draft.relaxed?.[side];
 const move=(index:number,role:Role)=>{try{const b=clone(battle);assignRole(b,side,index,role);setBattle(b);}catch(e){toast.error(localiseText((e as Error).message));}};
 return <div className="draft-roles" data-draft-side={side}>{ROLES.map(r=>{const i=roles.indexOf(r),h=i>=0?picks[i]:undefined,p=players.find(x=>x.role===r);const fit=h?hero(h):null;
  return <div className="draft-player" key={r} data-role={r}><HeroIcon id={h as string} size={48}/><div><small>{r} · {p?.handle}{h&&<span className="draft-order">{i+1}픽</span>}</small><strong>{h?name(h):'선택 대기'}</strong>
   {h&&p&&<small className="draft-mastery" data-mastery={Math.round(masteryOf(game,p,h))}><span>숙련 {Math.round(masteryOf(game,p,h))}</span>{fit&&fit.role!==r&&<span className="draft-offrole">{canPlay(fit,r)?'보조 포지션':'대체 배정'}</span>}</small>}
   {editable&&h&&battle.phase==='draft'&&<label className="draft-move"><span>포지션</span><select aria-label="포지션 바꾸기" value={r} onChange={e=>move(i,e.target.value as Role)}>{ROLES.filter(x=>x===r||relaxed||canPlay(fit!,x)).map(x=><option key={x} value={x}>{x} · {localiseText(ROLE_NAMES[x])}</option>)}</select></label>}
  </div></div>;})}</div>;
}
/** Why the AI (opponent or the user's coach) picked or banned each champion; built from the same scores. */
export function DraftNotes({battle,side,title}:{battle:Battle;side:number;title:string}){
 const notes=(battle.draft.notes||[]).filter(n=>n.side===side).slice(-5).reverse();
 const adjust=battle.adjust?.[side]||[];
 if(!notes.length&&!adjust.length)return null;
 return <div className="draft-notes" data-draft-notes={side}><h4>{title}</h4>
  {adjust.length>0&&<div className="draft-adjust"><b>세트 간 수정</b><ul>{adjust.map(w=><li key={w}>{w}</li>)}</ul></div>}
  {notes.map(n=><div key={n.step} className="draft-note"><b><span>{n.type==='ban'?'금지':'선택'}</span> <span translate="no">{name(n.hero)}{n.role?' ('+n.role+')':''}</span></b><ul>{n.why.map(w=><li key={w}>{w}</li>)}</ul></div>)}</div>;
}
/** Problems that keep the set from starting (final five roles, fearless). */
export function DraftProblems({battle}:{battle:Battle}){if(battle.draft.step<20)return null;const e=draftErrors(battle);return e.length?<div className="draft-problems" role="alert">{e.map(x=><p key={x}>{x}</p>)}</div>:null;}

/** Between sets: what the plan was, how it went (from the recorded counts) and where the set was lost; the user can
 * change the plan for the next set. Owner-mode careers leave the change to the coach. */
export function SetReviewPanel({battle,mySide,auto,setBattle}:{battle:Battle;mySide:number;auto:boolean;setBattle:(b:Battle)=>void}){
 const last=battle.games[battle.games.length-1];const r=last?.review||(battle.ops?setReview(battle):null);if(!r)return null;
 const e=execution(r,mySide),fail=failurePoint(r,mySide),won=last?.winner===mySide,t=battle.tactics[mySide];
 const set=(fn:(t:Tactics)=>void)=>{const b=clone(battle);fn(b.tactics[mySide]);setBattle(b);};
 return <div className="set-review" data-set-review={battle.games.length}><h4>세트 복기</h4>
  <p><b>계획</b> <span>{STYLE[r.plan[mySide]]}</span> · <span>상대 {STYLE[r.plan[1-mySide]]}</span></p>
  <p><b>실행</b> <span>시야 장악 {e.vision}%</span> · <span>합류 선점 {e.joins}%</span> · <span>한타 승리 {e.fights}%</span> · <span>시야 비용 {r.spent[mySide]}</span></p>
  {fail?<p data-failure-minute={fail.minute}><b>실패 지점</b> <span>{fail.minute}분부터 골드 열세가 굳어졌습니다</span>{fail.moments.slice(0,3).map(m=><span key={m.t+m.kind} className="review-moment"><time>{mmss(m.t)}</time> <span>{MOMENT[m.kind]||m.kind}</span></span>)}</p>:<p><b>실패 지점</b> <span>{won?'끝까지 골드 우위를 지켰습니다':'뚜렷한 열세 구간 없이 마무리 단계에서 밀렸습니다'}</span></p>}
  {auto?<p className="muted">다음 세트 계획은 코치가 복기 결과로 정합니다.</p>:battle.phase==='result'&&<div className="set-adjust"><b>다음 세트 계획</b>
   <label><span>운영 스타일</span><select aria-label="다음 세트 운영 스타일" value={t.style} onChange={ev=>set(x=>{x.style=ev.target.value as Tactics['style'];})}>{(Object.keys(STYLE) as Tactics['style'][]).map(k=><option key={k} value={k}>{localiseText(STYLE[k])}</option>)}</select></label>
   <label><span>시야 투자</span><select aria-label="다음 세트 시야 투자" value={String(t.vision)} onChange={ev=>set(x=>{x.vision=Number(ev.target.value);})}>{[...new Set([40,55,70,85,t.vision])].sort((a,b)=>a-b).map(v=><option key={v} value={v}>{v}%</option>)}</select></label>
   <label><span>합류 속도</span><select aria-label="다음 세트 합류 속도" value={String(t.tempo)} onChange={ev=>set(x=>{x.tempo=Number(ev.target.value);})}>{[...new Set([35,50,65,80,t.tempo])].sort((a,b)=>a-b).map(v=><option key={v} value={v}>{v}</option>)}</select></label>
  </div>}
 </div>;
}
