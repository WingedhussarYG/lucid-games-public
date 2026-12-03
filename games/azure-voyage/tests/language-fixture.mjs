import {initial} from '../lib/game.ts';
import {activePorts} from '../lib/world.ts';
import {portLanguages} from '../lib/languages.ts';

// Older subsystem tests isolate construction, insurance, diplomacy, etc.
// Use a selected admiral who has already studied the world's port languages.
// Language restrictions themselves are exercised with unmodified play saves in v15-systems.
export function gameReady(state=initial()) {
 const s=structuredClone(state);
 if(s.admiral===null){s.admiral=0;if(!s.ownedAdmirals.includes(0))s.ownedAdmirals.push(0);}
 s.admiralPosts[s.admiral]=s.flagship;
 s.learnedLanguages[`admiral-${s.admiral}`]=Object.fromEntries(activePorts.flatMap(p=>portLanguages(p.id)).map(l=>[l,5]));
 return s;
}
