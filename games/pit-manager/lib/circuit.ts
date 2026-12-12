// Circuit character and what each car area is worth there (backlog GP-02).
// One rule for every team: the lap-time model (race.ts paceTime) weighs the car's areas by the circuit, so the same
// development point gains more on one circuit than on another. Character comes from the circuit outline (share of
// straight running), the overtaking value and the tyre-wear rating already in the track data.
import type {Car,Component,Track} from './types';
export type Character={/** 0…1 share of long straights: rewards the power unit. */power:number;/** 0…1 slow, twisty running: rewards downforce. */downforce:number;/** 0…1 abrasive surface: rewards mechanical grip and spares the tyres. */mechanical:number};
const cache=new Map<string,Character>();
function straightShare(points:[number,number][]){const n=points.length;if(n<8)return .4;let straight=0,total=0;const w=3;
 for(let i=0;i<n;i++){const a=points[(i-w+n)%n],b=points[i],c=points[(i+w)%n],h1=Math.atan2(b[1]-a[1],b[0]-a[0]),h2=Math.atan2(c[1]-b[1],c[0]-b[0]);let turn=Math.abs(h2-h1);if(turn>Math.PI)turn=2*Math.PI-turn;const len=Math.hypot(c[0]-b[0],c[1]-b[1]);total+=len;if(turn<.06)straight+=len;}
 return total?straight/total:.4;}
const unit=(v:number)=>Math.max(0,Math.min(1,v));
export function trackCharacter(track:Track):Character{
 const hit=cache.get(track.id);if(hit)return hit;
 const power=unit(((straightShare(track.points)-.24)/.43)*.7+(track.overtaking??.5)*.3);
 const value={power,downforce:unit(1-power*.85),mechanical:unit(((track.tyreWear??1.5)-.75)/1.25)};
 cache.set(track.id,value);return value;
}
/** Share of the car's lap-time score per area on this circuit. Sums to .90 like the old fixed weights (.32/.25/.30/.03). */
export function carWeights(track:Track):Record<Component,number>{
 const c=trackCharacter(track),raw={aero:.22+.2*c.downforce,chassis:.19+.12*c.mechanical,power:.2+.2*c.power},scale=.87/(raw.aero+raw.chassis+raw.power);
 return {aero:raw.aero*scale,chassis:raw.chassis*scale,power:raw.power*scale,reliability:.03};
}
export function carScore(car:Pick<Car,Component>,track:Track){const w=carWeights(track);return car.aero*w.aero+car.chassis*w.chassis+car.power*w.power+car.reliability*w.reliability;}
/** Lap time (seconds) gained per point of each area on this circuit; the same factor as paceTime. */
export function areaValue(track:Track):Record<Component,number>{const w=carWeights(track);return {aero:w.aero*.17,chassis:w.chassis*.17,power:w.power*.17,reliability:w.reliability*.17};}
/** Tyre wear multiplier from the chassis on abrasive circuits (same for every car): about ±6 %. */
export function chassisWear(car:Pick<Car,'chassis'>,track:Track){return 1+(80-car.chassis)*.004*trackCharacter(track).mechanical;}
/** Lap time (seconds) a set of area changes is worth on this circuit; negative is faster. */
export function lapEffect(changes:Partial<Record<Component,number>>,track:Track){const v=areaValue(track);return -Object.entries(changes).reduce((n,[k,d])=>n+(d||0)*v[k as Component],0);}
export function characterLabel(c:Character){const top=c.power>.62?'고속·직선형':c.downforce>.62?'저속·코너형':'균형형';return c.mechanical>.66?top+' · 타이어 혹사':top;}
