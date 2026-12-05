// Ids a user mod can refer to in this build (public data only), written to mod-template.json at build time.
import fs from 'node:fs';
import path from 'node:path';
export function modTemplate({root,www}){
 const db=JSON.parse(fs.readFileSync(path.join(www,'data','football.json'),'utf8')),clubs=new Map();
 for(const l of [...db.leagues,...(db.stateLeagues||[])])for(const t of l.teams||[])if(!clubs.has(t.id))clubs.set(t.id,{id:t.id,name:t.name,short:t.short,abbr:t.abbr,crest:t.logo||'',league:l.id,...(t.stadium?{stadium:t.stadium}:{})});
 const people=Object.values(db.rosters).flat().map(p=>({id:p.id,name:p.name,club:p.teamId}));
 const staff=JSON.parse(fs.readFileSync(path.join(root,'lib','data','staff-catalog.json'),'utf8')).map(s=>({id:s.id,name:s.name,role:s.role}));
 return {fields:{clubs:['name','short','abbr','crest','stadium','color'],people:['name','short'],staff:['name'],leagues:['name']},clubs:[...clubs.values()],leagues:db.leagues.map(l=>({id:l.id,name:l.name})),people,staff};
}
