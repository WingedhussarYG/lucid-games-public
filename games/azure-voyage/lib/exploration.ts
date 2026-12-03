import {accountHomePort} from './account-home.ts';
import {personFleet} from './personnel.ts';
import {admiralGearBonus} from './equipment.ts';
import {z} from 'zod';
import {gainExperience,admiralLevel} from './nations.ts';
import {admirals,admiralAt,ports,sailors} from './world.ts';
import {landmarks,archivedLandmarks,landmarkById,landmarkByPortName} from './landmarks.ts';
import {geoKm} from './sea-route.ts';
import type {Game} from './game.ts';

const portId=z.number().int().min(0).max(ports.length-1);
const landmarkId=z.string().refine(id=>!!landmarkById(id),'알 수 없는 발견물입니다.');
export const explorationSchema=z.object({
 id:z.string().max(100),landmarkId,port:portId,homePort:portId.optional(),homeNation:z.string().max(30).optional(),admiral:z.number().int().min(0).max(admirals.length-1),
 startedAt:z.number().int().nonnegative(),endsAt:z.number().int().nonnegative(),
 days:z.number().int().min(3).max(7),chance:z.number().min(.08).max(.97),roll:z.number().min(0).lt(1),
 exploration:z.number().min(0).max(100),knowledge:z.number().min(0).max(100),distanceKm:z.number().nonnegative().max(20100),
 food:z.number().int().min(1).max(20),water:z.number().int().min(1).max(10),gold:z.number().int().nonnegative().max(10000),xp:z.number().int().nonnegative().max(1000)
}).refine(e=>e.endsAt===e.startedAt+e.days*10000&&landmarkById(e.landmarkId)?.portName===ports[e.port].name,'탐사 시간 또는 지역이 일치하지 않습니다.');
export const explorationResultSchema=z.object({id:z.string().max(100),landmarkId,port:portId,homePort:portId.optional(),homeNation:z.string().max(30).optional(),admiral:z.number().int().min(0).max(admirals.length-1),finishedAt:z.number().int().nonnegative(),success:z.boolean(),chance:z.number().min(.08).max(.97),gold:z.number().int().nonnegative(),xp:z.number().int().nonnegative()});
export const discoveryFields={legacyFinds:z.array(portId).max(ports.length).default([]),landmarkFinds:z.array(landmarkId).max(ports.length).default([]),landmarkReports:z.array(landmarkId).max(ports.length).default([])};
export function migrateDiscoveries(v:Record<string,any>){
 const original=archivedLandmarks.filter(l=>l.illustration<36),found=[...new Set<number>([...(v.found||[]),...(v.ruins||[])])];
 if(v.landmarkFinds===undefined){
  v.landmarkFinds=original.filter(l=>found.some(id=>ports[id]?.name===l.portName)).map(l=>l.id);
  v.landmarkReports=original.filter(l=>(v.reported||[]).some((id:number)=>ports[id]?.name===l.portName)).map(l=>l.id);
  v.legacyFinds=found.filter(id=>!original.some(l=>l.portName===ports[id]?.name));
 }else if(v.legacyFinds===undefined){v.legacyFinds=found.filter(id=>!landmarks.some(l=>l.portName===ports[id]?.name));}
 for(const key of ['landmarkFinds','landmarkReports'])if(Array.isArray(v[key]))v[key]=[...new Set(v[key].map((id:string)=>id==='qaitbay'?'nile-river':id))];
 for(const key of ['exploration','lastExploration'])if(v[key]?.landmarkId==='qaitbay')v[key].landmarkId='nile-river';
 return v;
}
export const currentLandmark=(s:Game,id?:string)=>{const local=landmarks.filter(l=>l.portName===ports[s.port].name);return id?local.find(l=>l.id===id):local.find(l=>!s.landmarkFinds.includes(l.id))||local[0];};
export const unreportedDiscoveries=(s:Game)=>s.landmarkFinds.filter(id=>!s.landmarkReports.includes(id));
export const legacyUnreported=(s:Game)=>[...new Set([...s.legacyFinds,...s.found.filter(id=>!landmarks.some(l=>l.portName===ports[id].name))])].filter(id=>!s.reported.includes(id));
const hasSurveyor=(s:Game)=>s.crew.some(i=>sailors[i]?.effect===3&&s.fleets.find(f=>f.id===s.activeFleet)?.ships.includes(s.crewPosts[i]??s.flagship));
export function explorationStats(s:Game){const a=admiralAt(s.admiral);return {exploration:Math.min(100,(a?.exploration??35)+admiralGearBonus(s,s.admiral).exploration+Math.floor((admiralLevel(s,s.admiral)-1)/3)+(hasSurveyor(s)?8:0)+(s.pirateTools.includes('telescope')?10:s.tools.includes('telescope')?5:0)),knowledge:Math.min(100,(a?.knowledge??35)+admiralGearBonus(s,s.admiral).knowledge+Math.floor((admiralLevel(s,s.admiral)-1)/3)+s.research*5+(s.pirateTools.includes('chart')?3:0)+(s.pirateTools.includes('telescope')?5:0))};}
export function explorationChance(exploration:number,knowledge:number,distanceKm:number,difficulty:number){
 const limit=(n:number)=>Math.min(100,Math.max(0,n));
 return Math.min(.97,Math.max(.08,.4+limit(exploration)*.0032+limit(knowledge)*.0026-Math.min(20100,Math.max(0,distanceKm))*.000014-(Math.min(5,Math.max(1,difficulty))-1)*.04));
}
export function explorationQuote(s:Game,id?:string){
 const landmark=currentLandmark(s,id);if(!landmark)return null;
 const admiral=admiralAt(s.admiral),home=accountHomePort(s),stats=explorationStats(s),distanceKm=Math.round(geoKm([home.lon,home.lat],[landmark.lon,landmark.lat]));
 const days=2+landmark.difficulty;
 return {landmark,...stats,home,homeNation:s.nationality,days,seconds:days*10,distanceKm,chance:explorationChance(stats.exploration,stats.knowledge,distanceKm,landmark.difficulty),food:Math.max(days,8-(hasSurveyor(s)?3:0)-(s.pirateTools.includes('telescope')?4:s.tools.includes('telescope')?2:0)),water:days,gold:700+landmark.difficulty*150+(admiral?.discoveryBonus??0)+s.research*100,xp:150+landmark.difficulty*30};
}
export const explorationCost=(s:Game)=>explorationQuote(s)?.food??8;
export const discoveredLandmarks=(s:Game)=>landmarks.filter(l=>s.landmarkFinds.includes(l.id));
export function beginExploration(s:Game,rng:()=>number,now:number,id?:string){
 if(s.admiral===null)throw Error('먼저 스타팅 제독을 선택하세요.');
 if(personFleet(s,`admiral-${s.admiral}`)?.id!==s.activeFleet)throw Error('탐사를 이끌 대표 제독을 직접 지휘 함대에 배치하세요.');
 if(s.exploration)throw Error('진행 중인 탐사를 먼저 마치세요.');
 const q=explorationQuote(s,id);if(!q)throw Error('이 항구에는 등록된 탐사지가 없습니다. 항해도에서 유적 시설을 찾아보세요.');
 if(s.landmarkFinds.includes(q.landmark.id))throw Error('이미 발견한 명소입니다.');
 if(s.food<q.food||s.water<q.water)throw Error(`탐사에는 식량 ${q.food}, 식수 ${q.water}이 필요합니다.`);
 const roll=rng();if(!Number.isFinite(roll)||roll<0||roll>=1)throw Error('탐사 판정을 준비하지 못했습니다. 다시 시도하세요.');
 s.food-=q.food;s.water-=q.water;s.lastExploration=null;
 s.exploration={id:`${now}-${s.port}-${s.day}`,landmarkId:q.landmark.id,port:s.port,homePort:q.home.id,homeNation:q.homeNation,admiral:s.admiral,startedAt:now,endsAt:now+q.seconds*1000,days:q.days,chance:q.chance,roll,exploration:q.exploration,knowledge:q.knowledge,distanceKm:q.distanceKm,food:q.food,water:q.water,gold:q.gold,xp:q.xp};
 s.log=[`${s.day}일 · ${q.landmark.name} 탐사 시작. ${q.seconds}초 · 예상 성공률 ${(q.chance*100).toFixed(1)}%.`,...s.log].slice(0,40);
}
export function finishExploration(s:Game,now:number){
 const e=s.exploration;if(!e||now<e.endsAt)return;
 const landmark=landmarkById(e.landmarkId)!;
 const success=e.roll<e.chance&&!s.landmarkFinds.includes(e.landmarkId);
 const gold=success?e.gold:0,xp=success?e.xp:0;
 s.day=Math.min(1000000,s.day+e.days);
 if(success){s.landmarkFinds.push(e.landmarkId);if(!s.found.includes(e.port))s.found.push(e.port);if(!s.ruins.includes(e.port))s.ruins.push(e.port);s.gold=Math.min(9e12,s.gold+gold);gainExperience(s,xp);}
 s.lastExploration={id:e.id,landmarkId:e.landmarkId,port:e.port,homePort:e.homePort,homeNation:e.homeNation,admiral:e.admiral,finishedAt:e.endsAt,success,chance:e.chance,gold,xp};
 s.exploration=null;
 s.log=[`${s.day}일 · ${success?`${landmark.name} 발견! ${gold.toLocaleString()} D · 경험치 ${xp} 획득.`:`${landmark.name} 탐사 실패. 보급품을 소모했으며, 다시 도전할 수 있습니다.`}`,...s.log].slice(0,40);
}
