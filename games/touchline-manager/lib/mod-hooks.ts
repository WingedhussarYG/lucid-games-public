// Where Touchline Manager keeps what a user mod may change (see lib/lucid-mods.ts and docs/MODDING.md).
// Clubs: game.teams, game.leagues[].teams and the stock data's leagues[].teams (name, short, abbr, logo = crest, stadium, color).
// People: game.players and the stock rosters. Staff: the owner's staff. Leagues: game.leagues and the stock leagues.
import {applyMods,applyModsToDatabase,type ModAdapter,type ModEntity} from './lucid-mods';
import {applyPublicRenames} from './public-renames';
import {KR,type Database,type Game} from './game';
// Created teams are never changed: a team carrying foundation, a founded-<hash> id, or a linked-career snapshot marked founded.
const created=(v:any)=>!!v&&typeof v==='object'&&!Array.isArray(v)&&(!!v.foundation&&typeof v.foundation==='object'||v.founded===true||typeof v.id==='string'&&v.id.startsWith('founded-'));
function* list(kind:ModEntity['kind'],items:unknown):Iterable<ModEntity>{if(Array.isArray(items))for(const obj of items)if(obj&&typeof obj==='object')yield {kind,obj};}
export const MOD_ADAPTER:ModAdapter={
 game:'touchline-manager',
 isState:(v:any)=>!!v&&Array.isArray(v.players)&&Array.isArray(v.teams)&&Array.isArray(v.leagues),
 *entities(g:any){
  yield* list('club',g.teams);
  for(const l of g.leagues||[])yield* list('club',l?.teams);
  yield* list('league',g.leagues);yield* list('person',g.players);yield* list('staff',g.career?.owner?.staff);
 },
 *dbEntities(db:any){
  for(const l of db.leagues||[])yield* list('club',l?.teams);
  for(const l of db.stateLeagues||[])yield* list('club',l?.teams);
  yield* list('league',db.leagues);
  for(const roster of Object.values(db.rosters||{}))yield* list('person',roster);
 },
 fields:{club:{name:'name',short:'short',abbr:'abbr',crest:'logo',stadium:'stadium',color:'color'},person:{name:'name',short:'short'},staff:{name:'name'},league:{name:'name'}},
 created,
 normalise:g=>applyPublicRenames(g),
 aliases:(kind,stock)=>kind==='club'&&Object.prototype.hasOwnProperty.call(KR,stock)?[KR[stock]]:[],
};
/** A career as the enabled mods show it (in place). Order: mod data out → public renames → enabled mods in. */
export const modGame=(g:Game):Game=>applyMods(g,MOD_ADAPTER);
/** The stock data as the enabled mods show it: the club list before a career starts and the base of new careers. */
export const modDatabase=(db:Database):Database=>applyModsToDatabase(db,MOD_ADAPTER);
