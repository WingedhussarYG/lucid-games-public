'use client';
import {Trophy} from 'lucide-react';
import {countryCode} from '@/lib/people-policy';
const flags:Record<string,string>={FRA:'🇫🇷',SWE:'🇸🇪',GRE:'🇬🇷',SVK:'🇸🇰',SUI:'🇨🇭',BEL:'🇧🇪',CRO:'🇭🇷',AUT:'🇦🇹',BUL:'🇧🇬',KEN:'🇰🇪',TZA:'🇹🇿',NZL:'🇳🇿',GUM:'🇬🇺',PLW:'🇵🇼',PER:'🇵🇪',CUW:'🇨🇼',SLV:'🇸🇻',CRC:'🇨🇷',NIC:'🇳🇮',BHS:'🇧🇸',GTM:'🇬🇹',HND:'🇭🇳',SGP:'🇸🇬',SVN:'🇸🇮',LKA:'🇱🇰',RUS:'🇷🇺',IND:'🇮🇳',UGA:'🇺🇬',ZAF:'🇿🇦',KOR:'🇰🇷',JPN:'🇯🇵',TPE:'🇹🇼',USA:'🇺🇸',DOM:'🇩🇴',VEN:'🇻🇪',MEX:'🇲🇽',PUR:'🇵🇷',CAN:'🇨🇦',CUB:'🇨🇺',NED:'🇳🇱',ITA:'🇮🇹',AUS:'🇦🇺',PAN:'🇵🇦',COL:'🇨🇴',GBR:'🇬🇧',ISR:'🇮🇱',CZE:'🇨🇿',NCA:'🇳🇮',BRA:'🇧🇷',CHN:'🇨🇳',PHI:'🇵🇭',HKG:'🇭🇰',THA:'🇹🇭',ESP:'🇪🇸',GER:'🇩🇪',PAK:'🇵🇰'};
export function NationFlag({code}:{code:string}){return <span className="nation-flag" role="img" aria-label={code+' 국기'}>{flags[countryCode(code)]||'🌐'}</span>;}
export function CompetitionBadge({kind,name,year}:{kind:string;name?:string;year?:number}){return <span className="competition-badge">{name||kind} {year}</span>;}
export function TrophyImage({kind}:{kind:string}){return <Trophy aria-label={kind} size={44}/>;}
export function MediaCredits(){return null;}
export function trophyKind(name:string){return /U23/.test(name)?'U23':/U18/.test(name)?'U18':/U15/.test(name)?'U15':/U12/.test(name)?'U12':/여자.*세계선수권/.test(name)?'WOMEN':/범아메리카/.test(name)?'AMERICAS':/유럽야구/.test(name)?'EURO':/중미·카리브 대회/.test(name)?'CAC':/중미 야구컵/.test(name)?'CENTRAL':/글로벌 게임즈/.test(name)?'GLOBALGAMES':/WDC/.test(name)?'WDC':/톱12/.test(name)?'TOP12':/범아시아 대회/.test(name)?'ASIAN':/프로 교류전/.test(name)?'APDC':/아시아야구/.test(name)?'ASIA_CHAMP':/일본|JDL/.test(name)?'JDL':/타이완|대만|TDL/.test(name)?'TDL':/한국|KDL/.test(name)?'KDL':'GLB';}
