'use strict';
const assert=require('node:assert/strict');
const fs=require('node:fs');const path=require('node:path');const os=require('node:os');
const {app,BrowserWindow}=require('electron');
const {startDesktop,localURL}=require('./desktop/main.cjs');
const root=path.resolve(__dirname,'..');
const temp=fs.mkdtempSync(path.join(os.tmpdir(),'lucid-native-test-'));
process.env.LUCID_GAMES_SAVE_ROOT=path.join(temp,'saves');
let handle,checks=0;
const pass=message=>{checks++;console.log('PASS '+message);};
const pause=ms=>new Promise(r=>setTimeout(r,ms));
async function waitFor(fn){for(let n=0;n<100;n++){if(await fn())return;await pause(100);}throw Error('Renderer did not become ready');}
async function js(source){return handle.win.webContents.executeJavaScript(source);}
async function run(){
 handle=await startDesktop({gameRoot:path.join(root,'portable-build'),userData:path.join(temp,'shell'),quiet:true,show:false,keepAppAlive:true,singleInstance:false});
 assert.ok(handle.win instanceof BrowserWindow);assert.equal(BrowserWindow.getAllWindows().length,1);assert.equal(handle.win.getTitle(),handle.config.title+' · Desktop');
 const prefs=handle.win.webContents.getLastWebPreferences();assert.equal(prefs.nodeIntegration,false);assert.equal(prefs.contextIsolation,true);assert.equal(prefs.sandbox,true);
 assert.ok(localURL(handle.origin+'/',handle.origin));for(const u of ['https://example.org','file:///tmp/a','javascript:alert(1)','http://127.0.0.1.evil.test/'])assert.equal(localURL(u,handle.origin),false);
 pass('dedicated BrowserWindow with isolated sandboxed renderer and local navigation boundary');
 const chooser=await js('document.body.innerText');assert.ok(chooser.includes('일반 플레이'));assert.ok(chooser.includes('웹 세이브 불러오기'));assert.ok(!chooser.includes('기본 브라우저'));
 assert.equal((await fetch(handle.origin+'/')).status,403);
 const cookies=await handle.win.webContents.session.cookies.get({url:handle.origin});assert.ok(cookies.some(c=>c.httpOnly&&c.name.startsWith('lucid_')));
 pass('native launch authenticates only its own cookie session and preserves mode/import chooser');
 for(const mode of ['player','sandbox']){
  await handle.win.loadURL(handle.origin+'/play?mode='+mode);
  await waitFor(()=>js("document.getElementById('root')?.children.length > 0"));
  assert.equal(await js('window.__PORTABLE__.mode'),mode);
  assert.equal(await js('typeof window.require'),'undefined');
  assert.equal(await js('typeof window.lucidDesktop.onBeforeClose'),'function');
  await js("localStorage.setItem('native-smoke-mode',"+JSON.stringify(mode)+")");
  await waitFor(()=>{try{return JSON.parse(fs.readFileSync(path.join(temp,'saves',mode,'preferences.json')))['native-smoke-mode']===mode;}catch{return false;}});
  assert.equal(JSON.parse(fs.readFileSync(path.join(temp,'saves',mode,'preferences.json')))['native-smoke-mode'],mode);
  pass(mode+' client mounts in the native window and saves preferences to its own mode directory');
 }
 await handle.win.loadURL(handle.origin+'/play?mode=player');
 await waitFor(()=>js("document.getElementById('root')?.children.length > 0"));
 assert.equal(await js("localStorage.getItem('native-smoke-mode')"),'player');
 await js("localStorage.setItem('native-close-flush','pending')");
 await handle.close(true);
 assert.ok(handle.win.isDestroyed());assert.equal(handle.child.pid,undefined);
 assert.equal(JSON.parse(fs.readFileSync(path.join(temp,'saves/player/preferences.json')))['native-close-flush'],'pending');
 for(const mode of ['player','sandbox'])assert.ok(fs.readdirSync(path.join(temp,'saves',mode,'backups')).length>0);
 pass('close drains pending preferences, checkpoints/backups both stores and exits the utility process');
 handle=await startDesktop({gameRoot:path.join(root,'portable-build'),userData:path.join(temp,'shell'),quiet:true,show:false,keepAppAlive:true,singleInstance:false});
 await handle.win.loadURL(handle.origin+'/play?mode=player');
 await waitFor(()=>js("document.getElementById('root')?.children.length > 0"));
 assert.equal(await js("localStorage.getItem('native-close-flush')"),'pending');
 await handle.close(true);
 pass('new utility process and new native window restore data from the previous run');
 const report={game:handle.config.slug,electron:process.versions.electron,node:process.versions.node,platform:process.platform,headless:process.argv.includes('--headless'),checks,passed:true,externalBrowserLaunched:false,hardwareWindowsMacTested:false,singleInstanceTested:false};
 fs.writeFileSync(path.join(__dirname,'native-verification.json'),JSON.stringify(report,null,2)+'\n');console.log(JSON.stringify(report));
 fs.rmSync(temp,{recursive:true,force:true});app.exit(0);
}
run().catch(error=>{console.error(error.stack);handle?.child?.kill();app.exit(1);});
