import {ancientByName,ancientPort} from './mythic-ports.ts';
import {isExecutionPort} from './special-ports.ts';
import {serviceCost} from './nations.ts';
import {z} from 'zod';
import {ports} from './world.ts';
import {personData,ownedPeople,aboardPeople,personFleet,personLocation} from './personnel.ts';
import {chartNeighbours} from './port-knowledge.ts';
import type {Game,Action} from './game.ts';
export const languageFields={languageVersion:z.literal(1).default(1),learnedLanguages:z.record(z.record(z.number().int().min(1).max(5))).default({})};
// Local and established maritime contact languages; national borders do not select language.
// This is a compact 15th–19th-century gameplay model, not a claim that every resident was multilingual.
const groups:[string[],string[]][]=[
[['포르투갈','카보베르데','상투메 프린시페'],['포르투갈어']],
[['스페인','멕시코','쿠바','도미니카공화국','푸에르토리코','베네수엘라','콜롬비아','파나마','우루과이','아르헨티나','에콰도르','온두라스','과테말라'],['스페인어']],
[['프랑스','아이티','프랑스령 기아나','레위니옹','모리셔스'],['프랑스어']],
[['영국','미국','자메이카','바하마','오스트레일리아'],['영어']],
[['네덜란드','벨기에','퀴라소','수리남'],['네덜란드어']],
[['이탈리아'],['이탈리아어']],[['독일'],['독일어']],[['아일랜드'],['아일랜드어','영어']],
[['그리스','키프로스'],['그리스어']],[['튀르키예'],['터키어']],[['러시아','흑해 연안'],['러시아어']],
[['덴마크'],['덴마크어']],[['노르웨이'],['노르웨이어','덴마크어']],[['스웨덴'],['스웨덴어']],
[['폴란드'],['폴란드어']],[['라트비아'],['라트비아어','독일어']],[['에스토니아'],['에스토니아어','독일어']],
[['핀란드'],['핀란드어','스웨덴어']],[['아이슬란드'],['아이슬란드어','덴마크어']],
[['몰타'],['몰타어','이탈리아어']],[['크로아티아'],['크로아티아어','이탈리아어']],
[['우크라이나'],['우크라이나어','러시아어']],[['불가리아'],['불가리아어','터키어']],
[['알제리','이집트','모로코','튀니지','리비아','레바논','지중해 동안','사우디아라비아','예멘','오만','이라크','바레인','카타르','모리타니'],['아랍어']],
[['이란'],['페르시아어']],[['파키스탄'],['신디어','페르시아어']],
[['인도'],['힌두스타니어','페르시아어']],[['스리랑카'],['싱할라어','타밀어']],
[['방글라데시'],['벵골어']],[['몰디브'],['디베히어','아랍어']],
[['미얀마'],['버마어']],[['말레이시아','싱가포르','브루나이'],['말레이어']],
[['인도네시아'],['말레이어','자바어']],[['태국'],['태국어']],[['베트남'],['베트남어']],
[['필리핀'],['타갈로그어','스페인어']],[['중국'],['중국어']],[['대만'],['민난어','중국어']],
[['대한민국','북한'],['한국어']],[['일본'],['일본어']],[['동티모르'],['테툼어','포르투갈어']],
[['세네갈','감비아'],['월로프어','만딩어']],[['시에라리온'],['템네어','포르투갈어']],
[['코트디부아르','가나'],['아칸어']],[['나이지리아','베냉'],['요루바어']],
[['카메룬'],['두알라어']],[['앙골라'],['킴분두어','포르투갈어']],
[['나미비아'],['코에코에어']],[['남아프리카공화국'],['코에코에어','네덜란드어']],
[['모잠비크','탄자니아','케냐'],['스와힐리어','아랍어']],[['소말리아','소말릴란드 연안'],['소말리어','아랍어']],
[['에리트레아'],['티그레어','아랍어']],[['마다가스카르'],['말라가시어']],
[['기니비사우'],['만딩어','포르투갈어']],[['말리'],['송가이어','만딩어','아랍어']],
[['캐나다'],['영어','프랑스어']],[['브라질'],['포르투갈어']],[['페루','칠레'],['스페인어','케추아어']],
[['뉴질랜드'],['마오리어','영어']],[['파푸아뉴기니'],['모투어']],
[['솔로몬제도'],['로부아어']],[['누벨칼레도니'],['드레후어','프랑스어']],
[['피지'],['피지어']],[['사모아'],['사모아어']],[['통가'],['통가어']],
[['프랑스령 폴리네시아'],['타히티어']],[['괌'],['차모로어','스페인어']],
];
const countries=Object.fromEntries(groups.flatMap(([countries,languages])=>countries.map(c=>[c,languages])));
const cityLanguages:Record<string,string[]>={
 '누크':['그린란드어','덴마크어'],'율도국':['한국어'],'해랑도':['한국어','중국어'],'집행 전단 임시 주둔 기지':['한국어','중국어','일본어','포르투갈어','스페인어','프랑스어','네덜란드어','터키어','이탈리아어','러시아어','영어'],'퀘벡':['프랑스어'],'뉴올리언스':['프랑스어','영어'],'뉴욕':['영어','네덜란드어'],'호놀룰루':['하와이어'],'항가로아':['라파누이어'],'나하':['류큐어','일본어','중국어'],
 '광저우':['광둥어','중국어'],'마카오':['광둥어','포르투갈어'],'샤먼':['민난어','중국어'],
 '고아':['콘칸어','포르투갈어'],'코지코드':['말라얄람어','아랍어'],'코치':['말라얄람어','포르투갈어'],
 '망갈루루':['칸나다어','말라얄람어'],'첸나이':['타밀어'],'푸두체리':['타밀어','프랑스어'],
 '마술리파트남':['텔루구어'],'콜카타':['벵골어','영어'],'수라트':['구자라트어','페르시아어'],'디우':['구자라트어','포르투갈어'],'뭄바이':['마라티어','힌두스타니어'],
 '아체':['아체어','말레이어'],'자카르타':['자바어','말레이어','네덜란드어'],'수라바야':['자바어','말레이어'],'마카사르':['마카사르어','말레이어'],
 '마닐라':['타갈로그어','스페인어'],'세부':['세부아노어','스페인어'],'홀로':['타우수그어','말레이어'],
 '더반':['줄루어','영어'],'모잠비크섬':['스와힐리어','포르투갈어'],'마푸투':['총가어','포르투갈어'],
};
export function portLanguages(id:number):string[]{const p=ports[id],ancient=p&&ancientByName(p.name);if(ancient)return portLanguages(ports.find(p=>p.name===ancient.origin)!.id);return p?cityLanguages[p.name]??countries[p.nation]??['말레이어']:[];}
const neighbourLanguages:Record<string,string[]>={
 '포르투갈어':['스페인어','아랍어'],'스페인어':['포르투갈어','프랑스어'],'프랑스어':['영어','이탈리아어'],'영어':['프랑스어','네덜란드어'],'네덜란드어':['영어','독일어'],'이탈리아어':['그리스어','아랍어'],'독일어':['네덜란드어','폴란드어'],
 '아일랜드어':['영어','프랑스어'],'덴마크어':['스웨덴어','독일어'],'노르웨이어':['덴마크어','스웨덴어'],'스웨덴어':['핀란드어','러시아어'],'러시아어':['스웨덴어','폴란드어'],'폴란드어':['독일어','러시아어'],
 '아랍어':['페르시아어','터키어'],'터키어':['아랍어','그리스어'],'페르시아어':['아랍어','힌두스타니어'],'힌두스타니어':['페르시아어','구자라트어'],
 '한국어':['중국어','일본어'],'일본어':['중국어','한국어'],'중국어':['일본어','한국어'],'광둥어':['중국어','말레이어'],'민난어':['중국어','말레이어'],
 '크메르어':['태국어','베트남어'],'말레이어':['중국어','아랍어'],'자바어':['말레이어','아랍어'],'아체어':['말레이어','아랍어'],'태국어':['말레이어','버마어'],'베트남어':['중국어','말레이어'],'버마어':['태국어','벵골어'],
 '스와힐리어':['아랍어','포르투갈어'],'송가이어':['만딩어','아랍어'],'만딩어':['월로프어','아랍어'],'월로프어':['만딩어','포르투갈어'],'킴분두어':['콩고어','포르투갈어'],
 '구자라트어':['힌두스타니어','페르시아어'],'텔루구어':['타밀어','힌두스타니어'],'콘칸어':['마라티어','포르투갈어'],'바스크어':['스페인어','프랑스어'],'케추아어':['스페인어','아이마라어'],'포와탄어':['영어','스페인어'],'타히티어':['하와이어','마오리어'],
};
const originNative:Record<string,string>={'버마':'버마어','크메르':'크메르어','조선':'한국어','오스만':'터키어','베네치아':'이탈리아어','페르시아':'페르시아어','서아프리카':'월로프어','말리':'송가이어','말레이권':'말레이어','잉글랜드':'영어','해적':'영어','폴리네시아':'타히티어','안데스':'케추아어','포와탄':'포와탄어','북아메리카·아프리카계':'영어','바스크·스페인령 아메리카':'바스크어','스와힐리':'스와힐리어','아체':'아체어','자바':'자바어','시암':'태국어','앙골라':'킴분두어','남아메리카':'스페인어','독일·네덜란드':'독일어'};
export function basePersonLanguages(ref:string):Record<string,number>{const p=personData(ref);if(!p)return {};const origin=p.origin,localNative:Record<string,string>={'sailor-4':'구자라트어','sailor-14':'텔루구어','sailor-39':'콘칸어'},native=localNative[ref]??originNative[origin]??Object.entries(originNative).find(([k])=>origin.startsWith(k))?.[1]??countries[origin]?.[0]??Object.entries(countries).find(([k])=>origin.startsWith(k))?.[1]?.[0]??'영어',near=neighbourLanguages[native]??countries[origin]?.slice(1)??['아랍어','포르투갈어'],languages=[...new Set([native,...near])].slice(0,3);if(languages.length<2)languages.push(native==='영어'?'프랑스어':'영어');return Object.fromEntries(languages.map((lang,i)=>[lang,i===0?5:/통역/.test(p.role)?Math.max(3,4-i):i===1?2:1]));}
export function personLanguages(s:Game,ref:string){const p=personData(ref),base=basePersonLanguages(ref);for(const [lang,level]of Object.entries(s.learnedLanguages[ref]??{}))base[lang]=Math.max(base[lang]||0,level);if(p&&/통역/.test(p.role))for(const lang of Object.keys(base))base[lang]=Math.max(3,base[lang]);return base;}
export const universalLanguagePort=(id:number)=>isExecutionPort(id)||!!ancientPort(id);
export const portLanguageLabel=(id:number)=>universalLanguagePort(id)?'모든 제독의 모국어':portLanguages(id).join(' · ');
export function fleetLanguage(s:Game,port=s.port,fleetId=s.activeFleet){const f=s.fleets.find(f=>f.id===fleetId),local=portLanguages(port),universal=universalLanguagePort(port);let level=0,person='',language=local[0]??'';for(const ref of aboardPeople(s,f?.ships??[])){const known=personLanguages(s,ref);for(const lang of universal?Object.keys(known):local)if((known[lang]||0)>level){level=known[lang];person=ref;language=lang;}}return {level,person,language,languages:local,allowed:universal||s.sandbox||level>=1};}
export const languageBlocked=(s:Game)=>!fleetLanguage(s).allowed;
export function languageNotice(s:Game,port=s.port){const l=fleetLanguage(s,port);return s.admiral===null&&!ownedPeople(s).length?'먼저 스타팅 제독을 선택하세요.':universalLanguagePort(port)?`모든 제독의 모국어로 소통할 수 있습니다.${l.level?` ${l.language} Lv.${l.level} · ${personData(l.person)?.name}`:''}`:l.level?`${l.language} Lv.${l.level} · ${personData(l.person)?.name}`:s.sandbox?'샌드박스 · 언어 제한 해제':`${l.languages.join(' / ')} 구사자가 승선하지 않아 시설을 이용할 수 없습니다. 식량·식수 보급, 출항과 승선 재배치는 가능합니다.`;}
export function schoolLanguages(s:Game){return [...new Set([...portLanguages(s.port),...portLanguages(s.port).flatMap(l=>neighbourLanguages[l]??[]),...chartNeighbours(s.port,true).flatMap(id=>portLanguages(id))])].sort();}
export function learnLanguage(s:Game,a:Action){const ref=a.personId??'',language=a.language??'';if(!ownedPeople(s).includes(ref as any))throw Error('학습할 제독 또는 항해사를 선택하세요.');if(personFleet(s,ref)?.dispatch||personLocation(s,ref)!==s.port)throw Error('현재 항구에 있는 인원만 학습할 수 있습니다.');if(!schoolLanguages(s).includes(language))throw Error('이 도서관에서 연구할 수 없는 언어입니다.');const current=personLanguages(s,ref)[language]||0;if(current>=5)throw Error('이미 숙련도 5입니다.');const next=/통역/.test(personData(ref)!.role)?Math.max(3,current+1):current+1,cost=serviceCost(s,500*(current+1)**2);if(s.gold<cost)throw Error('언어 연구 비용이 부족합니다.');s.gold-=cost;s.learnedLanguages[ref]??={};s.learnedLanguages[ref][language]=next;s.day++;return `${personData(ref)!.name} · ${language} Lv.${next} 습득 · ${cost.toLocaleString()} D · 1일.`;}
export function starterLanguage(s:Game){if(s.admiral===null)return;const ref=`admiral-${s.admiral}`;if(!fleetLanguage(s).level){s.learnedLanguages[ref]??={};s.learnedLanguages[ref][portLanguages(s.port)[0]]=1;}}
export function migrateLanguages(v:Record<string,any>){if(v.languageVersion===1)return v;v.languageVersion=1;v.learnedLanguages??={};if(v.admiral!=null){const ref=`admiral-${v.admiral}`,language=portLanguages(v.port??0)[0];if(!basePersonLanguages(ref)[language]){v.learnedLanguages[ref]??={};v.learnedLanguages[ref][language]=1;}}return v;}
