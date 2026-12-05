// Old public saves: names and ids retired after a public release load under the current ones.
// node scripts/check-public-renames.cjs
const assert=require('node:assert/strict');
const fs=require('node:fs');const path=require('node:path');const Module=require('node:module');
const ts=require('typescript');
const root=path.resolve(__dirname,'..');
require.extensions['.ts']=(mod,file)=>mod._compile(ts.transpileModule(fs.readFileSync(file,'utf8'),{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2022,esModuleInterop:true}}).outputText,file);
const original=Module._load;Module._load=function(id,parent,isMain){if(id==='cloudflare:workers')return {env:{}};if(id==='@/app/player-identity')return {getPlayer:async()=>null};if(id.startsWith('@/'))id=path.join(root,id.slice(2));return original.call(this,id,parent,isMain);};
const {applyPublicRenames}=require('../lib/public-renames.ts');
const {RAID_BOSSES}=require('../lib/operations.ts');
const {CATALOG}=require('../lib/catalog.server.ts');
const {freshState}=require('../lib/state.ts');
const {normalizeProgress}=require('../lib/progress.ts');
const checks=[];

// 1. Ghost fleet: the retired 코윈 헤일 names (Korean and English) come back as 데비 존스.
const ghost=RAID_BOSSES.find(b=>b.id==='ghost-fleet');
assert.equal(ghost.name,'데비 존스의 유령 함대');
const old=applyPublicRenames({
 ship:'코윈 헤일의 유령 함대 · 헤일의 해저 금고',boss:'코윈 헤일의 유령 함대',locker:'헤일의 해저 금고',
 en:'Corwin Hale’s Ghost Fleet',note:'코윈 헤일이 이끄는 함대를 격파했다. 코윈 헤일과 다시 싸운다.',
 path:'/art/raids/hale.webp',rec:{hale:3},
});
assert.deepEqual(old,{
 ship:'데비 존스의 유령 함대 · 데비 존스 로커',boss:'데비 존스의 유령 함대',locker:'데비 존스 로커',
 en:'Davy Jones’s Ghost Fleet',note:'데비 존스가 이끄는 함대를 격파했다. 데비 존스와 다시 싸운다.',
 path:'/art/raids/jones.webp',rec:{jones:3},
});
checks.push('retired 코윈 헤일 / Corwin Hale names and the hale id map to 데비 존스 / Davy Jones / jones');

// 2. Restored names are no longer rewritten.
const kept={a:'데비 존스의 유령 함대',b:'데비 존스 로커',c:'Davy Jones',d:'davy-jones'};
assert.deepEqual(applyPublicRenames(structuredClone(kept)),kept);
checks.push('restored Davy Jones names stay as they are');

// 3. The eltha boss is unchanged: id, archetype and image stay 'eltha'; earlier 'eldar' ids still map to it.
const eltha=RAID_BOSSES.find(b=>b.id==='eltha');
assert.ok(eltha&&eltha.archetype==='eltha'&&eltha.image==='/art/raids/eltha.webp');
assert.ok(fs.existsSync(path.join(root,'public/art/raids/eltha.webp')));
assert.deepEqual(applyPublicRenames({bossId:'eldar',ship:'raid-eldar-0'}),{bossId:'eltha',ship:'raid-eltha-0'});
checks.push('eltha boss kept; eldar ids still load as eltha');

// 4. A whole old save through the load path (normalizeProgress) shows the restored names.
const s=freshState(CATALOG);
s.history=[{id:'r1',result:'defeat',map:'x',era:'modern',ship:'코윈 헤일의 유령 함대 · 헤일의 해저 금고',damage:1,kills:0,xp:0,dollars:0,at:1,sandbox:false,mode:'raid',bossId:'ghost-fleet',raidWeek:1},
 {id:'r2',result:'defeat',map:'x',era:'modern',ship:'엘다 연합 · 엘리야급 초계함',damage:1,kills:0,xp:0,dollars:0,at:2,sandbox:false,mode:'raid',bossId:'eltha',raidWeek:2}];
normalizeProgress(s,CATALOG);
assert.equal(s.history[0].ship,'데비 존스의 유령 함대 · 데비 존스 로커');assert.equal(s.history[0].bossId,'ghost-fleet');
assert.equal(s.history[1].bossId,'eltha');assert.equal(s.history[1].ship,'엘다 연합 · 엘리야급 초계함');
assert.ok(!/헤일|Hale/.test(JSON.stringify(s)));
checks.push('old save loads with the restored names');

// 5. Kriegsmarine shows the parody flag, and its description says so.
const km=RAID_BOSSES.find(b=>b.id==='kriegsmarine');
assert.equal(km.flag,'/art/raids/kriegsmarine-flag.svg');assert.ok(km.description.includes('패러디'));
const svg=fs.readFileSync(path.join(root,'public',km.flag),'utf8');assert.ok(/<circle/.test(svg)&&/M24 9 36 21M36 9 24 21/.test(svg));
const cat=JSON.parse(fs.readFileSync(path.join(root,'lib/i18n/catalogue.json'),'utf8'));
const row=cat.find(r=>r[0]===km.description);assert.ok(row&&row.length===7&&row.every(Boolean));
for(const b of RAID_BOSSES)for(const t of [b.name,b.description])assert.ok(cat.some(r=>r[0]===t),'catalogue row for '+t);
checks.push('Kriegsmarine parody flag and translated boss texts');

console.log(checks.map(c=>'ok   '+c).join('\n'));console.log(`${checks.length} checks passed`);
