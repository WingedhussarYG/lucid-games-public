'use client';
import {useUiLocale,rawUiText} from '@/components/i18n/locale-provider';
import {innRecoveryQuote} from '@/lib/ship-service';
import {MapReportPanel} from './map-reports';
import {unreportedDiscoveries,legacyUnreported} from '@/lib/exploration';
import {NumberInput} from '@/components/ui/number-input';
import {toolCatalog} from '@/lib/pirate-tools';
import {EquipmentShop} from './equipment-panels';
import {PersonSkills} from './personnel';
import {languageBlocked,languageNotice} from '@/lib/languages';
import {LibraryPanel} from './library';
import {RecruitmentRules} from './admiralty';
import {provisionCapacity} from '@/lib/provisions';
import {CourtPanel} from './court';
import {courtByCity} from '@/lib/court-data';
import {dualName} from '@/lib/place-names';
import {useEffect,useState} from 'react';
import {PortWorkButton} from './port-work';
import {nextInnRefresh,INN_REFRESH_COST} from '@/lib/port-services';
import {durationLabel} from '@/lib/ships';
import {facilitiesBlocked,facilityRestriction,serviceCost} from '@/lib/nations';
import {AntarcticFacilities} from './antarctic-city';
import {ReparationPanel} from './reparation';
import {isExecutionPort,ANTARCTIC_PORT} from '@/lib/special-ports';
import {AntarcticQuest} from './antarctic-quest';
import {GuildPanel} from './guild';
import {Anchor,Store,Ship,BedDouble,Landmark,ScrollText,ShoppingBag,Sun,BookOpen,Crown,Wine,Library,Users,Mountain,Building2,Sparkles,RefreshCw} from 'lucide-react';
import {Dialog,DialogContent,DialogHeader,DialogTitle,DialogDescription} from '@/components/ui/dialog';
import {Game,Action,missions,progress,tavernOffers,tavernRefreshReason,hireCost,repairCost,maxHP,explorationCost,supplyCost,crewHas} from '@/lib/game';
import {ports,sailors,admirals,Facility,facilityNames,canonicalFacility} from '@/lib/world';
import {Portrait} from './portrait';
import {RoyalInventory} from './royal-rewards';
import {CityMap} from './city-map';
import {Shipyard} from './shipyard';
import {ExplorationPanel} from './exploration';
import {Admiralty} from './admiralty';
import {Tabs,TabsList,TabsTrigger,TabsContent} from '@/components/ui/tabs';
import {BankPanel,InvestmentPanel,DisasterShop,CrewRefill} from './economy-panels';
import {DiscoveryCatalog} from './exploration';
export {AdmiralSelector} from './admiralty';
const icons={dock:Anchor,market:Store,shipyard:Ship,inn:BedDouble,bank:Landmark,guild:ScrollText,shop:ShoppingBag,religion:Sun,estate:BookOpen,palace:Crown,tavern:Wine,library:Library,plaza:Users,ruins:Mountain,office:Building2,fortune:Sparkles};
const descriptions:Record<Facility,string>={dock:'보급과 출항',market:'시세 확인·교역',shipyard:'선박 건조·기함 교체·수리',inn:'휴식·회식·항해사 영입',bank:'두카트 예금·인출',guild:'의뢰·보상·도시 일손 돕기',shop:'항해 도구 구매',religion:'기부와 축복',estate:'발견물·항해도 보고',palace:'왕실 알현·칙령·작위',tavern:'회식·항해 소문',library:'문헌 연구',plaza:'도시 소식·일손 돕기',ruins:'유적 조사',office:'항만 투자·배당·제독 영입·지휘권 인계',fortune:'항해사 소재 점치기'};
export function Facilities({s,serverOffset,disabled,act,onTab,onChoose,opened,onOpen,onMapPort}:{s:Game;serverOffset:number;disabled:boolean;act:(a:Action)=>Promise<boolean|undefined>;onTab:(t:string)=>void;onChoose:()=>void;opened:Facility|null;onOpen:(f:Facility|null)=>void;onMapPort?:(id:number)=>void}){
 const {t:uiText,m:uiMessage,locale:uiLocale,n:uiName,f:uiFormat}=useUiLocale();
 const serviceDisabled=disabled,untranslated=languageBlocked(s);
 opened=opened?canonicalFacility(opened):null;
 disabled=serviceDisabled||(untranslated&&opened!=='dock'&&opened!=='office');
 const [time,setTime]=useState(Date.now()),[toolQty,setToolQty]=useState(1);
 useEffect(()=>{const timer=setInterval(()=>setTime(Date.now()),1000);return()=>clearInterval(timer);},[]);
 const now=time+serverOffset,port=ports[s.port],offers=tavernOffers(s,now),refreshReason=tavernRefreshReason(s,now),next=durationLabel(Math.ceil((nextInnRefresh(now)-now)/1000)),can=opened&&port.facilities.includes(opened);
 const questMap=()=>{onOpen(null);if(onMapPort)onMapPort(ANTARCTIC_PORT);else onTab('map');};
 const quest=(office=false)=><AntarcticQuest s={s} disabled={serviceDisabled} act={act} office={office} now={now} onMap={questMap} onOffice={()=>onOpen('office')}/>;
 if(isExecutionPort(s.port))return <AntarcticFacilities s={s} serverOffset={serverOffset} disabled={serviceDisabled} act={act} onTab={onTab} opened={opened} onOpen={onOpen}/>;
 return <>{uiText(port.name==='호바트'&&quest())}<CityMap s={s} disabled={serviceDisabled} onOpen={onOpen} onMap={()=>onTab('map')} act={act}/><Dialog open={!!opened} onOpenChange={o=>{if(!o)onOpen(null);}}><DialogContent className={`facility-dialog ${opened==='shipyard'?'shipyard-dialog':''}`}><DialogHeader><DialogTitle>{uiText(dualName(port))} · {uiText(opened==='palace'?(courtByCity(port.name)?.building??'왕궁'):opened&&facilityNames[opened])}</DialogTitle><DialogDescription>{uiText(opened&&descriptions[opened])}</DialogDescription></DialogHeader>{uiText(opened==='office'&&port.name==='호바트'&&quest(true))}{uiText(!facilitiesBlocked(s)&&(opened==='office'||opened==='inn')&&<RecruitmentRules/>)}{uiText(!can||!!(opened&&facilityRestriction(s,opened,s.port,now))||untranslated&&opened!=='dock'&&opened!=='office'?<p>{uiText(languageBlocked(s)?languageNotice(s):'이 항구의 시설을 이용할 수 없습니다. 평판이 중립적 이상이어야 합니다.')}</p>:<>
{uiText(opened==='library'&&<LibraryPanel s={s} disabled={disabled} act={act}/>)}
{uiText(opened==='ruins'&&<><ExplorationPanel s={s} serverOffset={serverOffset} disabled={disabled} act={act}/><button onClick={()=>onOpen(null)}>{uiText("유적 창 닫기")}</button></>)}
{uiText(opened==='office'&&<><ReparationPanel s={s} disabled={serviceDisabled} act={act}/>{uiText(!facilitiesBlocked(s)&&!untranslated&&<><Tabs defaultValue="investment"><TabsList><TabsTrigger value="investment">{uiText("항만 투자·배당")}</TabsTrigger><TabsTrigger value="admirals">{uiText("제독 영입·지휘")}</TabsTrigger></TabsList><TabsContent value="investment"><InvestmentPanel s={s} disabled={disabled} act={act}/><RoyalInventory s={s} disabled={disabled} act={act} now={now} location="office"/></TabsContent><TabsContent value="admirals"><Admiralty s={s} disabled={disabled} act={act} onChoose={()=>{onOpen(null);onChoose();}}/></TabsContent></Tabs></>)}</>)}
{uiText(opened==='fortune'&&<><Sparkles size={42}/><h3>{uiText("별이 가리키는 동료")}</h3><p>{uiText("아직 영입하지 않은 항해사 한 명의 이름과 출현 항구를 항해 일지에 기록합니다.")}</p><button disabled={disabled||s.gold<serviceCost(s,50)} onClick={()=>act({type:'fortune'})}>{uiMessage("동료의 행방 점치기 · {0} D",[serviceCost(s,50).toLocaleString(uiLocale)])}</button></>)}
{uiText(opened==='dock'&&<><CrewRefill s={s} disabled={disabled||untranslated||facilitiesBlocked(s)} act={act}/>{uiText(untranslated&&<p className="notice">{uiText("언어가 통하지 않아도 식량·식수 보급과 출항은 가능합니다. 선원 충원에는 현지 언어가 필요합니다.")}</p>)}<p className="notice">{uiMessage("이 함대는 최대 {0}일분을 보관합니다. 함대에 편성된 모든 선박의 평균 보급 용량을 기준으로 하며, 식량과 식수는 하루마다 각각 1씩 소모합니다.",[provisionCapacity(s)])}</p><p>{uiMessage("식량 {0}/{1} · 식수 {2}/{3} · 내구도 {4}/{5}",[s.food,provisionCapacity(s),s.water,provisionCapacity(s),s.hp,maxHP(s)])}</p><button disabled={disabled||s.gold<supplyCost(s)||s.food>=provisionCapacity(s)&&s.water>=provisionCapacity(s)||!!s.battle} onClick={()=>act({type:'supply'})}>{uiMessage("보급 충전 · {0} D",[supplyCost(s)])}</button><button className="gold" onClick={()=>{onOpen(null);onTab('map');}}>{uiText("세계 항해도 열기")}</button></>)}
{uiText(opened==='market'&&<><p>{uiText("지역별 교역품 가격을 비교하고 적재 공간을 관리하세요.")}</p><button className="gold" onClick={()=>{onOpen(null);onTab('trade');}}>{uiText("교역 시작")}</button></>)}
{uiText(opened==='shipyard'&&<Shipyard s={s} serverOffset={serverOffset} disabled={disabled} act={act}/>)}
{uiText(opened==='inn'&&<><div className="inn-intro"><BedDouble size={28}/><div><h3>{uiText("바람이 머무는 여관")}</h3><p>{uiMessage("휴식: 1일 경과 · 식량·식수 +15 · {0}",[crewHas(s,4)?'선체 완전 회복':'내구도 +20'])}</p></div><button disabled={disabled||s.gold<innRecoveryQuote(s).cost} onClick={()=>act({type:'rest'})}>{uiMessage("숙박·정비 · {0} D",[innRecoveryQuote(s).cost.toLocaleString(uiLocale)])}</button></div><section className="inn-banquet"><h3>{uiText("선술집 · 선원들의 이야기")}</h3><p>{uiMessage("함대 사기 {0}/100 · 회식 시 사기 +25. 사기가 90 이상이면 포격 피해가 5 증가하고, 승전 시 사기가 8 감소합니다.",[s.morale])}</p><button disabled={disabled||s.gold<250||s.morale>=100} onClick={()=>act({type:'banquet'})}>{uiText("회식 열기 · 250 D")}</button></section><h3>{uiText("머물고 있는 항해사")}</h3>{uiText(!s.sandbox&&!port.hub?<p className="notice">{uiText("이곳은 항해사 모집 거점이 아닙니다. 세계 항해도에서 ‘항해사 여관만’을 선택해 거점을 찾으세요.")}</p>:<><p className="muted">{uiMessage("{0} 현실 시간 1시간마다 교체됩니다. 다음 교체까지 {1}. 자동 교체 시 후보별 출현 확률 75%. 새로고침해도 손님은 바뀌지 않습니다.",[s.sandbox?'샌드박스에서는 모든 지역 인물이 후보에 포함됩니다.':'출신·활동 지역에 맞는 인물만 출현합니다.',next])}</p><div className="inn-refresh"><button className="gold" disabled={disabled||s.gold<INN_REFRESH_COST||!!refreshReason} aria-describedby="inn-refresh-notice" onClick={()=>act({type:'refreshInn'})}><RefreshCw size={17}/>{uiMessage("방문 항해사 교체 · {0} D",[INN_REFRESH_COST.toLocaleString(uiLocale)])}</button><p id="inn-refresh-notice" aria-live="polite">{uiMessage("{0} 자동 교체 시각은 유지됩니다.",[refreshReason??(s.gold<INN_REFRESH_COST?'교체 비용이 부족합니다.':'새 항해사가 최소 1명 방문합니다. 일부 손님은 다시 등장할 수 있으며 고용비는 별도입니다.')])}</p></div>{uiText(offers.length===0?<div className="notice">{uiText("지금은 고용할 수 있는 항해사가 없습니다. 다른 거점을 방문하거나 다음 교체 시간에 다시 찾아오세요.")}</div>:<div className="inn-roster">{offers.map(i=><article key={i}><Portrait index={sailors[i].portrait} name={sailors[i].name}/><div><small>{uiText(sailors[i].elite?'투자 전용 특임 · ':'')}{uiText(sailors[i].role)}</small><h3>{uiName(sailors[i].name)}</h3><small>{uiText(sailors[i].origin)} · {uiText(sailors[i].gender)} · {uiText(sailors[i].historical?'역사 인물':'창작 인물')}</small><p>{uiText(sailors[i].bonus)}</p><PersonSkills s={s} personId={`sailor-${i}`}/><p className="sailor-bio">{uiText(sailors[i].bio)}</p><button className="gold" disabled={disabled||s.gold<hireCost(s,i)} onClick={()=>act({type:'recruit',index:i})}>{uiMessage("고용 · {0} D",[hireCost(s,i).toLocaleString(uiLocale)])}</button></div></article>)}</div>)}</>)}<details className="recruit-guide"><summary>{uiText("항해사별 출현 항구 보기")}</summary>{sailors.map((sailor,i)=><p key={i}><b>{uiName(sailor.name)}</b> {uiText(sailor.elite?'· 현지 투자 400,000,000 D 필요 ':'')}{uiText(s.crew.includes(i)?'· 승선 중':'· '+sailor.ports.join(', '))}</p>)}</details></>)}
{uiText(opened==='bank'&&<><BankPanel s={s} disabled={disabled} act={act}/><RoyalInventory s={s} disabled={disabled} act={act} now={now} location="bank"/></>)}
{uiText(opened==='guild'&&<><GuildPanel s={s} disabled={disabled} act={act}/>{uiText(port.name==='호바트'&&quest())}<section className="port-work"><h3>{uiMessage("{0}의 광장 · 일손 돕기",[port.name])}</h3><p>{uiMessage("{0}의 {1} · 항해 {2}일째. 도시 일손을 도우면 게임 시간 하루가 지나고 120 두카트, 식량과 식수 각각 5를 받습니다.",[port.region,port.inland?'하천·내륙 교역 거점':'항구',s.day])}</p><p>{uiText("수행 후 현실 시간 24시간 뒤에 다시 이용할 수 있습니다. 다른 항구에서도 같은 대기 시간이 적용됩니다.")}</p><PortWorkButton s={s} serverOffset={serverOffset} disabled={disabled} act={act}/></section></>)}
{uiText(opened==='shop'&&<Tabs defaultValue="supplies"><TabsList><TabsTrigger value="supplies">{uiText("재난 대응품·항해 도구")}</TabsTrigger><TabsTrigger value="gear">{uiText("제독 장비")}</TabsTrigger></TabsList><TabsContent value="supplies"><DisasterShop s={s} disabled={disabled} act={act}/><label>{uiText("구급 상자 구매 수량")}<NumberInput aria-label={uiText("구급 상자 구매 수량")} min={1} max={99} value={toolQty} onValueChange={setToolQty}/></label><p className="muted">{uiText("해도·망원경은 영구 도구로 1개만 보유합니다.")}</p><div className="shop-list">{toolCatalog(s).map((item,i)=><article key={item.id}><ShoppingBag/><div><h3>{uiName(item.name)}</h3><p>{uiText(item.desc)}</p></div><button disabled={disabled||item.held||s.gold<item.cost*(item.id==='medicine'?toolQty:1)||!Number.isInteger(toolQty)||toolQty<1||toolQty>99} onClick={()=>act({type:'buytool',index:i,qty:item.id==='medicine'?toolQty:1})}>{uiText(item.held?'보유 중':`${(item.cost*(item.id==='medicine'?toolQty:1)).toLocaleString(uiLocale)} D`)}</button></article>)}</div></TabsContent><TabsContent value="gear"><EquipmentShop s={s} disabled={disabled} act={act} kind="gear"/></TabsContent></Tabs>)}
{uiText(opened==='religion'&&<><Sun size={48}/><h3>{uiText("항해의 무사함을 기원하며")}</h3><p>{uiText("200 두카트를 기부하면 7일간 폭풍 피해가 5 감소합니다. 중복으로 받을 수 없습니다.")}</p><p>{uiText(s.blessing>s.day?`축복이 ${s.blessing-s.day-1}일 더 유지됩니다.`:'현재 축복 없음')}</p><button disabled={disabled||s.gold<200||s.blessing>s.day} onClick={()=>act({type:'pray'})}>{uiText("기부와 기도 · 200 D")}</button></>)}
{uiText(opened==='estate'&&<><BookOpen size={48}/><h3>{uiMessage("세계 수집가 연맹 · 명성 {0}",[s.fame.toLocaleString(uiLocale)])}</h3><p>{uiText("모든 수집가 저택이 같은 발견물·보고 기록·명성을 공유합니다. 발견물당 명성 100을 얻습니다. 특별한 미지의 명소는 더 높은 명성을 줍니다.")}</p><p>{uiMessage("미보고 발견물 {0}개. 각 발견물당 300 두카트와 경험치 50을 받습니다.",[unreportedDiscoveries(s).length+legacyUnreported(s).length])}</p><button className="gold" disabled={disabled||!(unreportedDiscoveries(s).length+legacyUnreported(s).length)} onClick={()=>act({type:'report'})}>{uiText("발견물 일괄 보고")}</button><MapReportPanel s={s} disabled={disabled} act={act}/><DiscoveryCatalog s={s}/></>)}
{uiText(opened==='palace'&&<CourtPanel s={s} disabled={disabled} act={act} serverOffset={serverOffset}/>)}

</>)}</DialogContent></Dialog></>;
}
