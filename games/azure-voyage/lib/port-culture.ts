import {ancientByName} from './mythic-ports.ts';
type Place={name:string;nation:string;region:string;lat:number;lon:number};
export const cultureNames=['이베리아','북유럽 상업도시','지중해','러시아·북해','오스만·마그레브','서아프리카·사헬','인도양','동남아시아','중국','일본','조선','신대륙·태평양'];
export const majorCities=new Set('청람도|파페에테|아피아|누쿠알로파|수바|항가로아|시애틀|터코마|샌프란시스코|마드리드|파리|부셰르|단수이|더블린|그단스크|시라즈|프리타운|아비장|아크라|바고|롭부리|히로시마|리스본|포르투|세비야|바르셀로나|발렌시아|카디스|런던|브리스틀|플리머스|에든버러|더블린|보르도|낭트|마르세유|칼레|암스테르담|로테르담|안트베르펜|함부르크|뤼베크|단치히·그단스크|코펜하겐|스톡홀름|오슬로|베르겐|상트페테르부르크|아르한겔스크|리가|탈린|베네치아|제노바|피사|나폴리|팔레르모|라구사·두브로브니크|아테네|이스탄불|이즈미르|트라브존|알제|튀니스|트리폴리|알렉산드리아|카이로|수에즈|포트사이드|탕헤르|카사블랑카|다카르|엘미나|루안다|팀북투|케이프타운|모잠비크|몸바사|잔지바르|아덴|무스카트|호르무즈|바스라|바그다드|제다|수라트|고아|뭄바이|코지코드|코친|첸나이|콜카타|다카|콜롬보|말라카|아체|팔렘방|자카르타|수라바야|마닐라|세부|아유타야|방콕|하노이|호이안|호찌민|마카오|광저우|취안저우|푸저우|항저우|닝보|상하이|베이징|톈진|충칭|시안|서울·한양|동래·부산|평양|제주|나가사키|사카이|오사카|도쿄·에도|나하|가고시마|하코다테|아바나|산토도밍고|산후안|나소|포트로열|베라크루스|카르타헤나|파나마시티|콜론|보스턴|뉴욕|퀘벡|리마·카야오|과야킬|리우데자네이루|바이아·사우바도르|페르남부쿠·헤시피|부에노스아이레스|발파라이소|시드니|호놀룰루|오클랜드'.split('|'));
// Nassau is the sole pirate capital. Port Royal and Havana remain major ports;
// Haerang remains small. City labels, scenery and siege eligibility share this data.
export const centralCities=new Set('마르세유|리스본|세비야|런던|암스테르담|이스탄불|베네치아|서울·한양|도쿄·에도|베이징|아유타야|나소|상트페테르부르크|아르한겔스크|카이로|바그다드|팀북투|고아|말라카|마닐라|리마·카야오'.split('|'));
export function cultureOf(p:Place){const n=p.name==='해랑도'?'조선':p.nation;
 if(['중국','대만'].includes(n))return 8;if(n==='일본')return 9;if(['대한민국','북한','조선'].includes(n))return 10;
 if(['러시아','노르웨이','스웨덴','핀란드','덴마크','아이슬란드'].includes(n))return 3;
 if(p.region==='동남아시아')return 7;
 if(['인도','스리랑카','방글라데시','파키스탄','몰디브'].includes(n)||p.region==='아프리카'&&p.lat<5&&p.lon>25)return 6;
 if(['튀르키예','이집트','모로코','알제리','튀니지','리비아'].includes(n)||p.region==='중동·인도')return 4;
 if(p.region==='아프리카'&&p.lat<25&&p.lat> -25)return 5;
 if(p.region.includes('미')||p.region==='오세아니아')return 11;
 if(['포르투갈','스페인'].includes(n))return 0;
 if(['이탈리아','그리스','크로아티아','몰타','키프로스'].includes(n))return 2;
 return 1;
}
export const citySize=(p:Place)=>ancientByName(p.name)?2:['누크','해랑도'].includes(p.name)?0:p.name==='집행 전단 임시 주둔 기지'||p.name==='난징'?2:p.name==='우한'?1:centralCities.has(p.name)?3:majorCities.has(p.name)?2:((Math.round(Math.abs(p.lat*13+p.lon*7)))%3===0?0:1);
export const citySizeNames=['소규모 항구','중규모 항구','대규모 항구','중심도시'];
type CityArt={src:string;row:number;col:number;single:true;regional?:boolean;chronica?:boolean};
const cityScene=(name:string):CityArt=>({src:`/images/cities/regenerated-v2/${name}.webp`,row:0,col:0,single:true});
export function cityArt(p:Place):CityArt{
 const ancient=ancientByName(p.name);if(ancient)return cityScene(`${ancient.key}-city`);
 if(p.name==='집행 전단 임시 주둔 기지')return {...cityScene('chronica-glacier'),chronica:true};
 if(p.name==='누크'||p.nation==='남극'||['캐나다','미국'].includes(p.nation)&&p.lat>=60)return cityScene('arctic-turf-village');
 if(p.nation==='캐나다'||p.nation==='미국'&&p.lat>=40)return cityScene('north-american-frontier-town');
 return {...cityScene(`culture-${cultureOf(p)}-${citySize(p)}`),regional:true};
}
