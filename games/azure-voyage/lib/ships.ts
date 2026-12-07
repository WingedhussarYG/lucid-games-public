import {regionalDesigns,type BuildRegion} from './regional-ships.ts';
import {renownedDesigns,renownedPrices,renownedBuildSeconds} from './renowned-ships.ts';
export type ShipCategory = 'east' | 'west' | 'special';
export const shipCategories: Record<ShipCategory, string> = {east:'동양', west:'서양', special:'특수'};
export type Hull = {sandboxOnly?:boolean;legendaryArt?:number;buildRegion?:BuildRegion;crew?:number;artIndex?:number;artTemplate?:{category:ShipCategory;index:number};source?:{label:string;url:string};id:string; name:string; category:ShipCategory; tier:number; size:string; role:string; armament:string; history:string; hp:number; provisions:number; cargo:number; speed:number; power:number; price:number; buildSeconds:number};
export const MAX_PLAYER_TIER=20,MAX_SANDBOX_TIER=21;
export const shipSizeForTier=(tier:number)=>tier<=4?'소형':tier<=7?'중소형':tier<=9?'중형':tier===10?'준대형':tier<=17?'대형':tier<=20?'특대형':'전설급';
export const isSandboxHull=(h:Pick<Hull,'tier'|'sandboxOnly'>)=>!!h.sandboxOnly||h.tier>MAX_PLAYER_TIER;
// Grades, prices and performance are game balance, not historical measurements.
// Stable hull IDs and uncapped positive tiers allow future catalog additions.
export const provisionDaysByTier=Array.from({length:21},(_,i)=>Math.round(8+42*i/19));
export const provisionsForTier=(tier:number)=>provisionDaysByTier[tier-1]??Math.min(100,Math.max(8,50+(tier-10)*5));
const prices = [850,1800,3600,6500,10000,16000,24000,36000,52000,76000];
const seconds = [40,70,100,140,200,280,380,500,660,840];
type Design = [string,string,string,string,string,string,number,number,number,number];
const designs: Record<ShipCategory, Design[]> = {
 west: [
  ['caravel','카라벨','소형','탐험','소형 선회포','15–16세기 이베리아의 탐험 범선.',100,50,400,24],
  ['pinnace','피너스','소형','고속 연락','경포','근세 유럽의 소형 범선. 명칭은 여러 크기의 배에 쓰였다.',110,60,455,27],
  ['brig','브리그','중소형','기동','측면 경포','18세기에 널리 쓰인 두 돛대의 횡범선.',130,72,485,32],
  ['fluyt','플라위트','중형','교역','방어용 경포','16세기 말 네덜란드에서 발전한 화물 운송 범선.',145,115,410,29],
  ['carrack','대형 카락','대형','장거리 교역','측면 함포','15–16세기 대양 항해에 쓰인 카락의 대형 모델.',185,140,420,39],
  ['galleon','갤리온','대형','무장 교역','중형 함포','16–18세기 교역과 전투에 쓰인 갤리온 계열.',220,150,450,51],
  ['frigate','프리깃','대형','고속 전투','주포 갑판','18세기 순항·정찰·호위 임무의 범선 군함.',245,135,560,65],
  ['indiaman','동인도 무역선','초대형','대양 교역','호위용 함포','근세 유럽의 동인도 교역에 쓰인 대형 무장 상선.',285,240,455,54],
  ['two-decker','2층 포갑판 전열함','초대형','전투','2층 함포 갑판','18세기 전열 전투에 투입된 2층 포갑판 군함 계열.',350,190,470,82],
  ['first-rate','1급 전열함','초대형','함대 결전','3층 함포 갑판','18세기 영국식 분류의 대형 1급 전열함을 바탕으로 한 모델.',420,215,445,100],
 ],
 east: [
  ['coastal-junk','연안 정크','소형','연안 교역','소형 선회포','동아시아 정크 계열을 바탕으로 한 소형 상선 모델.',110,58,365,21],
  ['shachuan','사선','중소형','하천 교역','경포','중국의 평저형 사선(沙船) 계열을 바탕으로 한 모델.',125,78,375,24],
  ['fuchuan','복선','중형','대양 교역','경포','중국 푸젠 지역의 복선(福船) 계열을 바탕으로 한 모델.',150,95,400,30],
  ['guangchuan','광선','중형','교역','방어용 함포','중국 광둥 지역의 광선(廣船) 계열을 바탕으로 한 모델.',165,120,410,33],
  ['higaki','히가키 회선','대형','연안 대량 운송','방어용 경포','에도 시대 상업 항로의 히가키 회선을 바탕으로 한 모델.',180,175,395,30],
  ['benzai','벤자이선','대형','대량 운송','방어용 경포','에도 시대 일본의 화물 범선 벤자이선 계열.',205,205,420,34],
  ['ocean-fuchuan','대양 복선','대형','원양 교역','중형 함포','복선의 역사적 선형을 확대한 게임 내 교역 모델.',240,225,440,46],
  ['panokseon','판옥선','대형','포격','총통 포대','16세기 조선의 판옥선. 돛과 노를 함께 쓰는 군선이었다.',315,170,405,75],
  ['atakebune','아타케부네','초대형','중장갑','중무장 갑판','일본 전국 시대의 대형 군선. 돛과 노를 함께 사용했다.',365,190,385,84],
  ['great-fuchuan','대형 무장 복선','초대형','무장 교역','중형 함포 포대','복선 계열을 바탕으로 한 고등급 무장 상선 모델.',390,280,440,79],
 ],
 special: [
  ['felucca','펠루카','소형','연안 탐사','소형 선회포','지중해권의 라틴 돛 소형 범선 계열.',95,45,425,20],
  ['cutter','커터','소형','고속 연락','경포','18세기 연락·순찰에 쓰인 단일 돛대 범선 계열.',105,55,490,25],
  ['schooner','스쿠너','중소형','기동 교역','경포','18세기에 널리 쓰인 종범 중심의 범선 계열.',125,80,520,28],
  ['xebec','지벡','중형','고속 교역','측면 경포','16–19세기 지중해의 빠른 무장 상선. 돛과 노를 함께 쓸 수 있었다.',150,105,550,35],
  ['armed-xebec','무장 지벡','중형','고속 전투','측면 함포','지벡 계열을 바탕으로 무장을 강화한 게임 모델.',180,100,565,48],
  ['bomb-ketch','봄 케치','중형','포격','박격포·함포','18세기 해안 포격용 폭탄선. 강화된 선체에 박격포를 탑재했다.',230,95,415,65],
  ['galleass','갈레아스','대형','중무장','선수·측면 함포','16세기 지중해의 대형 노·돛 병용 군선.',285,135,420,74],
  ['turtle','거북선','대형','돌격','총통·덮개 갑판','임진왜란기 조선의 돌격 군선. 돛과 노를 함께 사용했다.',345,140,435,81],
  ['heavy-bomb','중무장 폭탄선','대형','집중 포격','중박격포 포대','폭탄선 계열을 바탕으로 한 고등급 게임 모델.',345,145,405,96],
  ['great-galleass','대형 갈레아스','초대형','중장갑 결전','중함포·노 추진','갈레아스 선형을 바탕으로 한 최상위 게임 모델.',460,185,420,98],
 ],
};
export const hulls: Hull[] = (Object.keys(designs) as ShipCategory[]).flatMap(category=>designs[category].map((d,i)=>({id:`${category}-${d[0]}`,name:d[1],category,tier:i+1,provisions:provisionsForTier(i+1),size:d[2],role:d[3],armament:d[4],history:d[5],hp:d[6],cargo:d[7],speed:d[8],power:d[9],price:prices[i],buildSeconds:seconds[i]})));
for(const [id,base,name] of [['charter-indiaman','west-indiaman','왕립 특허 동인도선'],['charter-treasure','east-great-fuchuan','황실 특허 대복선'],['charter-corsair','special-great-galleass','항만연맹 특허 갈레아스']]){const h=hulls.find(x=>x.id===base)??hulls.find(x=>x.category===(id==='charter-indiaman'?'west':id==='charter-treasure'?'east':'special')&&x.tier===10)!;hulls.push({...h,id,name,tier:10,provisions:provisionsForTier(10),hp:Math.round(h.hp*1.15),cargo:Math.round(h.cargo*1.2),speed:Math.round(h.speed*1.08),power:Math.round(h.power*1.12),price:110000,buildSeconds:960,history:h.history+' 항구 투자로 해금되는 개량 게임 모델.'});}
for(const r of regionalDesigns)hulls.push({id:r.id,name:r.name,category:'special',tier:r.tier,provisions:provisionsForTier(r.tier),size:r.tier<4?'소형':r.tier<7?'중형':'대형',role:r.role,armament:r.power<25?'소형 방어 무장':'측면 함포',history:r.note+' '+r.period+' · '+r.rig,hp:r.hp,cargo:r.cargo,speed:r.speed,power:r.power,price:Math.round(prices[r.tier-1]*1.05),buildSeconds:seconds[r.tier-1],buildRegion:r.region,crew:r.crew,artIndex:r.index});
// Sandbox-only tier-21 hulls: famous real ships. The ids are kept from an earlier public build.
const legendaryDesigns:[string,string,string,number,number,number,number,number,string,[string,string]][]=[
 ['copper-meridian','팬시 호','고속 해적선',3600,1700,1500,850,180,'해적 헨리 에브리의 46문 기함. 원래 스페인 원정대의 사략선 찰스 2세 호였으나 1694년 반란으로 빼앗았고, 1695년 무굴 제국의 보물선 간지 사와이를 습격해 악명을 떨쳤다.',['실존 인물 · 헨리 에브리','https://en.wikipedia.org/wiki/Henry_Every']],
 ['ivory-delta','크로난','중무장 기함',4200,1550,1250,980,220,'1672년 진수한 스웨덴 해군의 126문 기함으로, 당대 세계 최대급 군함이었다. 1676년 욀란드 해전에서 급선회하다 전복·폭발했고, 1980년 해저에서 난파선이 발견되었다.',['실존 선박 · 크로난','https://en.wikipedia.org/wiki/Kronan_(ship)']],
 ['queen-annes-revenge','앤여왕의복수 호','해적 기함',3900,1850,1200,950,260,'검은 수염 에드워드 티치가 프랑스 노예무역선 라 콩코르드를 빼앗아 개조한 실존 기함. 1718년 노스캐롤라이나 보퍼트 해협에서 좌초했으며 난파선 유물이 발굴되었습니다. 외형은 역사 기록을 바탕으로 한 게임용 재구성입니다.',['실존 선박 · 앤여왕의복수 호','https://en.wikipedia.org/wiki/Queen_Anne%27s_Revenge']],
 ['saffron-ferry','로열 포춘','해적 전투함',4450,1500,1380,1020,240,'해적 바살러뮤 로버츠가 마지막으로 탄 42문 기함. 1722년 서아프리카 로페스곶 앞바다에서 영국 해군 HMS 스왈로와 싸우다 로버츠가 전사하고 배는 나포되었다.',['실존 인물 · 바살러뮤 로버츠','https://en.wikipedia.org/wiki/Bartholomew_Roberts']],
 ['cedar-basin','로리앙','함대 결전 기함',4700,2000,1180,1050,900,'프랑스 해군의 120문 1급 전열함. 1798년 나폴레옹의 이집트 원정 함대 기함으로 출항했으나, 같은 해 나일 해전(아부키르만)에서 불이 붙어 폭발했다.',['실존 선박 · 로리앙','https://en.wikipedia.org/wiki/French_ship_Orient_(1791)']],
];
for(const r of renownedDesigns)hulls.push({...r,size:shipSizeForTier(r.tier),provisions:provisionsForTier(r.tier),armament:'강화 함포 · 게임 설정',price:renownedPrices[r.tier-11],buildSeconds:renownedBuildSeconds[r.tier-11]});
for(const [index,[id,name,role,hp,cargo,speed,power,crew,history,[label,url]]] of legendaryDesigns.entries())hulls.push({id:`legendary-${id}`,name,role,hp,cargo,speed,power,crew,category:'special',tier:21,size:shipSizeForTier(21),armament:'전설 함포',history,source:{label,url},provisions:provisionsForTier(21),price:5000000,buildSeconds:7200,sandboxOnly:true,legendaryArt:index});
export const catalogHulls=(s:{sandbox?:boolean})=>hulls.filter(h=>s.sandbox||!isSandboxHull(h));
// Regrade models without changing their persistent IDs or sprite positions.
const revisedTiers:Record<string,number>={'east-atakebune':7,'east-ocean-fuchuan':8,'east-panokseon':9,'special-turtle':9,'regional-jong':7,'regional-baltimore-clipper':8};
for(const h of hulls){const tier=revisedTiers[h.id];if(!tier)continue;const old=h.tier;h.hp=Math.round(h.hp*(tier/old)**.7);h.power=Math.round(h.power*(tier/old)**.8);h.tier=tier;h.provisions=provisionsForTier(tier);h.price=Math.round(prices[tier-1]*(h.buildRegion?1.05:1));h.buildSeconds=seconds[tier-1];}
for(const h of hulls)h.size=shipSizeForTier(h.tier);
export const hullDesignId=(id:string)=>id.split('~')[0];
export const hullById = (id:string) => {if(typeof id!=='string'||!/^[-a-z]+(?:~[2-9][0-9]*|~1[0-9]+)?$/.test(id))return undefined;const h=hulls.find(h=>h.id===hullDesignId(id));return h?(h.id===id?h:{...h,id}):undefined;};
export const catalogTiers = [...new Set(hulls.map(h=>h.tier))].sort((a,b)=>a-b);
export const legacyHull = (level:number) => compactLegacy({id:'legacy',name:['','새벽의 카라벨','청해의 카라벨','바람의 카락','오로라 갤리온','대양의 갤리온'][level]||'기존 기함',category:'west' as ShipCategory,tier:level,provisions:provisionsForTier(level),size:shipSizeForTier(level),role:'기존 기함',armament:'기존 함포',history:'기존 항해에서 이어 온 선박. 확장 상태를 그대로 유지합니다.',hp:80+level*20,cargo:[50,65,85,115,175][level-1]??175,speed:380,power:18+level*5,price:850+1750*level*(level-1),buildSeconds:0},level);
export const durationLabel = (seconds:number) => seconds<60?`${Math.ceil(seconds)}초`:`${Math.floor(seconds/60)}분${seconds%60?` ${Math.ceil(seconds%60)}초`:''}`;

