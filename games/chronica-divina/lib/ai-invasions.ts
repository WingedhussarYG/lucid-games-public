import {galaxyOf,galaxyDistance} from './galaxy-data';
import type {State} from './engine';
import {colonyCount,defense,note,rng} from './engine';
import {species} from './cosmos';
import {factionsFor,type Relation} from './polity';
import {nationalWeakness,usableWorld} from './frontier';

export const AI_INVASION_INTERVAL_DAYS=20;
export type AiAttackScale='raid'|'campaign'|'full';
// Per nation, per 20 simulation days. Full invasion is included in the total.
export function aiInvasionPolicy(d:Pick<Relation,'relation'|'treaty'>){
 if(d.treaty==='war')return{attack:.10,full:.02,campaign:.035};
 if(d.treaty==='none'&&d.relation<0)return{attack:.05,full:.005,campaign:.01};
 return{attack:0,full:0,campaign:0};
}
export function aiAttackScale(d:Pick<Relation,'relation'|'treaty'>,roll:number):AiAttackScale|null{
 const p=aiInvasionPolicy(d);
 if(!Number.isFinite(roll)||roll<0||roll>=p.attack)return null;
 return roll<p.full?'full':roll<p.full+p.campaign?'campaign':'raid';
}
const names:Record<AiAttackScale,string>={raid:'소규모 습격',campaign:'행성 침공',full:'전면침공'};
export function aiInvasionTurn(s:State){const {planets}=galaxyOf(s);const starDistance=(a:number,b:number)=>galaxyDistance(s,a,b);
 if(s.aiPaused||s.controlLost||s.day===0||s.day%AI_INVASION_INTERVAL_DAYS!==0||!colonyCount(s))return;
 for(const [index,f] of factionsFor(s).entries()){
  const owner=index+1,d=s.diplomacy[index];
  if(s.multiplayer?.players[f.id]?.human||s.multiplayer&&s.multiplayer.players[f.id]?.team===s.multiplayer.players[s.activeRealm]?.team||!d||f.controlLost||s.sovereignty[f.id]||!colonyCount(s,owner)||!aiInvasionPolicy(d).attack)continue;
  const held=planets.filter(p=>s.worlds[p.id].owner===owner&&usableWorld(s,p.id));
  const targets=planets.filter(p=>s.worlds[p.id].owner===0&&usableWorld(s,p.id)&&s.combat?.planet!==p.id&&s.surface?.operation?.planet!==p.id);
  if(!held.length||!targets.length)continue;
  const scale=aiAttackScale(d,rng(s));if(!scale)continue;
  const distance=(p:typeof planets[number])=>Math.min(...held.map(h=>starDistance(h.system,p.system)));
  targets.sort((a,b)=>distance(a)-distance(b)||defense(s,a.id,f.id)-defense(s,b.id,f.id)||a.id-b.id);
  const selected=scale==='full'?targets:targets.slice(0,scale==='campaign'?Math.min(3,Math.max(1,Math.ceil(held.length/2))):1);
  const base=75+held.length*20+Math.min(s.day,1500)*.4+species[f.race].combat*.4;
  const strength=base*({raid:.85,campaign:1.3,full:2.1}[scale])/Math.sqrt(selected.length);
  const pressure={raid:12,campaign:25,full:38}[scale];
  note(s,`${f.short}의 ${names[scale]}: 자국 행성 ${selected.length}곳이 공격받고 있습니다.`,'danger');
  if(scale==='full'){d.treaty='war';d.relation=Math.min(d.relation,-80);}
  else d.relation=Math.max(-100,d.relation-10);
  d.budget=Math.max(0,d.budget-selected.length*({raid:150,campaign:350,full:600}[scale]));
  for(const p of selected){
   const force=strength*(.85+rng(s)*.3)*nationalWeakness(s,f.id,s.activeRealm),guard=defense(s,p.id,f.id),w=s.worlds[p.id];
   if(force<=guard){note(s,`${p.name} 방어군이 ${f.short}의 공격을 격퇴했습니다.`,'war');continue;}
   w.stability=Math.max(0,w.stability-pressure);
   w.garrison=Math.max(0,Math.floor(w.garrison*(scale==='raid'?.9:scale==='campaign'?.8:.65)));
   if(scale!=='raid'&&w.stability<25){
    w.owner=owner;w.garrison=Math.round(force*.35);
    w.troops={infantry:0,elite:0,armor:0,air:0};w.investment=0;w.stability=45;
    note(s,`${f.short}의 침공으로 ${p.name}을 잃었습니다. 방어망을 강화하고 탈환하세요.`,'danger');
   }else note(s,`${f.short}이 ${p.name}을 공격했습니다. 안정도 −${pressure}.`,'danger');
  }
 }
}
