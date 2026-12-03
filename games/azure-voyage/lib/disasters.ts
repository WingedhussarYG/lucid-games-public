import {secretPortReason} from './mythic-ports.ts';
import {entryRestriction} from './nations.ts';
import {overseasAccessReason} from './national-routes.ts';
import {activePorts} from './world.ts';
import {minimumCrew} from './ships.ts';
import {z} from 'zod';
import {ports,sailors} from './world.ts';
import {activeFleet,hullHP,vessel} from './fleets.ts';
import {complement,crewCount,loseCargo,recordLoss,settleInsurance,damageBasis,damageLoss} from './economy.ts';
import {geoKm,portAnchorage,positionOnRoute} from './sea-route.ts';
import type {Game} from './game.ts';
export const DISASTER_CHANCE=.035;
export const disasters=[
 {id:'storm',name:'풍랑',item:'storm-sail',itemName:'방풍 돛·배수 도구',price:450,hull:.075,crew:.035,speed:.5},
 {id:'calm',name:'무풍지대',item:'sweeps',itemName:'예비 노·예인 장비',price:350,hull:.015,crew:.035,speed:.18},
 {id:'rats',name:'쥐떼',item:'rat-trap',itemName:'쥐덫·방역 상자',price:250,hull:.025,crew:.035,speed:.85},
 {id:'plague',name:'전염병',item:'quarantine',itemName:'검역 의약품',price:550,hull:.02,crew:.12,speed:.65},
 {id:'mutiny',name:'선상반란',item:'wages',itemName:'비상 급료·협상 증서',price:650,hull:.05,crew:.09,speed:.55},
] as const;
export const disasterSchema=z.object({kind:z.number().int().min(0).max(4),trigger:z.number().int().min(0).max(300),duration:z.number().int().min(3).max(7),resolved:z.boolean()});
export function plannedDisaster(days:number,rng:()=>number,prevention=0){if(rng()>=DISASTER_CHANCE)return null;if(prevention>0&&rng()<prevention)return null;return {kind:Math.min(4,Math.floor(rng()*5)),trigger:Math.floor(rng()*Math.max(1,Math.min(300,days-1))),duration:3+Math.min(4,Math.floor(rng()*5)),resolved:false};}
export function activeDisaster(s:Game){const v=s.voyage,d=v?.disaster;return v&&d&&!d.resolved&&v.processed>=d.trigger&&v.processed<d.trigger+d.duration?disasters[d.kind]:null;}
export function conditionFactor(s:Game){return Math.max(.08,Math.min(...activeFleet(s).ships.map(id=>{const h=vessel(s,id);return Math.pow(Math.min(hullHP(s,id)/h.hp,crewCount(s,id)/minimumCrew(h)),1.2);})));}
export function autoResolveDisaster(s:Game,now?:number){const d=activeDisaster(s);if(!d||!s.voyage?.disaster)return false;const key=(s.items['pirate-'+d.item]||0)>0?'pirate-'+d.item:d.item;if(!(s.items[key]>0))return false;const v=s.voyage;if(now!==undefined&&v.travelled!==undefined){const part=Math.max(0,Math.min(1,(now-v.startedAt)/10000-v.processed));v.partKm=(v.partKm||0)+(v.stepKm||0)*Math.max(0,part-(v.partAt||0));v.partAt=part;}s.items[key]--;s.voyage.disaster.resolved=true;if(key.startsWith('pirate-'))s.morale=Math.min(100,s.morale+10);s.log=[`${s.day}일 · ${d.name} 발생 · ${d.itemName} 자동 사용으로 해결했습니다.`,...s.log].slice(0,40);return true;}
export function disasterDamage(s:Game,now=Date.now()){const d=activeDisaster(s);if(!d)return;const beforeDamage=damageBasis(s);for(const id of activeFleet(s).ships){const h=vessel(s,id),before=hullHP(s,id),aboard=crewCount(s,id),protection=d.id==='storm'?(s.blessing>s.day?5:0)+(s.crew.some(i=>s.crewPosts[i]===id&&sailors[i]?.effect===5)?10:0):0;const hit=Math.max(1,Math.ceil(h.hp*d.hull)-protection),next=Math.max(1,before-hit);s.shipHP[id]=next;const lost=Math.min(aboard,Math.max(1,Math.ceil(complement(s,id)*d.crew)));s.shipCrew[id]=aboard-lost;}s.hp=s.shipHP[s.flagship];if(d.id==='rats')s.food=Math.max(0,s.food-3);if(d.id==='mutiny')s.morale=Math.max(0,s.morale-8);const cargo=d.id==='storm'||d.id==='rats'?loseCargo(s,.04):{value:0,count:0};recordLoss(s,d.name,{...damageLoss(s,beforeDamage),cargo:cargo.value},now);}
export function shouldRescue(s:Game){return activeFleet(s).ships.some(id=>hullHP(s,id)/vessel(s,id).hp<=.12||crewCount(s,id)/complement(s,id)<=.12);}
export function rescue(s:Game,now=Date.now()){const v=s.voyage!;const pos=positionOnRoute(v.points,Math.min(1,(v.travelled??0)/Math.max(1,v.km)));let port=v.from,distance=Infinity;for(const p of activePorts){if(secretPortReason(s,p.id)||p.inland||overseasAccessReason(s,p.id)||entryRestriction(s,p.id,now))continue;const d=geoKm(pos,portAnchorage(p.id));if(d<distance){distance=d;port=p.id;}}const cargo=loseCargo(s,.3),cash=Math.floor(s.gold*.2);s.gold-=cash;recordLoss(s,'난파·인양',{cargo:cargo.value,cash},now);s.port=port;const f=activeFleet(s);f.port=port;for(const id of f.ships){s.shipPorts[id]=port;s.shipHP[id]=Math.max(s.shipHP[id],Math.ceil(vessel(s,id).hp*.22));s.shipCrew[id]=Math.max(crewCount(s,id),Math.ceil(complement(s,id)*.25));}s.hp=s.shipHP[s.flagship];s.voyage=null;s.lastRescue={port,day:s.day,cargo:cargo.count,cash};if(!s.visited.includes(port))s.visited.push(port);s.log=[`${s.day}일 · 난파! ${ports[port].name} 인근으로 인양. 화물 ${cargo.count}개·소지금 ${cash.toLocaleString()} D 손실. 은행 예금은 보전되었습니다.`,...s.log].slice(0,40);settleInsurance(s);}
