// Backlog FB-05 (football): in/out of possession shape. Usage: run-test.mjs <game> portable/team-shape.test.ts
import {type Player,type Tactics} from '../lib/game';
import {roleMovement} from '../lib/tactical-roles';
import {chanceAfter,punishChance,actionSuccess} from '../lib/match-events';
import {shapeMap,defenceRole,defencePoint,aiShape,transitionDistance,blockSize,shapeFit,shapeSummary} from '../lib/team-shape';
import {FORMATIONS} from '../lib/formations';
let failed=0;const check=(name:string,ok:boolean,detail='')=>{console.log((ok?'ok   ':'FAIL ')+name+(detail?' — '+detail:''));if(!ok)failed++;};
const base:Tactics={formation:'4-3-3',mentality:'균형',press:'보통',passing:'보통',lineup:Array.from({length:11},(_,i)=>'p'+i)};
const shaped:Tactics={...base,defShape:'4-5-1'};
const lw=FORMATIONS['4-3-3'].indexOf('LW');
check('each slot has a defensive slot (one to one, keeper fixed)',new Set(shapeMap('4-3-3','4-5-1')).size===11&&shapeMap('4-3-3','4-5-1')[0]===0);
check('a 4-3-3 winger defends as a wide midfielder in a 4-5-1',defenceRole(shaped,lw)==='LM',defenceRole(shaped,lw));
const att=roleMovement(shaped,'p'+lw,lw,50,50,true),def=roleMovement(shaped,'p'+lw,lw,50,50,false),plainDef=roleMovement(base,'p'+lw,lw,50,50,false);
check('position follows possession: the winger drops into the midfield line without the ball',def[0]<plainDef[0]-10&&def[0]<att[0],`with ${att[0].toFixed(0)} / without ${def[0].toFixed(0)} (no shape ${plainDef[0].toFixed(0)})`);
check('shape summary: deeper block, measured transition distance',blockSize(shaped)>blockSize(base)&&transitionDistance(shaped)>0&&transitionDistance(base)===0,JSON.stringify(shapeSummary(shaped)));
// trade-off, same functions for both sides
const fewer=chanceAfter('pass',base,shaped,.3,undefined,undefined),more=chanceAfter('pass',base,base,.3,undefined,undefined);
check('a deeper defensive block gives fewer chances',fewer<more,`${fewer.toFixed(3)} < ${more.toFixed(3)}`);
const wide:Tactics={...base,defShape:'5-4-1'};
const open=punishChance(wide,base,'mid'),tight=punishChance(base,base,'mid');
check('a long move between shapes is punished more on the counter',open>tight,`${open.toFixed(3)} > ${tight.toFixed(3)}`);
// role execution: the same defender is weaker in a defensive role he is not trained for
const fw={id:'f',pos:'LW',rating:75,potential:80,age:24,positions:['LW']} as unknown as Player;
const lb={...fw,pos:'LB',positions:['LB']} as Player;
const back:Tactics={...base,defShape:'5-4-1'},slot=lw,role=defenceRole(back,slot);
check('role execution: an untrained player in his defensive role wins fewer duels',shapeFit(back,fw,slot)<1&&actionSuccess('carry',base,back,undefined,fw,1,shapeFit(back,fw,slot))>actionSuccess('carry',base,back,undefined,fw,1,1),`${role}: fit ${shapeFit(back,fw,slot)} (LB ${shapeFit(back,lb,slot)})`);
// computer-run clubs: same input, same rule
check('computer-run clubs defend in the standard deeper shape unless attacking',aiShape(base).defShape==='4-5-1'&&aiShape({...base,mentality:'공격'}).defShape===undefined&&aiShape(shaped).defShape==='4-5-1');
check('defence point of the keeper stays in goal',defencePoint(shaped,0)[0]<15);
console.log(failed?`${failed} FAILED`:'all checks passed');process.exitCode=failed?1:0;
