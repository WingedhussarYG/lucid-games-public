'use strict';
// The local server of a static (browser-only) game module, such as World of Realms. No Electron here, so
// tests/static-server.test.cjs runs it in plain Node.
//
// User mods, desktop launcher only: when the module's config.json says modApi:1, the enabled mods that the launcher
// checked (mods.cjs prepare → .launch.json) are served read-only as /api/mods, with the images they list under
// /__lucid_mods/<id>/assets/. Anything else under those paths is 404. The website build serves the same files
// without this server, so it never has /api/mods or /__lucid_mods/.
const fs=require('node:fs');
const path=require('node:path');
const http=require('node:http');
const {safeName,jsonFile}=require('./modules.cjs');

const MIME={'.html':'text/html; charset=utf-8','.mjs':'text/javascript','.js':'text/javascript','.wasm':'application/wasm','.json':'application/json','.png':'image/png','.jpg':'image/jpeg','.webp':'image/webp','.svg':'image/svg+xml','.css':'text/css'};
const IMAGE={'.png':'image/png','.webp':'image/webp','.jpg':'image/jpeg','.jpeg':'image/jpeg'};
const MOD_ID=/^[a-z0-9][a-z0-9-]{1,46}[a-z0-9]$/;
const MAX_IMAGE=4*1024*1024;

// The manifest and its asset map, or null (no mod API, no mods, or a manifest that is not as the launcher writes it).
function loadMods(dir,mods){
  const config=jsonFile(path.join(dir,'config.json'),{});
  if(config?.modApi!==1||typeof config.slug!=='string')return {api:false};
  const empty={api:true,manifest:{schema:1,game:config.slug,mods:[]},assets:new Map()};
  if(!mods?.file||!mods?.dir)return empty;
  try{
    const manifest=JSON.parse(fs.readFileSync(mods.file,'utf8')),assets=new Map();
    if(manifest?.schema!==1||manifest.game!==config.slug||!Array.isArray(manifest.mods)||manifest.mods.length>64)throw Error('Invalid manifest');
    for(const mod of manifest.mods){
      if(!MOD_ID.test(mod?.id)||!Array.isArray(mod.assets))throw Error('Invalid mod');
      const prefix='/__lucid_mods/'+mod.id+'/',base=path.resolve(mods.dir,mod.id);
      for(const url of mod.assets){
        if(typeof url!=='string'||!url.startsWith(prefix+'assets/')||!/^[A-Za-z0-9._/-]+\.(?:png|webp|jpe?g)$/i.test(url)||url.split('/').some(p=>p==='..'||p==='.'))throw Error('Invalid asset');
        const target=path.resolve(base,url.slice(prefix.length));
        if(!target.startsWith(base+path.sep))throw Error('Invalid asset');
        assets.set(url,target);
      }
    }
    return {api:true,manifest,assets};
  }catch(error){console.error('mods: '+error.message);return empty;}
}

async function staticServer(dir,entry,mods=null){
  const modded=loadMods(dir,mods);
  let origin;
  const server=http.createServer((req,res)=>{
    try {
      if(!['GET','HEAD'].includes(req.method)||req.headers.host!==new URL(origin).host||req.headers.origin&&req.headers.origin!==origin){res.writeHead(403);res.end();return;}
      const url=new URL(req.url,origin);
      const common={'X-Content-Type-Options':'nosniff','Referrer-Policy':'no-referrer','Cross-Origin-Resource-Policy':'same-origin'};
      if(url.pathname==='/api/mods'||url.pathname.startsWith('/__lucid_mods/')){
        const notFound=()=>{res.writeHead(404,{...common,'Cache-Control':'no-store'});res.end();};
        if(!modded.api)return notFound();
        if(url.pathname==='/api/mods'){
          const body=Buffer.from(JSON.stringify(modded.manifest));
          res.writeHead(200,{...common,'Content-Type':'application/json','Content-Length':body.length,'Cache-Control':'no-store','Content-Security-Policy':"default-src 'none'; sandbox"});
          res.end(req.method==='HEAD'?undefined:body);return;
        }
        const file=modded.assets.get(url.pathname),st=file&&fs.lstatSync(file,{throwIfNoEntry:false});
        if(!st?.isFile()||st.size>MAX_IMAGE)return notFound();
        res.writeHead(200,{...common,'Content-Type':IMAGE[path.extname(file).toLowerCase()],'Content-Length':st.size,'Cache-Control':'no-store','Content-Security-Policy':"default-src 'none'; sandbox"});
        if(req.method==='HEAD')res.end();else fs.createReadStream(file).on('error',()=>res.destroy()).pipe(res);
        return;
      }
      const name=url.pathname==='/'?entry:decodeURIComponent(url.pathname.slice(1));
      if(!safeName(name)){res.writeHead(400);res.end();return;}
      const file=path.join(dir,name),st=fs.statSync(file,{throwIfNoEntry:false});
      if(!st?.isFile()){res.writeHead(404);res.end();return;}
      res.writeHead(200,{...common,'Content-Type':MIME[path.extname(name)]||'application/octet-stream','Content-Length':st.size});
      if(req.method==='HEAD')res.end();else fs.createReadStream(file).on('error',()=>res.destroy()).pipe(res);
    }catch{res.writeHead(400);res.end();}
  });
  await new Promise((resolve,reject)=>{server.once('error',reject);server.listen(0,'127.0.0.1',resolve);});
  origin='http://127.0.0.1:'+server.address().port;
  return {origin,url:origin+'/',modded:modded.manifest?.mods?.length||0,close:()=>new Promise(resolve=>{server.close(resolve);server.closeAllConnections();})};
}
module.exports={staticServer,loadMods};
