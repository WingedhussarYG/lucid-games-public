'use client';
import {useUiLocale,rawUiText} from '@/components/i18n/locale-provider';
import {Fragment,useEffect,useState} from 'react';
import {Compass,Check,BookOpen,MapPin,Timer,Crown,ExternalLink,Mountain,Landmark as LandmarkIcon} from 'lucide-react';
import {Progress} from '@/components/ui/progress';
import type {Game,Action} from '@/lib/game';
import {explorationQuote} from '@/lib/exploration';
import {catalogLandmarks} from '@/lib/discovery-catalog';
import {landmarks,type Landmark} from '@/lib/landmarks';
import {landmarkImage} from '@/lib/landmark-art';
import {ports} from '@/lib/world';
import {dualName} from '@/lib/place-names';
const fmt=(n:number)=>n.toLocaleString('ko-KR');
export function LandmarkArt({landmark,uncovered=true,lazy=false}:{landmark:Landmark;uncovered?:boolean;lazy?:boolean}){
 const {t:uiText,n:uiName,f:uiFormat,locale:uiLocale,number:fmt}=useUiLocale();
 const image=landmarkImage(landmark.id);
 if(image)return <img className={`landmark-art landmark-illustration ${uncovered?'':'unexplored'}`} src={image} alt={uiFormat("{0} 창작 일러스트",[landmark.name])} width={1200} height={800} loading={lazy?'lazy':'eager'} decoding="async" draggable={false}/>;
 const index=landmark.illustration,cell=index%12;
 if(index>=36){const Icon=landmark.kind!=='자연 명소'?LandmarkIcon:Mountain;return <div role="img" aria-label={uiFormat("{0} 탐사 표지",[landmark.name])} className={`landmark-art landmark-emblem ${uncovered?'':'unexplored'}`}><Icon size={72}/><span>{uiText(landmark.kind)}</span></div>;}
 return <div role="img" aria-label={uiFormat("{0} 창작 일러스트",[landmark.name])} className={`landmark-art ${uncovered?'':'unexplored'}`} style={{backgroundImage:`url(/landmarks-${Math.floor(index/12)+1}.webp)`,backgroundSize:'400% 300%',backgroundPosition:`${cell%4/3*100}% ${Math.floor(cell/4)/2*100}%`}}/>;
}
export function ExplorationPanel({s,serverOffset,disabled,act}:{s:Game;serverOffset:number;disabled:boolean;act:(a:Action)=>Promise<boolean|undefined>}){
 const {t:uiText,m:uiMessage,number:fmt,n:uiName,f:uiFormat,locale:uiLocale}=useUiLocale();
 const [time,setTime]=useState(Date.now()),[selection,setSelection]=useState<string>();
 useEffect(()=>{if(!s.exploration)return;setTime(Date.now());const timer=setInterval(()=>setTime(Date.now()),200);return()=>clearInterval(timer);},[s.exploration?.id]);
 const e=s.exploration,local=landmarks.filter(l=>l.portName===ports[s.port].name),selected=e?.landmarkId||(local.some(l=>l.id===selection)?selection:s.lastExploration?.port===s.port&&local.some(l=>l.id===s.lastExploration?.landmarkId)?s.lastExploration.landmarkId:undefined),q=explorationQuote(s,selected),result=s.lastExploration?.landmarkId===q?.landmark.id?s.lastExploration:null;
 if(!q)return <p className="notice">{uiText("이 항구에는 등록된 탐사지가 없습니다. 항해도의 시설 검색에서 ‘유적’을 선택해 탐사 항구를 찾으세요.")}</p>;
 const found=s.landmarkFinds.includes(q.landmark.id),now=time+serverOffset,percent=e?Math.min(100,Math.max(0,(now-e.startedAt)/(e.endsAt-e.startedAt)*100)):found?100:0,remaining=e?Math.max(0,Math.ceil((e.endsAt-now)/1000)):q.seconds;
 const stats=e??q,home=e?e.homePort===undefined?null:ports[e.homePort]:q.home,homeNation=e?e.homeNation:q.homeNation;
 return <section className={`exploration-panel ${found?'discovery-complete':''}`} aria-label={uiText("유적 탐사")}>
  {uiText(local.length>1&&<label className="landmark-picker">{uiText("탐사할 명소")}<select aria-label={uiText("탐사할 명소")} value={q.landmark.id} disabled={!!e} onChange={event=>setSelection(event.target.value)}>{local.map(l=><option key={l.id} value={l.id}>{uiName(l.name)}{uiText(s.landmarkFinds.includes(l.id)?' · 발견 완료':'')}</option>)}</select></label>)}<div className="exploration-scene"><LandmarkArt landmark={q.landmark} uncovered={found}/><div className="discovery-caption"><span>{uiText(found?'발견 기록':e?'탐사대 조사 중':'현지의 소문')}</span><h2>{uiName(q.landmark.name)}</h2><p>{uiText(q.landmark.id==='vinson'?'남극':dualName(ports[s.port]))} · {uiText(q.landmark.kind)}</p></div>{uiText(found&&<span className="discovery-seal"><Check size={18}/>{uiText("발견")}</span>)}</div>
  <div className="exploration-content"><div className="exploration-location"><MapPin size={16}/><span>{uiMessage("난도 {0}/5 · {1}°, {2}°",[q.landmark.difficulty,q.landmark.lat.toFixed(2),q.landmark.lon.toFixed(2)])}</span></div><p>{uiText(q.landmark.description)}</p>
   {uiText(!found&&<><div className="exploration-chance"><span>{uiText("예상 성공률")}<strong>{uiText((stats.chance*100).toFixed(1))}<small>%</small></strong></span><span>{uiText("예상 실패율")}<strong>{uiText(((1-stats.chance)*100).toFixed(1))}<small>%</small></strong></span></div><dl className="exploration-stats"><div><dt><Compass size={15}/>{uiText("탐사력")}</dt><dd>{uiText(stats.exploration)}/100</dd></div><div><dt><BookOpen size={15}/>{uiText("지식")}</dt><dd>{uiText(stats.knowledge)}/100</dd></div><div><dt><Crown size={15}/>{uiText("선단 본국 거리")}</dt><dd>{uiText(fmt(stats.distanceKm))}{uiText(" km")}</dd></div></dl><p className="exploration-guidance">{uiText(home?<>{uiMessage("선단 국적 {0}의 중심도시 {1}에서 유적까지 멀어질수록 성공률이 낮아집니다.",[homeNation,home.name])}</>:<>{uiText("기존 탐사는 시작 당시 저장된 거리 보정을 유지합니다. 새 탐사부터 선단 국적의 중심도시를 기준으로 계산합니다.")}</>)}{uiText(" 독립 국적은 제노바를 기준으로 합니다. 탐사 중 국적을 변경해도 진행 중 판정은 바뀌지 않습니다. 측량사·망원경은 탐사력을, 도서관 연구는 지식을 보완합니다.")}</p></>)}
   {uiText(e?<div className="exploration-progress"><div><strong><Compass size={18}/>{uiText("탐사 게이지")}</strong><b>{uiText(Math.floor(percent))}%</b></div><Progress value={percent} aria-label={uiText("유적 탐사 진행률")}/><p><Timer size={15}/>{uiText(remaining?`${remaining}초 후 조사 완료`:'조사 완료 · 결과를 확인하고 있습니다.')}</p><small>{uiText("화면을 닫아도 탐사는 계속됩니다. 결과는 한 번만 판정됩니다.")}</small></div>:result?<div className={`exploration-result ${result.success?'success':'failure'}`} role="status"><strong>{uiText(result.success?<><Check size={19}/>{uiMessage("{0} 발견!",[q.landmark.name])}</>:<><Compass size={19}/>{uiText("탐사 실패")}</>)}</strong><p>{uiText(result.success?`${fmt(result.gold)} D · 경험치 ${result.xp} 획득. 발견물 도감에 기록했습니다.`:'현장 조사에 필요한 단서를 확보하지 못했습니다. 보급품을 준비하거나 탐사력·지식을 높여 다시 도전하세요.')}</p></div>:found?<p className="notice">{uiText("이미 조사한 명소입니다. 기존 발견 기록이 보존되었습니다.")}</p>:null)}
   {uiText(!found&&!e&&<><div className="exploration-cost"><span><Timer size={16}/>{uiMessage("{0}초 · {1}일",[q.seconds,q.days])}</span><span>{uiMessage("식량 {0} · 식수 {1}",[q.food,q.water])}</span><span>{uiMessage("성공 보상 {0} D · 경험치 {1}",[fmt(q.gold),q.xp])}</span></div><button className="gold" disabled={disabled||s.admiral===null||s.food<q.food||s.water<q.water} onClick={()=>act({type:'ruins',mode:q.landmark.id})}><Compass size={18}/>{uiText(result&&!result.success?'다시 탐사하기':'탐사대 출발')}</button></>)}
   {uiText(q.landmark.source&&<a className="landmark-source" href={q.landmark.source} target="_blank" rel="noreferrer">{uiText("명소 자료 ")}<ExternalLink size={13}/></a>)}
  </div>
 </section>;
}
export function DiscoveryCatalog({s}:{s:Game}){
 const {t:uiText,m:uiMessage,n:uiName,f:uiFormat,locale:uiLocale,number:fmt}=useUiLocale();
 const collator=new Intl.Collator(uiLocale);
 const visible=catalogLandmarks(s).sort((a,b)=>collator.compare(uiText(a.continent),uiText(b.continent))||collator.compare(uiText(a.region),uiText(b.region))||collator.compare(uiText(a.landmark.name),uiText(b.landmark.name))),found=visible.filter(l=>l.found).length,legacy=[...new Set(s.legacyFinds)].sort((a,b)=>collator.compare(uiText(ports[a].region),uiText(ports[b].region))||collator.compare(uiText(ports[a].name),uiText(ports[b].name)));
 const section=(discovered:boolean)=>{
  const entries=visible.filter(l=>l.found===discovered),label=discovered?'발견한 유적':'미발견 유적';
  return <section className="catalog-section" aria-label={uiText(label)}><h3>{uiMessage("{0} · {1}곳",[label,entries.length])}</h3>{uiText(!entries.length?<p className="catalog-intro">{uiText(discovered?'아직 발견한 유적이 없습니다. 유적 시설이 있는 항구에서 첫 탐사를 시작하세요.':'현재 목록의 모든 유적을 발견했습니다.')}</p>:<div className="landmark-catalog">{entries.map(({landmark:l,continent,region},index)=>{
   const previous=entries[index-1],groupStart=!previous||previous.continent!==continent||previous.region!==region;
   return <Fragment key={l.id}>{uiText(groupStart&&<h4 className="catalog-region-heading">{uiText(continent===region?continent:`${continent} · ${region}`)}</h4>)}<article data-landmark={l.id} className={discovered?'recorded':''}><LandmarkArt landmark={l} uncovered={discovered} lazy/><div><small>{uiText(l.id==='vinson'?'남극':dualName(ports.find(p=>p.name===l.portName)!))} · {uiText(l.kind)}</small><h3>{uiName(l.name)}</h3><span>{uiText(discovered?'발견 완료':`미발견 · 난도 ${l.difficulty}/5`)}</span>{uiText(discovered&&<><p>{uiText(l.description)}</p>{uiText(l.source&&<a className="landmark-source" href={l.source} target="_blank" rel="noreferrer">{uiText("명소 자료 ")}<ExternalLink size={13}/></a>)}</>)}</div></article></Fragment>;
  })}</div>)}</section>;
 };
 return <><p className="catalog-intro">{uiMessage("명소 {0}/{1}곳 발견 · 발견한 유적을 먼저 표시합니다. 각 목록은 대륙 → 지역 → 명소 이름을 선택한 언어의 정렬 순서로 표시합니다.",[found,visible.length])}</p>{uiText(section(true))}{uiText(legacy.length>0&&<details className="legacy-discoveries"><summary>{uiMessage("이전 항해에서 수집한 기록 · {0}개",[legacy.length])}</summary>{legacy.map(id=><p key={id}>{uiText(ports[id].region)} · {uiName(ports[id].name)} · {uiText(ports[id].discovery)}</p>)}</details>)}{uiText(section(false))}</>;
}
