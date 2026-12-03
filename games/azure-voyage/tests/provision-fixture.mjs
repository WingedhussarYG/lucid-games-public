import {gameReady} from './language-fixture.mjs';
import {overseasCapital} from '../lib/national-routes.ts';
import {activePorts} from '../lib/world.ts';
import {initial,schema} from '../lib/game.ts';
import {provisionCapacity} from '../lib/provisions.ts';
import {hullById,minimumCrew} from '../lib/ships.ts';
// Explicit long-range fixture. Range tests use the actual low-grade starter.
export function oceanReady(state=gameReady()){
 const s=structuredClone(state),h=hullById('west-first-rate'),f=s.fleets.find(x=>x.id===s.activeFleet);
 if(!s.ownedHulls.includes(h.id))s.ownedHulls.push(h.id);
 f.ships=[h.id];f.flagship=h.id;s.flagship=h.id;s.hp=h.hp;if(s.admiral!==null)s.admiralPosts[s.admiral]=h.id;
 s.knownPorts=activePorts.map(p=>p.id);s.openedOverseas=activePorts.filter(p=>overseasCapital(p.id)!==null).map(p=>p.id);s.shipPorts[h.id]=s.port;s.shipHP[h.id]=h.hp;s.shipCrew[h.id]=minimumCrew(h);s.food=provisionCapacity(s);s.water=provisionCapacity(s);
 return schema.parse(s);
}
