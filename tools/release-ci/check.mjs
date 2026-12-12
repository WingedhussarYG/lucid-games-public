// node run-test.mjs <gameRoot> <entry.ts> [args...] — bundle a TS entry against a game tree and run it.
import fs from 'node:fs';import path from 'node:path';import {createRequire} from 'node:module';import {spawnSync} from 'node:child_process';
const [root,entry,...rest]=process.argv.slice(2);const deps=process.env.TEST_DEPS||process.cwd();
const esbuild=createRequire(path.join(deps,'portable','package.json'))('esbuild');
const stub={name:'stub',setup(b){b.onResolve({filter:/^(server-only|cloudflare:workers|next\/headers|next\/navigation)$/},()=>({path:'x',namespace:'stub'}));b.onLoad({filter:/.*/,namespace:'stub'},()=>({contents:'export const headers=()=>new Headers();export const env={};export const redirect=()=>{};export const useRouter=()=>({});',loader:'js'}));
 b.onResolve({filter:/^@game\//},a=>({path:path.join(root,a.path.slice(6))+'.ts'}));}};
const out=path.join(deps,'.t-'+process.pid+'.mjs');
try{await esbuild.build({entryPoints:[path.resolve(entry)],outfile:out,bundle:true,format:'esm',platform:'node',target:'node22',tsconfig:path.join(root,'tsconfig.json'),alias:{'@':root},nodePaths:[path.join(deps,'node_modules')],plugins:[stub],logLevel:'error',define:{'process.env.NODE_ENV':'"test"'},banner:{js:"import {createRequire as __cr} from 'node:module';const require=__cr(import.meta.url);"}});
 const run=spawnSync(process.execPath,['--max-old-space-size=3000',out,...rest],{cwd:root,stdio:'inherit',env:{...process.env,GAME_ROOT:root}});process.exitCode=run.status??1;}finally{if(!process.env.KEEP)fs.rmSync(out,{force:true});}
