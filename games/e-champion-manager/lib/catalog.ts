import nationalityFacts from './data/nationality-overrides.json';
import headStaff from './data/staff-heads.json';
import data from './data/real-data.json';
import {Club,Player,Staff} from './types';
export const CLUBS=data.clubs as unknown as Club[];
export const PLAYERS=data.players as unknown as Player[];
export const STAFF=[...data.staff,...headStaff] as unknown as Staff[];
export const club=(id:string)=>CLUBS.find(c=>c.id===id);
export const LEAGUES=['LXK','LXC','LXE','LXN','LXP','LXB'];
export const NATIONS:Record<string,string>={KOR:'대한민국',CHN:'중국',TPE:'대만',HKG:'홍콩',JPN:'일본',VNM:'베트남',USA:'미국',CAN:'캐나다',BRA:'브라질',FRA:'프랑스',DEU:'독일',DNK:'덴마크',ESP:'스페인',TUR:'튀르키예',AUS:'호주'};
for(const [nation,code] of Object.entries({OMN:'OM',PAK:'PK',SAU:'SA',ARE:'AE',IND:'IN',JOR:'JO',KAZ:'KZ',LKA:'LK',KGZ:'KG',MYS:'MY',LAO:'LA',MNG:'MN'}))NATIONS[nation]=new Intl.DisplayNames(['ko'],{type:'region'}).of(code)||nation;
for(const fact of Object.values(nationalityFacts))if(!NATIONS[fact.nationality])NATIONS[fact.nationality]=new Intl.DisplayNames(['ko'],{type:'region'}).of(fact.countryCode)||fact.nationality;
export function nameOf(id:string){return id.startsWith('national:')?(NATIONS[id.slice(9)]||id.slice(9))+' 대표팀':club(id)?.name||id||'미정';}
export function shortOf(id:string){return id.startsWith('national:')?id.slice(9):club(id)?.short||'?';}
