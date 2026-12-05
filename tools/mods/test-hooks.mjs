// node tools/mods/test-hooks.mjs [game ...] — bundles each game's portable/mod-hooks.test.ts and runs it in Node.
// The sports games share Touchline Manager's installed dependencies (MOD_TEST_DEPS, PORTABLE_ESBUILD override).
// For the rename-order test, Touchline's public rename table gets one test entry:
// person "mod-test-person" named "Stock Person Old" is renamed to "Stock Person New".
import fs from 'node:fs';
import path from 'node:path';
import {createRequire} from 'node:module';
import {spawnSync} from 'node:child_process';
import {fileURLToPath} from 'node:url';
const src=path.resolve(path.dirname(fileURLToPath(import.meta.url)),'../..');
const all=['touchline-manager','dugout-manager','gridiron-manager','pit-manager','e-champion-manager','sports-empire'];
const list=process.argv.slice(2).length?process.argv.slice(2):all;
const deps=process.env.MOD_TEST_DEPS||path.join(src,'games','touchline-manager');
const esbuild=createRequire(path.join(deps,'portable','package.json'))(process.env.PORTABLE_ESBUILD||'esbuild');
function fnv(s,seed){let h=seed>>>0;for(const b of new TextEncoder().encode(s)){h^=b;h=Math.imul(h,0x01000193)>>>0;}return h;}
const nameHash=s=>fnv(s,0x811c9dc5).toString(16).padStart(8,'0')+fnv(s,0x2f1a7c3b).toString(16).padStart(8,'0');
const stub={name:'stub',setup(b){
 b.onResolve({filter:/^(server-only|cloudflare:workers|next\/headers|next\/navigation)$/},()=>({path:'x',namespace:'stub'}));
 b.onLoad({filter:/.*/,namespace:'stub'},()=>({contents:'export const headers=()=>new Headers();export const env={};export const redirect=()=>{};export const useRouter=()=>({});',loader:'js'}));
 b.onLoad({filter:/public-renames\.ts$/},a=>{
  const text=fs.readFileSync(a.path,'utf8'),head='const RENAMES:Record<string,{old:string;name:string}>={';
  if(!text.includes(head))return undefined;
  return {contents:text.replace(head,head+'"mod-test-person":{old:'+JSON.stringify(nameHash('Stock Person Old'))+',name:"Stock Person New"},'),loader:'ts'};
 });
}};
let failed=0;
for(const game of list){
 const root=path.join(src,'games',game),entry=path.join(root,'portable','mod-hooks.test.ts');
 if(!fs.existsSync(entry)){console.log(game+': no test');failed++;continue;}
 const out=path.join(root,'portable','.mod-hooks.test.mjs');
 try{
  await esbuild.build({entryPoints:[entry],outfile:out,bundle:true,format:'esm',platform:'node',target:'node22',tsconfig:path.join(root,'tsconfig.json'),
   alias:{'@':root},nodePaths:[path.join(deps,'node_modules')],plugins:[stub],logLevel:'error',define:{'process.env.NODE_ENV':'"test"'},
   banner:{js:"import {createRequire as __cr} from 'node:module';const require=__cr(import.meta.url);"}});
  const run=spawnSync(process.execPath,[out],{cwd:root,stdio:'inherit',env:{...process.env,GAME_ROOT:root}});
  if(run.status!==0)failed++;
 }catch(e){console.log(game+': build failed: '+e.message);failed++;}
 finally{fs.rmSync(out,{force:true});}
}
if(failed){console.log(failed+' game(s) failed');process.exit(1);}
console.log('all mod hook tests passed');
