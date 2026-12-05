// Ids a user mod can refer to in this build (public data only), written to mod-template.json at build time.
import fs from 'node:fs';
import path from 'node:path';
export function modTemplate({root}){
 const read=f=>JSON.parse(fs.readFileSync(path.join(root,'lib','data',f),'utf8'));
 const thames=read('thames-club.json'),clubs=[...read('sandbox-clubs.json').filter(c=>c.id!==thames.id),thames];
 return {fields:{clubs:['name','crest','stadium']},clubs:clubs.map(c=>({id:c.id,name:c.name,sport:c.sport,league:c.league||'',crest:c.logo||'',...(c.stadium?{stadium:c.stadium}:{})}))};
}
