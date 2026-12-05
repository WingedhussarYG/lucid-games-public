// Where Dugout Manager keeps what a user mod may change (see lib/lucid-mods.ts and docs/MODDING.md).
// Clubs: game.teams and the stock data's teams (name, short, stadium, color). Crests come from the public crest table (modCrests).
// People: game.players and the stock players. Staff: the club office's staff. Leagues: game.leagues.
import {activeMods,applyMods,applyModsToDatabase,applyModsToTable,type ModAdapter,type ModEntity} from './lucid-mods';
import crestPaths from './public-crest-paths.json';
import type {Database,Game} from './game';
// Created teams are never changed: a team carrying foundation, a founded-<hash> id, or a linked-career snapshot marked founded.
const created=(v:any)=>!!v&&typeof v==='object'&&!Array.isArray(v)&&(!!v.foundation&&typeof v.foundation==='object'||v.founded===true||typeof v.id==='string'&&v.id.startsWith('founded-'));
function* list(kind:ModEntity['kind'],items:unknown):Iterable<ModEntity>{if(Array.isArray(items))for(const obj of items)if(obj&&typeof obj==='object')yield {kind,obj};}
export const MOD_ADAPTER:ModAdapter={
 game:'dugout-manager',
 isState:(v:any)=>!!v&&Array.isArray(v.players)&&Array.isArray(v.teams)&&Array.isArray(v.leagues),
 *entities(g:any){yield* list('club',g.teams);yield* list('league',g.leagues);yield* list('person',g.players);yield* list('staff',g.office?.staff);},
 *dbEntities(db:any){yield* list('club',db.teams);yield* list('person',db.players);},
 fields:{club:{name:'name',short:'short',stadium:'stadium',color:'color'},person:{name:'name'},staff:{name:'name'},league:{name:'name'}},
 created,
};
/** A career as the enabled mods show it (in place). */
export const modGame=(g:Game):Game=>applyMods(g,MOD_ADAPTER);
/** The stock data as the enabled mods show it: the club list before a career starts and the base of new careers. */
export const modDatabase=(db:Database):Database=>applyModsToDatabase(db,MOD_ADAPTER);
let crests:{key:unknown;table:Record<string,string>}|undefined;
/** Club id → crest image: the public crest table with the enabled mods' crests on top. */
export function modCrests():Record<string,string>{
 const key=activeMods();if(!key)return crestPaths as Record<string,string>;
 if(crests?.key!==key)crests={key,table:applyModsToTable({...(crestPaths as Record<string,string>)},'club','crest')};
 return crests.table;
}
