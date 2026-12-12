import fs from 'node:fs';
import path from 'node:path';
import {brotliCompressSync,brotliDecompressSync,constants,deflateRawSync} from 'node:zlib';
import {fileURLToPath,pathToFileURL} from 'node:url';
import {createRequire} from 'node:module';
import {desktopSource} from './source-fingerprint.mjs';
const here=path.dirname(fileURLToPath(import.meta.url)),root=path.dirname(here),out=path.join(root,'portable-build');
const require=createRequire(import.meta.url);
const esbuild=process.env.PORTABLE_ESBUILD?require(process.env.PORTABLE_ESBUILD):require('esbuild');
const config=JSON.parse(fs.readFileSync(path.join(here,'config.json')));
const source=desktopSource(root);
// This is disposable build output, never the user's separate save directory.
// Rebuilding must replace changed files and remove retired artwork.
fs.rmSync(out,{recursive:true,force:true});
const src=path.join(root,'public'),www=path.join(out,'www');fs.mkdirSync(www,{recursive:true});
function walk(dir){return fs.existsSync(dir)?fs.readdirSync(dir,{withFileTypes:true}).flatMap(d=>d.isDirectory()?walk(path.join(dir,d.name)):d.isFile()?[path.join(dir,d.name)]:[]):[];}
const exclusions=fs.existsSync(path.join(here,'asset-exclusions.json'))?JSON.parse(fs.readFileSync(path.join(here,'asset-exclusions.json'))):[];
for(const file of walk(src)){
 const rel=path.relative(src,file);if(exclusions.includes(rel)||/\.(zip|map|tar|gz|tgz|xz)$/.test(file)){fs.rmSync(path.join(www,rel),{force:true});continue;}
 const dest=path.join(www,rel);fs.mkdirSync(path.dirname(dest),{recursive:true});fs.copyFileSync(file,dest);
}
for(const name of ['server.mjs','storage.mjs','save-import.mjs','config.json'])fs.copyFileSync(path.join(here,name),path.join(out,name));
// Converter for saves from the earlier release line: the hook sits next to routes.mjs and reads its hashed table through ctx.data().
if(fs.existsSync(path.join(here,'migrate-private.mjs'))){fs.copyFileSync(path.join(here,'migrate-private.mjs'),path.join(out,'migrate-private.mjs'));fs.rmSync(path.join(out,'migrate'),{recursive:true,force:true});fs.mkdirSync(path.join(out,'migrate'),{recursive:true});for(const f of fs.readdirSync(path.join(here,'migrate')).filter(f=>/^[a-z0-9][a-z0-9._-]{0,80}\.json$/i.test(f)))fs.copyFileSync(path.join(here,'migrate',f),path.join(out,'migrate',f));}
fs.mkdirSync(path.join(out,'migrations'),{recursive:true});for(const f of walk(path.join(root,'drizzle')).filter(f=>f.endsWith('.sql')))fs.copyFileSync(f,path.join(out,'migrations',path.basename(f)));
const imports=[],routes=[];
for(const [i,f]of walk(path.join(root,'app')).filter(f=>f.endsWith('/route.ts')&&(f.includes('/app/api/')||f.includes('/app/data/'))&&!f.includes('/portable')).entries()){
 const url='/'+path.relative(path.join(root,'app'),path.dirname(f)).split(path.sep).join('/');
 const params=[];const pattern=url.replace(/\[([^\]]+)\]/g,(_,name)=>{params.push(name);return '([^/]+)';});
 imports.push(`import * as route${i} from ${JSON.stringify(f)};`);routes.push(`{pattern:new RegExp(${JSON.stringify('^'+pattern+'/?$')}),params:${JSON.stringify(params)},handler:route${i}}`);
}
let special='';
if(config.slug==='bluewater-command')special=`import {readPlayer,writePlayer} from '../lib/store.server';import {CATALOG} from '../lib/catalog.server';import {applyAction} from '../lib/state';const ready=new Set();export async function bootstrap(mode){if(ready.has(mode))return;const id='portable-'+mode;const {state,revision}=await readPlayer(id);if(state.sandbox!==(mode==='sandbox')){applyAction(state,{action:'sandbox',enabled:mode==='sandbox'},CATALOG,true);await writePlayer(id,state,revision);}ready.add(mode);}`;
imports.push("export {validatePortableState} from '../lib/portable-save-validate';");
if(config.slug==='e-champion-manager')imports.push("export {encodeCareer,discardCareer} from '../lib/career-codec';");
const entry=imports.join('\n')+`\n${special}\nconst routes=[${routes.join(',')}];export async function dispatch(req){const p=new URL(req.url).pathname;for(const r of routes){const match=p.match(r.pattern);if(!match)continue;const fn=r.handler[req.method];if(!fn)return Response.json({error:'Method not allowed'},{status:405});const params=Object.fromEntries(r.params.map((k,i)=>[k,decodeURIComponent(match[i+1])]));return fn(req,{params:Promise.resolve(params)});}return Response.json({error:'Unknown API'},{status:404});}`;
const serverEntry=path.join(here,'.routes.generated.ts');fs.writeFileSync(serverEntry,entry);
const aliases={name:'portable-bridge',setup(build){
 build.onResolve({filter:/^(cloudflare:workers|next\/headers|next\/navigation)$/},()=>({path:path.join(here,'context.mjs')}));
 build.onResolve({filter:/\?raw$/},args=>({path:args.path.startsWith('@/')?path.resolve(root,args.path.slice(2).replace(/\?raw$/,'')):path.resolve(args.resolveDir,args.path.replace(/\?raw$/,'')),namespace:'raw'}));
 build.onLoad({filter:/.*/,namespace:'raw'},args=>({contents:fs.readFileSync(args.path,'utf8'),loader:'text'}));
 build.onResolve({filter:/^server-only$/},()=>({path:'empty',namespace:'empty'}));
 build.onLoad({filter:/.*/,namespace:'empty'},()=>({contents:'',loader:'js'}));
}};
const serverBuild=await esbuild.build({entryPoints:[serverEntry],outfile:path.join(out,'routes.mjs'),bundle:true,format:'esm',platform:'node',target:'node24',tsconfig:path.join(root,'tsconfig.json'),plugins:[aliases],metafile:true,logLevel:'warning',define:{'process.env.NODE_ENV':'"production"'}});
let uiImports='',ui='',extraCss='';
if(config.slug==='azure-voyage'){
 uiImports=`import Game from '../components/game/game-client';import {UiLocaleProvider as Provider} from '../components/i18n/locale-provider';`;ui=`<Provider><Game developer={mode==='sandbox'} mode={mode} email="local@portable.local"/></Provider>`;
}else if(config.slug==='chronica-divina'){
 uiImports=`import Game from '../components/campaign';import {LanguageProvider as Provider} from '../components/localisation';`;ui=`<Provider><Game mode={mode} signInPath="/"/></Provider>`;
}else if(config.slug==='bluewater-command'){
 uiImports=`import Game from '../components/game/Game';import Provider from '../components/i18n/LanguageProvider';import {catalogFor} from '../lib/catalog.server';`;
 ui=`<Provider initialLocale="ko-KR"><Game initialCatalog={catalogFor(mode==='sandbox')} account={{displayName:'로컬 플레이어',email:'local@portable.local'}} signInPath="/" signOutPath="/" signedOut={false}/></Provider>`;
 extraCss=['battle-hud.css','account-controls.css','languages.css'].map(n=>`import '../app/${n}';`).join('');
}else{
 uiImports=`import Game from '../app/page';import {LanguageSelector} from '../components/language-provider';`;ui='<><LanguageSelector signedIn={true}/><Game/></>';
}
const clientEntry=path.join(here,'.client.generated.tsx');fs.writeFileSync(clientEntry,`import './bootstrap';import {mode} from './bootstrap';import React from 'react';import {createRoot} from 'react-dom/client';import '../app/globals.css';${extraCss}${uiImports}\ncreateRoot(document.getElementById('root')!).render(${ui});`);
const projectRequire=createRequire(path.join(root,'package.json'));
const tailwindRequire=createRequire(fs.realpathSync(projectRequire.resolve('@tailwindcss/postcss')));
const postcss=tailwindRequire('postcss'),tailwind=projectRequire('@tailwindcss/postcss');
const css={name:'portable-css',setup(build){build.onResolve({filter:/^\//},args=>args.kind==='url-token'?{path:args.path,external:true}:undefined);build.onLoad({filter:/\.css$/},async args=>({contents:(await postcss([tailwind()]).process(fs.readFileSync(args.path,'utf8'),{from:args.path})).css,loader:'css',resolveDir:path.dirname(args.path)}));}};
// Apply the same build-time localisation transform as the web build so every UI string uses the locale catalogues.
const localiser=await (async()=>{const file=path.join(root,'build','localisation-plugin.ts');if(!fs.existsSync(file))return null;const tmp=path.join(out,'.localisation-plugin.mjs');fs.mkdirSync(out,{recursive:true});fs.writeFileSync(tmp,esbuild.transformSync(fs.readFileSync(file,'utf8'),{loader:'ts',format:'esm'}).code);try{return (await import(pathToFileURL(tmp).href)).gameLocalisation();}finally{fs.rmSync(tmp,{force:true});}})();
const localise={name:'portable-localisation',setup(build){if(!localiser)return;build.onLoad({filter:/\.tsx$/},args=>{if(/node_modules/.test(args.path))return undefined;const result=localiser.transform(fs.readFileSync(args.path,'utf8'),args.path);return result?{contents:typeof result==='string'?result:result.code,loader:'tsx',resolveDir:path.dirname(args.path)}:undefined;});}};
await esbuild.build({entryPoints:[clientEntry],outdir:path.join(www,'_portable'),entryNames:'game',chunkNames:'[name]-[hash]',splitting:true,bundle:true,format:'esm',platform:'browser',target:['chrome110','safari16','firefox110'],tsconfig:path.join(root,'tsconfig.json'),jsx:'automatic',plugins:[css,localise],minify:true,metafile:true,define:{'process.env.NODE_ENV':'"production"'},logLevel:'warning'}).then(result=>fs.writeFileSync(path.join(out,'bundle-inputs.json'),JSON.stringify(Object.keys(result.metafile.inputs))));
fs.writeFileSync(path.join(www,'index.html'),`<!doctype html><html lang="ko"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>${config.title}</title><link rel="icon" href="/favicon.svg"><link rel="stylesheet" href="/_portable/game.css"><style>#portable-bar{position:fixed;bottom:0;left:0;right:0;z-index:99999;display:flex;gap:18px;align-items:center;padding:6px 18px;background:#101820;color:#cbd9e5;border-top:1px solid #486175;font:12px/1.5 "Lucid Noto Sans", "Lucid Noto Sans SC", "Lucid Noto Sports", sans-serif}#portable-bar a{color:#bddd96}body{padding-bottom:36px!important}</style></head><body><script>/*PORTABLE_BOOT*/</script><div id="root"></div><div id="portable-bar"><b><span id="portable-title">${config.title}</span> · <span data-bar="edition">로컬판</span></b><span id="portable-mode-label"></span><a href="/" data-bar="exit" onclick="return confirm(window.__barText('confirm'))">모드 선택 / 종료</a><button data-bar="folder" onclick="alert(window.__PORTABLE__.saveDirectory)">세이브 폴더 위치</button></div><script>(()=>{const T={ko:{edition:'로컬판',exit:'모드 선택 / 종료',folder:'세이브 폴더 위치',sandbox:'개발자 샌드박스',player:'일반 플레이',confirm:'게임의 저장 완료를 확인했습니까? 모드 선택 화면으로 이동합니다.'},en:{edition:'Local edition',exit:'Choose mode / Exit',folder:'Save folder location',sandbox:'Developer sandbox',player:'Standard play',confirm:'Have you confirmed that the game has finished saving? You will return to the mode selection screen.'},de:{edition:'Lokale Ausgabe',exit:'Modus wählen / Beenden',folder:'Speicherordner',sandbox:'Entwickler-Sandbox',player:'Normales Spiel',confirm:'Wurde das Spiel fertig gespeichert? Sie kehren zur Modusauswahl zurück.'},fr:{edition:'Édition locale',exit:'Choisir le mode / Quitter',folder:'Dossier de sauvegarde',sandbox:'Bac à sable développeur',player:'Partie standard',confirm:'Avez-vous vérifié que la sauvegarde est terminée ? Vous allez revenir à l’écran de choix du mode.'},es:{edition:'Edición local',exit:'Elegir modo / Salir',folder:'Carpeta de guardado',sandbox:'Sandbox de desarrollo',player:'Partida normal',confirm:'¿Has comprobado que la partida terminó de guardarse? Volverás a la pantalla de selección de modo.'},ja:{edition:'ローカル版',exit:'モード選択 / 終了',folder:'セーブフォルダーの場所',sandbox:'開発者サンドボックス',player:'通常プレイ',confirm:'ゲームの保存が完了したことを確認しましたか？モード選択画面に戻ります。'},zh:{edition:'本地版',exit:'选择模式 / 退出',folder:'存档文件夹位置',sandbox:'开发者沙盒',player:'常规游戏',confirm:'是否已确认游戏保存完成？将返回模式选择界面。'}};const title=${JSON.stringify(config.title)},names={};const lang=()=>(document.documentElement.lang||'ko').slice(0,2);const pick=()=>T[lang()]||T.ko;window.__barText=k=>pick()[k];const apply=()=>{const t=pick(),bar=document.getElementById('portable-bar');if(!bar)return;document.querySelectorAll('#portable-bar [data-bar]').forEach(e=>{e.textContent=t[e.dataset.bar];});{const m=document.getElementById('portable-mode-label');if(m)m.textContent=(window.__PORTABLE__&&window.__PORTABLE__.mode)==='sandbox'?t.sandbox:t.player;}const l=document.documentElement.lang||'ko-KR',el=document.getElementById('portable-title');if(!el)return;if(l.startsWith('ko')){el.textContent=title;return;}if(names[l]){el.textContent=names[l];return;}fetch('/locales/'+l+'.json').then(r=>r.ok?r.json():null).then(c=>{names[l]=(c&&c.messages&&c.messages[title])||title;if(document.documentElement.lang===l)el.textContent=names[l];}).catch(()=>{});};apply();new MutationObserver(apply).observe(document.documentElement,{attributes:true,attributeFilter:['lang']});})();</script><script type="module" src="/_portable/game.js"></script></body></html>`);
fs.unlinkSync(serverEntry);fs.unlinkSync(clientEntry);
// The unpackaged build stays readable for development and its existing verification tools.
// Keep a smaller lossless representation only when it beats ordinary ZIP compression.
for (const file of walk(www)) {
 const extension = path.extname(file);
 if (!['.js','.mjs','.css','.svg','.json'].includes(extension) || fs.statSync(file).size < 16384) continue;
 const original = fs.readFileSync(file);
 const packed = brotliCompressSync(original, {params: {
  [constants.BROTLI_PARAM_MODE]: constants.BROTLI_MODE_TEXT,
  [constants.BROTLI_PARAM_QUALITY]: 8,
 }});
 if (packed.length + 96 >= deflateRawSync(original, {level:9}).length) continue;
 if (!brotliDecompressSync(packed).equals(original)) throw Error('Packed web asset mismatch: '+file);
 const relative = path.relative(www,file);
 const dest = path.join(out,'.compressed-www',relative+'.br');
 fs.mkdirSync(path.dirname(dest), {recursive:true});
 fs.writeFileSync(dest, packed);
}
// Mod template (ids → public names and crests of this build) for the launcher's "export mod template"; see docs/MODDING.md.
if(fs.existsSync(path.join(here,'mod-template.mjs'))){const {modTemplate}=await import(pathToFileURL(path.join(here,'mod-template.mjs')).href);fs.writeFileSync(path.join(out,'mod-template.json'),JSON.stringify({format:'lucid-mod-template',schema:1,game:config.slug,gameVersion:config.releaseTag,...(await modTemplate({root,www}))}));}
fs.mkdirSync(path.join(out,'desktop'),{recursive:true});for(const name of ['main.cjs','native-preload.cjs','electron-lock.json'])fs.copyFileSync(path.join(here,'desktop',name),path.join(out,'desktop',name));
fs.writeFileSync(path.join(out,'package.json'),JSON.stringify({name:config.slug,productName:config.title,version:'1.0.0',main:'desktop/main.cjs',private:true}));
if(desktopSource(root).fingerprint!==source.fingerprint)throw Error('Source changed during desktop compilation; rebuild before packaging.');
fs.writeFileSync(path.join(out,'build-info.json'),JSON.stringify({version:config.version,releaseTag:config.releaseTag,sourceCommit:config.sourceCommit,webSourceVersion:config.webSourceVersion,...source,serverInputs:Object.keys(serverBuild.metafile.inputs),clientInputs:JSON.parse(fs.readFileSync(path.join(out,'bundle-inputs.json')))},null,2)+'\n');
console.log(JSON.stringify({slug:config.slug,output:out,apiRoutes:routes.length,assetFiles:walk(www).length}));
