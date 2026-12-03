import fs from 'node:fs';
import path from 'node:path';
import {createHash} from 'node:crypto';
import {fileURLToPath} from 'node:url';

export function desktopSource(root=path.dirname(path.dirname(fileURLToPath(import.meta.url)))){
 const files=[];
 const walk=dir=>{if(fs.existsSync(dir))for(const item of fs.readdirSync(dir,{withFileTypes:true})){const file=path.join(dir,item.name);if(item.isDirectory())walk(file);else if(item.isFile())files.push(file);}};
 for(const dir of ['app','components','lib','drizzle','public','db','data'])walk(path.join(root,dir));
 for(const name of ['private/future-national-bonuses.json','package.json','package-lock.json','pnpm-lock.yaml','tsconfig.json',...['build.mjs','bootstrap.ts','config.json','context.mjs','save-import.mjs','server.mjs','storage.mjs','asset-exclusions.json','package.json','package-desktop.py','macos_bundle.py','source-fingerprint.mjs','electron_runtime.py','run-desktop.py','desktop/main.cjs','desktop/native-preload.cjs','desktop/electron-lock.json'].map(f=>'portable/'+f)])if(fs.existsSync(path.join(root,name)))files.push(path.join(root,name));
 const sources=files.map(file=>({file:path.relative(root,file).split(path.sep).join('/'),absolute:file})).filter(x=>x.file!=='lib/portable-releases.json').sort((a,b)=>a.file.localeCompare(b.file,'en')).map(({file,absolute})=>({file,sha256:createHash('sha256').update(fs.readFileSync(absolute)).digest('hex')}));
 return {algorithm:'sha256-source-v1',fingerprint:createHash('sha256').update(JSON.stringify(sources)).digest('hex'),sources};
}
if(process.argv[1]&&path.resolve(process.argv[1])===fileURLToPath(import.meta.url))console.log(JSON.stringify(desktopSource(process.argv[2])));
