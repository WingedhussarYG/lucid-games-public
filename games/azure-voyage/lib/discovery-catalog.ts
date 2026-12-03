import {ancientByName} from './mythic-ports.ts';
import {landmarks,type Landmark} from './landmarks.ts';
import {ports} from './world.ts';
import {tradeRegion} from './trade-regions.ts';
import type {Game} from './game.ts';

const collator=new Intl.Collator('ko-KR');
const continents:Record<string,string>={유럽:'유럽',아프리카:'아프리카','중동·인도':'아시아',동남아시아:'아시아',동아시아:'아시아',북중미:'북아메리카',남미:'남아메리카',오세아니아:'오세아니아',남극:'남극'};
export function discoveryLocation(l:Landmark){
 const port=ports.find(p=>p.name===l.portName)!;
 if(l.id==='vinson')return {continent:'남극',region:'남극'};
 if(ancientByName(l.portName))return {continent:'전설의 대륙',region:port.region};
 return {continent:continents[port.region]??port.region,region:tradeRegion(port)};
}
export function catalogLandmarks(s:Pick<Game,'landmarkFinds'|'ancientCharters'>){
 const found=new Set(s.landmarkFinds);
 return landmarks.filter(l=>(l.id!=='vinson'||found.has(l.id))&&(!ancientByName(l.portName)||s.ancientCharters.includes(ancientByName(l.portName)!.id)))
  .map(landmark=>({landmark,found:found.has(landmark.id),...discoveryLocation(landmark)}))
  .sort((a,b)=>Number(b.found)-Number(a.found)||collator.compare(a.continent,b.continent)||collator.compare(a.region,b.region)||collator.compare(a.landmark.name,b.landmark.name)||collator.compare(a.landmark.id,b.landmark.id));
}
