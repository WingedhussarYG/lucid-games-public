'use strict';
const {BrowserWindow,utilityProcess,ipcMain,dialog,Menu}=require('electron');
const fs=require('node:fs');
const path=require('node:path');
const {randomUUID}=require('node:crypto');
const {rtsName}=require('./saves.cjs');
const {writeAtomic,jsonFile}=require('./modules.cjs');
const {staticServer}=require('./static-server.cjs');
const {ORIGIN}=require('./modules.cjs');
const WIKI=ORIGIN+'/wiki/';
const rtsWindows=new Map();
ipcMain.on('lucid:rts-storage',(event,action,name,data)=>{
  const backend=rtsWindows.get(event.sender.id);
  if(!backend||!event.senderFrame || new URL(event.senderFrame.url).origin!==backend.origin){event.returnValue=null;return;}
  try{
    const dir=backend.dir;
    if(action==='list'||action==='listAll'){
      const files=fs.readdirSync(dir).filter(rtsName).sort();
      event.returnValue=action==='list'?files.filter(n=>n.endsWith('.rsav')).reverse():files;
      return;
    }
    if(!rtsName(name))throw Error('Invalid save name');
    const file=path.join(dir,name);
    if(action==='read'){event.returnValue=fs.existsSync(file)?new Uint8Array(fs.readFileSync(file)):null;return;}
    if(action==='write'){
      if(!(data instanceof Uint8Array)||data.byteLength>64*1024*1024)throw Error('Invalid save');
      writeAtomic(file,data);
    }else if(action==='remove'){fs.rmSync(file,{force:true});}else throw Error('Invalid operation');
    event.returnValue='';
  }catch(err){event.returnValue=['write','remove'].includes(action)?String(err.message):null;}
});
function validLocal(address,origin){
  try{return new URL(address).origin===origin&&!new URL(address).username&&!new URL(address).password;}catch{return false;}
}
async function portableServer(root,saves,mode,onGameExit,careers,mods,support=null){
  const env={...process.env,PORTABLE_NO_BROWSER:'1',LUCID_DESKTOP:'1',LUCID_GAMES_SAVE_ROOT:saves};
  for(const variable of ['PORTABLE_PORT','PORTABLE_TEST_TOKEN_FILE','NODE_OPTIONS','NODE_PATH','ELECTRON_RUN_AS_NODE','LUCID_MODS_MANIFEST','LUCID_MODS_DIR'])delete env[variable];
  // enabled user mods (mods.cjs prepare): the module's server.mjs serves them read-only
  if(mods){env.LUCID_MODS_MANIFEST=mods.file;env.LUCID_MODS_DIR=mods.dir;}
  const child=utilityProcess.fork(path.join(root,'server.mjs'),[],{cwd:root,env,stdio:'pipe',serviceName:'Lucid game'});
  let exiting=false,exitCode=null,diagnostic='';
  child.stdout?.resume();child.stderr?.on('data',bytes=>{diagnostic=(diagnostic+bytes.toString()).slice(-600);});
  const stopped=new Promise(resolve=>child.once('exit',code=>{exitCode=code;resolve(code);if(!exiting)onGameExit(code);}));
  try{
    const ready=await new Promise((resolve,reject)=>{
      const timer=setTimeout(()=>reject(Error('Local game startup timed out')),60_000);
      child.on('message',info=>{
        if(info?.type==='lucid-exit-request'){onGameExit(null);return;}
        if(info?.type==='lucid-careers-request'&&typeof info.id==='string'){answerCareers(child,info.id,careers);return;}
        if(info?.type==='lucid-coupons-request'&&typeof info.id==='string'){answerCoupons(child,info,support);return;}
        if(info?.type!=='lucid-ready')return;
        clearTimeout(timer);
        if(!/^http:\/\/127\.0\.0\.1:\d+$/.test(info.origin)||!validLocal(info.launchURL,info.origin)){reject(Error('Unexpected game origin'));return;}
        resolve(info);
      });
      stopped.then(()=>{clearTimeout(timer);reject(Error('Game startup failed: '+diagnostic));});
    });
    const token=new URL(ready.launchURL).searchParams.get('launch');
    if(!/^[0-9a-f]{64}$/.test(token))throw Error('Invalid local session');
    const slug=JSON.parse(fs.readFileSync(path.join(root,'config.json'))).slug;
    return {origin:ready.origin,url:ready.origin+'/play?mode='+mode,cookie:{url:ready.origin,name:'lucid_'+slug.replaceAll('-','_'),value:token,httpOnly:true,sameSite:'strict',path:'/'},
      async close(){exiting=true;if(exitCode===null){child.postMessage({type:'lucid-shutdown'});const code=await stopped;if(code!==0)throw Error('Game closing failed: '+code);}}};
  }catch(e){exiting=true;child.kill();throw e;}
}
// Sports Empire asks for the other manager games' saves (read-only, as unified-save data) to list owner careers.
function answerCareers(child,id,careers){
  if(!/^[0-9a-f]{24}$/.test(id))return;
  let reply;try{reply=careers?{type:'lucid-careers',id,games:careers()}:{type:'lucid-careers',id,error:'Unavailable'};}catch(e){reply={type:'lucid-careers',id,error:String(e.message)};}
  try{child.postMessage(reply);}catch{}
}
// A manager game asks for the parent-company support coupons Sports Empire issued to it (read-only feed, see saves.cjs
// parentSupport). `support` is bound to the game this process runs, so a process can only ask about itself.
function answerCoupons(child,info,support){
  if(!/^[0-9a-f]{24}$/.test(info.id))return;
  let reply;
  try{reply=support&&['player','sandbox'].includes(info.mode)?{type:'lucid-coupons',id:info.id,feed:support(info.game,info.mode)}:{type:'lucid-coupons',id:info.id,error:'Unavailable'};}
  catch(e){reply={type:'lucid-coupons',id:info.id,error:String(e.message)};}
  try{child.postMessage(reply);}catch{}
}
function mountReturn(label){
  if(document.getElementById('lucid-return'))return;
  const link=document.createElement('a');
  link.id='lucid-return';link.textContent=label;link.href='/__lucid_return';
  Object.assign(link.style,{position:'fixed',right:'10px',bottom:'8px',zIndex:'2147483647',padding:'5px 10px',borderRadius:'5px',background:'#14212c',color:'#fff',font:'13px system-ui',lineHeight:'20px',textDecoration:'none',boxShadow:'0 0 0 1px #617480'});
  document.body.append(link);
}
const SUPPORT_GAMES=['touchline-manager','dugout-manager','court-manager','gridiron-manager','pit-manager','e-champion-manager'];
async function openGame(record,root,saveRoot,mode,finished,labels={},careers=null,mods=null,support=null) {
  const stat=record.kind==='static';
  let win,game,closing=false,closed=false;
  async function close(){
    if(closing||closed)return;closing=true;
    try{
      if(win&&!win.isDestroyed()&&!stat){
        const nonce=randomUUID();
        await new Promise((resolve,reject)=>{
          const timer=setTimeout(()=>{clean();reject(Error('Game save is still pending'));},30000);
          function clean(){clearTimeout(timer);ipcMain.removeListener('lucid:close-ready',listener);}
          function listener(event,res){if(event.sender===win.webContents&&res?.nonce===nonce){clean();res.ok?resolve():reject(Error(res.error));}}
          ipcMain.on('lucid:close-ready',listener);win.webContents.send('lucid:prepare-close',nonce);
        });
      }
      await game?.close();
      closed=true;if(win&&!win.isDestroyed()){rtsWindows.delete(win.webContents.id);win.destroy();}finished();
    }catch(e){dialog.showErrorBox(record.title,String(e.message));}finally{closing=false;}
  }
  const unexpected=code=>{
    if(closed||closing||!win)return;
    if(code===null){void close();return;}
    closed=true;rtsWindows.delete(win.webContents.id);win.destroy();finished();dialog.showErrorBox(record.title,'Game process exited ('+code+')');
  };
  try{
    const lang=Object.hasOwn({ko:1,en:1,es:1,ja:1,zh:1,de:1,fr:1},labels.lang)?labels.lang:'en';
    const region={ko:'ko-KR',en:record.id==='gridiron-manager'?'en-US':'en-GB',es:'es-ES',ja:'ja-JP',zh:'zh-CN',de:'de-DE',fr:'fr-FR'};
    let selected=lang;
    if(!stat){
      const tags=record.id==='chronica-divina'?{...region,ko:'ko',ja:'ja',de:'de',fr:'fr'}:region;
      const keys={'chronica-divina':'chronica-divina:language','azure-voyage':'azure-voyage:ui-locale:v1','bluewater-command':'bluewater-language'};
      const key=keys[record.id]||'sports-suite-language-v1';
      const file=path.join(saveRoot,mode,'preferences.json'),prefs=jsonFile(file,{});
      if(prefs['lgp.lang']!==lang||!prefs[key]){
        prefs['lgp.lang']=lang;prefs[key]=tags[lang];writeAtomic(file,JSON.stringify(prefs));
      }
      selected=prefs[key];
    }
    game=stat?await staticServer(root,record.entry,mods):await portableServer(root,saveRoot,mode,unexpected,record.id==='sports-empire'?careers:null,mods,
      support&&SUPPORT_GAMES.includes(record.id)?(game,m)=>{if(game!==record.id)throw Error('Unavailable');return support(game,m);}:null);
    const modded=(stat?game.modded:mods?.mods?.length)?' · '+(labels.modded||'Modded')+' ('+(stat?game.modded:mods.mods.length)+')':'';
    win=new BrowserWindow({width:1440,height:920,show:false,title:record.title+modded,backgroundColor:'#11151c',
      webPreferences:{partition:'lucid-game-'+randomUUID(),contextIsolation:true,nodeIntegration:false,sandbox:true,
        preload:path.join(__dirname,stat?'rts-preload.cjs':'game-preload.cjs')}});
    const contents=win.webContents,session=contents.session;
    session.setPermissionRequestHandler((_w,_p,cb)=>cb(false));
    session.setPermissionCheckHandler(()=>false);
    session.webRequest.onBeforeRequest((d,cb)=>{
      let ok=validLocal(d.url,game.origin)||d.url.startsWith('blob:'+game.origin+'/')||d.url.startsWith('data:');
      if(ok&&!stat&&validLocal(d.url,game.origin)){
        const p=new URL(d.url).pathname;
        if(p==='/'||/^\/(?:downloads|signin-[a-z-]+|signout-[a-z-]+|callback|api\/portable(?:[-/]|$)|__portable\/save\/)/.test(p))ok=false;
      }
      cb({cancel:!ok});
    });
    contents.on('will-navigate',(e,u)=>{
      if(!validLocal(u,game.origin)){e.preventDefault();return;}
      if(new URL(u).pathname==='/__lucid_return'){e.preventDefault();void close();}
    });
    contents.setWindowOpenHandler(()=>({action:'deny'}));
    session.on('will-download',e=>e.preventDefault());
    if(game.cookie)await session.cookies.set(game.cookie);
    if(stat){
      const dir=path.join(saveRoot,'rts');fs.mkdirSync(dir,{recursive:true});
      rtsWindows.set(contents.id,{origin:game.origin,dir});
    }
    win.setMenu(Menu.buildFromTemplate([{label:labels.library||'Library',submenu:[{label:labels.back||'Return to launcher',click:close}]},{label:labels.view||'View',submenu:[{role:'resetZoom'},{role:'zoomIn'},{role:'zoomOut'},{role:'togglefullscreen'}]}]));
    win.on('close',e=>{if(!closed){e.preventDefault();void close();}});
    if(modded)win.on('page-title-updated',(e,title)=>{e.preventDefault();win.setTitle(title+modded);});
    const page=new URL(game.url);page.searchParams.set('lang',selected);
    if(record.id==='bluewater-command')await session.cookies.set({url:game.origin,name:'bluewater-language',value:selected,path:'/'});
    await win.loadURL(page.href);
    await contents.insertCSS('a[href="/downloads"],#portable-bar a[href="/"]{display:none!important}');
    const back=labels.back||'Return to launcher';
    await contents.executeJavaScript('('+mountReturn.toString()+')('+JSON.stringify(back)+')');
    win.show();win.focus();
    return {win,close};
  }catch(e){closed=true;if(win&&!win.isDestroyed()){rtsWindows.delete(win.webContents.id);win.destroy();}await game?.close();throw e;}
}
module.exports={openGame,WIKI};
