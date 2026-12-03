'use client';
import {useUiLocale} from '@/components/i18n/locale-provider';
import {Rocket,FlaskConical,Anvil,Shield,Landmark,ShoppingBag,Users,BriefcaseBusiness,Radar,ArrowRight} from 'lucide-react';
import type {Game,Action} from '@/lib/game';
import {supplyCost,crewHas} from '@/lib/game';
import type {Facility} from '@/lib/world';
import {ANTARCTIC_NAME,ANTARCTIC_DESCRIPTION,ANTARCTIC_STORY,ANTARCTIC_QUEST} from '@/lib/special-ports';
import {Dialog,DialogContent,DialogHeader,DialogTitle,DialogDescription} from '@/components/ui/dialog';
import {InvestmentPanel,CrewRefill} from './economy-panels';
import {GuildPanel} from './guild';
import {PortWorkButton} from './port-work';
import {ExplorationPanel} from './exploration';
import {provisionCapacity} from '@/lib/provisions';
// Same atlas cell, Lucide facilities and placement as Chronica Divina's human glacier surface.
const pins=[
 {icon:Rocket,x:21,y:69,name:'출항소',sub:'우주항',facility:'dock'},
 {icon:FlaskConical,x:63,y:33,name:'유적',sub:'유적 탐사국',facility:'ruins'},
 {icon:Anvil,x:83,y:60,name:'군수 공장',sub:'접근 불가'},
 {icon:Shield,x:48,y:17,name:'방어 사령부',sub:'접근 불가'},
 {icon:Landmark,x:43,y:47,name:'기지 본부',sub:'금지 구역',facility:'palace'},
 {icon:ShoppingBag,x:65,y:76,name:'교역소',sub:'성간 교역소',facility:'market'},
 {icon:Users,x:22,y:39,name:'여관·선술집',sub:'항성 라운지',facility:'inn'},
 {icon:BriefcaseBusiness,x:40,y:80,name:'공관·조합',sub:'행정 업무국',facility:'office'},
 {icon:Radar,x:79,y:34,name:'궤도 관제국',sub:'접근 불가'},
] as const;
type Props={s:Game;serverOffset:number;disabled:boolean;act:(a:Action)=>Promise<boolean|undefined>;onTab:(t:string)=>void;opened:Facility|null;onOpen:(f:Facility|null)=>void};
export function AntarcticFacilities({s,serverOffset,disabled,act,onTab,opened,onOpen}:Props){
 const {t:uiText,m:uiMessage,locale:uiLocale,n:uiName,f:uiFormat}=useUiLocale();const selected=pins.find(p=>'facility' in p&&p.facility===opened);return <><section className="city-panel antarctic-city"><header className="city-title"><div><span className="eyebrow">{uiText("집행 전단 · 남극")}</span><h1>{uiText(ANTARCTIC_NAME)}</h1><p className="antarctic-mystery">{uiText(ANTARCTIC_DESCRIPTION)}</p></div><button className="gold" onClick={()=>onTab('map')}>{uiText("항해도 ")}<ArrowRight size={18}/></button></header><div className="city-scroll"><div className="city-plan antarctic-plan"><div className="city-art" role="img" aria-label={uiText("신성 연대기 빙하 행성 인간 기지")} style={{backgroundImage:'url(/images/cities/regenerated-v2/chronica-glacier.webp)',backgroundSize:'cover',backgroundPosition:'0% 0%'}}/>{pins.map(p=>{const Icon=p.icon,active='facility' in p;return <button key={p.name} className={`antarctic-pin ${active?'':'dummy'}`} style={{left:`${p.x}%`,top:`${p.y}%`}} disabled={disabled||!active} onClick={()=>{'facility' in p&&onOpen(p.facility);}}><Icon size={22}/><b>{uiName(p.name)}</b><small>{uiText(p.sub)}</small></button>;})}</div></div><p className="antarctic-story">{uiText(ANTARCTIC_STORY)}</p></section><Dialog open={!!opened} onOpenChange={o=>{if(!o)onOpen(null);}}><DialogContent className="facility-dialog antarctic-dialog"><DialogHeader><DialogTitle>{uiText(selected?.name??'시설')} · {uiText(selected?.sub)}</DialogTitle><DialogDescription>{uiText("집행 전단 임시 주둔 기지 · 모든 제독의 모국어로 소통할 수 있습니다.")}</DialogDescription></DialogHeader>
{uiText(opened==='palace'&&<section className="base-commander"><Shield size={48}/><h2>{uiText("집행 전단 현지 사령관")}</h2><p className="notice">{uiText("집행 전단 소속만 입장 가능한 금지 구역입니다.")}</p><blockquote>{uiText("“한때 동맹이었던 이들에게 공격받아 이 행성에 불시착했습니다. 곧 떠날 테니 부디 이곳에 대해 발설하지 말아주시오.”")}</blockquote></section>)}
{uiText(opened==='office'&&<>{uiText(s.antarcticCharter&&!s.antarcticQuestDone&&<section className="notice"><h3>{uiText(ANTARCTIC_QUEST)}</h3><p>{uiText("발견 보고 보상 · 50,000 D · 집행 전단 평판 +250")}</p><button className="gold" disabled={disabled} onClick={()=>act({type:'antarcticClaim'})}>{uiText("행정 업무국에 발견 보고")}</button></section>)}<h3>{uiText("행정 업무 지원")}</h3><PortWorkButton s={s} serverOffset={serverOffset} disabled={disabled} act={act}/><GuildPanel s={s} disabled={disabled} act={act}/><InvestmentPanel s={s} disabled={disabled} act={act}/></>)}
{uiText(opened==='ruins'&&<ExplorationPanel s={s} serverOffset={serverOffset} disabled={disabled} act={act}/>)}
{uiText(opened==='market'&&<><p>{uiText("기지에 필요한 생선·육류와 금속 원자재를 거래합니다.")}</p><button className="gold" disabled={disabled} onClick={()=>{onOpen(null);onTab('trade');}}>{uiText("성간 교역소 이용")}</button></>)}
{uiText(opened==='inn'&&<><h3>{uiText("항성 라운지")}</h3><p>{uiText("임시 숙소와 식당입니다. 이곳에서는 항해사를 고용할 수 없습니다.")}</p><p>{uiMessage("숙박 · 1일 경과, 식량·식수 +15, {0}",[crewHas(s,4)?'선체 완전 회복':'내구도 +20'])}</p><div className="two-actions"><button disabled={disabled||s.gold<100} onClick={()=>act({type:'rest'})}>{uiText("숙박 · 100 D")}</button><button disabled={disabled||s.gold<250||s.morale>=100} onClick={()=>act({type:'banquet'})}>{uiText("회식 · 250 D")}</button></div></>)}
{uiText(opened==='dock'&&<><p>{uiText("보급과 선원 충원만 가능합니다. 선박 건조·수리 시설은 제공하지 않습니다.")}</p><CrewRefill s={s} disabled={disabled} act={act}/><p>{uiMessage("식량 {0}/{1} · 식수 {2}/{3}",[s.food,provisionCapacity(s),s.water,provisionCapacity(s)])}</p><button disabled={disabled||s.gold<supplyCost(s)||s.food>=provisionCapacity(s)&&s.water>=provisionCapacity(s)} onClick={()=>act({type:'supply'})}>{uiMessage("보급 충전 · {0} D",[supplyCost(s).toLocaleString(uiLocale)])}</button><button className="gold" onClick={()=>{onOpen(null);onTab('map');}}>{uiText("항해도 열기")}</button></>)}
</DialogContent></Dialog></>;}
