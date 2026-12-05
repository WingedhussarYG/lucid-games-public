// Ids a user mod can refer to in this build (public data only), written to mod-template.json at build time.
import fs from 'node:fs';
import path from 'node:path';
export function modTemplate({root}){
 const data=JSON.parse(fs.readFileSync(path.join(root,'lib','data','real-data.json'),'utf8'));
 const heads=JSON.parse(fs.readFileSync(path.join(root,'lib','data','staff-heads.json'),'utf8'));
 return {fields:{clubs:['name','short','crest','color'],people:['name','short'],staff:['name']},
  clubs:data.clubs.map(c=>({id:c.id,name:c.name,short:c.short,league:c.league,crest:c.logo||'',color:c.color})),
  people:data.players.map(p=>({id:p.id,name:p.name,short:p.handle,club:p.team})),
  staff:[...data.staff,...heads].map(s=>({id:s.id,name:s.name,club:s.team}))};
}
