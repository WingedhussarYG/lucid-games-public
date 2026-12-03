'use strict';
const assert=require('node:assert/strict'),fs=require('node:fs'),os=require('node:os'),path=require('node:path');
const {pathToFileURL}=require('node:url');
const {app,BrowserWindow}=require('electron');
const {startDesktop}=require(process.env.LUCID_DESKTOP_MAIN||'./desktop/main.cjs');
const root=path.resolve(__dirname,'..'),temp=fs.mkdtempSync(path.join(os.tmpdir(),'lucid-startup-'));
const config=JSON.parse(fs.readFileSync(path.join(root,'portable/config.json')));
app.setPath('appData',temp);process.env.LUCID_GAMES_SAVE_ROOT=path.join(temp,'saves');
let handle;const checks=[];
const timer=setTimeout(()=>{console.error('Startup test timed out');handle?.child?.kill();app.exit(2);},20000);
const pause=ms=>new Promise(r=>setTimeout(r,ms));
async function until(fn){for(let i=0;i<100;i++){if(fn())return;await pause(25);}throw Error('Window was not created');}
function fixture(name,server){const dir=path.join(temp,name);fs.mkdirSync(dir);fs.writeFileSync(path.join(dir,'config.json'),JSON.stringify(config));fs.writeFileSync(path.join(dir,'server.mjs'),server);return dir;}
async function run(){
 const profile=path.join(temp,'Lucid Games Desktop',config.slug);assert.equal(fs.existsSync(profile),false);
 const slow=fixture('slow',`await new Promise(r=>setTimeout(r,1500));await import(${JSON.stringify(pathToFileURL(path.join(root,'portable-build/server.mjs')).href)});`);
 let finished=false;
 const pending=startDesktop({gameRoot:slow,quiet:true,keepAppAlive:true,singleInstance:false}).then(x=>{finished=true;handle=x;return x;});
 await until(()=>BrowserWindow.getAllWindows().length===1);
 assert.equal(finished,false);
 assert.equal(BrowserWindow.getAllWindows()[0].isVisible(),true,'Native window must be visible while local startup is pending');
 checks.push('visible window before delayed local server is ready');
 handle=await pending;
 assert.equal(handle.win.isVisible(),true);assert.equal(fs.existsSync(profile),true);
 assert.ok((await handle.win.webContents.executeJavaScript('document.body.innerText')).includes('일반 플레이'));
 checks.push('first-run profile is created and game chooser is visible');
 await handle.close(true);
 const broken=fixture('broken',"throw Error('intentional-startup-failure');");
 const began=Date.now();await assert.rejects(startDesktop({gameRoot:broken,quiet:true,keepAppAlive:true,singleInstance:false}),/로컬 서버 시작 실패/);
 assert.ok(Date.now()-began<5000,'Failed local process must reject immediately');
 assert.equal(BrowserWindow.getAllWindows().length,0);
 const log=fs.readFileSync(path.join(temp,'saves/desktop-startup.log'),'utf8');assert.ok(log.includes('intentional-startup-failure'));
 checks.push('failed local process exits promptly, closes loading window and records diagnostic');
 const report={game:config.slug,passed:true,checks,windowVisibilityTested:true,freshProfileTested:true,backendFailureTested:true,platform:process.platform,electron:process.versions.electron,osWindowBackend:'ozone-headless',hardwareWindowsMacTested:false,singleInstanceTested:false};
 fs.writeFileSync(path.join(root,'portable/startup-verification.json'),JSON.stringify(report,null,2)+'\n');console.log(JSON.stringify(report));
 clearTimeout(timer);fs.rmSync(temp,{recursive:true,force:true});app.exit(0);
}
run().catch(e=>{console.error(e.stack);clearTimeout(timer);handle?.child?.kill();app.exit(1);});
