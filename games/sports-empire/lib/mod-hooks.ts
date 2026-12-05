// Where Sports Empire keeps what a user mod may change (see lib/lucid-mods.ts and docs/MODDING.md).
// The server keeps the group and the page sends actions, so mods change what the page shows only:
// the clubs of the group the server sends (name, logo = crest, stadium), the acquisition market and report text.
// Clubs the player created or rebranded keep their own names. The server save never holds mod data.
import {activeMods,applyMods,applyModsToDatabase,type ModAdapter,type ModEntity} from './lucid-mods';
import {CATALOG,type State} from './empire-game';
import {SANDBOX_CLUBS} from './empire-sandbox';
// Never changed: clubs the player created or rebranded, and linked careers whose snapshot is marked founded
// (created teams in a manager game, including founded-<hash> team ids) or that carry a created-team design.
const created=(c:any)=>!!c&&typeof c==='object'&&!Array.isArray(c)&&(typeof c.sport==='string'&&(c.source==='custom'||String(c.id).startsWith('custom:')||!!c.brand?.previousName||!!c.brand?.emblem)||c.founded===true||!!c.foundation||typeof c.teamId==='string'&&c.teamId.startsWith('founded-')||c.snapshot?.founded===true);
function* list(kind:ModEntity['kind'],items:unknown):Iterable<ModEntity>{if(Array.isArray(items))for(const obj of items)if(obj&&typeof obj==='object')yield {kind,obj};}
export const MOD_ADAPTER:ModAdapter={
 game:'sports-empire',
 isState:(v:any)=>!!v&&Array.isArray(v.clubs)&&Array.isArray(v.links)&&Array.isArray(v.reports),
 *entities(s:any){yield* list('club',s.clubs);},
 *dbEntities(db:any){yield* list('club',db.clubs);},
 fields:{club:{name:'name',crest:'logo',stadium:'stadium'}},
 created,
};
const market={clubs:[] as unknown[]};
/** The acquisition market (static club lists) as the enabled mods show it. Repeated calls do nothing. */
export function modMarket(){if(!activeMods()||market.clubs.length)return;market.clubs=[...CATALOG,...SANDBOX_CLUBS];applyModsToDatabase(market,MOD_ADAPTER);}
/** The group the server sent, as the enabled mods show it (display only: actions never carry it back). */
export function modView<T extends {state:State}>(profile:T):T{
 modMarket();if(!activeMods())return profile;
 const s=applyMods(profile.state,MOD_ADAPTER) as any;delete s.lucidMods;return profile;
}
/** A crest the page may show: the public crests and, on the desktop, an enabled mod's image. */
export const crestSource=(logo?:string)=>!!logo&&(logo.startsWith('/club-crests/')||/^\/__lucid_mods\/[a-z0-9-]+\/assets\/[A-Za-z0-9._/-]+\.(?:png|webp|jpe?g)$/i.test(logo)&&!logo.includes('..'));
