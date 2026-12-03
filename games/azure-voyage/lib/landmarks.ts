import {ancientPorts} from './mythic-ports.ts';
import {landmarksV28} from './landmarks-v28.ts';
// Real places; their dates and appearances are interpreted across the early-modern era.
// IDs and illustration indices are permanent save/asset identifiers.
export type Landmark={id:string;portName:string;name:string;lat:number;lon:number;kind:string;difficulty:number;description:string;source:string;illustration:number};
type Place=Omit<Landmark,'illustration'>;
const unesco=(id:number)=>`https://whc.unesco.org/en/list/${id}/`;
const places:Place[]=[
 {id:'belem',portName:'리스본',name:'벨렝 탑',lat:38.692,lon:-9.216,kind:'해안 요새',difficulty:1,description:'테주강 하구를 지키는 석조 탑. 마누엘 양식의 장식에 대양 항해의 흔적이 남아 있습니다.',source:unesco(263)},
 {id:'alcazar',portName:'세비야',name:'세비야 알카사르',lat:37.383,lon:-5.991,kind:'궁전',difficulty:1,description:'세비야의 왕궁. 아치 회랑과 중정에 이베리아의 여러 건축 전통이 겹쳐 있습니다.',source:unesco(383)},
 {id:'tower-london',portName:'런던',name:'런던탑',lat:51.508,lon:-.076,kind:'왕실 요새',difficulty:1,description:'템스강 북안의 요새. 중앙의 화이트 타워와 성벽에서 런던의 오랜 방어 역사를 읽습니다.',source:unesco(488)},
 {id:'san-marco',portName:'베네치아',name:'산마르코 대성당',lat:45.434,lon:12.34,kind:'종교 건축',difficulty:2,description:'베네치아 광장을 마주한 대성당. 돔과 모자이크에 동지중해와의 교류가 새겨져 있습니다.',source:unesco(394)},
 {id:'parthenon',portName:'아테네·피레아스',name:'파르테논 신전',lat:37.972,lon:23.727,kind:'고대 유적',difficulty:3,description:'아테네 아크로폴리스의 도리스식 신전. 피레아스에서 내륙 언덕으로 탐사대를 보냅니다.',source:unesco(404)},
 {id:'hagia-sophia',portName:'이스탄불',name:'아야 소피아',lat:41.008,lon:28.98,kind:'역사 건축',difficulty:2,description:'이스탄불의 거대한 돔 건축. 비잔티움과 오스만 시대의 층위를 함께 살펴봅니다.',source:unesco(356)},
 {id:'bryggen',portName:'베르겐',name:'브뤼겐 한자동맹 지구',lat:60.397,lon:5.324,kind:'교역 지구',difficulty:2,description:'베르겐 항구에 이어진 목조 상관들. 북해 교역을 이끈 상인들의 생활 흔적을 기록합니다.',source:unesco(59)},
 {id:'dubrovnik',portName:'두브로브니크',name:'두브로브니크 성벽',lat:42.641,lon:18.108,kind:'도시 성곽',difficulty:2,description:'아드리아해와 구시가를 감싼 석조 성벽. 해상 도시의 방어 체계를 조사합니다.',source:unesco(95)},
 {id:'edinburgh',portName:'에든버러·리스',name:'에든버러 성',lat:55.949,lon:-3.201,kind:'고성',difficulty:3,description:'화산암 언덕 위에 세워진 성채. 리스 항구에서 에든버러 구시가로 향합니다.',source:unesco(728)},
 {id:'giza',portName:'카이로',name:'기자 피라미드',lat:29.979,lon:31.134,kind:'고대 유적',difficulty:4,description:'나일강 서쪽 사막에 솟은 피라미드군. 카이로에서 기자 고원으로 육상 탐사대를 보냅니다.',source:unesco(86)},
 {id:'qaitbay',portName:'알렉산드리아',name:'카이트베이 요새',lat:31.214,lon:29.886,kind:'해안 요새',difficulty:2,description:'옛 파로스 등대 터에 들어선 해안 요새. 알렉산드리아 동항 입구를 지키는 성벽을 조사합니다.',source:'https://en.wikipedia.org/wiki/Citadel_of_Qaitbay'},
 {id:'carthage',portName:'튀니스',name:'카르타고 유적',lat:36.853,lon:10.323,kind:'고대 도시',difficulty:4,description:'튀니스 동쪽 해안에 남은 고대 도시 유적. 지중해 교역의 중심지였던 흔적을 살핍니다.',source:unesco(37)},
 {id:'byblos',portName:'베이루트',name:'비블로스 유적',lat:34.119,lon:35.646,kind:'고대 항구',difficulty:3,description:'베이루트 북쪽의 고대 항구 도시. 성채와 여러 시대의 발굴 구역을 함께 조사합니다.',source:unesco(295)},
 {id:'al-baleed',portName:'살랄라',name:'알 발리드 유적',lat:17.007,lon:54.134,kind:'교역 도시 유적',difficulty:3,description:'살랄라의 해안 유적. 인도양 항로와 유향 교역을 잇던 도시의 석조 흔적이 남아 있습니다.',source:unesco(1010)},
 {id:'bom-jesus',portName:'고아',name:'봄 지저스 대성당',lat:15.5,lon:73.911,kind:'종교 건축',difficulty:2,description:'올드 고아의 붉은빛 석조 대성당. 인도 서해안에 전해진 건축 문화를 기록합니다.',source:unesco(234)},
 {id:'shore-temple',portName:'첸나이',name:'마하발리푸람 해안 사원',lat:12.617,lon:80.199,kind:'고대 사원',difficulty:3,description:'첸나이 남쪽 해변의 화강암 사원. 파도 곁에 선 계단식 탑과 조각을 조사합니다.',source:unesco(249)},
 {id:'galle',portName:'갈레',name:'갈레 요새',lat:6.025,lon:80.216,kind:'해안 성곽',difficulty:2,description:'스리랑카 남서부 해안의 성곽 도시. 인도양 항로를 지키던 두꺼운 해안 방벽이 남아 있습니다.',source:unesco(451)},
 {id:'wat-mahathat',portName:'아유타야',name:'왓 마하탓',lat:14.357,lon:100.568,kind:'불교 유적',difficulty:3,description:'아유타야 옛 도심의 사원 유적. 붉은 벽돌 탑과 회랑터를 따라 왕도의 흔적을 찾습니다.',source:unesco(576)},
 {id:'hoi-an',portName:'호이안',name:'호이안 내원교',lat:15.878,lon:108.326,kind:'교역 도시 명소',difficulty:2,description:'호이안의 지붕 덮인 다리. 국제 무역항에 정착했던 상인들의 교류를 기록합니다.',source:unesco(948)},
 {id:'a-famosa',portName:'말라카',name:'아 파모사 성문',lat:2.191,lon:102.25,kind:'요새 유적',difficulty:2,description:'말라카에 남은 포르투갈 요새의 성문. 해협을 지나는 교역선과 방어 시설의 관계를 조사합니다.',source:unesco(1223)},
 {id:'gyeongbokgung',portName:'서울·한양',name:'경복궁',lat:37.579,lon:126.977,kind:'왕궁',difficulty:2,description:'한양의 조선 왕궁. 근정전과 마당의 배치에서 왕실 의례와 건축 전통을 살펴봅니다.',source:'https://en.wikipedia.org/wiki/Gyeongbokgung'},
 {id:'forbidden-city',portName:'베이징',name:'자금성',lat:39.916,lon:116.397,kind:'왕궁',difficulty:3,description:'베이징의 황궁. 붉은 담장 안에 이어진 전각과 대칭적인 축선을 조사합니다.',source:unesco(439)},
 {id:'west-lake',portName:'항저우',name:'항저우 서호',lat:30.242,lon:120.15,kind:'문화 경관',difficulty:2,description:'항저우의 호수와 정원 경관. 제방과 섬, 수면 위 석탑을 항해 일지에 그립니다.',source:unesco(1334)},
 {id:'shuri',portName:'나하',name:'슈리성',lat:26.217,lon:127.72,kind:'왕궁',difficulty:3,description:'나하의 류큐 왕궁. 붉은 전각과 석조 성벽에 바다를 건넌 문화가 겹쳐 있습니다.',source:unesco(972)},
 {id:'elmina',portName:'상조르즈다미나',name:'엘미나 성',lat:5.082,lon:-1.349,kind:'해안 요새',difficulty:3,description:'가나 해안의 흰 성채. 대서양 교역과 노예무역의 아픈 역사를 함께 기록합니다.',source:unesco(34)},
 {id:'table-mountain',portName:'케이프타운',name:'테이블 마운틴',lat:-33.962,lon:18.409,kind:'자연 명소',difficulty:3,description:'케이프타운 뒤편에 펼쳐진 평평한 산정. 남아프리카의 지형과 고유 식생을 관찰합니다.',source:unesco(1007)},
 {id:'kilwa',portName:'킬와',name:'킬와 대모스크 유적',lat:-8.957,lon:39.52,kind:'종교 유적',difficulty:4,description:'킬와 키시와니의 산호석 모스크 유적. 동아프리카와 인도양을 잇던 도시의 흔적입니다.',source:unesco(144)},
 {id:'sao-sebastiao',portName:'모잠비크섬',name:'상 세바스티앙 요새',lat:-15.027,lon:40.744,kind:'해안 요새',difficulty:3,description:'모잠비크섬 북쪽의 큰 성채. 바다에 면한 보루와 인도양 항해의 기록을 조사합니다.',source:unesco(599)},
 {id:'morro',portName:'아바나',name:'모로 요새',lat:23.15,lon:-82.356,kind:'해안 요새',difficulty:3,description:'아바나 만 입구를 내려다보는 성채. 카리브 교역항을 지키는 성벽과 포대를 살펴봅니다.',source:unesco(204)},
 {id:'montagu',portName:'나소',name:'몬태규 요새',lat:25.074,lon:-77.306,kind:'해안 요새',difficulty:1,description:'나소 동쪽 해안의 낮은 석회암 요새. 바하마의 얕은 바다와 항구 방어를 기록합니다.',source:'https://www.bahamas.com/plan-your-trip/things-to-do/fort-montagu'},
 {id:'fort-charles',portName:'포트로열',name:'찰스 요새',lat:17.936,lon:-76.843,kind:'해안 요새',difficulty:2,description:'포트로열의 항구 입구를 지키던 요새. 붉은 벽돌 포대에 카리브 해상 세력의 흔적이 남아 있습니다.',source:'https://www.jnht.com/site_fort_charles.php'},
 {id:'uxmal',portName:'메리다·프로그레소',name:'우슈말 마법사의 피라미드',lat:20.36,lon:-89.771,kind:'고대 유적',difficulty:5,description:'메리다 남쪽 우슈말의 마야 유적. 둥근 바닥을 가진 높은 피라미드와 정교한 석조 장식을 조사합니다.',source:unesco(791)},
 {id:'pachacamac',portName:'리마·카야오',name:'파차카막 유적',lat:-12.257,lon:-76.9,kind:'고대 신전',difficulty:4,description:'리마 남쪽 해안 사막의 성소. 흙벽돌 신전과 넓은 의례 공간이 남아 있습니다.',source:'https://pachacamac.cultura.pe/'},
 {id:'tongariki',portName:'항가로아',name:'아후 통가리키',lat:-27.126,lon:-109.276,kind:'석상 유적',difficulty:5,description:'라파누이섬의 모아이 석상군. 항가로아에서 섬 동쪽의 긴 제단으로 탐사대를 보냅니다.',source:unesco(715)},
 {id:'ubirr',portName:'카카두',name:'우비르 암벽화',lat:-12.409,lon:132.958,kind:'암벽화 유적',difficulty:5,description:'카카두의 사암 바위 쉼터에 남은 원주민 암벽화. 지역 공동체의 문화유산을 존중하며 관찰합니다.',source:'https://kakadu.gov.au/things-do/activities/rock-art/'},
 {id:'great-barrier-reef',portName:'케언스',name:'그레이트 배리어 리프',lat:-16.75,lon:145.97,kind:'자연 명소',difficulty:4,description:'케언스 앞바다에서 이어지는 산호초 지대. 산호와 얕은 바다의 생태를 조사합니다.',source:unesco(154)}
];
export const archivedLandmarks:Landmark[]=[...places.map((p,illustration)=>({...p,illustration})),...landmarksV28];
export const retiredLandmarkIds=new Set(['tamsui-blue-hole','rio-grande','qaitbay','himeji','ephesus','angkor','sigiriya','moai-rano']);
export const landmarks:Landmark[]=[...archivedLandmarks.filter(l=>!retiredLandmarkIds.has(l.id)),...ancientPorts.map((p,i)=>({id:`ancient-${p.key}`,portName:p.name,name:`${p.name}의 침몰 기록`,lat:p.lat,lon:p.lon,kind:'전설 속 유적',difficulty:5,description:`가라앉은 ${p.name}의 옛 수도에 남은 기록. 살아남은 섬의 서고에서 고대 항로와 침몰의 전승을 조사합니다. 널리 알려진 초고대문명설과 침몰 대륙 음모론을 모티브로 설정한 가상 위치입니다.`,source:'',illustration:86+i}))];
export const landmarkById=(id:string)=>landmarks.find(p=>p.id===id)??archivedLandmarks.find(p=>p.id===id);
export const landmarkByPortName=(name:string)=>landmarks.find(p=>p.portName===name);
