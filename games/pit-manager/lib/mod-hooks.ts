// Where Pit Manager keeps what a user mod may change (see lib/lucid-mods.ts and docs/MODDING.md).
// Pit Manager's server keeps the career and the page sends commands, so mods change what the page shows only:
// the career the server sends (teams, drivers = people, staff), the team list of the setup screen and the crest table.
// The server-side save never holds mod data, so a save made with mods loads with stock data when the mods are off.
import {activeMods,applyMods,applyModsToDatabase,applyModsToTable,type ModAdapter,type ModEntity} from './lucid-mods';
import crestPaths from './public-crest-paths.json';
import {TEAM_CHOICES} from './data';
import type {Game} from './types';
// Created teams are never changed: a team carrying foundation, a founded-<hash> id, or a linked-career snapshot marked founded.
const created=(v:any)=>!!v&&typeof v==='object'&&!Array.isArray(v)&&(!!v.foundation&&typeof v.foundation==='object'||v.founded===true||typeof v.id==='string'&&v.id.startsWith('founded-'));
function* list(kind:ModEntity['kind'],items:unknown):Iterable<ModEntity>{if(Array.isArray(items))for(const obj of items)if(obj&&typeof obj==='object')yield {kind,obj};}
export const MOD_ADAPTER:ModAdapter={
 game:'pit-manager',
 isState:(v:any)=>!!v&&Array.isArray(v.teams)&&Array.isArray(v.drivers)&&Array.isArray(v.staff),
 *entities(g:any){yield* list('club',g.teams);yield* list('person',g.drivers);yield* list('staff',g.staff);yield* list('staff',g.office?.staff);},
 *dbEntities(db:any){yield* list('club',db.teams);},
 fields:{club:{name:'name',short:'short',color:'color'},person:{name:'name',short:'short'},staff:{name:'name'}},
 created,
};
/** The career the server sent, as the enabled mods show it (display only: commands never carry it back). */
export function modView(g:Game):Game{const view=applyMods(g,MOD_ADAPTER) as any;delete view.lucidMods;return view;}
let choices:{key:unknown;list:typeof TEAM_CHOICES}|undefined,crests:{key:unknown;table:Record<string,string>}|undefined;
/** The setup screen's team list as the enabled mods show it. */
export function modChoices():typeof TEAM_CHOICES{
 const key=activeMods();if(!key)return TEAM_CHOICES;
 if(choices?.key!==key)choices={key,list:applyModsToDatabase({teams:TEAM_CHOICES.map(t=>({...t}))},MOD_ADAPTER).teams};
 return choices.list;
}
/** Team id → crest image: the public crest table with the enabled mods' crests on top. */
export function modCrests():Record<string,string>{
 const key=activeMods();if(!key)return crestPaths as Record<string,string>;
 if(crests?.key!==key)crests={key,table:applyModsToTable({...(crestPaths as Record<string,string>)},'club','crest')};
 return crests.table;
}