const complements:Record<ShipCategory,number[]>={west:[24,32,55,38,120,180,240,160,600,850],east:[18,30,44,52,36,45,95,160,240,160],special:[12,25,35,95,130,75,250,160,110,380]};
export const shipComplement=(h:Hull)=>h.crew??(h.id==='legacy'?[0,24,32,120,180,210][h.tier]||24:complements[h.category][h.tier-1]||Math.round(h.hp*.5));
export const hullArt=(h:Hull)=>h.artTemplate??(h.id==='legacy'?{category:'west',index:h.tier<=2?0:h.tier===3?4:5}:{category:h.category,index:hullDesignId(h.id)==='charter-indiaman'?7:h.id.startsWith('charter-')?9:hulls.filter(x=>x.category===h.category).findIndex(x=>x.id===hullDesignId(h.id))});

// Tier capacity is a game balance floor; merchant designs retain extra hold space.
export const cargoByTier=[50,65,85,115,175,205,240,280,340,410];
export const cargoForTier=(tier:number)=>cargoByTier[tier-1]??410+(tier-10)*70;
for(const h of hulls)h.cargo=Math.max(h.cargo,cargoForTier(h.tier));
export const officerCapacity=(h:Hull)=>Math.round(2+10*(h.tier-1)/19);
export const minimumCrew=(h:Hull)=>Math.max(4,Math.ceil(shipComplement(h)*.4));

