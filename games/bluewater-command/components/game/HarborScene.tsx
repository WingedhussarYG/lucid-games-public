'use client';
import {useLanguage} from '@/components/i18n/LanguageProvider';
import Localised from '@/components/i18n/Localised';
import {MapPin,ChevronDown,Check,Shield,Target,Zap,Settings2,ArrowRight} from 'lucide-react';
import {CLASSES,NATIONS,PORTS,type Ship} from '@/lib/naval';
import {primaryFirepower} from '@/lib/systems';
import NationFlag from './NationFlag';
import HarborArtwork from './HarborArtwork';

type Props={ship:Ship;stats:Ship;port:typeof PORTS[number];onChoosePort:()=>void;onManageShip:()=>void};
export default function HarborScene({ship,stats,port,onChoosePort,onManageShip}:Props){
 const {locale}=useLanguage(),money=(n:number)=>n.toLocaleString(locale);
 return <Localised><section className="harbor" aria-label={`${port.name} · ${port.scenery}`}><HarborArtwork ship={ship} port={port}/><div className="harbor-shade"/><div className="harbor-topline"><button className="port-selector" onClick={onChoosePort}><MapPin size={15}/><b>{port.name}</b><span>{port.country}</span><ChevronDown size={15}/></button><span className="port-coords">{port.coords}</span></div><div className="flagship-title"><span className="eyebrow"><span><NationFlag nation={ship.nation}/></span> {NATIONS[ship.nation].name} <i/> TIER {String(ship.tier).padStart(2,'0')} · {CLASSES[ship.classId].name}</span><h1>{ship.name}</h1><div className="ship-english">{ship.english.toUpperCase()}</div><span className="ship-status"><Check size={13}/>출항 준비 완료</span></div><div className="harbor-footer"><div className="flagship-metrics"><div><Shield/><span>내구도<b>{money(stats.hp)}</b></span></div><div><Target/><span>주무장 화력<b>{money(primaryFirepower(stats))}</b></span></div><div><Zap/><span>최대 속력<b>{Math.round(stats.speed*.7)}<small> kn</small></b></span></div></div><button className="glass-button" onClick={onManageShip}><Settings2 size={17}/>함선 관리<ArrowRight size={16}/></button></div><div className="harbor-caption">{port.name} · {port.country} | 모항 정박 풍경</div></section></Localised>;
}
