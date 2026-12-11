'use strict';
// node --test launcher-desktop/tests/  — checks of the mod format and its validator (no Electron needed).
const test=require('node:test');
const assert=require('node:assert/strict');
const fs=require('node:fs');
const os=require('node:os');
const path=require('node:path');
const {ModStore,readZip,validateFiles,imageSize,LIMITS}=require('../app/mods.cjs');
const {zip,zipOf,png,webp,jpeg,sampleMod}=require('./mod-fixtures.cjs');
const code=(fn,expected)=>{try{fn();}catch(e){assert.equal(e.code,expected,e.message);return;}assert.fail('expected '+expected);};
const tmp=()=>fs.mkdtempSync(path.join(os.tmpdir(),'lgp-mods-'));
const files=obj=>new Map(Object.entries(obj).map(([k,v])=>[k,Buffer.isBuffer(v)?v:Buffer.from(v)]));
const manifest=(over={})=>({format:'lucid-mod',schema:1,id:'sample-mod',name:'Sample Mod',version:'1.0.0',author:'Sample Author',permissions:['names'],games:{'touchline-manager':{clubs:{'8240':{name:'Sample Mod FC'}}}},...over});
const withManifest=(m,extra={})=>files({'mod.json':JSON.stringify(m),...extra});

test('a valid fictional mod passes and is normalised',()=>{
 const s=sampleMod({club:'8240',person:'p1'});
 const {manifest:m}=validateFiles(files(s.files));
 assert.equal(m.id,'sample-mod-fc');assert.deepEqual(m.assets,['assets/crests/sample-mod-fc.png']);
 assert.equal(m.games['touchline-manager'].clubs['8240'].name,'Sample Mod FC');
 // the same through a real zip, also when the zip holds the mod folder itself
 assert.equal(validateFiles(readZip(zipOf(s.files))).manifest.version,'1.0.0');
 const nested=Object.fromEntries(Object.entries(s.files).map(([k,v])=>['sample-mod-fc/'+k,v]));
 assert.equal(validateFiles(readZip(zipOf(nested))).manifest.id,'sample-mod-fc');
});
test('script and other executable files are refused',()=>{
 for(const name of ['assets/x.js','x.mjs','assets/run.wasm','index.html','assets/crest.svg','tool.exe','lib.so','run.sh','a.py','assets/style.css','nested.zip'])
  code(()=>validateFiles(withManifest(manifest(),{[name]:'alert(1)'})),'CODE_NOT_ALLOWED');
 code(()=>validateFiles(withManifest(manifest(),{'data/notes.json':'{}'})),'FILE_NOT_ALLOWED');
 code(()=>validateFiles(withManifest(manifest(),{'assets/a.gif':'GIF89a'})),'FILE_NOT_ALLOWED');
});
test('bad paths are refused (traversal, absolute, backslash, hidden, reserved)',()=>{
 for(const name of ['../evil.png','assets/../../evil.png','/etc/passwd','C:/x.png','assets\\x.png','assets/.hidden.png','assets/con.png','assets/a .png','./mod.json'])
  code(()=>readZip(zip([{name:'mod.json',data:JSON.stringify(manifest())},{name,data:png()}])),'BAD_PATH');
 code(()=>validateFiles(withManifest(manifest(),{['assets/'+'a'.repeat(70)+'.png']:png()})),'BAD_PATH');
});
test('malicious archives are refused',()=>{
 const m=JSON.stringify(manifest());
 // symbolic link member
 code(()=>readZip(zip([{name:'mod.json',data:m},{name:'assets/link.png',data:'/etc/passwd',mode:0o120777}])),'LINK_NOT_ALLOWED');
 // encrypted member
 code(()=>readZip(zip([{name:'mod.json',data:m,flags:0x801}])),'UNSUPPORTED_ZIP');
 // unknown compression method
 code(()=>readZip(zip([{name:'mod.json',data:m,method:12}])),'UNSUPPORTED_ZIP');
 // a member that inflates beyond its declared size (zip bomb)
 code(()=>readZip(zip([{name:'mod.json',data:m},{name:'assets/bomb.png',data:Buffer.alloc(3*1024*1024),usize:1000}])),'TOO_LARGE');
 // high compression ratio
 code(()=>readZip(zip([{name:'assets/bomb.png',data:Buffer.alloc(6*1024*1024)}])),'TOO_LARGE');
 // wrong checksum
 code(()=>readZip(zip([{name:'mod.json',data:m,crc:1234}])),'NOT_ZIP');
 // duplicate names that differ only in case
 code(()=>readZip(zip([{name:'assets/A.png',data:png()},{name:'assets/a.png',data:png()}])),'DUPLICATE_FILE');
 // data after the archive, not a zip at all, truncated
 code(()=>readZip(zip([{name:'mod.json',data:m}],{trailing:Buffer.from('junk')})),'NOT_ZIP');
 code(()=>readZip(Buffer.from('this is not a zip archive at all, sorry')),'NOT_ZIP');
 const good=zip([{name:'mod.json',data:m}]);code(()=>readZip(good.subarray(0,good.length-30)),'NOT_ZIP');
 // too many members
 code(()=>readZip(zip(Array.from({length:LIMITS.entries+1},(_,i)=>({name:'assets/f'+i+'.png',data:'x',method:0})))),'TOO_MANY_FILES');
 // no manifest
 code(()=>validateFiles(readZip(zip([{name:'assets/a.png',data:png()}]))),'NO_MANIFEST');
});
test('oversize files and archives are refused',()=>{
 code(()=>validateFiles(withManifest(manifest(),{'assets/big.png':Buffer.concat([png(),Buffer.alloc(LIMITS.image)])})),'TOO_LARGE');
 code(()=>validateFiles(files({'mod.json':Buffer.alloc(LIMITS.json+1,32)})),'TOO_LARGE');
 code(()=>readZip(Buffer.alloc(LIMITS.archive+1)),'TOO_LARGE');
 code(()=>validateFiles(withManifest(manifest(),{'assets/huge.png':png(5000,1)})),'TOO_LARGE');
 code(()=>validateFiles(withManifest(manifest(),{'README.txt':Buffer.alloc(LIMITS.text+1,65)})),'BAD_FILE');
});
test('images are checked by content, not by name',()=>{
 assert.deepEqual(imageSize(png(10,20),'png'),[10,20]);assert.deepEqual(imageSize(webp(33,44),'webp'),[33,44]);assert.deepEqual(imageSize(jpeg(50,60),'jpg'),[50,60]);
 const crestMod=manifest({permissions:['names','images'],games:{'touchline-manager':{clubs:{'8240':{crest:'assets/c.png'}}}}});
 code(()=>validateFiles(withManifest(crestMod,{'assets/c.png':'<svg onload="alert(1)"/>'})),'BAD_IMAGE');
 code(()=>validateFiles(withManifest(crestMod,{'assets/c.png':jpeg()})),'BAD_IMAGE');
 assert.ok(validateFiles(withManifest(crestMod,{'assets/c.png':png()})));
});
test('manifest schema: fields, permissions, assets and games are strict',()=>{
 code(()=>validateFiles(withManifest(manifest({format:'other'}))),'BAD_MANIFEST');
 code(()=>validateFiles(withManifest(manifest({schema:2}))),'UNSUPPORTED_SCHEMA');
 code(()=>validateFiles(withManifest(manifest({id:'Bad Id'}))),'BAD_FIELD');
 code(()=>validateFiles(withManifest(manifest({version:'one'}))),'BAD_FIELD');
 code(()=>validateFiles(withManifest(manifest({script:'x'}))),'UNKNOWN_FIELD');
 code(()=>validateFiles(withManifest(manifest({games:{'no-such-game':{}}}))),'UNKNOWN_GAME');
 code(()=>validateFiles(withManifest(manifest({games:{'touchline-manager':{clubs:{'8240':{name:'<b>x</b>'}}}}}))),'BAD_FIELD');
 code(()=>validateFiles(withManifest(manifest({games:{'touchline-manager':{clubs:{'8240':{onload:'x'}}}}}))),'UNKNOWN_FIELD');
 // content needs its declared permission
 code(()=>validateFiles(withManifest(manifest({games:{'touchline-manager':{clubs:{'8240':{crest:'assets/c.png'}}}}}),{'assets/c.png':png()})),'PERMISSION_MISSING');
 code(()=>validateFiles(withManifest(manifest({games:{'touchline-manager':{text:{'en-GB':{'a':'b'}}}}}))),'PERMISSION_MISSING');
 // references must point at files of the mod
 code(()=>validateFiles(withManifest(manifest({permissions:['images'],games:{'touchline-manager':{clubs:{'8240':{crest:'assets/missing.png'}}}}}))),'MISSING_ASSET');
 code(()=>validateFiles(withManifest(manifest({permissions:['images'],games:{'touchline-manager':{clubs:{'8240':{crest:'https://example.com/x.png'}}}}}))),'BAD_ASSET');
 code(()=>validateFiles(withManifest(manifest({permissions:['images'],games:{'touchline-manager':{clubs:{'8240':{crest:'assets/../mod.json'}}}}}))),'BAD_ASSET');
 // prototype keys
 code(()=>validateFiles(files({'mod.json':'{"format":"lucid-mod","schema":1,"id":"sample-mod","name":"S","version":"1.0.0","author":"A","permissions":["names"],"games":{"touchline-manager":{"clubs":{"__proto__":{"name":"x"}}}}}'})),'BAD_FIELD');
});
test('strategy game content (factions, units, buildings, abilities) has a strict schema',()=>{
 const rts={permissions:['rts-factions','rts-units','rts-buildings','rts-abilities','images'],games:{'world-of-realms':{
  factions:[{id:'sample-league',name:'Sample League',color:'#336699',emblem:'assets/emblem.png',basedOn:'human'}],
  units:[{id:'sample-pikeman',name:'Sample Pikeman',faction:'sample-league',basedOn:'footman',stats:{hp:420,attack:12,armor:2,speed:3,range:1,buildTime:20,cost:{gold:120,wood:10}},abilities:['sample-brace'],sprite:{image:'assets/pike.png',frameWidth:32,frameHeight:32,frames:4}}],
  buildings:[{id:'sample-barracks',name:'Sample Barracks',faction:'sample-league',stats:{hp:1500,buildTime:60,cost:{gold:200}},produces:['sample-pikeman']}],
  abilities:[{id:'sample-brace',name:'Brace',params:{cooldown:30,duration:5}}]}}};
 const extra={'assets/emblem.png':png(),'assets/pike.png':png(128,32)};
 const {manifest:m}=validateFiles(withManifest(manifest(rts),extra));
 assert.equal(m.games['world-of-realms'].units[0].sprite.frames,4);
 const bad=structuredClone(rts);bad.games['world-of-realms'].units[0].stats.hp=-5;
 code(()=>validateFiles(withManifest(manifest(bad),extra)),'BAD_FIELD');
 const bad2=structuredClone(rts);bad2.games['world-of-realms'].units[0].script='x';
 code(()=>validateFiles(withManifest(manifest(bad2),extra)),'UNKNOWN_FIELD');
 const bad3=structuredClone(rts);bad3.permissions=['images'];
 code(()=>validateFiles(withManifest(manifest(bad3),extra)),'PERMISSION_MISSING');
 // pierce armour (World of Realms) is a stat of units and buildings, in range
 const pierce=structuredClone(rts);pierce.games['world-of-realms'].units[0].stats.pierceArmor=4;pierce.games['world-of-realms'].buildings[0].stats.pierceArmor=7;
 assert.equal(validateFiles(withManifest(manifest(pierce),extra)).manifest.games['world-of-realms'].buildings[0].stats.pierceArmor,7);
 pierce.games['world-of-realms'].units[0].stats.pierceArmor=1e5;
 code(()=>validateFiles(withManifest(manifest(pierce),extra)),'BAD_FIELD');
 // a strategy game takes no sports sections
 const sports=structuredClone(rts);sports.permissions.push('names');sports.games['world-of-realms'].clubs={'1':{name:'Sample FC'}};
 code(()=>validateFiles(withManifest(manifest(sports),extra)),'UNKNOWN_FIELD');
});
test('store: import, enable, order, manifest for the game, remove; hand-made folders are checked too',()=>{
 const base=tmp(),store=new ModStore(base);
 try{
  const s=sampleMod({club:'8240'});
  const zipFile=path.join(base,'sample.zip');fs.writeFileSync(zipFile,zipOf(s.files));
  assert.equal(store.importZip('touchline-manager',zipFile).id,'sample-mod-fc');
  code(()=>store.importZip('pit-manager',zipFile),'NOT_FOR_GAME');
  const module={version:'v55-public.19',config:{modApi:1}};
  let rows=store.summary('touchline-manager',module);
  assert.equal(rows.length,1);assert.equal(rows[0].enabled,false);assert.equal(rows[0].compatible,true);
  assert.equal(store.prepare('touchline-manager',module),null);
  store.setEnabled('touchline-manager','sample-mod-fc',true);
  const two=sampleMod({club:'5807',id:'second-sample',name:'Second Sample'});fs.writeFileSync(zipFile,zipOf(two.files));store.importZip('touchline-manager',zipFile);
  store.setEnabled('touchline-manager','second-sample',true);
  store.move('touchline-manager','second-sample',-1);
  assert.deepEqual(store.summary('touchline-manager',module).map(r=>r.id),['second-sample','sample-mod-fc']);
  const launch=store.prepare('touchline-manager',module);
  const sent=JSON.parse(fs.readFileSync(launch.file,'utf8'));
  assert.deepEqual(sent.mods.map(m=>m.id),['second-sample','sample-mod-fc']);
  assert.equal(sent.mods[1].content.clubs['8240'].crest,'/__lucid_mods/sample-mod-fc/assets/crests/sample-mod-fc.png');
  // a game module without mod support, or out of the version range, gets nothing
  assert.equal(store.prepare('touchline-manager',{version:'v55-public.19',config:{}}),null);
  const ranged=sampleMod({club:'8240',id:'ranged-sample',extra:{minVersion:'v55-public.30'}});fs.writeFileSync(zipFile,zipOf(ranged.files));store.importZip('touchline-manager',zipFile);
  store.setEnabled('touchline-manager','ranged-sample',true);
  assert.equal(store.summary('touchline-manager',module).find(r=>r.id==='ranged-sample').compatible,false);
  assert.equal(store.prepare('touchline-manager',module).mods.length,2);
  // a folder edited by hand to carry a script is refused at the next check
  fs.writeFileSync(path.join(base,'mods','touchline-manager','sample-mod-fc','assets','evil.js'),'alert(1)');
  const broken=store.summary('touchline-manager',module).find(r=>r.id==='sample-mod-fc');
  assert.equal(broken.valid,false);assert.equal(broken.error,'CODE_NOT_ALLOWED');assert.equal(broken.enabled,false);
  // and a symbolic link inside a mod folder
  fs.rmSync(path.join(base,'mods','touchline-manager','sample-mod-fc','assets','evil.js'));
  fs.symlinkSync('/etc/hostname',path.join(base,'mods','touchline-manager','sample-mod-fc','assets','link.png'));
  assert.equal(store.summary('touchline-manager',module).find(r=>r.id==='sample-mod-fc').error,'LINK_NOT_ALLOWED');
  store.remove('touchline-manager','sample-mod-fc');
  assert.ok(!fs.existsSync(path.join(base,'mods','touchline-manager','sample-mod-fc')));
  assert.deepEqual(Object.keys(store.enabledAll()),['touchline-manager']);
 }finally{fs.rmSync(base,{recursive:true,force:true});}
});
test('a mod for several games hands each game only the pictures its own content refers to',()=>{
 const base=tmp(),store=new ModStore(base);
 try{
  const m={format:'lucid-mod',schema:1,id:'sample-both',name:'Sample Both',version:'1.0.0',author:'Sample Author',permissions:['names','images','rts-factions'],games:{
   'touchline-manager':{clubs:{'8240':{name:'Sample Mod FC',crest:'assets/crests/a.png'}}},
   'world-of-realms':{factions:[{id:'sample-order',name:'Sample Order',basedOn:'francia',emblem:'assets/factions/b.png'}]}}};
  const all=withManifest(m,{'assets/crests/a.png':png(),'assets/factions/b.png':png(),'assets/unused.png':png()});
  const checked=validateFiles(all).manifest;
  assert.deepEqual(checked.assets,['assets/crests/a.png','assets/factions/b.png']);
  assert.deepEqual(checked.gameAssets,{'touchline-manager':['assets/crests/a.png'],'world-of-realms':['assets/factions/b.png']});
  const zipFile=path.join(base,'both.zip');fs.writeFileSync(zipFile,zipOf(Object.fromEntries(all)));
  for(const game of ['touchline-manager','world-of-realms']){store.importZip(game,zipFile);store.setEnabled(game,'sample-both',true);}
  const read=game=>JSON.parse(fs.readFileSync(store.prepare(game,{version:game==='touchline-manager'?'v55-public.19':'6.0.2-public.13',config:{modApi:1}}).file,'utf8')).mods[0].assets;
  assert.deepEqual(read('touchline-manager'),['/__lucid_mods/sample-both/assets/crests/a.png']);
  assert.deepEqual(read('world-of-realms'),['/__lucid_mods/sample-both/assets/factions/b.png']);
 }finally{fs.rmSync(base,{recursive:true,force:true});}
});
