export const DAY_MS = 10000;
export const winds = [
 {name:'순풍',factor:1.25,description:'돛을 밀어 주는 바람 · 속도 +25%',key:'tail'},
 {name:'측풍',factor:1,description:'옆에서 불어오는 바람 · 기준 속도',key:'cross'},
 {name:'역풍',factor:.65,description:'맞바람 속 감속 항해 · 속도 −35%',key:'head'},
] as const;
export function windAt(seed:number,day:number){
 let n=(seed^Math.imul(day+1,374761393))>>>0;
 n=Math.imul(n^(n>>>13),1274126177)>>>0;
 return winds[((n^(n>>>16))>>>0)%winds.length];
}
export function windDuration(km:number,speed:number,seed:number,bonus?:Partial<Record<string,number>>){
 let travelled=0,days=0;
 do {travelled+=speed*(windAt(seed,days).factor+(bonus?.[windAt(seed,days).key]||0));days++;} while(travelled+1e-7<km&&days<300);
 return days;
}
type Journey = {windBonus?:Partial<Record<string,number>>;pausedAt?:number;startedAt:number;days:number;km:number;windSeed?:number;baseSpeed?:number;travelled?:number;processed?:number;stepKm?:number;partAt?:number;partKm?:number};
export function voyageWind(v:Journey,day:number){const wind=windAt(v.windSeed??1,day);return {...wind,factor:wind.factor+(v.windBonus?.[wind.key]||0)};}
export function voyageMotion(v:Journey,now:number){
 now=v.pausedAt??now;
 if(v.travelled!==undefined){const elapsed=Math.max(0,now-v.startedAt),processed=v.processed??0,part=Math.min(1,Math.max(0,elapsed/DAY_MS-processed)),wind=voyageWind(v,processed),speed=v.stepKm??(v.baseSpeed??1)*wind.factor,travelled=Math.min(v.km,v.travelled+(v.partKm||0)+Math.min(Math.max(0,v.km-v.travelled-(v.partKm||0)),speed*Math.max(0,part-(v.partAt||0))));return {fraction:v.km?travelled/v.km:part,finished:Math.min(processed+1,Math.floor(elapsed/DAY_MS)),wind,speed,remainingSeconds:Math.max(0,Math.ceil((v.km-travelled)/Math.max(1,speed)*10)),nextWindSeconds:Math.ceil(10-part*10)};}

 const elapsed=Math.max(0,Math.min(v.days*DAY_MS,now-v.startedAt));
 const finished=Math.floor(elapsed/DAY_MS),part=(elapsed%DAY_MS)/DAY_MS;
 if(v.windSeed===undefined||v.baseSpeed===undefined){
  const fraction=elapsed/(v.days*DAY_MS);
  return {fraction,finished,wind:null,speed:v.km/v.days,remainingSeconds:Math.ceil((v.days*DAY_MS-elapsed)/1000),nextWindSeconds:0};
 }
 let travelled=0;
 for(let d=0;d<finished;d++)travelled+=Math.min(Math.max(0,v.km-travelled),v.baseSpeed*voyageWind(v,d).factor);
 const wind=voyageWind(v,Math.min(finished,v.days-1));
 const speed=v.baseSpeed*wind.factor;
 const segment=Math.min(Math.max(0,v.km-travelled),speed);
 travelled+=segment*part;
 const fraction=v.km===0?elapsed/(v.days*DAY_MS):Math.min(1,travelled/v.km);
 // Estimate using today's wind; tomorrow's weather can move the ETA.
 const remainingSeconds=finished>=v.days?0:Math.max(1,Math.ceil((1-part)*10+Math.max(0,v.km-travelled-segment*(1-part))/speed*10));
 return {fraction,finished,wind,speed,remainingSeconds,nextWindSeconds:Math.ceil(10-part*10)};
}
