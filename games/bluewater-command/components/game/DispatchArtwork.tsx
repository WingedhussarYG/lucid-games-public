
import Localised from '@/components/i18n/Localised';
import {Anchor,UserRound} from 'lucide-react';
import {HARBOR_ARTWORK} from '@/lib/harbor-artwork';
import {CLASSES,OFFICERS,type Ship} from '@/lib/naval';

export function DispatchShipArt({ship}:{ship?:Ship}){
 const art=ship&&HARBOR_ARTWORK.ships[ship.id],atlas=art&&HARBOR_ARTWORK.atlases[art.atlas];
 if(!ship||!art||!atlas)return <Localised><div className="dispatch-ship-art empty" aria-label="함선 미선택"><Anchor size={32}/></div></Localised>;
 const [x,y,w,h]=art.frame;
 return <Localised><div className="dispatch-ship-art" role="img" aria-label={`${CLASSES[ship.classId].name} · ${ship.name} 함선 일러스트`} data-ship-art={ship.id}><div style={{aspectRatio:`${w}/${h}`,width:`min(100cqw,${w/h*100}cqh)`}}><img src={atlas.src} alt="" width={atlas.width} height={atlas.height} loading="lazy" decoding="async" draggable={false} style={{width:`${atlas.width/w*100}%`,height:`${atlas.height/h*100}%`,left:`${-x/w*100}%`,top:`${-y/h*100}%`}}/></div></div></Localised>;
}
export function DispatchOfficerArt({id,role}:{id:string;role:'admiral'|'captain'}){
 const o=OFFICERS.find(o=>o.id===id&&o.type===role);
 return <Localised><div className={`dispatch-officer-art ${role}`}>
  {o?<img src={o.portrait} alt={`${o.name} ${role==='admiral'?'제독':'함장'} 초상화`} width={88} height={108} loading="lazy" decoding="async"/>:<span aria-label={`${role==='admiral'?'제독':'함장'} 미배치`}><UserRound size={28}/></span>}
 </div></Localised>;
}
