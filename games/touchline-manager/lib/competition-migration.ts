import type {Game} from './game';
import {repairFutureNations} from './nations-league';
import {settleWorld} from './world';
import {COMPETITION_REVISION} from './extra-cup-rules';
export {COMPETITION_REVISION} from './extra-cup-rules';
/** Once per save; never replace played fixtures or an active match. */
export function migrateCompetitions(g:Game):Game{
 if(!g.world||g.match||g.career?.national?.match||g.contentPacks?.includes(COMPETITION_REVISION))return g;
 g={...g,world:structuredClone(g.world),schedules:structuredClone(g.schedules),contentPacks:[...(g.contentPacks||[]),COMPETITION_REVISION]};
 const gold=g.world!.competitions['nafc.nations_cup'],qual=g.world!.competitions['qual:nafc.gold'];
 if(gold&&gold.phase!=='qualification-wait'&&!(g.schedules[gold.id]||[]).flat().some(f=>f.hg!==null)&&(!qual||!(g.schedules[qual.id]||[]).flat().some(f=>f.hg!==null))){delete g.world!.competitions[gold.id];delete g.schedules[gold.id];if(qual){delete g.world!.competitions[qual.id];delete g.schedules[qual.id];}}
 for(const c of Object.values(g.world!.competitions))if(c.category==='national'&&!['nations','announced','friendly','qualification','gold-qualification'].includes(c.format))c.renewal=`${Number(c.end.slice(0,4))+1}-01-01`;
 return settleWorld(repairFutureNations(g),g.day);
}
