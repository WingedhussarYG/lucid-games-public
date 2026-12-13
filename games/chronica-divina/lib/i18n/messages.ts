import {randomGalaxy} from './random-galaxy';
import {rebellionV2} from './rebellion-v2';
import {bulkActions} from './bulk-actions';
import {surfaceExpansion} from './surface-expansion';
import {aiInvasions} from './ai-invasions';
import {surface} from './surface';
import {nationNames} from './nation-names';
import {starNamePairs} from '../galaxy-data';
import {hulls,vesselName} from '../ships';
import {help} from './ui-help';
import {notices} from './ui-notices';
import {fragments} from './ui-fragments';
import {speciesLore} from './species-lore';
import {goodsNames} from './goods';
import {rules} from './rules';
import {engineering} from './engineering';
import {defence} from './defence';
import {events} from './events';
import {arsenal} from './arsenal';
import {errors} from './errors';
import {connections} from './connections';
import {journal} from './journal';
import {journalMore} from './journal-more';
import {sovereigntyLog} from './sovereignty-log';
import {worldDetails} from './world-details';
import {core} from './ui-core';
import {panels} from './ui-panels';
import {actions} from './ui-actions';
import {dynamic} from './ui-dynamic';
import {dataLabels} from './data-labels';
import {properNames} from './proper-names';
import {speciesRevision} from './species-revision';
import {megaConquest} from './mega-conquest';
export type MessageRow=readonly [string,string,string,string,string,string,string];
const parse=(text:string)=>text.trim().split('\n').filter(Boolean).map(line=>{const row=line.split('|');if(row.length!==7)throw Error('Invalid locale row: '+row[0]);return row as unknown as MessageRow;});
const catalogue:MessageRow[]=[...parse(randomGalaxy),...parse(rebellionV2),...parse(bulkActions),...parse(surfaceExpansion),...parse(aiInvasions),...parse(surface),...parse(core),...parse(worldDetails),...parse(sovereigntyLog),...parse(journalMore),...parse(journal),...parse(connections),...parse(errors),...parse(arsenal),...parse(events),...parse(defence),...parse(engineering),...parse(rules),...parse(goodsNames),...parse(speciesLore),...parse(fragments),...parse(notices),...parse(help),...parse(panels),...parse(actions),...parse(dynamic),...parse(dataLabels),...properNames.trim().split('\n').map(line=>{const [ko,name]=line.split('|');return [ko,name,name,name,name,name,name] as MessageRow;})];

