import {cultureOf} from './port-culture.ts';
import {ports} from './world.ts';
export const siegeScenes=['mediterranean','east-asian','northern','tropical'] as const;
export function siegeScenery(port:number){const p=ports[port],c=cultureOf(p);return `/images/v51/siege/${[8,9,10].includes(c)?'east-asian':[1,3].includes(c)?'northern':[5,6,7,11].includes(c)?'tropical':'mediterranean'}.webp`;}
