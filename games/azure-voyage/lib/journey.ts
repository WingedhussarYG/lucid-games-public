import {secretPortReason} from './mythic-ports.ts';
import {revealRoute,revealPort} from './fog.ts';
import {ports} from './world.ts';
import {entryRestriction,gainExperience} from './nations.ts';
import {triggerAmbush} from './encounters.ts';
import {activeFleet,hullHP,vessel} from './fleets.ts';
import {voyageWind,DAY_MS} from './wind.ts';
import {autoResolveDisaster,activeDisaster,conditionFactor,disasterDamage,rescue,shouldRescue} from './disasters.ts';
import {complement,crewCount,recordLoss,settleInsurance,damageBasis,damageLoss} from './economy.ts';
import type {Game} from './game.ts';
export function nextDayDistance(s:Game){const v=s.voyage!;return (v.baseSpeed??v.km/v.days)*voyageWind(v,v.processed).factor*conditionFactor(s)*(activeDisaster(s)?.speed??1);}
function arrive(s:Game,now?:number){const v=s.voyage!;const blocked=secretPortReason(s,v.to)||(v.coastalApproach?'해안 공격 대기':entryRestriction(s,v.to,now??v.startedAt+v.processed*DAY_MS));if(blocked){if(!v.arrivalBlocked)s.log=[`${s.day}일 · ${blocked} 외해에서 대기합니다. 항해도에서 목적지를 변경하세요.`,...s.log].slice(0,40);v.arrivalBlocked=true;v.stepKm=0;return;}s.port=v.to;activeFleet(s).port=v.to;for(const id of activeFleet(s).ships)s.shipPorts[id]=v.to;if(!s.visited.includes(v.to)){s.visited.push(v.to);gainExperience(s,100);}s.log=[`${s.day}일 · ${ports[s.port].name} 입항. ${v.processed}일 항해 완료.`,...s.log].slice(0,40);revealPort(s,s.port);s.voyage=null;settleInsurance(s);}
export function advanceJourney(s:Game,now:number){const v=s.voyage;if(!v||s.battle||s.siege||s.raid)return;if(v.arrivalBlocked){arrive(s,now);return;}if(shouldRescue(s)){rescue(s,v.startedAt+v.processed*DAY_MS);return;}const elapsed=Math.min(2000,Math.max(0,Math.floor((now-v.startedAt)/DAY_MS)));
 // In-flight saves from earlier versions retain their original arrival schedule.
 if(v.travelled===undefined){const target=Math.min(v.days,elapsed),delta=Math.max(0,target-v.processed);s.food=Math.max(0,s.food-delta);s.water=Math.max(0,s.water-delta);s.day+=delta;gainExperience(s,delta*10);revealRoute(s,v.points,v.processed/Math.max(1,v.days),target/Math.max(1,v.days));v.processed=target;if(target>=v.days)arrive(s);s.supplies=Math.min(s.food,s.water);return;}
 while(v.processed<elapsed&&s.voyage){autoResolveDisaster(s,v.startedAt+v.processed*DAY_MS);const hazard=activeDisaster(s);if(hazard&&v.disaster?.trigger===v.processed)s.log=[`${s.day}일 · ${hazard.name} 발생! ${hazard.itemName}으로 해결하거나 자연 해소까지 버텨야 합니다.`,...s.log].slice(0,40);
 const before=v.travelled;v.travelled=Math.min(v.km,v.travelled+(v.partKm||0)+nextDayDistance(s)*(1-(v.partAt||0)));revealRoute(s,v.points,before/Math.max(1,v.km),v.travelled/Math.max(1,v.km));disasterDamage(s,v.startedAt+(v.processed+1)*DAY_MS);
 if(s.food===0||s.water===0){const beforeDamage=damageBasis(s);for(const id of activeFleet(s).ships){const hp=hullHP(s,id),next=Math.max(1,hp-Math.ceil(vessel(s,id).hp*.06)),before=crewCount(s,id),after=Math.max(0,before-Math.ceil(complement(s,id)*.08));s.shipHP[id]=next;s.shipCrew[id]=after;}s.hp=s.shipHP[s.flagship];recordLoss(s,'보급 고갈',damageLoss(s,beforeDamage),v.startedAt+(v.processed+1)*DAY_MS);}
 s.food=Math.max(0,s.food-1);s.water=Math.max(0,s.water-1);s.day++;gainExperience(s,10);v.processed++;v.partAt=0;v.partKm=0;
 if(v.disaster&&!v.disaster.resolved&&v.processed>=v.disaster.trigger+v.disaster.duration){v.disaster.resolved=true;s.log=[`${s.day}일 · 재난이 자연 해소되었습니다. 수리와 선원 충원은 입항 후 가능합니다.`,...s.log].slice(0,40);}
 if(shouldRescue(s)){rescue(s,v.startedAt+v.processed*DAY_MS);break;}if(v.travelled+1e-7>=v.km){arrive(s);break;}v.stepKm=nextDayDistance(s);if(triggerAmbush(s,v.startedAt+v.processed*DAY_MS))break;
 }
 if(s.voyage){autoResolveDisaster(s,now);v.stepKm=v.arrivalBlocked?0:nextDayDistance(s);v.days=Math.min(2000,v.processed+Math.max(1,Math.ceil((v.km-v.travelled)/Math.max(1,v.stepKm))));}s.supplies=Math.min(s.food,s.water);s.shipHP[s.flagship]=s.hp;
}
