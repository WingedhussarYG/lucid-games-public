// Ids a user mod can refer to in this build (public data only), written to mod-template.json at build time.
// Pit Manager makes its grid in code, so this bundles lib/game.ts once and reads a fresh career's teams, drivers and staff.
import fs from 'node:fs';
import path from 'node:path';
import {createRequire} from 'node:module';
import {pathToFileURL} from 'node:url';
export async function modTemplate({root}){
 const require=createRequire(path.join(root,'portable','package.json'));
 const esbuild=process.env.PORTABLE_ESBUILD?require(process.env.PORTABLE_ESBUILD):require('esbuild');
 const tmp=path.join(root,'portable','.mod-template-entry.mjs');
 try{
  await esbuild.build({stdin:{contents:"import {createGame} from '@/lib/game';import {TEAM_CHOICES} from '@/lib/data';import crests from '@/lib/public-crest-paths.json';export const g=createGame({manager:'Template',team:TEAM_CHOICES[0].id,mode:'manager'},1);export {crests};",resolveDir:root,loader:'ts'},
   outfile:tmp,bundle:true,format:'esm',platform:'node',target:'node22',tsconfig:path.join(root,'tsconfig.json'),alias:{'@':root},logLevel:'error',
   banner:{js:"import {createRequire as __cr} from 'node:module';const require=__cr(import.meta.url);"}});
  const {g,crests}=await import(pathToFileURL(tmp).href);
  return {fields:{clubs:['name','short','crest','color'],people:['name','short'],staff:['name']},
   clubs:g.teams.filter(t=>!t.foundation).map(t=>({id:t.id,name:t.name,short:t.short,color:t.color,crest:crests[t.id]||''})),
   people:g.drivers.filter(d=>!d.generated).map(d=>({id:d.id,name:d.name,short:d.short,club:d.team})),
   staff:g.staff.filter(s=>!s.generated).map(s=>({id:s.id,name:s.name,role:s.role,club:s.team}))};
 }finally{fs.rmSync(tmp,{force:true});}
}
