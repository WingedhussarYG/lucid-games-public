import geometry from './tracks.json';
import type {Driver,Staff,Stats,Team,Track,Tyre,Strategy,Component,Facility,StaffRole} from './types';
export const TRACKS=geometry as Track[];
export const SNAPSHOT='2026-09-26';
export const CAP=215_000_000;
export const COMPONENTS:Record<Component,string>={aero:'공기역학',chassis:'섀시·서스펜션',power:'파워유닛 통합',reliability:'냉각·신뢰성'};
export const FACILITIES:Record<Facility,string>={medical:'의료 시설',factory:'설계·제작 공장',windTunnel:'풍동·CFD 센터',simulator:'드라이버 시뮬레이터',pitCentre:'피트 훈련 센터'};
export const STAFF_ROLES:Record<StaffRole,string>={principal:'팀 감독',technical:'기술 책임자',aero:'공기역학 책임자',engineer:'레이스 엔지니어',pit:'피트 크루 책임자',mechanic:'피트 정비사'};
export const TYRES:Record<Tyre,{name:string;color:string;life:number;pace:number}>={S:{name:'소프트',color:'#ff6069',life:20,pace:-.6},M:{name:'미디엄',color:'#ffcf49',life:32,pace:0},H:{name:'하드',color:'#edf1f7',life:46,pace:.6},I:{name:'인터미디어트',color:'#63da99',life:35,pace:1},W:{name:'웨트',color:'#69bfff',life:40,pace:2}};
export const OWNERSHIP=['자동차 제조사','기술·에너지 기업','개인 투자자','중동 왕실 자본','스포츠 투자 그룹','컨소시엄'];
export function emptyStats():Stats{return {points:0,wins:0,podiums:0,poles:0,starts:0,dnfs:0,fastest:0,sprintWins:0,finishes:Array(24).fill(0),qualifyingFinishes:Array(24).fill(0)};}
const grid=[
 ['woking','워킹 플랫아웃','TS','#ff9200','🇬🇧','Northline Drive',88,90,88,89,'Lorne Nolan','Lorne Nolan','NOL',1,'🇬🇧',26,92,99,40,'Oakley Prescott','Oakley Prescott','PRE',81,'🇦🇺',25,92,93,22],
 ['brackley','브래클리 스틴트','BV','#40d9bc','🇩🇪','Northline Drive',94,93,96,92,'Gabe Renwick','Gabe Renwick','REN',63,'🇬🇧',28,94,98,35,'Umberto Amato','Umberto Amato','AMA',12,'🇮🇹',20,94,93,8],
 ['maranello','마라넬로 디퓨저','FS','#ff4b56','🇮🇹','Valley Drive',93,92,92,90,'Cédric Lacroix','Cédric Lacroix','LAC',16,'🇲🇨',28,91,96,40,'Leland Holt','Leland Holt','HOL',44,'🇬🇧',41,94,92,55],
 ['miltonkeynes','밀턴킨스 스로틀','MW','#6399ff','🇦🇹','Cinder Drive',88,89,90,85,'Maarten van Beek','Maarten van Beek','BEE',3,'🇳🇱',28,96,97,60,'Grégoire Hamel','Grégoire Hamel','HML',6,'🇫🇷',21,87,89,5],
 ['faenza','파엔차 패독','MP','#a6b9ff','🇮🇹','Cinder Drive',82,82,87,83,'Lars Lindley','Lars Lindley','LIN',30,'🇳🇿',24,84,89,3,'Alan Leland','Alan Leland','LEL',41,'🇬🇧',19,76,81,1.2],
 ['enstone','엔스톤 시케인','OS','#fc8ccc','🇫🇷','Northline Drive',81,80,90,83,'Paul Guillot','Paul Guillot','GUI',10,'🇫🇷',30,89,89,12,'Fabián Cárdenas','Fabián Cárdenas','CAR',43,'🇦🇷',23,81,82,2],
 ['kannapolis','캐너폴리스 에어박스','GS','#d3d9e1','🇺🇸','Valley Drive',77,78,87,84,'Émile Olivier','Émile Olivier','OLI',31,'🇫🇷',30,89,89,7,'Otis Blackwood','Otis Blackwood','BLA',87,'🇬🇧',21,87,89,2.5],
 ['hinwil','힌빌 섹터','CC','#ff8c72','🇩🇪','Feld Works',75,78,81,79,'Niklas Hoffmann','Niklas Hoffmann','HOF',27,'🇩🇪',39,89,87,8,'Guilherme Borges','Guilherme Borges','BOR',5,'🇧🇷',21,81,84,2],
 ['grove','그로브 에어박스','SA','#37b1ff','🇬🇧','Northline Drive',75,74,88,79,'César Saldaña','César Saldaña','SAL',55,'🇪🇸',32,92,92,15,'Anan Srisai','Anan Srisai','SRI',23,'🇹🇭',30,88,89,10],
 ['northants','노샘프턴셔 트랙리밋','CS','#54c8a6','🇬🇧','Kiri Drive',73,74,75,72,'Félix Avendaño','Félix Avendaño','AVE',14,'🇪🇸',45,92,94,20,'Lorne Stafford','Lorne Stafford','STA',18,'🇨🇦',27,82,78,3],
 ['fishers','피셔스 순풍','FF','#b9b6ed','🇺🇸','Valley Drive',70,72,85,76,'Samuel Palacios','Samuel Palacios','PAL',11,'🇲🇽',36,87,82,10,'Väinö Virtanen','Väinö Virtanen','VIR',77,'🇫🇮',37,89,87,10],
] as const;
// Reserve and test drivers the teams named for 2026: the first one of each team takes the reserve seat, the others start as free agents.
const RESERVES=[
 ['woking','Luca Fontana','FON',150,'🇮🇹',21,79,80],
 ['brackley','Floyd Varney','VAR',151,'🇩🇰',24,78,79],
 ['brackley','Tristan Poirier','POI',152,'🇫🇷',23,77,79],
 ['maranello','Aldo Gatti','GAT',99,'🇮🇹',32,80,81],
 ['miltonkeynes','Yamato Takahashi','TAK',22,'🇯🇵',26,84,85],
 ['faenza','Aoi Ishikawa','ISH',155,'🇯🇵',25,77,78],
 ['faenza','Nolan Todorov','TOD',156,'🇧🇬',19,74,75],
 ['enstone','Kerem Mosley','MOS',157,'🇮🇳',26,74,74],
 ['kannapolis','Jett Dietrich','DIE',7,'🇦🇺',23,78,79],
 ['kannapolis','Ren Hayashi','HAY',159,'🇯🇵',32,76,77],
 ['hinwil','Ford Selby','SEL',160,'🇬🇧',18,73,74],
 ['grove','Luther Barton','BAR',161,'🇬🇧',24,76,76],
 ['grove','Valentin Möller','MLL',162,'🇫🇷',25,76,77],
 ['northants','Julian Carbone','CAR',163,'🇺🇸',21,76,77],
 ['northants','Sacha Visser','VIS',2,'🇧🇪',34,79,79],
 ['fishers','Zeng Gangzhuo','GAN',24,'🇨🇳',27,80,80],
 ['fishers','Chinedu Hopper','HOP',166,'🇺🇸',26,79,80],
] as const;
export const TEAM_CHOICES=[...grid.map(t=>({id:t[0],name:t[1],short:t[2],color:t[3],country:t[4],drivers:[t[11],t[20]],fictional:false}))];
const surnames=['Hartley','Moreau','Keller','Sato','Costa','Bianchi','Kim','Reed','Weber','Silva','Tanaka','Park','Durand','Wright','Rossi','Novak'];
const firsts=['Alex','Theo','Luca','Ryo','Gabriel','Marco','Minjun','Oliver','Leon','Rafael','Hiro','Jiho','Louis','James','Matteo','Adam'];
export function makeDriver(id:string,name:string,short:string,number:number,country:string,age:number,pace:number,qualifying:number,salary:number,team:string|null,role:Driver['role']='race',generated=false):Driver{return {id,name,short,number,country,age,team,role,pace,qualifying,racecraft:pace,tyreManagement:Math.min(98,pace+1),wet:pace-2,consistency:pace,fitness:96,sharpness:90,morale:80,potential:Math.min(99,pace+(age<25?10:2)),salary,contractEnd:2026+(number%3),superLicence:true,generated,stats:emptyStats(),career:emptyStats(),titles:0,nextContract:null};}
export function initialWorld(){const drivers:Driver[]=[],teams:Team[]=[],staff:Staff[]=[];
 grid.forEach((r,i)=>{const [id,name,short,color,country,engine,aero,chassis,power,reliability]=r;
  const seats:[string,string]=[`${id}-1`,`${id}-2`];
  for(let k=0;k<2;k++){const o=10+k*9;drivers.push(makeDriver(seats[k],String(r[o+1]),String(r[o+2]),Number(r[o+3]),String(r[o+4]),Number(r[o+5]),Number(r[o+6]),Number(r[o+7]),Number(r[o+8])*1e6,id));}
  const reserve=makeDriver(`${id}-reserve`,`${firsts[i]} ${surnames[i]}`,surnames[i].slice(0,3).toUpperCase(),100+i,country,20+i%4,67+i%8,69+i%7,450000,id,'reserve',true);drivers.push(reserve);
  const ids=Object.keys(STAFF_ROLES).map((role,j)=>{const sid=`staff-${id}-${role}`;staff.push({id:sid,name:`${firsts[(i+j)%16]} ${surnames[(i*3+j+5)%16]}`,role:role as StaffRole,skill:Math.max(65,aero-6+j),salary:(role==='principal'?5:1.3)*1e6,team:id,end:2028});return sid;});
  teams.push({id,name,short,color,country,engine,budget:160e6+(10-i)*8e6,capSpent:60e6,staff:ids,facilities:{medical:1,factory:i<4?4:3,windTunnel:i<4?4:2,simulator:3,pitCentre:3},car:{name:`${short}-26`,aero,chassis,power,reliability,level:1,condition:[100,100],spares:4,engineUses:[0,0],engines:[1,1],gridPenalty:[0,0]},research:{aero:0,chassis:0,power:0,reliability:0},projects:[],drivers:seats,reserve:reserve.id,development:'aero',stats:emptyStats(),titles:0,driverTitles:0,reputation:aero,hiredResearch:40,managementBudget:80e6,ownership:i<4?'자동차·모터스포츠 기업':'민간 투자 자본'});
 });
 const seated=new Set<string>();
 RESERVES.forEach((r,i)=>{const [team,name,short,number,country,age,pace,qualifying]=r;const t=teams.find(x=>x.id===team),first=!!t&&!seated.has(team);const d=makeDriver(`${team}-res26-${i}`,name,short,number,country,age,pace,qualifying,first?900000:600000,first?team:null,first?'reserve':'free');drivers.push(d);if(first&&t){seated.add(team);const old=drivers.find(x=>x.id===t.reserve);if(old){old.team=null;old.role='free';}t.reserve=d.id;}});
 for(let i=0;i<16;i++)drivers.push(makeDriver(`rookie-${i}`,`${firsts[(i+5)%16]} ${surnames[(i+8)%16]}`,`R${i+1}`,120+i,['🇰🇷','🇯🇵','🇬🇧','🇫🇷','🇩🇪','🇧🇷','🇮🇹','🇺🇸'][i%8],18+i%7,62+i%17,64+i%17,250000+(i%8)*160000,null,'free',true));
 for(let i=0;i<25;i++){const role=(Object.keys(STAFF_ROLES) as StaffRole[])[i%5];staff.push({id:`hire-${i}`,name:`${firsts[i%16]} ${surnames[(i+7)%16]}`,role,skill:67+(i*7)%30,salary:role==='principal'?3e6+i*170000:750000+i*95000,team:null,end:2026});}
 return {teams,drivers,staff};}
export function defaultStrategy(laps:number,sprint=false,wet=false):Strategy{return {startTyre:wet?'I':'M',pace:'balanced',energy:'balanced',plan:sprint?[]:[{lap:Math.round(laps*.44),tyre:'H'}],autoPit:true,teamOrder:'race',pitNext:null};}
export const SOURCES:{name:string;url:string}[]=[];
