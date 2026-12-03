import {investmentLevel} from './investment-rules.ts';
import {canonicalPort,ports} from './world.ts';
import {INVESTMENT_WEEK_MS} from './investment-decay.ts';

// This transforms IDs, never array indices. Existing ship/admiral IDs stay intact.
export function migratePorts(v:Record<string,any>){
 if(v.portVersion===2)return v;
 if(v.invested===undefined)v.invested=Object.fromEntries(Object.entries(v.investments??{}).map(([id,n])=>[id,1500*Number(n)*(Number(n)+1)/2]));
 const id=(n:number)=>canonicalPort(n);
 if(Number.isInteger(v.port))v.port=id(v.port);
 for(const key of ['visited','found','reported','ruins'])if(Array.isArray(v[key]))v[key]=[...new Set(v[key].map(id))];
 if(v.fleets)v.fleets=v.fleets.map((f:any)=>({...f,port:id(f.port)}));
 if(v.shipPorts)v.shipPorts=Object.fromEntries(Object.entries(v.shipPorts).map(([k,n])=>[k,id(Number(n))]));
 for(const key of ['construction','exploration','lastExploration','lastRescue','guildJob'])if(v[key])v[key]={...v[key],port:id(v[key].port)};
 if(v.claims)v.claims=v.claims.map((q:any)=>({...q,port:id(q.port)}));
 if(v.questContracts)v.questContracts=Object.fromEntries(Object.entries(v.questContracts).map(([k,q]:[string,any])=>[k,{...q,port:id(q.port)}]));
 if(v.voyage)v.voyage={...v.voyage,from:id(v.voyage.from),to:id(v.voyage.to),pathVersion:0};
 for(const key of ['invested','investments','dividendDays']){
  if(!v[key])continue;
  const out:Record<number,number>={};
  for(const [keyId,value] of Object.entries(v[key])){const p=id(Number(keyId)),n=Number(value);out[p]=key==='invested'?(out[p]??0)+n:Math.max(out[p]??0,n);}
  v[key]=out;
 }
 if(v.nationalInvestments){const out:Record<number,Record<string,number>>={};for(const [p,buckets] of Object.entries(v.nationalInvestments)){const target=out[id(Number(p))]??={};for(const [nation,n] of Object.entries(buckets as Record<string,number>))target[nation]=(target[nation]??0)+n;}v.nationalInvestments=out;}
 if(v.investmentClocks){const out:Record<number,any>={};for(const [p,c] of Object.entries(v.investmentClocks) as [string,any][]){const target=id(Number(p)),old=out[target];
   // A merge must never charge depreciation twice or bring it forward.
   if(!old||c.epoch+(c.weeks+1)*INVESTMENT_WEEK_MS>old.epoch+(old.weeks+1)*INVESTMENT_WEEK_MS)out[target]={...c};
  }v.investmentClocks=out;}
 if(v.invested)for(const [p,n] of Object.entries(v.invested))v.investments={...v.investments,[p]:Math.min(3,investmentLevel(Number(n)))};
 v.portVersion=2;return v;
}

export const isActivePort=(id:number)=>!!ports[id]&&!ports[id].retired;
