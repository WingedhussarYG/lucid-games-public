import {nationalCapitals} from './court-data.ts';
import {ports,portId} from './world.ts';

// The same national hub used by initial nationality selection. Independent
// accounts use Genoa; neither the admiral nor the current port changes this.
export function accountHomePort(s:{nationality?:string}){
 return ports[portId(nationalCapitals[s.nationality??'독립']??nationalCapitals['독립'])];
}
