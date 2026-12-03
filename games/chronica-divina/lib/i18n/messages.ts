import {randomGalaxy} from './random-galaxy';
import {rebellionV2} from './rebellion-v2';
import {bulkActions} from './bulk-actions';
import {surfaceExpansion} from './surface-expansion';
import {aiInvasions} from './ai-invasions';
import {surface} from './surface';
import {nationNames} from './nation-names';
import {starNamePairs} from '../galaxy-data';
import {hulls,vesselName} from '../ships';
import {help} from './ui-help';
import {notices} from './ui-notices';
import {fragments} from './ui-fragments';
import {speciesLore} from './species-lore';
import {goodsNames} from './goods';
import {rules} from './rules';
import {engineering} from './engineering';
import {defence} from './defence';
import {events} from './events';
import {arsenal} from './arsenal';
import {errors} from './errors';
import {connections} from './connections';
import {journal} from './journal';
import {journalMore} from './journal-more';
import {sovereigntyLog} from './sovereignty-log';
import {worldDetails} from './world-details';
import {core} from './ui-core';
import {panels} from './ui-panels';
import {actions} from './ui-actions';
import {dynamic} from './ui-dynamic';
import {dataLabels} from './data-labels';
import {properNames} from './proper-names';
import {speciesRevision} from './species-revision';
import {megaConquest} from './mega-conquest';
export type MessageRow=readonly [string,string,string,string,string,string,string];
const parse=(text:string)=>text.trim().split('\n').filter(Boolean).map(line=>{const row=line.split('|');if(row.length!==7)throw Error('Invalid locale row: '+row[0]);return row as unknown as MessageRow;});
const catalogue:MessageRow[]=[...parse(randomGalaxy),...parse(rebellionV2),...parse(bulkActions),...parse(surfaceExpansion),...parse(aiInvasions),...parse(surface),...parse(core),...parse(worldDetails),...parse(sovereigntyLog),...parse(journalMore),...parse(journal),...parse(connections),...parse(errors),...parse(arsenal),...parse(events),...parse(defence),...parse(engineering),...parse(rules),...parse(goodsNames),...parse(speciesLore),...parse(fragments),...parse(notices),...parse(help),...parse(panels),...parse(actions),...parse(dynamic),...parse(dataLabels),...properNames.trim().split('\n').map(line=>{const [ko,name]=line.split('|');return [ko,name,name,name,name,name,name] as MessageRow;})];

const lookup=new Map([...catalogue,...nationNames,...parse(speciesRevision),...parse(megaConquest)].map(row=>[row[0],row]));
// Faction short names once stored as the first seven characters of the full name read as the full name.
for(const row of nationNames)if(row[0].length>7&&!lookup.has(row[0].slice(0,7))){const cut:MessageRow=[row[0].slice(0,7),row[1],row[2],row[3],row[4],row[5],row[6]];lookup.set(cut[0],cut);}
// Generated star and planet names stored in Korean (campaigns created in Korean) read in the Latin spelling elsewhere.
for(const [ko,latin] of starNamePairs)for(const n of ['',' I',' II',' III'])if(!lookup.has(ko+n)){const l=latin+n,row:MessageRow=[ko+n,l,l,l,l,l,l];lookup.set(ko+n,row);}
const classNames=['급',' class',' clase','級','级','-Klasse',' classe'];
for(const hull of hulls)for(let race=0;race<15;race++){
 const source=vesselName(hull,race);if(lookup.has(source))continue;
 const traditional=source.match(/^(.*)급(?: (.*))?$/),culture=source.match(/^(.*) (\d+)형$/);
 const parts=traditional||culture;if(!parts||!lookup.has(parts[1]))continue;
 const root=lookup.get(parts[1])!;
 const row=[source,...[1,2,3,4,5,6].map(column=>culture?`${root[column]} Mk ${parts[2]}`:`${root[column]}${classNames[column]}${parts[2]?' '+(lookup.get(parts[2])?.[column]??parts[2]):''}`)] as unknown as MessageRow;
 lookup.set(source,row);
}
export const messages=[...lookup.values()];
