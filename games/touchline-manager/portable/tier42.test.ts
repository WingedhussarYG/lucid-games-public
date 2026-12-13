import assert from 'node:assert/strict';
import {promotionPool} from '../lib/world';
const ids=(...keys:string[])=>keys.map(id=>({team:{id}}));
for(const league of ['eng','ger','fra','ita','esp','kor']){
 const upper=league+'.1',lower=league+'.2';
 const g:any={world:{pools:{[lower]:ids('top','promoted','low','bg','bg','next')},competitions:{[upper]:{teams:['top','promoted']},[lower]:{teams:['low']}}}};
 assert.deepEqual(promotionPool(g,lower),['bg','next']);
 g.world.competitions[upper].teams=['top'];g.world.competitions[lower].teams=['promoted'];
 assert.deepEqual(promotionPool(JSON.parse(JSON.stringify(g)),lower),['low','bg','next']);
}
console.log('PASS tier exclusion, relegation and unique candidate lists');
