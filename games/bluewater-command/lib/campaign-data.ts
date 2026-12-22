import type {Island,SeaMap} from './naval';
import {enabledHidden} from './campaign-hidden';
// Data for the World War scenarios. Side A: Allies/Entente. Side B: Axis/Central Powers.
// Only the great powers field fleets (the rest is kept in campaign-hidden.ts). Smaller countries appear as lands to occupy or liberate;
// their supply goes to the leading navy of their side.
// Sea control runs from -100 (side B) to +100 (side A). Turn length is two months.
export type Side='A'|'B';
export type ScenarioId='pacific'|'ww2'|'ww1';
export type ZoneDef={id:string;name:string;theatre:'pacific'|'atlantic';map:string;x:number;y:number;links:string[]};
const zone=(id:string,name:string,theatre:ZoneDef['theatre'],map:string,x:number,y:number,links:string):ZoneDef=>({id,name,theatre,map,x,y,links:links.split(' ')});
// x/y use the dispatch chart (1000 = 360° of longitude); values over 1000 are east of the date line.
export const ZONES:ZoneDef[]=[
 zone('korea','대한해협 · 동중국해','pacific','tsushima',846,163,'japan malacca'),
 zone('japan','일본 근해','pacific','homeland',900,142,'korea aleutian philippine'),
 zone('aleutian','알류샨 · 베링해','pacific','bering',996,96,'japan central'),
 zone('central','중부 태평양','pacific','ocean',1000,192,'aleutian philippine hawaii'),
 zone('hawaii','하와이','pacific','homeland',1068,196,'central solomon'),
 zone('philippine','필리핀해','pacific','archipelago',876,212,'japan malacca central solomon'),
 zone('solomon','솔로몬 · 산호해','pacific','solomon',938,284,'philippine hawaii'),
 zone('malacca','말라카 · 동인도','pacific','malacca',800,250,'korea philippine indian'),
 zone('indian','인도양','pacific','ocean',720,262,'malacca satlantic emed'),
 zone('norwegian','노르웨이해','atlantic','lofoten',508,64,'channel natlantic'),
 zone('baltic','발트해','atlantic','inland',553,88,'channel'),
 zone('america','북미 동부 · 카리브해','atlantic','caribbean',306,172,'natlantic satlantic'),
 zone('natlantic','북대서양','atlantic','ocean',392,106,'norwegian america channel eatlantic'),
 zone('channel','북해 · 영국 해협','atlantic','channel',503,102,'norwegian baltic natlantic eatlantic'),
 zone('eatlantic','동대서양','atlantic','ocean',452,152,'natlantic channel wmed satlantic'),
 zone('wmed','서지중해','atlantic','sicily',516,143,'eatlantic emed'),
 zone('emed','동지중해','atlantic','aegean',572,153,'wmed indian'),
 zone('satlantic','남대서양','atlantic','ocean',428,322,'america eatlantic indian'),
];
export const zoneDef=(id:string)=>ZONES.find(z=>z.id===id)!;
/** `core` homelands and `route` lands cannot be taken; they supply a navy while its sea is not closed. */
export type LandDef={id:string;name:string;zone:string;owner:string;controller:string;income:number;cost:number;core?:boolean;flag?:string};
const land=(id:string,name:string,zoneId:string,owner:string,controller:string,income:number,cost:number,extra:Partial<LandDef>={}):LandDef=>({id,name,zone:zoneId,owner,controller,income,cost,...extra});
export type Goal={lands?:string[];control?:[string,number][];hold?:{zones:string[];count:number}};
export type NationDef={id:string;name:string;side:Side;playable?:boolean;free?:boolean;fictional?:boolean;joins:number;starts?:number;income:number;home:string;goal:Goal;goalText:string;brief:string;fleets:{name:string;zone:string;ships:string}[]};
export type HistoricalOp={id:string;name:string;zone:string;from:number;to:number;text:string};
export type ScenarioDef={id:ScenarioId;name:string;period:string;year:number;month:number;turns:number;zones:string[];view:[number,number,number,number];summary:string;control:Record<string,number>;opens?:Record<string,number>;lands:LandDef[];nations:NationDef[];sideGoal:Record<Side,Goal>;past:{turn:number;land?:[string,string];control?:[string,number][]}[];ops:HistoricalOp[];refit?:Record<string,number>};
const PACIFIC=ZONES.filter(z=>z.theatre==='pacific').map(z=>z.id),ATLANTIC=ZONES.filter(z=>z.theatre==='atlantic').map(z=>z.id);
const pacificLands=[
 land('japan','일본 본토','japan','JP','JP',5,0,{core:true}),
 land('korea','한국','korea','KR','JP',2,14),
 land('china','중국 해안','korea','ROC','JP',2,12),
 land('philippines','필리핀','philippine','PH','US',3,10,{flag:'🇵🇭'}),
 land('marianas','마리아나 제도','philippine','JP','JP',1,8),
 land('malaya','말레이 · 싱가포르','malacca','GB','GB',3,10),
 land('indies','네덜란드령 동인도','malacca','NL','NL',3,10),
 land('burma','버마','indian','GB','GB',2,9),
 land('india','인도 · 실론','indian','GB','GB',3,0,{core:true}),
 land('newguinea','뉴기니 · 솔로몬','solomon','CW','CW',2,8),
 land('australia','호주','solomon','CW','CW',2,0,{core:true}),
 land('wake','웨이크 · 길버트','central','US','US',1,6),
 land('marshalls','마셜 제도','central','JP','JP',1,8),
 land('hawaii','하와이','hawaii','US','US',4,0,{core:true}),
 land('aleutians','알류샨 열도','aleutian','US','US',1,6),
];
const pacificNations=(join:number):NationDef[]=>[
 {id:'US',name:'미국',side:'A',playable:true,joins:join,starts:join,income:4,home:'hawaii',goal:{lands:['philippines','marianas'],control:[['japan',0]]},goalText:'필리핀과 마리아나 제도를 우리 편으로 두고 일본 근해에서 일본의 우세 끝내기',brief:'진주만 직후의 항모 중심 함대. 초반을 버티면 1943년부터 새 전함과 항모가 쏟아집니다.',fleets:[
  {name:'제16기동부대',zone:'hawaii',ships:'Enterprise San_Francisco Louisville Monaghan Ward'},
  {name:'제17기동부대',zone:'central',ships:'Lexington Astoria Minneapolis Sims Clemson'},
  {name:'아시아 함대',zone:'philippine',ships:'Houston Boise John_D._Edwards Pope Sealion Salmon'}]},
 {id:'JP',name:'일본',side:'B',playable:true,joins:join,starts:join,income:6,home:'japan',goal:{hold:{zones:PACIFIC,count:5}},goalText:'마지막 턴까지 태평양·인도양 해역 9곳 가운데 5곳 이상 유지',brief:'개전 초 가장 강한 함대. 시간이 갈수록 불리하므로 초반에 전선을 넓혀야 합니다.',fleets:[
  {name:'제1항공함대',zone:'japan',ships:'Akagi Kaga Hiei Kirishima Kagerō Hamakaze'},
  {name:'제2항공전대',zone:'philippine',ships:'Shōkaku Zuikaku Tone Yukikaze Shiratsuyu I-26'},
  {name:'남방부대',zone:'malacca',ships:'Kongō Haruna Atago Takao Fubuki Ikazuchi'},
  {name:'연합함대 주력',zone:'japan',ships:'Nagato Mutsu Myōkō Haguro Akatsuki Shigure'}]},
 {id:'GB',name:'영국',side:'A',playable:true,joins:1,starts:join,income:4,home:'indian',goal:{lands:['malaya','burma'],control:[['indian',60],['malacca',60]]},goalText:'말레이와 버마를 우리 편으로 두고 인도양과 말라카 제해권 +60 달성',brief:'인도양을 지키는 동방함대. 말라카를 되찾아야 끝나는 전역입니다.',fleets:[
  {name:'Z 부대',zone:'malacca',ships:'Prince_of_Wales Repulse Dorsetshire Electra Express'},
  {name:'동방함대',zone:'indian',ships:'Hermes Resolution Ramillies Kent Vanquisher Walker'},
  {name:'남서태평양 전대',zone:'solomon',ships:'Exeter HMS_Enterprise Emerald Jervis Nubian'}]},
];
const europeLands=[
 land('britain','영국 본토','channel','GB','GB',5,0,{core:true}),
 land('france','프랑스','channel','FR','FR',4,13),
 land('lowlands','네덜란드 · 벨기에','channel','NL','NL',2,10),
 land('norway','노르웨이','norwegian','NO','NO',2,9),
 land('denmark','덴마크','baltic','DK','DK',1,7),
 land('poland','폴란드','baltic','PL','PL',2,9),
 land('germany','독일 본토','baltic','DE','DE',6,0,{core:true}),
 land('leningrad','레닌그라드','baltic','SU','SU',3,0,{core:true}),
 land('gibraltar','지브롤터','eatlantic','GB','GB',1,0,{core:true}),
 land('northafrica','북아프리카','wmed','FR','FR',2,10),
 land('italy','이탈리아 본토','wmed','IT','IT',4,0,{core:true}),
 land('greece','그리스','emed','GR','GR',2,9,{flag:'🇬🇷'}),
 land('egypt','이집트 · 수에즈','emed','GB','GB',2,12),
 land('usa','미국 동해안','america','US','US',5,0,{core:true}),
];
export const SCENARIOS:ScenarioDef[]=[
{id:'pacific',name:'태평양 전쟁',period:'1941년 12월 ~ 1945년 8월',year:1941,month:12,turns:23,zones:PACIFIC,view:[655,70,475,275],
 summary:'하와이에서 인도양까지 해역 9곳. 항공모함과 섬을 두고 다투는 전역입니다.',
 control:{japan:-90,korea:-90,philippine:-45,malacca:-40,central:0,aleutian:20,solomon:45,hawaii:80,indian:60},
 lands:pacificLands,nations:[...pacificNations(1),...enabledHidden('pacific')],sideGoal:{A:{lands:['philippines','marianas'],control:[['japan',0]]},B:{hold:{zones:PACIFIC,count:5}}},past:[],
 ops:[
  {id:'java',name:'자바해 해전',zone:'malacca',from:2,to:3,text:'동인도로 향하는 길목입니다.'},
  {id:'midway',name:'미드웨이',zone:'central',from:4,to:5,text:'항공모함 결전입니다.'},
  {id:'guadalcanal',name:'과달카날',zone:'solomon',from:6,to:8,text:'솔로몬의 섬을 두고 벌인 소모전입니다.'},
  {id:'leyte',name:'레이테만',zone:'philippine',from:18,to:19,text:'필리핀 앞바다의 대규모 해전입니다.'}],
 refit:{Nevada:194212,Pennsylvania:194204,Tennessee:194204,Maryland:194204,Colorado:194204,California:194405,'West Virginia':194407,Valiant:194208,'Queen Elizabeth':194206}},
{id:'ww2',name:'제2차 세계대전',period:'1939년 9월 ~ 1945년 8월',year:1939,month:9,turns:36,zones:ZONES.map(z=>z.id),view:[232,30,900,330],
 summary:'세계의 바다 18곳. 유럽에서 시작해 1941년 12월 태평양까지 번집니다.',
 control:{norwegian:20,baltic:-60,america:80,natlantic:40,channel:40,eatlantic:40,wmed:0,emed:20,satlantic:40,japan:-90,korea:-90,philippine:-10,malacca:20,central:0,aleutian:20,solomon:50,hawaii:80,indian:70},
 opens:Object.fromEntries(PACIFIC.filter(z=>z!=='indian').map(z=>[z,14])),
 lands:[...europeLands,...pacificLands],
 nations:[
  {id:'GB',name:'영국',side:'A',playable:true,joins:1,income:3,home:'channel',goal:{lands:['france','norway','lowlands','poland'],control:[['baltic',80],['wmed',60],['emed',60]]},goalText:'프랑스·노르웨이·저지대·폴란드를 우리 편으로 두고 발트해 제해권 +80, 지중해 두 해역 제해권 +60 달성',brief:'가장 큰 해군이지만 지킬 바다도 가장 넓습니다. 어디를 비울지가 승부처입니다.',fleets:[
   {name:'본토함대',zone:'channel',ships:'Nelson Rodney Ark_Royal Norfolk Jervis Jersey'},
   {name:'북방 초계대',zone:'natlantic',ships:'Hood Renown Sheffield Belfast Cossack Kelly'},
   {name:'지중해함대',zone:'emed',ships:'Warspite Malaya Ajax Nubian Electra Truant'},
   {name:'남대서양 전대',zone:'satlantic',ships:'Exeter Dorsetshire Kent Express'}]},
  {id:'FR',name:'프랑스',side:'A',playable:true,joins:1,income:1,home:'wmed',goal:{lands:['france','northafrica','poland','norway'],control:[['baltic',60],['wmed',60],['emed',60]]},goalText:'프랑스·북아프리카를 지키고 폴란드·노르웨이를 해방하며 발트해와 지중해 두 해역 제해권 +60 달성',brief:'빠른 함대로 지중해를 지킵니다. 본토가 넘어가도 함대는 계속 싸웁니다.',fleets:[
   {name:'대서양 기동부대',zone:'eatlantic',ships:'Dunkerque Strasbourg Montcalm Gloire Le_Fantasque Le_Triomphant'},
   {name:'지중해 함대',zone:'wmed',ships:'Provence Bretagne Algérie Foch Le_Terrible Casabianca'}]},
  {id:'DE',name:'독일',side:'B',playable:true,joins:1,income:14,home:'baltic',goal:{hold:{zones:ATLANTIC,count:2}},goalText:'마지막 턴까지 대서양·지중해 해역 9곳 가운데 2곳 이상 유지',brief:'수는 적지만 강한 전함과 잠수함. 적을 나누어 상대하고 수송로를 끊어야 합니다.',fleets:[
   {name:'대양 전투단',zone:'baltic',ships:'Scharnhorst Gneisenau Admiral_Hipper Leberecht_Maass Hans_Lody Karl_Galster'},
   {name:'발트 순양전대',zone:'baltic',ships:'Blücher Admiral_Scheer Königsberg Köln Leipzig'},
   {name:'통상 파괴대',zone:'satlantic',ships:'Admiral_Graf_Spee Deutschland'},
   {name:'잠수함대',zone:'natlantic',ships:'U-47 U-48'}]},
  {id:'IT',name:'이탈리아',side:'B',playable:true,joins:6,starts:6,income:4,home:'wmed',goal:{lands:['greece'],hold:{zones:['wmed','emed'],count:1}},goalText:'그리스를 우리 편으로 두고 마지막 턴까지 지중해 두 해역 가운데 1곳 이상 유지',brief:'지중해 한가운데의 고속 함대. 영국 지중해함대를 막고 그리스를 차지해야 합니다.',fleets:[
   {name:'제1함대',zone:'wmed',ships:'Giulio_Cesare Conte_di_Cavour Zara Fiume Maestrale Libeccio'},
   {name:'제2함대',zone:'wmed',ships:'Vittorio_Veneto Trento Bolzano Lanciere Ascari Scirè'}]},
  {id:'SU',name:'소련',side:'A',playable:true,joins:11,starts:11,income:3,home:'baltic',goal:{lands:['poland','norway'],control:[['baltic',60]]},goalText:'폴란드와 노르웨이를 우리 편으로 두고 발트해 제해권 +60 달성',brief:'발트해에 갇힌 함대로 시작합니다. 동맹의 지원을 받아 바닷길을 뚫어야 합니다.',fleets:[
   {name:'발트 함대',zone:'baltic',ships:'Gangut Petropavlovsk Kirov Maxim_Gorky Storozhevoy L-3'},
   {name:'북방 함대',zone:'norwegian',ships:'Gremyashchy Sokrushitelny K-21'}]},
  ...pacificNations(14).filter(n=>n.id!=='GB').map(n=>n.id==='US'?{...n,home:'america',goal:{lands:['philippines'],control:[['central',50]] as [string,number][]},goalText:'필리핀을 우리 편으로 두고 중부 태평양 제해권 +50 달성',brief:'두 바다에서 동시에 싸웁니다. 새로 만든 함대를 어느 쪽에 보낼지 정해야 합니다.',fleets:[...n.fleets,{name:'대서양 함대',zone:'america',ships:'Texas New_York Wasp Ranger Gleaves Benson'}]}:{...n,income:8,goal:{hold:{zones:PACIFIC,count:7}},goalText:'마지막 턴까지 태평양·인도양 해역 9곳 가운데 7곳 이상 유지'}),
  ...enabledHidden('ww2'),
 ],
 sideGoal:{A:{lands:['france','philippines'],control:[['baltic',60]]},B:{hold:{zones:ZONES.map(z=>z.id),count:10}}},
 past:[
  {turn:1,land:['poland','DE'],control:[['baltic',-80]]},
  {turn:4,land:['denmark','DE']},{turn:5,land:['norway','DE'],control:[['norwegian',-55]]},
  {turn:5,land:['lowlands','DE']},{turn:5,land:['france','DE'],control:[['channel',10],['eatlantic',10],['wmed',-15],['emed',10]]},
  {turn:10,land:['greece','DE'],control:[['emed',-10],['wmed',-20]]},
  {turn:13,control:[['natlantic',20],['norwegian',-35],['philippine',-45],['malacca',-40]]}],
 ops:[
  {id:'norway',name:'노르웨이 해전',zone:'norwegian',from:4,to:5,text:'피오르를 두고 벌인 해전입니다.'},
  {id:'matapan',name:'마타판곶 해전',zone:'emed',from:9,to:10,text:'동지중해의 야간 해전입니다.'},
  {id:'bismarck',name:'비스마르크 추격전',zone:'natlantic',from:10,to:11,text:'북대서양의 전함 추격전입니다.'},
  {id:'midway2',name:'미드웨이',zone:'central',from:17,to:18,text:'항공모함 결전입니다.'},
  {id:'normandy',name:'노르망디 상륙',zone:'channel',from:29,to:30,text:'프랑스로 향하는 상륙 함대를 지킵니다.'},
  {id:'leyte2',name:'레이테만',zone:'philippine',from:31,to:32,text:'필리핀 앞바다의 대규모 해전입니다.'}],
 refit:{Nevada:194212,Pennsylvania:194204,Tennessee:194204,Maryland:194204,Colorado:194204,California:194405,'West Virginia':194407}},
{id:'ww1',name:'제1차 세계대전',period:'1914년 8월 ~ 1918년 11월',year:1914,month:8,turns:26,zones:ATLANTIC,view:[250,35,370,335],
 summary:'드레드노트의 시대. 북해의 대함대와 대양함대가 마주 보고, 지중해와 남대서양에서도 싸웁니다.',
 control:{norwegian:30,baltic:-60,america:60,natlantic:45,channel:20,eatlantic:40,wmed:20,emed:-10,satlantic:20},
 lands:[
  land('britain','영국 본토','channel','GB','GB',5,0,{core:true}),
  land('france','프랑스','eatlantic','FR','FR',4,0,{core:true}),
  land('belgium','벨기에','channel','BE','DE',2,11,{flag:'🇧🇪'}),
  land('germany','독일 본토','baltic','DE','DE',6,0,{core:true}),
  land('petrograd','페트로그라드','baltic','RU','RU',3,0,{core:true}),
  land('balticcoast','발트 연안','baltic','RU','RU',2,10),
  land('scotland','오크니 · 셰틀랜드','norwegian','GB','GB',2,10),
  land('italy','이탈리아 본토','wmed','IT','IT',3,0,{core:true}),
  land('dardanelles','다르다넬스','emed','TR','TR',3,13),
  land('egypt','이집트 · 수에즈','emed','GB','GB',2,12),
  land('cameroon','독일령 카메룬','satlantic','DE','DE',1,7),
  land('azores','아조레스 항로','natlantic','PT','PT',2,9,{flag:'🇵🇹'}),
  land('usa','미국 동해안','america','US','US',3,0,{core:true})],
 nations:[
  {id:'GB',name:'영국',side:'A',playable:true,joins:1,income:2,home:'channel',goal:{lands:['belgium'],control:[['baltic',80]]},goalText:'벨기에를 해방하고 발트해 제해권 +80 달성',brief:'세계 최대의 드레드노트 함대. 대양함대를 항구 밖에서 꺾어야 합니다.',fleets:[
   {name:'대함대',zone:'channel',ships:'Iron_Duke Marlborough Erin Bellerophon Acasta Shark'},
   {name:'순양전함대',zone:'norwegian',ships:'Lion Queen_Mary Arethusa Glasgow Dreadnought E9'},
   {name:'남대서양 전대',zone:'satlantic',ships:'Invincible Bristol Kent_(1901)'}]},
  {id:'DE',name:'독일',side:'B',playable:true,joins:1,income:12,home:'baltic',goal:{hold:{zones:ATLANTIC,count:3}},goalText:'마지막 턴까지 해역 9곳 가운데 3곳 이상 유지',brief:'수는 뒤지지만 장갑이 두꺼운 대양함대. 영국 함대를 나누어 꺾어야 합니다.',fleets:[
   {name:'대양함대 전열',zone:'baltic',ships:'König Grosser_Kurfürst Kaiser Friedrich_der_Grosse V-25 V-26'},
   {name:'정찰함대',zone:'channel',ships:'Seydlitz Moltke Von_der_Tann Derfflinger U-9'},
   {name:'제2전대',zone:'baltic',ships:'Nassau Westfalen'},
   {name:'순양 전대',zone:'satlantic',ships:'Dresden Emden'},
   {name:'지중해 잠수함대',zone:'emed',ships:'U-35 U-38'}]},
  {id:'FR',name:'프랑스',side:'A',playable:true,joins:1,income:1,home:'eatlantic',goal:{lands:['belgium'],control:[['emed',60],['wmed',60],['baltic',50]]},goalText:'벨기에를 해방하고 지중해 두 해역 제해권 +60, 발트해 제해권 +50 달성',brief:'지중해를 맡은 함대입니다. 다르다넬스를 열고 북해의 동맹을 도와야 합니다.',fleets:[
   {name:'지중해 함대',zone:'wmed',ships:'Courbet Jean_Bart Waldeck-Rousseau Casque Bisson Curie'}]},
  {id:'RU',name:'러시아',side:'A',playable:true,joins:1,income:3,home:'baltic',goal:{control:[['baltic',60]]},goalText:'발트해 제해권 +60 달성',brief:'좁은 발트해에서 독일 함대와 맞섭니다. 새 전함이 들어올 때까지 버티십시오.',fleets:[
   {name:'발트 함대',zone:'baltic',ships:'Bogatyr Admiral_Makarov Novik Sevastopol'}]},
  {id:'IT',name:'이탈리아',side:'A',playable:true,joins:6,starts:6,income:2,home:'wmed',goal:{lands:['dardanelles'],control:[['wmed',80],['emed',80],['baltic',20]]},goalText:'다르다넬스를 점령하고 지중해 두 해역 제해권 +80, 발트해 제해권 +20 달성',brief:'1915년에 참전합니다. 지중해의 주도권을 놓고 동쪽으로 나아가십시오.',fleets:[
   {name:'이탈리아 전함대',zone:'wmed',ships:'Dante_Alighieri Giulio_Cesare Conte_di_Cavour Quarto Indomito Ardito'}]},
  {id:'TR',name:'오스만 제국',side:'B',joins:2,income:7,home:'emed',goal:{},goalText:'',brief:'',fleets:[{name:'오스만 함대',zone:'emed',ships:'Yavuz_Sultan_Selim Midilli Hamidiye Muavenet-i_Milliye'}]},
  {id:'US',name:'미국',side:'A',joins:17,income:2,home:'america',goal:{},goalText:'',brief:'',fleets:[{name:'제6전투전대',zone:'america',ships:'New_York Texas Arkansas Smith Lamson'}]}],
 sideGoal:{A:{lands:['belgium','dardanelles'],control:[['baltic',80]]},B:{hold:{zones:ATLANTIC,count:3}}},
 past:[{turn:5,land:['cameroon','GB'],control:[['satlantic',50]]}],
 ops:[
  {id:'falkland',name:'포클랜드 해전',zone:'satlantic',from:2,to:3,text:'남쪽 바다의 순양전대를 쫓습니다.'},
  {id:'dogger',name:'도거뱅크 해전',zone:'channel',from:3,to:4,text:'순양전함끼리 맞붙은 해전입니다.'},
  {id:'gallipoli',name:'다르다넬스',zone:'emed',from:4,to:7,text:'해협을 여는 작전입니다.'},
  {id:'jutland',name:'유틀란트 해전',zone:'channel',from:11,to:12,text:'두 나라 주력함대의 결전입니다.'}]},
];
export const scenarioDef=(id:string)=>{const s=SCENARIOS.find(s=>s.id===id);if(!s)throw new Error('시나리오를 확인하십시오.');return s;};
/** Russia uses the pre-Soviet part of the Soviet ship list; Free French ships use the French one. */
export const fleetNation=(id:string)=>id==='FF'?'FR':id==='RU'?'SU':id;
const island=(rows:number[][]):Island[]=>rows.map(([x,y,rx,ry,angle=0],i)=>({x,y,rx,ry,angle,seed:i*3+7}));
export const CAMPAIGN_MAPS:SeaMap[]=[
 {id:'ocean',name:'대양',region:'원양 · 개방 수역',coords:'원양 항로',climate:'temperate',terrain:'개방 수역',description:'엄폐할 섬이 없는 먼바다. 사거리와 진형, 함재기가 승부를 가릅니다.',sea:'#123a52',land:'#5c7a64',islands:[],captureZones:[{x:800,y:480},{x:1200,y:800},{x:1600,y:1120}]},
 {id:'archipelago',name:'필리핀 군도',region:'서태평양 · 필리핀해',coords:'12° N · 125° E',climate:'tropic',terrain:'군도',description:'큰 섬 사이의 해협으로 전대가 갈라집니다. 한쪽 해협을 뚫고 나와 측면을 노리십시오.',sea:'#125063',land:'#4a7a55',islands:island([[980,330,270,170,.35],[1440,1270,280,170,.3],[1210,800,90,75],[520,1250,130,90,-.4],[1880,340,125,90,.4]]),captureZones:[{x:760,y:800},{x:1200,y:1010},{x:1640,y:800}]},
 {id:'homeland',name:'본토 연안',region:'본토 방어 수역',coords:'연안 방어선',climate:'temperate',terrain:'연안',description:'길게 뻗은 해안을 등지고 싸웁니다. 북쪽 육지를 엄폐물로 삼거나 남쪽 바다로 우회하십시오.',sea:'#174458',land:'#5f7f5e',islands:island([[1200,-330,1250,760,.05],[1660,1290,110,75,.3]]),captureZones:[{x:800,y:760},{x:1200,y:700},{x:1600,y:820}]},
 {id:'sicily',name:'시칠리아 해협',region:'지중해 · 시칠리아',coords:'37° N · 11° E',climate:'med',terrain:'해협',description:'시칠리아와 튀니지 사이의 좁은 바다. 가운데 섬을 끼고 도는 기동이 중요합니다.',sea:'#164a63',land:'#93895f',islands:island([[1330,-160,520,560,.1],[900,1840,680,650,-.06],[1240,860,85,65,.3]]),captureZones:[{x:800,y:700},{x:1200,y:640},{x:1600,y:900}]},
 {id:'inland',name:'발트 내해',region:'북유럽 · 발트해',coords:'56° N · 18° E',climate:'arctic',terrain:'내해',description:'양쪽 해안과 큰 섬이 바다를 좁힙니다. 어뢰와 기습을 조심하며 항로를 지키십시오.',sea:'#25475a',land:'#74877a',islands:island([[1100,-420,1150,800,.04],[1300,2030,1180,830,.03],[1200,900,115,150,.4]]),captureZones:[{x:780,y:800},{x:1200,y:620},{x:1620,y:830}]},
];
