export type ShipCategory='fighter'|'transport'|'bomber'|'warship'|'fortress';
export type Hull={name:string;class:string;role:string;power:number;hp:number;range:number;speed:number;cargo:number;fuel:number;cost:number;alloy:number;nav:number;arms:number;rank:number;weapon:string;tier:number;category:ShipCategory;subclass:string;size:string;length:number;armor:number;art:number;sandboxOnly:boolean};
export const shipCategories=[{key:'fighter',name:'전투기'},{key:'transport',name:'수송기'},{key:'bomber',name:'폭격기'},{key:'warship',name:'우주함선'},{key:'fortress',name:'이동 요새'}] as const;
const sizeFor=(tier:number)=>tier<=4?'소형':tier<=7?'중소형':tier<=9?'중형':tier===10?'준대형':tier<=17?'대형':'특대형';
const legacy=[
 {name:'개척자급',subclass:'탐사정',category:'transport',tier:1,role:'빠른 첫 탐사',power:24,hp:120,range:26,speed:8,cargo:60,fuel:100,cost:0,alloy:0,nav:0,arms:0,rank:0,weapon:'펄스 레이저 2문',length:40,armor:4,art:1},
 {name:'창날급',subclass:'초계함',category:'warship',tier:2,role:'근거리 해적 토벌',power:66,hp:220,range:40,speed:11,cargo:90,fuel:140,cost:4500,alloy:80,nav:1,arms:0,rank:0,weapon:'레일건 4문 · 요격포',length:120,armor:8,art:3},
 {name:'방주급',subclass:'수송선',category:'transport',tier:3,role:'장거리 대량 수송',power:52,hp:320,range:65,speed:10,cargo:250,fuel:240,cost:8500,alloy:150,nav:1,arms:0,rank:0,weapon:'방어 레이저 4문',length:240,armor:10,art:1},
 {name:'유성급',subclass:'구축함',category:'warship',tier:4,role:'성계 전쟁의 주력',power:180,hp:580,range:95,speed:16,cargo:160,fuel:280,cost:18000,alloy:360,nav:2,arms:2,rank:1,weapon:'중레일건 8문 · 미사일',length:450,armor:15,art:4},
 {name:'여명급',subclass:'순양전함',category:'warship',tier:6,role:'거대 생명체 사냥',power:420,hp:1100,range:125,speed:20,cargo:300,fuel:380,cost:42000,alloy:900,nav:3,arms:3,rank:2,weapon:'입자포 12문 · 어뢰',length:900,armor:22,art:6},
 {name:'천궁급',subclass:'전함',category:'warship',tier:10,role:'제국의 전략 기함',power:950,hp:2200,range:180,speed:24,cargo:500,fuel:500,cost:100000,alloy:2200,nav:4,arms:4,rank:3,weapon:'중력 주포 · 항성 어뢰',length:1800,armor:30,art:7},
] as const;
const names=['새벽','섬광','청람','은익','서광','성운','백야','천랑','청룡','성왕','광륜','성맥','심공','운각','백겁','천해','휘령','연성','공명','무극'];
const naval=['초계함','호위함','구축함','구축함','순양함','순양함','항공모함','순양전함','포격전함','전함','순양전함','전함','포격전함','항공모함','전함','포격전함','항공모함','전함','포격전함','항공모함'];
const navalArt:Record<string,number>={'초계함':3,'호위함':3,'구축함':4,'순양함':5,'순양전함':6,'전함':7,'포격전함':8,'항공모함':9};
const hulls:Hull[]=legacy.map(h=>({...h,class:`${h.tier}등급 · ${h.subclass}`,size:sizeFor(h.tier),sandboxOnly:false}));
for(let tier=1;tier<=20;tier++)for(const category of ['fighter','transport','bomber','warship','fortress'] as ShipCategory[]){
 if(category==='fortress'&&tier<8)continue;
 const effective=1+(tier-1)*9/19,factor=1.44**(effective-1),fort=category==='fortress',subclass=category==='warship'?naval[tier-1]:category==='fighter'?'요격 전투기':category==='transport'?'성간 수송기':category==='bomber'?'중폭격기':'이동 요새';
 const power=Math.round(factor*({fighter:35,transport:12,bomber:54,warship:48,fortress:470}[category]));
 const hp=Math.round(factor*({fighter:65,transport:150,bomber:110,warship:145,fortress:6000}[category]));
 hulls.push({name:`${names[tier-1]}${{fighter:'익',transport:'상단',bomber:'폭풍',warship:'',fortress:'성채'}[category]}급`,class:`${tier}등급 · ${subclass}`,category,subclass,tier,sandboxOnly:false,size:fort?'초거대 요새':sizeFor(tier),length:fort?6000+(tier-8)*1800:Math.round(({fighter:14,transport:75,bomber:28,warship:95,fortress:1}[category])*1.31**(effective-1)),power,hp,armor:Math.min(fort?88:55,fort?65+(tier-8)*1.8:({fighter:2,transport:7,bomber:8,warship:12,fortress:0}[category])+tier*2),range:Math.round(35+effective*12),speed:fort?Math.max(1,4-Math.floor((tier-8)/4)):category==='fighter'?20+effective*2:category==='transport'?10+effective:category==='bomber'?12+effective:12+effective*1.4,cargo:Math.round(factor*({fighter:8,transport:140,bomber:16,warship:48,fortress:600}[category])),fuel:fort?800+tier*25:100+effective*35,cost:Math.round(factor*(fort?42000:category==='warship'?3800:2200)),alloy:Math.round(factor*(fort?1100:category==='warship'?85:45)),nav:Math.min(4,Math.floor(tier/2.5)),arms:category==='transport'?0:Math.min(4,Math.floor(tier/2.5)),rank:Math.min(4,Math.floor((tier-1)/3)),weapon:fort?'행성 공성포 · 중력 방벽 · 다층 요격망':category==='fighter'?'연사 펄스포 · 유도 미사일':category==='transport'?'호위 레이저 · 근접 요격포':category==='bomber'?'반물질 폭탄 · 관통 어뢰':subclass==='항공모함'?'함재기 편대 · 대공 방어망':subclass==='포격전함'?'초장거리 질량포 · 공성 미사일':'중입자 주포 · 레일건 · 어뢰',role:fort?'수 km 규모의 공성 거점. 극도로 느리지만 압도적인 선체와 장갑.':category==='fighter'?'빠른 기동과 요격. 적은 적재량과 낮은 선체.':category==='transport'?'함대 화물 용량에 특화된 장거리 물류선.':category==='bomber'?'행성 강습 시 해당 함선 화력 +35%.':subclass==='항공모함'?'함재기 지원으로 함대 화력 +8% (최대 +24%).':'해군 함종을 계승한 성간 전투 주력.',art:fort?tier>=15?11:10:category==='fighter'?0:category==='transport'?1:category==='bomber'?2:navalArt[subclass]});
}
for(const h of hulls){for(const k of ['power','hp','range','cargo','fuel','cost','alloy','length','armor'] as const)h[k]=Math.round(h[k]/2);h.speed=Math.round(h.speed*5)/10;if(h.category==='fortress'){h.cost*=5;h.alloy*=5;}}
export {hulls};
export const visibleHulls=(sandbox=false)=>hulls.map((h,id)=>({...h,id})).filter(h=>sandbox||!h.sandboxOnly);
export const shipBuildDays=(h:Hull,port:number,industry:number,megaBonus=0)=>Math.max(1,Math.ceil(h.tier*(h.category==='fortress'?8:2)/(1+port*.2+industry*.15+megaBonus)))*(h.category==='fortress'?2:1);

