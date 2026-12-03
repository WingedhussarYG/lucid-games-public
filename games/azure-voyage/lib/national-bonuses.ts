import type {Game} from './game.ts';
import type {Nation} from './nations.ts';
import {accountLevel,MAX_ACCOUNT_LEVEL} from './account-level.ts';

export type NationalEffect='trade'|'speed'|'combat'|'build'|'xp'|'bounty'|'dividend'|'repair'|'assault'|'victory'|'defense'|'assaultDefense';
type Effect={kind:NationalEffect;value:number};
type NationalBonus={description:string;base:Effect|null;mastery:Effect|null;masteryExtra?:Effect};
const entry=(description:string,base:Effect,mastery:Effect):NationalBonus=>({description,base,mastery});
const effect=(kind:NationalEffect,value:number):Effect=>({kind,value});
// Historical themes inspire these balanced game modifiers; they are not measurements of national superiority.
export const nationalBonuses:Record<Nation,NationalBonus>={
 '독립':{description:'효과 없음',base:null,mastery:null},
 '베네치아':entry('지중해 중개 무역과 아르세날레 조선소',effect('trade',.06),effect('build',.08)),
 '프랑스':entry('왕립 조선소 육성과 해군 정비',effect('build',.08),effect('combat',.10)),
 '스페인':entry('무장 갤리온과 보물선단 호송',effect('combat',.08),effect('bounty',.15)),
 '포르투갈':entry('대양 항로 개척과 축적된 항해 지식',effect('speed',.10),effect('xp',.15)),
 '잉글랜드':entry('원양 해군과 항해술',effect('combat',.10),effect('speed',.07)),
 '네덜란드':entry('효율적인 상선 건조와 국제 중계 무역',effect('build',.10),effect('trade',.08)),
 '오스만':{...entry('지중해 해안 거점 공략과 제국 조선소',effect('assault',.03),effect('build',.10)),masteryExtra:effect('assault',.02)},
 '중국':entry('비단·도자기 해상 교역과 원정 항해의 지식',effect('trade',.06),effect('xp',.15)),
 '일본':entry('무장 선단과 주인선 항로',effect('combat',.07),effect('speed',.07)),
 '한국':entry('조선 수군의 함포 전술과 수영 정비 체계',effect('combat',.10),effect('repair',.15)),
 '해적':entry('전리품 분배와 숙련된 약탈 선단',effect('bounty',.20),effect('combat',.12)),
 '집행 전단':{description:'남극의 숨겨진 원정군 · 선택·이민 불가',base:null,mastery:null},
};
const labels:Record<NationalEffect,string>={trade:'교역품 판매 대금',speed:'항해 속도',combat:'해전 전투력·강적 포격 피해',build:'선박 건조비',xp:'제독 획득 경험치',bounty:'일반 해전 승리 보상',dividend:'투자 배당',repair:'선박 수리비',assault:'항구 공격 성공률',victory:'해전 승률',defense:'해전 방어 확률',assaultDefense:'항구 점령 방어 확률'};
export function nationalEffectText(e:Effect|null){return e?`${labels[e.kind]} ${['build','repair'].includes(e.kind)?'−':'+'}${Math.round(e.value*100)}${['assault','victory','defense','assaultDefense'].includes(e.kind)?'%p':'%'}`:'효과 없음';}
export const nationalMasteryUnlocked=(s:Pick<Game,'xp'>)=>accountLevel(s)>=MAX_ACCOUNT_LEVEL;
export function nationBonus(s:{nationality:Nation;xp:number}){
 const result:Record<NationalEffect,number>={trade:0,speed:0,combat:0,build:0,xp:0,bounty:0,dividend:0,repair:0,assault:0,victory:0,defense:0,assaultDefense:0},n=nationalBonuses[s.nationality];
 for(const e of [n.base,nationalMasteryUnlocked(s)?n.mastery:null,nationalMasteryUnlocked(s)?n.masteryExtra:null])if(e)result[e.kind]+=e.value;
 for(const key of ['assault','victory','defense','assaultDefense'] as const)result[key]=Math.min(.05,result[key]);
 return result;
}
