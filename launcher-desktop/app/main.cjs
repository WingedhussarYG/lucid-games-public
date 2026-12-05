'use strict';
const {app,BrowserWindow,ipcMain,dialog,session,shell}=require('electron');
const fs=require('node:fs');
const path=require('node:path');
const {fileURLToPath}=require('node:url');
const {games,ORIGIN,CATALOG,validateItem,writeAtomic,jsonFile,install,compareRelease}=require('./modules.cjs');
const {Profiles}=require('./profiles.cjs');
const {openGame,WIKI}=require('./game.cjs');
app.setName('Lucid Games Public');
app.setAppUserModelId('games.lucidpublic.launcher');
app.setPath('userData',path.join(app.getPath('appData'),'Lucid Games Public','shell'));
if(!app.requestSingleInstanceLock()){app.quit();} else void start().catch(error=>{dialog.showErrorBox('Lucid Games Public',String(error.message));app.exit(1);});
async function start(){
  const base=path.join(app.getPath('appData'),'Lucid Games Public'),modules=path.join(base,'modules'),legacy=path.join(base,'games');
  fs.mkdirSync(base,{recursive:true});app.setPath('userData',path.join(base,'shell'));
  await app.whenReady();
  const home=path.join(__dirname,'index.html'),connection=session.fromPartition('persist:lgp-downloads');
  const installed=id=>{const rec=jsonFile(path.join(modules,id,'installed.json'),null);return rec?validateItem(rec):null;};
  const moduleRoot=id=>{const rec=installed(id);return rec?path.join(modules,id,rec.sha256):null;};
  const profiles=new Profiles(base,legacy,moduleRoot);
  let game=null,activeId=null,busy=false,offline=false;
  const cache=path.join(base,'catalog.json');
  const allowed=new Set(['ko','en','es','ja','zh','de','fr']);
  const seed=fs.readdirSync(__dirname).map(s=>/^locale-([a-z]{2})\.seed$/.exec(s)?.[1]).find(s=>allowed.has(s));
  const bundle=path.join(path.dirname(process.execPath),process.platform==='darwin'?'../../../../Lucid Public Content':'../Lucid Public Content');
  const hasBundle=fs.existsSync(path.join(bundle,'catalog.json'));
  let available=new Map();
  function readCatalog(value){
    if(value?.edition!=='public')throw Error('Invalid public edition catalog');
    const entries=value?.schema===1?value.games:value?.format===1?value.modules:null;
    if(!Array.isArray(entries))throw Error('Invalid launcher catalog');
    const list=entries.map(validateItem);
    if(new Set(list.map(i=>i.id)).size!==list.length)throw Error('Duplicate game');
    return new Map(list.map(i=>[i.id,i]));
  }
  if(fs.existsSync(cache))available=readCatalog(jsonFile(cache));else if(hasBundle)available=readCatalog(jsonFile(path.join(bundle,'catalog.json')));
  const win=new BrowserWindow({width:1180,height:870,minWidth:720,minHeight:480,backgroundColor:'#f6f2e9',
    title:'Lucid Games Public',icon:path.join(__dirname,'icons','launcher-256.png'),autoHideMenuBar:true,
    webPreferences:{preload:path.join(__dirname,'preload.cjs'),nodeIntegration:false,contextIsolation:true,sandbox:true}});
  const trusted=win.webContents;
  const dialogs=require('./dialogs.json');
  let activeLanguage=seed||'en';
  const msg=i=>dialogs[activeLanguage][i];
  handle('language',lang=>{if(allowed.has(lang))activeLanguage=lang;});
  function notify(){if(!win.isDestroyed())trusted.send('launcher:changed');}
  function allow(event){try{return event.sender===trusted && event.senderFrame===trusted.mainFrame && fileURLToPath(event.senderFrame.url)===home;}catch{return false;}}
  function handle(name,handler){ipcMain.handle('launcher:'+name,(e,...args)=>{if(!allow(e))throw Error('Unauthorized');return handler(...args);});}
  async function exclusive(action){if(busy)throw Error('Another operation is in progress');busy=true;notify();try{return await action();}finally{busy=false;notify();}}
  async function refresh(){
    const response=await connection.fetch(CATALOG,{redirect:'error',cache:'no-store',signal:AbortSignal.timeout(15000)});
    if(!response.ok)throw Error('Catalog HTTP '+response.status);
    const data=await response.json(),cacheable=readCatalog(data);
    writeAtomic(cache,JSON.stringify(data));available=cacheable;offline=false;notify();
  }
  handle('state',()=>({offline,hasBundle,busy,activeId,items:Object.entries(games).map(([id,title])=>{
    const release=available.get(id),local=installed(id);return {id,title,latest:release?.version,bytes:release?.bytes,installed:local?.version,update:!!local&&!!release&&compareRelease(release,local)>=0&&local.sha256!==release.sha256,kind:release?.kind||local?.kind,requires:release?.requires||local?.requires};
  })}));
  handle('refresh',async()=>{try{await refresh();}catch(e){offline=true;notify();throw e;}});
  handle('download',id=>exclusive(async()=>{
    if(!available.has(id)||id===activeId)throw Error('Game unavailable for download');
    const item=available.get(id),local=installed(id);
    if(local&&compareRelease(item,local)<0)throw Error('A newer version is already on this device');
    let at=0;
    await install(item,modules,(url,opts)=>{
      const file=path.join(bundle,item.id+'-'+item.version+'.lgm');
      if(hasBundle&&fs.existsSync(file))return new Response(require('node:stream').Readable.toWeb(fs.createReadStream(file)));
      return connection.fetch(url,{...opts,signal:AbortSignal.timeout(20*60_000)});
    },(received,total)=>{
      if(Date.now()-at>160||received===total){at=Date.now();trusted.send('launcher:progress',{id,received,total});}
    });await profiles.archive().activate(id);
  }));
  handle('play',(id,mode,labels)=>exclusive(async()=>{
    if(!Object.hasOwn(games,id)||!['player','sandbox'].includes(mode)||!installed(id))throw Error('Download the game first');
    if(game){game.win.show();game.win.focus();return;}
    activeId=id;
    try{
      const saveRoot=await profiles.archive().activate(id);
      game=await openGame(installed(id),moduleRoot(id),saveRoot,mode,()=>{game=null;activeId=null;if(!win.isDestroyed()){win.show();win.focus();notify();}},labels);
      win.hide();
    }catch(e){activeId=null;throw e;}
  }));
  function needIdle(){if(activeId)throw Error('Close the game before transferring saves');}
  handle('export',()=>exclusive(async()=>{
    needIdle();const result=await dialog.showSaveDialog(win,{defaultPath:path.join(app.getPath('downloads'),'Lucid-Public-Saves-'+new Date().toISOString().slice(0,10)+'.lpsave.json'),filters:[{name:'Lucid Games Public',extensions:['json']}]});
    if(result.canceled)return null;return profiles.archive().export(result.filePath);
  }));
  handle('import',()=>exclusive(async()=>{
    needIdle();const result=await dialog.showOpenDialog(win,{properties:['openFile'],filters:[{name:'Lucid Games Public',extensions:['json']}]});
    if(result.canceled)return null;
    return profiles.archive().restore(result.filePaths[0],async options=>{
      let offset=0;
      while(true){
        const page=options.slice(offset,offset+6);
        const buttons=[msg(0),...page.map((o,i)=>(activeLanguage==='ko'?games[o.game]:o.game)+' · '+msg(1)+' '+(offset+i+1))];
        const more=offset+page.length<options.length;
        if(more)buttons.push(msg(2));
        buttons.push(msg(3));
        const {response}=await dialog.showMessageBox(win,{type:'question',message:msg(4),buttons,defaultId:0,cancelId:buttons.length-1,noLink:true});
        if(response===buttons.length-1)return null;
        if(!response)return -1;
        if(response<=page.length)return offset+response-1;
        offset+=page.length;
      }
    });
  }));
  handle('wiki',lang=>shell.openExternal(WIKI+'?lang='+(allowed.has(lang)?lang:'en')));handle('website',lang=>shell.openExternal(ORIGIN+'/?lang='+(allowed.has(lang)?lang:'en')));
  trusted.setWindowOpenHandler(()=>({action:'deny'}));
  trusted.on('will-navigate',e=>e.preventDefault());
  win.on('close',e=>{if(busy||game){e.preventDefault();if(game){game.win.show();game.win.focus();}}});
  app.on('before-quit',e=>{if(game){e.preventDefault();void game.close();}});
  app.on('second-instance',()=>{const current=game?.win||win;current.show();current.focus();});
  app.on('window-all-closed',()=>app.quit());
  await win.loadFile(home,{query:seed?{lang:seed}:{}});
  void refresh().catch(()=>{offline=true;notify();});
}