const lookup=new Map([...catalogue,...nationNames,...parse(speciesRevision),...parse(megaConquest)].map(row=>[row[0],row]));
// Faction short names once stored as the first seven characters of the full name read as the full name.
for(const row of nationNames)if(row[0].length>7&&!lookup.has(row[0].slice(0,7))){const cut:MessageRow=[row[0].slice(0,7),row[1],row[2],row[3],row[4],row[5],row[6]];lookup.set(cut[0],cut);}
// Generated star and planet names stored in Korean (campaigns created in Korean) read in the Latin spelling elsewhere.
for(const [ko,latin] of starNamePairs)for(const n of ['',' I',' II',' III'])if(!lookup.has(ko+n)){const l=latin+n,row:MessageRow=[ko+n,l,l,l,l,l,l];lookup.set(ko+n,row);}
const classNames=['급',' class',' clase','級','级','-Klasse',' classe'];
for(const hull of hulls)for(let race=0;race<15;race++){
 const source=vesselName(hull,race);if(lookup.has(source))continue;
 const traditional=source.match(/^(.*)급(?: (.*))?$/),culture=source.match(/^(.*) (\d+)형$/);
 const parts=traditional||culture;if(!parts||!lookup.has(parts[1]))continue;
 const root=lookup.get(parts[1])!;
 const row=[source,...[1,2,3,4,5,6].map(column=>culture?`${root[column]} Mk ${parts[2]}`:`${root[column]}${classNames[column]}${parts[2]?' '+(lookup.get(parts[2])?.[column]??parts[2]):''}`)] as unknown as MessageRow;
 lookup.set(source,row);
}
// Apply the novel spelling to built-in dictionary values only. Never rewrite user saves.
const novelNames41:Record<string,string>={
 "엘다 연합": "Eltha Union",
 "에바 제국": "Eva Empire",
 "카파시아 왕국": "Kingdom of Capasia",
 "신 벨로키아": "New Bellokia",
 "집행 전단": "Legion of Enforcement",
 "초신성 연맹": "Supernova League",
 "초신성 반란군": "Supernova Rebels",
 "우마르 고왕국": "Umar Old Kingdom",
 "카빌라 선봉군": "Kavila Vanguard",
 "카빌라 본 함대": "Kavila Main Fleet",
 "카빌라 수확자": "Kavila Harvesters",
 "크라시아 공화국 의회 사병": "Krasian Republic Parliamentary Private Army",
 "레오나드 왕국": "Kingdom of Leonard",
 "가빈 신정 왕국": "Gabin Theocratic Kingdom",
 "타락한 헤테보잔 반란군": "Fallen Hetebozan Rebels",
 "헤테보잔 제국": "Hetebozan Empire",
 "에트루리아 제국": "Etrurian Empire",
 "차원 의회": "Dimensional Council",
 "킹덤 본 함대": "Kingdom Main Fleet",
 "킹덤 협력 세력": "Kingdom Auxiliaries",
 "헤테보잔 맹약단": "Hetebozan Pact Guard",
 "세르니아 연방": "Sernian Federation",
 "야민 부족 연맹": "Yamin Tribal Confederation",
 "우주 무역 연합": "Space Trade Alliance",
 "카카루쿠": "Kakaruku",
 "헤테보잔 추방 함대": "Hetebozan Exile Fleet",
 "차원 의회 접경 동맹": "Frontier League of the Dimensional Council",
 "구 벨로키아": "Old Bellokia",
 "미르 용제국": "Mir Dragon Empire",
 "크라시아 공화국 헥터": "Krasian Republic Hector",
 "초신성 무인 기갑단": "Supernova Automaton Corps",
 "차원 의회 재건단": "Dimensional Reconstruction Corps",
 "망크피 연합 왕국": "United Kingdom of Mankpi",
 "자유의 아들들": "Sons of Freedom",
 "브랜디아": "Brandia",
 "엘다 유산 연합": "Eltha Heritage Union",
 "엘다": "Eltha",
 "벨로키아": "Bellokia",
 "벨로키아 왕국": "Kingdom of Bellokia",
 "카파시아": "Capasia",
 "카빌라": "Kavila",
 "카빌라 군체": "Kavila Hive",
 "가빈": "Gabin",
 "가빈 신성 제국": "Holy Gabin Empire",
 "크라시아": "Krasia",
 "크라시아 공화국": "Krasian Republic",
 "오르도스 연방": "Ordos Federation",
 "킹덤": "Kingdom",
 "킹덤의 아이들": "Children of Kingdom",
 "킹덤 선봉대": "Kingdom Vanguard",
 "세르니아": "Sernia",
 "에트루리아": "Etruria",
 "헤테보잔": "Hetebozan",
 "헤테보잔 자치령": "Hetebozan Autonomous Territory",
 "브레나": "Brena",
 "야민": "Yamin",
 "우마르": "Umar",
 "미르": "Mir",
 "초신성연맹": "Supernova League",
 "집행전단": "Legion of Enforcement",
 "세위카를": "Seo’yi’kaar",
 "이세벨": "Jezebel",
 "란 에브": "Lahn Ev",
 "데카르": "Dekar",
 "제노아": "Genoa",
 "사이린": "Sairin",
 "사이린 발렌티나": "Sairin Valentina",
 "뱅상": "Vancsang",
 "뱅상 디토마소": "Vancsang Detomatho",
 "제레미 코르비누스": "Jeremy Corvinus",
 "제레미아 코르비누스": "Jeremiah Corvinus",
 "제레미야 코르비누스": "Jeremiah Corvinus",
 "카리우스": "Carius",
 "카리우스 섭정": "Regent Carius",
 "트라톤 국왕": "King Traton",
 "이니그마 여왕": "Queen Enigma",
 "이졸데 여제": "Empress Isolde",
 "헥터": "Hector",
 "사르지": "Sarji",
 "아르발린": "Arvalin",
 "아키젠": "Akizen",
 "그란디아스": "Grandias",
 "로잘린": "Rosalin",
 "콘월": "Cornwall",
 "레오나드": "Leonard",
 "판테온": "Pantheon",
 "시트리": "Sitri",
 "멘타트": "Mentat"
};
const spellings41:Record<string,string>={"ELTHA Alliance": "Eltha Union", "ELTHA": "Eltha", "Kabila": "Kavila", "KABILA": "KAVILA", "Capacia": "Capasia", "Kapasia": "Capasia", "Velokia": "Bellokia", "Sewikarl": "Seo’yi’kaar", "Ran Eve": "Lahn Ev", "Vancsang Di Tommaso": "Vancsang Detomatho", "Vincent Di Tommaso": "Vancsang Detomatho", "Karius": "Carius", "Holy Gavin Empire": "Holy Gabin Empire", "Krasia Republic": "Krasian Republic", "Sons of Liberty": "Sons of Freedom", "Jiphaeng Flotilla": "Legion of Enforcement", "Enforcement Squadron": "Legion of Enforcement", "Flotilla Jiphaeng": "Legion of Enforcement", "Flottille Jiphaeng": "Legion of Enforcement", "Enforcement Corps": "Legion of Enforcement"};
for(const [key,row] of lookup){
 const name=novelNames41[key];
 if(name){lookup.set(key,[key,name,name,name,name,name,name]);continue}
 const out=[...row];
 for(let i=1;i<out.length;i++){
  for(const [old,canonical] of Object.entries(spellings41))if(out[i].includes(old))out[i]=out[i].split(old).join(canonical);
 }
 lookup.set(key,out as unknown as MessageRow);
}
export const messages=[...lookup.values()];
