import assert from 'node:assert/strict';
import {healthSchema,compactHealth,newHealth,recordLoad} from '../lib/health';
const health=newHealth(17,1);for(let i=0;i<200;i++)recordLoad(health,'athlete-'+i,14,10+i,'evt#'+i,true);
const before=structuredClone(health);
const wire=compactHealth({managerFeatures:{health}}).managerFeatures.health;
assert.deepEqual(healthSchema.parse(JSON.parse(JSON.stringify(wire))),before);assert.deepEqual(health,before);assert.deepEqual(healthSchema.parse(before),before);assert(JSON.stringify(wire).length<JSON.stringify(before).length);
console.log('Load history round-trip OK',JSON.stringify(before).length,JSON.stringify(wire).length);

import {packGame,unpackGame} from '../lib/save-wire';
const career={players:[{id:'one',rating:77}],managerFeatures:{health}};
assert.deepEqual(unpackGame(JSON.parse(JSON.stringify(packGame(career as any)))),career);
