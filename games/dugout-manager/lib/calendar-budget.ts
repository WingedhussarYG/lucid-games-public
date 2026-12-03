import type {Game} from './baseball-types';

export function calendarBudget(game:Game){
 // Idle dates require no fixture simulation. Keep crowded dates in separate requests.
 const next=game.fixtures.reduce((date,f)=>!f.done&&f.date<date?f.date:date,'9999-12-31');
 const idle=Math.floor((Date.parse(next)-Date.parse(game.day))/86400000);
 return Math.max(1,Math.min(7,idle));
}