export const priorShipStats=Object.fromEntries(hulls.map(h=>[h.id,{hp:h.hp,cargo:h.cargo,speed:h.speed,power:h.power,crew:shipComplement(h),price:h.price}]));
const tierMeans=new Map<number,Record<string,number>>();
for(const tier of catalogTiers){const rows=hulls.filter(h=>h.tier===tier);tierMeans.set(tier,Object.fromEntries(['hp','cargo','speed','power'].map(key=>[key,rows.reduce((n,h)=>n+(h as any)[key],0)/rows.length])));}
for(const h of hulls){
 const t=(h.tier-1)/19,means=tierMeans.get(h.tier)!;
 if(h.tier>1)for(const [key,start,end]of [['hp',100,460],['cargo',50,410],['speed',400,560],['power',24,103]] as const){const role=Math.max(.85,Math.min(1.15,h[key]/means[key]));h[key]=Math.round((start+(end-start)*t)*role);}
 h.crew=Math.max(4,Math.round(24+(priorShipStats[h.id].crew-24)*9/19));
}
function compactLegacy(h:Hull,level:number):Hull {const t=9/19;return {...h,hp:Math.round(100+(h.hp-100)*t),cargo:Math.round(50+(h.cargo-50)*t),power:Math.round(23+(h.power-23)*t),crew:Math.round(24+(([0,24,32,120,180,210][level]||24)-24)*t)};}

for(const h of hulls.filter(h=>h.tier===21))for(const key of ['hp','cargo','speed','power'] as const){const cap=Math.max(...hulls.filter(x=>x.tier===20).map(x=>x[key])),role=priorShipStats[h.id][key]/tierMeans.get(21)![key];h[key]=Math.round(cap*(1.03+Math.max(0,Math.min(.1,(role-.85)*.2))));}
