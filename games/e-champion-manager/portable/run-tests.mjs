// Portable test runner (both editions): bundles each portable/*.test.ts named on the command line (default: the
// esports rule tests) with esbuild and runs it in Node. No network, no account data, no files left behind.
// usage: node portable/run-tests.mjs [esports-rules] [balance-seasons -- <seeds> <seasons>]
import fs from 'node:fs';import path from 'node:path';import os from 'node:os';import {createRequire} from 'node:module';import {spawnSync} from 'node:child_process';import {fileURLToPath} from 'node:url';
const root=path.resolve(path.dirname(fileURLToPath(import.meta.url)),'..');
const argv=process.argv.slice(2),cut=argv.indexOf('--'),names=(cut<0?argv:argv.slice(0,cut)),extra=cut<0?[]:argv.slice(cut+1);
const list=(names.length?names:['esports-rules']).map(n=>path.join(root,'portable',n.replace(/\.test\.ts$/,'')+'.test.ts'));
const esbuild=createRequire(path.join(root,'portable','package.json'))(process.env.PORTABLE_ESBUILD||'esbuild');
const stub={name:'stub',setup(b){b.onResolve({filter:/^(server-only|cloudflare:workers|next\/headers|next\/navigation)$/},()=>({path:'x',namespace:'stub'}));b.onLoad({filter:/.*/,namespace:'stub'},()=>({contents:'export const headers=()=>new Headers();export const env={};export const redirect=()=>{};export const useRouter=()=>({});',loader:'js'}));}};
const deps=process.env.TEST_DEPS?path.join(process.env.TEST_DEPS,'node_modules'):path.join(root,'node_modules');
let failed=0;
for(const entry of list){
 if(!fs.existsSync(entry)){console.log('missing '+entry);failed++;continue;}
 const out=path.join(os.tmpdir(),'ec-test-'+process.pid+'-'+path.basename(entry,'.ts')+'.mjs');
 try{
  await esbuild.build({entryPoints:[entry],outfile:out,bundle:true,format:'esm',platform:'node',target:'node22',tsconfig:path.join(root,'tsconfig.json'),alias:{'@':root},nodePaths:[deps],plugins:[stub],logLevel:'error',define:{'process.env.NODE_ENV':'"test"'},banner:{js:"import {createRequire as __cr} from 'node:module';const require=__cr(import.meta.url);"}});
  console.log('# '+path.basename(entry));
  const run=spawnSync(process.execPath,['--max-old-space-size=3000',out,...extra],{cwd:root,stdio:'inherit',env:{...process.env,GAME_ROOT:root}});
  if(run.status!==0)failed++;
 }catch(e){console.log(path.basename(entry)+': build failed: '+e.message);failed++;}
 finally{fs.rmSync(out,{force:true});}
}
if(failed){console.log(failed+' test file(s) failed');process.exit(1);}
console.log('all test files passed');
