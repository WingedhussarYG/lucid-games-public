'use strict';
const {app,BrowserWindow,Menu,dialog,ipcMain,utilityProcess}=require('electron');
const fs=require('node:fs');
const path=require('node:path');
const crypto=require('node:crypto');
let startupLog='';
function log(message){try{if(startupLog)fs.appendFileSync(startupLog,new Date().toISOString()+' '+String(message).replace(/([?&](?:token|launch|key)=)[^&#\s]+/ig,'$1[redacted]')+'\n');}catch{}}
function fatal(error){log(error.stack||error.message||error);if(error.code==='STARTUP_CANCELLED'){app.exit(0);return;}dialog.showErrorBox('게임 시작 실패',String(error.message||error)+(startupLog?'\n\n실행 기록: '+startupLog:''));app.exit(1);}

function localURL(value,origin){try{const u=new URL(value);return u.protocol==='http:'&&u.origin===origin&&!u.username&&!u.password;}catch{return false;}}
async function startDesktop(options={}){
 const gameRoot=options.gameRoot||path.resolve(__dirname,'..');
 const config=JSON.parse(fs.readFileSync(path.join(gameRoot,'config.json'),'utf8'));
 const saveRoot=process.env.LUCID_GAMES_SAVE_ROOT||path.join(app.getPath('home'),'Lucid Games',config.slug);
 fs.mkdirSync(saveRoot,{recursive:true});startupLog=path.join(saveRoot,'desktop-startup.log');
 if(fs.existsSync(startupLog)&&fs.statSync(startupLog).size>1024*1024)fs.renameSync(startupLog,startupLog+'.previous');
 log('Starting '+config.slug+' '+config.version+'-'+config.releaseTag+' on '+process.platform+' '+process.arch+'; Electron '+process.versions.electron);
 app.setName(config.title);
 const userData=options.userData||path.join(app.getPath('appData'),'Lucid Games Desktop',config.slug);
 fs.mkdirSync(userData,{recursive:true});
 app.setPath('userData',userData);
 app.setAppUserModelId('local.lucidgames.'+config.slug);
 if(process.argv.includes('--safe-graphics')&&!app.isReady())app.disableHardwareAcceleration();
 let win,child,closing=false,closed=false,origin='',readyReject,gameLoaded=false;
 if(options.singleInstance!==false&&!app.requestSingleInstanceLock()){log('Single-instance lock not acquired; requested existing window activation.');app.quit();return null;}
 app.on('second-instance',()=>{if(win&&!win.isDestroyed()){if(win.isMinimized())win.restore();win.show();win.focus();}});
 await app.whenReady();
 const partition='lucid-'+config.slug+'-'+crypto.randomUUID();
 win=new BrowserWindow({width:1440,height:960,minWidth:800,minHeight:600,show:options.show!==false,title:config.title+' · 시작 중',backgroundColor:'#0c141b',autoHideMenuBar:true,webPreferences:{preload:path.join(__dirname,'native-preload.cjs'),partition,nodeIntegration:false,contextIsolation:true,sandbox:true,webSecurity:true,allowRunningInsecureContent:false,webviewTag:false}});
 log('Native window created.');
 win.webContents.on('render-process-gone',(_event,details)=>log('Renderer exited: '+JSON.stringify(details)));
 const ses=win.webContents.session;
 ses.setPermissionRequestHandler((_contents,_permission,callback)=>callback(false));
 ses.setPermissionCheckHandler(()=>false);
 ses.webRequest.onBeforeRequest((details,callback)=>{
  const ok=localURL(details.url,origin)||details.url==='about:blank'||details.url.startsWith('data:')||details.url.startsWith('blob:'+origin+'/');
  callback({cancel:!ok});
 });
 function rejectNavigation(event,url){if(!localURL(url,origin)){event.preventDefault();if(!options.quiet)dialog.showMessageBox(win,{type:'info',title:config.title,message:'온라인 계정 연결은 웹버전에서 이용하세요.',detail:'이 창에서는 로컬 게임만 실행합니다.'});}}
 win.webContents.on('will-navigate',rejectNavigation);
 win.webContents.on('will-redirect',rejectNavigation);
 win.webContents.setWindowOpenHandler(({url})=>{if(localURL(url,origin))void win.loadURL(url);return{action:'deny'};});
 ses.on('will-download',async(event,item)=>{
  if(!localURL(item.getURL(),origin)&&!item.getURL().startsWith('blob:'+origin+'/')){event.preventDefault();return;}
  item.setSaveDialogOptions({title:'파일 저장',defaultPath:path.join(app.getPath('downloads'),path.basename(item.getFilename()))});
 });
 async function drain(){
  if(win.isDestroyed())return;
  const nonce=crypto.randomUUID();
  await new Promise((resolve,reject)=>{
   const timer=setTimeout(()=>{cleanup();reject(Error('창의 저장 요청이 아직 끝나지 않았습니다. 잠시 후 다시 종료하세요.'));},30000);
   const listener=(event,result)=>{if(event.sender!==win.webContents||result?.nonce!==nonce)return;cleanup();result.ok?resolve():reject(Error(result.error||'저장 요청 확인 실패'));};
   function cleanup(){clearTimeout(timer);ipcMain.removeListener('lucid:close-ready',listener);}
   ipcMain.on('lucid:close-ready',listener);win.webContents.send('lucid:prepare-close',nonce);
  });
 }
 async function close(confirmed=false){
  if(closing||closed)return;
  if(!gameLoaded){closed=true;const error=Object.assign(Error('게임 시작을 취소했습니다.'),{code:'STARTUP_CANCELLED'});readyReject?.(error);child?.kill();win.destroy();if(!options.keepAppAlive)app.quit();return;}
  if(!confirmed){const answer=await dialog.showMessageBox(win,{type:'question',title:config.title,message:'게임 내 저장 완료를 확인한 뒤 종료하세요.',detail:'전송 중인 저장 요청과 로컬 백업을 마친 다음 창을 닫습니다.',buttons:['종료','계속 플레이'],defaultId:1,cancelId:1});if(answer.response!==0)return;}
  closing=true;
  try{
   await drain();win.setTitle(config.title+' · 저장 및 종료 중');win.webContents.stop();
   if(child?.pid){await new Promise((resolve,reject)=>{const timer=setTimeout(()=>reject(Error('로컬 저장 종료가 지연되고 있습니다. 저장 폴더를 삭제하지 말고 잠시 기다려 주세요.')),60000);child.once('exit',code=>{clearTimeout(timer);code===0?resolve():reject(Error('로컬 서버 종료 오류: '+code));});child.postMessage({type:'lucid-shutdown'});});}
   closed=true;win.destroy();if(!options.keepAppAlive)app.quit();
  }catch(e){closing=false;if(!win.isDestroyed())win.setTitle(config.title);if(options.quiet)throw e;await dialog.showMessageBox(win,{type:'error',title:config.title,message:e.message});}
 }
 win.on('close',event=>{if(!closed){event.preventDefault();void close(false);}});
 app.on('before-quit',event=>{if(!closed){event.preventDefault();void close(false);}});
 app.on('window-all-closed',()=>{if(closed&&!options.keepAppAlive)app.quit();});
 app.on('activate',()=>{if(win&&!win.isDestroyed())win.show();});
 Menu.setApplicationMenu(Menu.buildFromTemplate([{label:config.title,submenu:[{label:'모드 선택',click:()=>{if(gameLoaded)void win.loadURL(origin+'/');}},{label:'종료',click:()=>void close(false)}]},{label:'보기',submenu:[{role:'resetZoom'},{role:'zoomIn'},{role:'zoomOut'},{role:'togglefullscreen'}]},{label:'편집',submenu:[{role:'undo'},{role:'redo'},{type:'separator'},{role:'cut'},{role:'copy'},{role:'paste'},{role:'selectAll'}]}]));
 await win.loadURL('data:text/html;charset=utf-8,'+encodeURIComponent('<!doctype html><html lang="ko"><meta charset="utf-8"><title>게임 시작 중</title><style>body{margin:0;min-height:100vh;display:grid;place-items:center;background:#0c141b;color:#e9eef3;font:18px/1.7 system-ui}main{padding:40px}p{color:#afc4d5}</style><main><h1>게임을 시작하고 있습니다.</h1><p>로컬 저장과 게임 화면을 준비하고 있습니다.</p></main></html>'));
 if(closed)throw Object.assign(Error('게임 시작을 취소했습니다.'),{code:'STARTUP_CANCELLED'});
 const env={...process.env,PORTABLE_NO_BROWSER:'1',LUCID_DESKTOP:'1'};
 delete env.ELECTRON_RUN_AS_NODE;delete env.NODE_OPTIONS;delete env.NODE_PATH;
 child=utilityProcess.fork(path.join(gameRoot,'server.mjs'),[],{cwd:gameRoot,env,stdio:'pipe',serviceName:config.title+' local save server'});
 let errors='';child.stderr?.on('data',chunk=>{const text=chunk.toString();errors=(errors+text).slice(-6000);log(text);});
 child.stdout?.on('data',()=>{});
 child.on('exit',code=>{log('Local server exited: '+code+'\n'+errors);if(!closing&&!closed&&gameLoaded){if(!options.quiet)dialog.showErrorBox(config.title,'로컬 저장 서버가 종료되었습니다.\n'+errors+'\n실행 기록: '+startupLog);closed=true;if(!win.isDestroyed())win.destroy();if(!options.keepAppAlive)app.quit();}});
 let ready;
 try{ready=await new Promise((resolve,reject)=>{
  let settled=false,stderrTimer;
  const timer=setTimeout(()=>finish(Error('로컬 서버 시작 시간 초과\n'+errors)),options.startupTimeout||45000);
  const failed=code=>{const done=()=>finish(Error('로컬 서버 시작 실패: '+code+'\n'+errors));if(child.stderr&&!child.stderr.readableEnded){child.stderr.once('end',done);stderrTimer=setTimeout(done,250);}else done();};
  function finish(error,data){if(settled)return;settled=true;clearTimeout(timer);clearTimeout(stderrTimer);child.removeListener('exit',failed);readyReject=null;error?reject(error):resolve(data);}
  readyReject=error=>finish(error);child.once('exit',failed);
  child.on('message',data=>{
   if(data?.type==='lucid-ready'){
    let u;try{u=new URL(data.origin);}catch{finish(Error('로컬 실행 주소 검증 실패'));return;}
    if(u.protocol!=='http:'||u.hostname!=='127.0.0.1'||!u.port||!localURL(data.launchURL,data.origin)){finish(Error('로컬 실행 주소 검증 실패'));return;}
    origin=data.origin;finish(null,data);
   }else if(data?.type==='lucid-exit-request'){void close(true);}
  });
 });
 readyReject=null;
 log('Local save server ready.');
 await win.loadURL(ready.launchURL);
 gameLoaded=true;
 if(options.show!==false){win.show();win.focus();}
 log('Game screen loaded; visible='+win.isVisible());
 }catch(error){log(error.stack||error);closed=true;child?.kill();if(!win.isDestroyed())win.destroy();throw error;}
 return {win,child,origin,config,close,localURL,startupLog};
}
module.exports={startDesktop,localURL};
if(require.main===module){process.once('uncaughtException',fatal);process.once('unhandledRejection',fatal);startDesktop().catch(fatal);}
