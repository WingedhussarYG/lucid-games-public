import {factionsFor,raceStat,resourceCost} from './polity';
import {species,peacefulSpecies,voluntaryRecruit,warOnlyRace} from './species';
import {officers,isLeader} from './expansion';
import {needLocal,spend,rng,note,type State,type Action} from './engine';

export const peacefulFaction=(s:State,index:number)=>!!factionsFor(s)[index]&&peacefulSpecies(s.race,factionsFor(s)[index].race);
export function marketBlockReason(s:State,p:number){
 const owner=s.worlds[p]?.owner;
 if(owner===undefined)return '행성이 없습니다.';
 if(s.worlds[p].rebellion||s.invasions?.some(e=>e.planet===p&&e.occupied))return '반란 또는 외우주 점령으로 행성 시설을 사용할 수 없습니다.';
 if(owner===0)return null;
 if(warOnlyRace(s.race))return '이 종족은 타 세력과 교역하지 않습니다. 지배 행성의 내부 보급망만 이용할 수 있습니다.';
 if(owner>0&&!peacefulFaction(s,owner-1))return '카빌라와는 교역할 수 없습니다. 지배권을 확보해야 합니다.';
 if(owner>0&&s.diplomacy[owner-1].treaty==='war')return '교전 중인 세력과는 교역할 수 없습니다.';
 return null;
}
export const recruitAllowed=(s:State,id:number)=>!!officers[id]&&(s.sandbox||!species[officers[id].race].hidden)&&voluntaryRecruit(s.race,officers[id].race)&&(!isLeader(id)||officers[id].race===s.race);
export const officerUsable=(s:State,o:State['officers'][number])=>!!officers[o.id]&&(s.sandbox||!species[officers[o.id].race].hidden)&&o.bond!=='contained'&&(recruitAllowed(s,o.id)||o.bond==='controlled'||o.bond==='contract'||o.bond==='vassal');
export function controlCandidates(s:State){return [...new Set([...(s.captives||[]),...s.officers.filter(o=>o.bond==='contained').map(o=>o.id)])].filter(id=>officers[id]&&(s.sandbox||!species[officers[id].race].hidden)&&(!isLeader(id)||officers[id].race===s.race)&&id!==s.admiral.portrait&&!s.officers.some(o=>o.id===id&&o.bond!=='contained')).map(id=>officers[id]);}
export function controlQuote(s:State,id:number){
 const target=officers[id],chance=target?Math.max(.15,Math.min(.95,.45+s.tech.physics*.07+s.tech.society*.03+raceStat(s,'mental')+(s.government===9?.2:0)-species[target.race].resistance)):0;
 return {science:200,influence:60,chance:s.sandbox?1:chance,cooldown:Math.max(0,(s.controlCooldowns?.[id]||0)-s.day)};
}
export function controlBlockReason(s:State,id:number){
 if(!controlCandidates(s).some(o=>o.id===id))return '정신조종할 포획 개체를 선택하세요.';
 if(s.journey||s.combat)return '항해·교전이 끝난 후 정신조종할 수 있습니다.';
 if(marketBlockReason(s,s.planet)||s.worlds[s.planet].owner!==0||s.worlds[s.planet].buildings.lab<1)return '연구단지가 있는 지배 행성에 정박하세요.';
 if(s.tech.physics<2||s.tech.society<2)return '차원 물리 2단계와 성간 행정 2단계가 필요합니다.';
 const q=controlQuote(s,id);if(q.cooldown)return `정신 방벽 재동조까지 ${q.cooldown}일 남았습니다.`;
 if(s.science<resourceCost(s,q.science)||s.influence<resourceCost(s,q.influence))return '연구 200과 영향력 60이 필요합니다.';
 return null;
}
const legacyNames:Record<string,string>={'천혈족':'헤테보잔','카이루 수인족':'브레나','식해 군체':'카빌라','오르딘 기계체':'초신성 연맹','성림족':'엘다 연합','철각족':'우주야만족','흑성귀':'킹덤 선봉대','나락 산란군':'흑성 균열군','나락의 산란군':'꺼진 별의 균열','포식 군체':'카빌라'};
const oldHullPrefixes=['초신성','아발론','아스가르드','오리온','크로노스','히페리온','엘리시움','아르카디아','아스트라','영원'];
const newHullPrefixes=['광륜','성맥','심공','운각','백겁','천해','휘령','연성','공명','무극'];
function renameText(text:string){let value=Object.entries(legacyNames).reduce((v,[old,name])=>v.replaceAll(old,name),text);oldHullPrefixes.forEach((old,i)=>{for(const suffix of ['익급','상단급','폭풍급','성채급','급'])value=value.replaceAll(old+suffix,newHullPrefixes[i]+suffix);});return value;}
export function ensureContactRules(s:State){
 s.captives??=[];s.controlCooldowns??={};
 let changed=false;
 for(let i=0;i<s.diplomacy.length;i++)if(!peacefulFaction(s,i)){const d=s.diplomacy[i];if(d.treaty==='trade'||d.treaty==='alliance')changed=true;if(d.treaty!=='war')d.relation=-100;d.treaty='war';}
 for(const o of s.officers){if(!officers[o.id])continue;if(!recruitAllowed(s,o.id)&&o.bond!=='controlled'&&o.bond!=='vassal'&&!(o.bond==='contract'&&officers[o.id].race!==4&&s.race!==4)){if(o.bond!=='contained')changed=true;o.bond='contained';o.assignment='reserve';o.target=0;}else o.bond??=officers[o.id].race===s.race&&warOnlyRace(s.race)?'collective':'contract';}
 if((s.contactVersion||0)<2){s.contactVersion=2;s.log=s.log.map(entry=>({...entry,text:renameText(entry.text)}));if(s.battle){s.battle.enemy=renameText(s.battle.enemy);s.battle.lines=s.battle.lines.map(renameText);}if(s.combat)s.combat.enemy=renameText(s.combat.enemy);s.admiral.name=renameText(s.admiral.name);if(changed)note(s,'접촉 규약 변경: 괴물 세력과의 조약을 종료했습니다. 기존 타종족 괴물 인재는 격리되며 정신조종 성공 후 다시 배치할 수 있습니다.','diplomacy');}
 return s;
}
export function captureOfficer(s:State,previousOwner:number){
 if(previousOwner<1||!factionsFor(s)[previousOwner-1])return;
 const race=factionsFor(s)[previousOwner-1].race,candidate=officers.find(o=>o.race===race&&(s.sandbox||!species[o.race].hidden)&&o.id!==s.admiral.portrait&&!s.officers.some(x=>x.id===o.id)&&!s.captives.includes(o.id)&&!isLeader(o.id));
 if(candidate){s.captives.push(candidate.id);note(s,`${candidate.name} 포획. 정신조종 전까지 격리되며 함대·행성 보너스를 제공하지 않습니다.`,'war');}
}
export function contactAction(s:State,a:Action){
 if(a.type!=='mindControl')return false;
 const id=a.target!,reason=controlBlockReason(s,id);if(reason)throw Error(reason);needLocal(s);
 const q=controlQuote(s,id),o=officers[id];spend(s,{science:q.science,influence:q.influence});const success=rng(s)<q.chance;
 if(success){s.officers=s.officers.filter(x=>x.id!==id);s.officers.push({id,assignment:'reserve',target:0,bond:'controlled'});s.captives=s.captives.filter(x=>x!==id);delete s.controlCooldowns[id];note(s,`${o.name} 정신조종 성공. 신경 구속이 유지되는 동안 ${o.role==='navigator'?'항해사':'참모'}로 배치할 수 있습니다.`,'fleet');}
 else{s.controlCooldowns[id]=s.day+10;note(s,`${o.name} 정신조종 실패. 포획 상태는 유지되며 10일 후 다시 시도할 수 있습니다.`,'danger');}
 return true;
}
