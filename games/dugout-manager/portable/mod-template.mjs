// Ids a user mod can refer to in this build (public data only), written to mod-template.json at build time.
import fs from 'node:fs';
import path from 'node:path';
export function modTemplate({root,www}){
 const db=JSON.parse(fs.readFileSync(path.join(www,'data','baseball.json'),'utf8'));
 const crests=JSON.parse(fs.readFileSync(path.join(root,'lib','public-crest-paths.json'),'utf8'));
 const staff=JSON.parse(fs.readFileSync(path.join(root,'lib','data','staff-catalog.json'),'utf8'));
 return {fields:{clubs:['name','short','crest','stadium','color'],people:['name'],staff:['name'],leagues:['name']},
  clubs:db.teams.map(t=>({id:t.id,name:t.name,short:t.short,league:t.league,crest:crests[t.id]||'',stadium:t.stadium,color:t.color})),
  leagues:[...new Set(db.teams.map(t=>t.league))].map(id=>({id})),
  people:db.players.map(p=>({id:p.id,name:p.name,club:p.team})),
  staff:staff.map(s=>({id:s.id,name:s.name,role:s.role}))};
}
