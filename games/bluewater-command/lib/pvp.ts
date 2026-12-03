import {PHYSICS_VERSION} from './ship-collision';
import {createSim,neutralInput,step,MAX_TICKS,type Input,type Sim} from './engine';
import {MAPS,TERRAIN_VERSION,type Ship} from './naval';
import {hashSeed} from './operations';
export type PvpPlayer={userId:string;name:string;slot:number;ship:Ship;aa:number;lastSeen:number;sequence:number;input:Input|null};
export type PvpRoom={id:string;title:string;host:string;sandbox:boolean;tier:number;status:'lobby'|'battle'|'finished'|'closed';players:PvpPlayer[];createdAt:number;lastTickAt:number;sim?:Sim};
export type PublicPvpRoom={id:string;title:string;hostSlot:number;mine:number;tier:number;sandbox:boolean;status:PvpRoom['status'];players:{name:string;slot:number;ship:Ship;online:boolean}[];sequence:number;serverNow:number;sim?:Sim};
export type PvpRoomSummary={id:string;title:string;tier:number;count:number;teams:number[]};
export function sanitizeInput(value:unknown):Input{
 const v=value as Partial<Input>;
 if(!v||typeof v!=='object'||!['throttle','turn','x','y'].every(k=>Number.isFinite(v[k as keyof Input]))||Math.abs(v.throttle!)>1||Math.abs(v.turn!)>1||v.x!<0||v.x!>2400||v.y!<0||v.y!>1600||![0,1,2,3,4].includes(v.weapon!)||![0,1,2,3,4].includes(v.ability!)||!['AP','HE'].includes(v.ammo!)||typeof v.auto!=='boolean'||typeof v.autopilot!=='boolean'||typeof v.fire!=='boolean'||!Number.isInteger(v.autoMask)||v.autoMask!<0||v.autoMask!>31||!Number.isInteger(v.focus)||v.focus!< -1||v.focus!>9)throw new Error('조작 범위를 확인하십시오.');
 return {t:0,throttle:v.throttle!,turn:v.turn!,x:v.x!,y:v.y!,fire:v.fire!,weapon:v.weapon!,ammo:v.ammo!,ability:v.ability!,auto:v.auto!,autopilot:v.autopilot!,autoMask:v.autoMask!,focus:v.focus!};
}
export function beginPvp(room:PvpRoom,catalog:Ship[],now:number){
 const seed=hashSeed(room.id),host=room.players.find(p=>p.userId===room.host)!,pool=catalog.filter(s=>s.era===host.ship.era&&s.tier===room.tier);
 const ships=Array.from({length:10},(_,i)=>room.players.find(p=>p.slot===i)?.ship||{...pool[(seed+i*7)%pool.length]});
 room.sim=createSim({engineVersion:2,commandVersion:2,physicsVersion:PHYSICS_VERSION,terrainVersion:TERRAIN_VERSION,id:room.id,seed,mapId:MAPS[seed%MAPS.length].id,difficulty:3,era:host.ship.era,ships,aa:0,startedAt:now,sandbox:room.sandbox,mode:'pvp',allyCount:5});
 for(const p of room.players)room.sim.units[p.slot].aa=p.aa;
 room.status='battle';room.lastTickAt=now;
}
export function advancePvp(room:PvpRoom,now:number){
 if(room.status!=='battle'||!room.sim)return false;
 const sim=room.sim;sim.sight=new Map();sim.sightTick=-1;
 const overdue=now-room.lastTickAt;const ticks=Math.min(overdue>30000?MAX_TICKS-sim.tick:120,Math.max(0,Math.floor(overdue/100)));
 for(let t=0;t<ticks&&!sim.result;t++){
  const controls:Record<number,Input>={};
  for(const p of room.players)if(p.input&&room.lastTickAt-p.lastSeen<5000){controls[p.slot]={...p.input};p.input.ability=0;}
  step(sim,neutralInput(),controls);room.lastTickAt+=100;
 }
 if(sim.result||sim.tick>=MAX_TICKS)room.status='finished';
 return ticks>0||room.status==='finished';
}
export function publicRoom(room:PvpRoom,userId:string,now=Date.now()):PublicPvpRoom{
 const me=room.players.find(p=>p.userId===userId);if(!me)throw new Error('이 방의 참가자가 아닙니다.');
 const mine=me.slot,team=mine<5?0:1;
 const sim=room.sim?structuredClone(room.sim):undefined;
 if(sim){sim.config.viewUnit=mine;sim.sight=new Map();sim.sightTick=-1;sim.grid=[];sim.units.forEach(u=>{u.path=[];delete u.nav;});
  if(team){for(const u of sim.units)u.team=u.team===0?1:0;for(const p of sim.shots)p.team=1-p.team;for(const z of sim.zones){if(z.owner>=0)z.owner=1-z.owner;if(z.capture>=0)z.capture=1-z.capture;}sim.score=[sim.score[1],sim.score[0]];if(sim.result&&sim.result!=='draw')sim.result=sim.result==='victory'?'defeat':'victory';sim.log=sim.log.map(e=>({...e,attacker:{...e.attacker,team:e.attacker.team===0?1:0},victim:{...e.victim,team:e.victim.team===0?1:0}}));}
 }
 return {id:room.id,title:room.title,hostSlot:room.players.find(p=>p.userId===room.host)?.slot??-1,mine,tier:room.tier,sandbox:room.sandbox,status:room.status,players:room.players.map(p=>({name:p.name,slot:p.slot,ship:p.ship,online:now-p.lastSeen<12000})),sequence:me.sequence,serverNow:now,sim};
}