const humanShips=['카라벨','피너스','브리그','플라위트','대형 카락','갤리온','프리깃','동인도 무역선','2층 포갑판 전열함','1급 전열함','골든 하인드','메리 로즈','대형 무장 복선','USS 컨스티튜션','바사','대형 갈레아스','HMS 로열 소버린','HMS 빅토리','산티시마 트리니다드','소버린 오브 더 시즈'];
const culturalNames:Record<number,string[]>={1:['빛깃','은빛 날개','심판의 눈','광휘의 창','조화의 성가','천상의 왕관','성역의 날개','영원의 전당'],3:['별의 잎','유산의 방주','황혼의 꽃','은월의 검','기억의 수련','여명의 왕좌','성운 정원','찬란한 낙원'],4:['칼날날개','운반복낭','포자분사체','촉수사냥꾼','심연포식자','공허거수','산란모체','초거대 군체핵'],8:['균열 박쥐','조공 운반체','지옥 불씨','빙의 갈퀴','악몽 군주','심연의 포식성','차원 둥지','떠도는 판데모니움'],2:['쇠이빨','짐꾼','폭발통','검은 도끼','부족의 망치','강철 전왕','전쟁 둥지','움직이는 철산'],6:['매의 눈','구름 짐배','천둥 독수리','늑대 발톱','곰의 분노','야민의 수호자','정령 둥지','세계수 거처'],13:['새끼 고룡','구름 궁정 비행선','불숨결 고룡','전사 고룡','장로 고룡','왕족 고룡','태고의 용모','시원의 용황'],5:['니들','벡터 캐리어','임펄스','엣지','헬릭스','넥서스','매트릭스','메가 코어']};
export function vesselColumn(h:Hull){return h.category==='fighter'?0:h.category==='transport'?1:h.category==='bomber'?2:h.category==='fortress'?7:h.subclass==='항공모함'?6:['전함','포격전함','순양전함'].includes(h.subclass)?5:h.subclass==='순양함'?4:3;}
// Twelve role names retain the underlying hull IDs and statistics. Irkein names
// are planets explicitly named in Chronica Divina, revised Korean volumes I–II.
export const revisedClassNames:Record<number,readonly string[]>={
 7:['아르발린','무스카트','분데릴','아키젠','칼리스토','로잘린','레노아','오를레앙','콘월','그란디아스','아르덴','살데란트'],
 9:['스카디','스키드블라드니르','묠니르','티르','헤임달','프레이야','펜리르','토르','요르문간드','발키리','비프로스트','위그드라실'],
 10:['날쌘 송곳니','등짐 거북','불씨 익룡','뿔의 추격자','돌비늘','천둥 볏','붉은 발톱','왕의 엄니','투석룡','하늘 둥지','방랑 거갑','태고의 등뼈'],
 11:['혼불','장송의 방주','망령의 숨결','떠도는 혼','무덤 파수꾼','잿빛 성가','저승의 사냥꾼','불멸의 관','황천의 종','혼령 둥지','공허 영묘','죽은 별의 왕좌'],
};
export function vesselName(h:Hull,race:number){if(race===0&&h.category!=='fighter')return humanShips[h.tier-1]+'급 '+h.subclass;const revised=revisedClassNames[race];if(revised)return revised[h.art]+' '+h.tier+'형';const pool=culturalNames[race];return pool?pool[vesselColumn(h)]+' '+h.tier+'형':h.name;}
const vesselCultures:Record<number,string>={1:'hetebozan',2:'barbarian',3:'eltha',4:'kabila',5:'supernova-v2',6:'brena',7:'irkein',8:'kingdom',9:'nidavellir',10:'kakaruku',11:'necronomian',12:'umar',13:'mir'};
export function vesselSprite(h:Hull,race:number,transparent=false){
 const culture=vesselCultures[race],tile=vesselColumn(h),width=transparent&&race===2?2046:2048;
 if(culture)return {src:`/vessels/${culture}-${transparent?'transparent':'catalogue'}.webp`,x:tile%4*(width/4),y:Math.floor(tile/4)*384,w:width/4,h:384,width,height:768,bowAngle:h.category==='fortress'&&race!==13?90:150};
 return {src:transparent?'/spacecraft-combat-atlas.png':'/spacecraft-atlas.webp',x:h.art%4*418,y:Math.floor(h.art/4)*941/3,w:418,h:941/3,width:1672,height:941,bowAngle:h.category==='fortress'?90:155};
}
