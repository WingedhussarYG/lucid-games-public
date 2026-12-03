import {galaxyOf} from './galaxy-data';
import {buildings,type Building,type Tech} from './cosmos';
import type {State} from './engine';
import {defaultRelation,factionPool,factionsFor,relationKey} from './polity';

export const developmentFields = [
  {key:'colonies',name:'영토 규모',unit:'행성',digits:0,description:'현재 지배하는 행성 수'},
  {key:'systems',name:'성계 지배',unit:'성계',digits:0,description:'세 행성을 모두 지배하는 성계 수'},
  {key:'development',name:'평균 행성 발전',unit:'단계',digits:2,description:'지배 행성의 개발 단계 평균'},
  {key:'population',name:'총인구',unit:'억',digits:2,description:'지배 행성에 거주하는 인구의 합계'},
  {key:'commerce',name:'경제 기반',unit:'단계',digits:0,description:'우주항 + 성간 교역소의 시설 단계 합계'},
  {key:'industry',name:'산업 기반',unit:'단계',digits:0,description:'궤도 주조소의 시설 단계 합계'},
  {key:'science',name:'과학 기반',unit:'단계',digits:0,description:'연구단지의 시설 단계 합계'},
  {key:'defense',name:'방어 기반',unit:'단계',digits:0,description:'궤도 방어망의 시설 단계 합계'},
  {key:'administration',name:'행정 기반',unit:'단계',digits:0,description:'중앙 정부청사 + 행정 업무국의 시설 단계 합계'},
  {key:'garrison',name:'주둔군 규모',unit:'전력',digits:0,description:'지배 행성에 배치된 주둔군 전력의 합계'},
  {key:'stability',name:'평균 안정도',unit:'%',digits:1,description:'지배 행성의 안정도 평균'},
] as const;
export type DevelopmentField=typeof developmentFields[number]['key'];
export type NationIntel={
  id:string;owner:number;name:string;race:number;government:number;color:string;
  home:number;active:boolean;alive:boolean;controlLost:boolean;
  metrics:Record<DevelopmentField,number>;facilities:Record<Building,number>;
  tech:Record<Tech,number>|null;
};

// A read-only projection: do not create AI profiles or advance the campaign to view intelligence.
export function nationIntelligence(s:State):NationIntel[]{const {systems}=galaxyOf(s);
  const nations=[{id:s.activeRealm,name:s.name,race:s.race,gov:s.government,
    color:factionPool().find(f=>f.id===s.activeRealm)?.color??'#8ce8ce',home:Math.floor(s.capital/3),controlLost:s.controlLost},...factionsFor(s)];
  return nations.map((nation,owner)=>{
    const owned=s.worlds.flatMap((w,p)=>w.owner===owner?[{w,p}]:[]);
    const count=owned.length;
    const total=(key:'development'|'population'|'stability'|'garrison')=>owned.reduce((sum,{w})=>sum+w[key],0);
    const facilities=Object.fromEntries(buildings.map(b=>[b.key,owned.reduce((sum,{w})=>sum+w.buildings[b.key],0)])) as Record<Building,number>;
    const profile=owner===0?s:s.realmStates[nation.id];
    const capital=profile?.capital??nation.home*3;
    const home=s.worlds[capital]?.owner===owner?capital:owned[0]?.p??-1;
    return {
      id:nation.id,owner,name:nation.name,race:nation.race,government:nation.gov,color:nation.color,
      home,active:owner===0,alive:count>0,controlLost:!!nation.controlLost,
      metrics:{
        colonies:count,systems:systems.filter(system=>s.worlds.slice(system.id*3,system.id*3+3).every(w=>w.owner===owner)).length,
        population:total('population'),development:count?total('development')/count:0,
        stability:count?total('stability')/count:0,garrison:total('garrison'),
        commerce:facilities.port+facilities.exchange,industry:facilities.forge,science:facilities.lab,
        defense:facilities.shield,administration:facilities.government+facilities.office,
      },facilities,tech:profile?{...profile.tech}:null,
    };
  });
}

export const relationLabels={self:'자국',war:'전쟁',hostile:'적대',alliance:'동맹',trade:'교역',friendly:'우호',neutral:'중립',extinct:'소멸'} as const;
export type RelationStatus=keyof typeof relationLabels;
export type NationRelation={status:RelationStatus;score:number|null;permanent:boolean};

export function nationRelation(s:State,a:NationIntel,b:NationIntel):NationRelation{
  if(!a.alive||!b.alive)return {status:'extinct',score:null,permanent:false};
  if(a.id===b.id)return {status:'self',score:null,permanent:false};
  if(a.race===4||b.race===4)return {status:'war',score:-100,permanent:true};
  // Active diplomacy is newer than the pair snapshot, which is saved when changing realms.
  const current=a.active?s.diplomacy[b.owner-1]:b.active?s.diplomacy[a.owner-1]:undefined;
  const relation=current??s.relations[relationKey(a.id,b.id)]??defaultRelation(a.race,b.race);
  const status=relation.treaty==='none'?(relation.relation<0?'hostile':relation.relation>=40?'friendly':'neutral'):relation.treaty;
  return {status,score:relation.relation,permanent:false};
}

export function sortNations(nations:NationIntel[],field:DevelopmentField,direction:'desc'|'asc'='desc'){
  return [...nations].sort((a,b)=>(a.alive===b.alive?0:a.alive?-1:1)||
    (a.metrics[field]-b.metrics[field])*(direction==='asc'?1:-1)||a.id.localeCompare(b.id));
}
