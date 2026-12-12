import assert from 'node:assert/strict';
import {HEROES,hero,DRAFT_POOL,ROLES} from '../lib/heroes';
assert.equal(new Set(DRAFT_POOL.map(h=>h.id)).size,64);
for(const id of [25,26,17,28,24]){assert(DRAFT_POOL.includes(hero('hero-'+id)));const old=HEROES.find(h=>h.replaces==='hero-'+id);assert(old && old.hidden && hero(old.id)===old && !DRAFT_POOL.includes(old));}
for(const role of ROLES)console.log(role,DRAFT_POOL.filter(h=>h.role===role).length);
