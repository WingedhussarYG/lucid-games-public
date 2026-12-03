'use client';
import {useUiLocale} from '@/components/i18n/locale-provider';
import {facilityRestriction,facilitiesBlocked} from '@/lib/nations';
import {languageBlocked} from '@/lib/languages';
import {dualName} from '@/lib/place-names';
import {courtByCity} from '@/lib/court-data';
import {Anchor,Store,Ship,BedDouble,Landmark,ScrollText,ShoppingBag,Sun,BookOpen,Crown,Wine,Library,Users,Mountain,Building2,Sparkles,Compass,ArrowRight} from 'lucide-react';
import {Game,Action} from '@/lib/game';
import {currentLandmark} from '@/lib/exploration';
import {ports,Facility,facilityNames} from '@/lib/world';
import {cityArt,citySize,citySizeNames,cultureOf,cultureNames} from '@/lib/port-culture';
const icons={dock:Anchor,market:Store,shipyard:Ship,inn:BedDouble,bank:Landmark,guild:ScrollText,shop:ShoppingBag,religion:Sun,estate:BookOpen,palace:Crown,tavern:Wine,library:Library,plaza:Users,ruins:Mountain,office:Building2,fortune:Sparkles};
const anchors:Record<Facility,[number,number]>={palace:[50,16],religion:[22,22],ruins:[80,16],estate:[37,31],library:[66,30],office:[83,39],bank:[17,45],guild:[43,48],plaza:[61,51],market:[28,64],inn:[53,69],tavern:[77,67],shop:[10,64],fortune:[88,55],shipyard:[17,78],dock:[70,82]};
export function CityMap({s,disabled,onOpen,onMap,act}:{s:Game;disabled:boolean;onOpen:(f:Facility)=>void;onMap:()=>void;act:(a:Action)=>Promise<boolean|undefined>}){
 const {t:uiText,m:uiMessage,n:uiName,f:uiFormat,locale:uiLocale}=useUiLocale();
 const port=ports[s.port],landmark=currentLandmark(s),art=cityArt(port);
 return <section className="city-panel"><header className="city-title"><div><span className="eyebrow">{uiText("PORT TOWN · ")}{uiText(port.region)}</span><h1>{uiText(dualName(port))}</h1><p>{uiMessage("{0} · {1} · {2} · {3}개 시설",[port.nation,citySizeNames[citySize(port)],port.inland?'하천·내륙 교역 거점':'정박 중',port.facilities.length])}</p></div><button className="gold" onClick={onMap}>{uiText("출항 준비 ")}<ArrowRight size={18}/></button></header><div className="city-scroll" tabIndex={0} aria-label={uiFormat("{0} 도시 도면. 작은 화면에서는 좌우로 이동할 수 있습니다.",[port.name])}><div className="city-plan"><div className="city-art" role="img" aria-label={uiFormat("{0} 도면",[art.regional?cultureNames[cultureOf(port)]+' 양식의 '+citySizeNames[citySize(port)]:port.name+' 항구'])} style={{backgroundImage:`url(${art.src})`,backgroundSize:art.regional?'100% 100%':'cover',backgroundPosition:'0% 0%'}}/>{port.facilities.map(f=>{const Icon=icons[f];return <button className={`city-building building-${f}`} style={{left:`${anchors[f][0]}%`,top:`${anchors[f][1]}%`}} key={f} disabled={disabled||!!facilityRestriction(s,f)||languageBlocked(s)&&f!=='dock'&&f!=='office'} onClick={()=>onOpen(f)} aria-label={uiFormat("{0} {1} 방문",[port.name,facilityNames[f]])}><Icon size={17}/><span>{uiText(f==='palace'?(courtByCity(port.name)?.building??'왕궁'):facilityNames[f])}</span>{uiText(f==='shipyard'&&s.constructions.some(c=>c.port===s.port)&&<span className="building-badge" aria-label={uiText("건조 주문 있음")}>!</span>)}</button>;})}<span className="city-watermark">{uiText("청해의 항로")}</span></div></div><div className="city-bottom"><span><Compass size={17}/>{uiText(" 건물 이름을 누르면 시설에 들어갑니다.")}<small>{uiText("문화권·규모별 창작 도면 · 실제 도시 배치와 다릅니다.")}</small></span><button disabled={disabled||languageBlocked(s)||!landmark} onClick={()=>onOpen('ruins')}>{uiText(!landmark?'등록된 탐사지 없음':s.landmarkFinds.includes(landmark.id)?'발견한 명소 보기':'유적·명소 탐사')}</button></div></section>;
}
