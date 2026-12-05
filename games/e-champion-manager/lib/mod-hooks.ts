// Where e-Champion Manager keeps what a user mod may change (see lib/lucid-mods.ts and docs/MODDING.md).
// Clubs live in the static catalog (lib/catalog.ts: name, short, logo = crest, color), so the catalog is modded once per page.
// A career copies people: state.players (name, handle = short name) and state.staff (name).
// The catalog clubs are also listed for careers so that text written with a club name follows the mod and falls back.
import {applyMods,applyModsToDatabase,type ModAdapter,type ModEntity} from './lucid-mods';
import {CLUBS,PLAYERS,STAFF} from './catalog';
import type {GameState} from './types';
function* list(kind:ModEntity['kind'],items:unknown):Iterable<ModEntity>{if(Array.isArray(items))for(const obj of items)if(obj&&typeof obj==='object')yield {kind,obj};}
const catalog={clubs:CLUBS,players:PLAYERS,staff:STAFF};
export const MOD_ADAPTER:ModAdapter={
 game:'e-champion-manager',
 isState:(v:any)=>!!v&&v.schema===1&&Array.isArray(v.players)&&Array.isArray(v.staff)&&typeof v.club==='string',
 *entities(s:any){yield* list('club',CLUBS);yield* list('person',s.players);yield* list('staff',s.staff);},
 *dbEntities(db:any){yield* list('club',db.clubs);yield* list('person',db.players);yield* list('staff',db.staff);},
 fields:{club:{name:'name',short:'short',crest:'logo',color:'color'},person:{name:'name',short:'handle'},staff:{name:'name'}},
 // created teams (if a future version adds them) and founded snapshots are never changed
 created:(v:any)=>!!v&&typeof v==='object'&&!Array.isArray(v)&&(!!v.foundation||v.founded===true||typeof v.id==='string'&&v.id.startsWith('founded-')),
};
/** The static catalog (clubs, people) as the enabled mods show it. Call before the first render; repeated calls do nothing. */
export function modCatalog(){applyModsToDatabase(catalog,MOD_ADAPTER);}
/** A career as the enabled mods show it (in place). */
export function modGame(s:GameState):GameState{modCatalog();return applyMods(s,MOD_ADAPTER);}
