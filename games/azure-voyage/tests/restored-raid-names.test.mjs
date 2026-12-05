// Raid bosses restored to their original public-domain and historical names (Hong Gildong, Captain Flint, Davy Jones,
// Mocha Dick, Queen Anne's Revenge). The ELTHA boss keeps its id and names. Saves made under the retired public names and ids load with the restored ones.
import test from 'node:test';
import assert from 'node:assert/strict';
import {existsSync} from 'node:fs';
import {createHash} from 'node:crypto';
import {fileURLToPath} from 'node:url';
import {gameReady} from './language-fixture.mjs';
import {schema} from '../lib/game.ts';
import {ports,portId} from '../lib/world.ts';
import {raidBosses,raidBoss,raidModel,raidPortrait} from '../lib/raid-data.ts';
import {bossSprite} from '../lib/raid-appearance.ts';
import {courts} from '../lib/court-data.ts';
import {applyPublicRenames} from '../lib/public-renames.ts';
import catalog from '../lib/ui-i18n/catalog.json' with {type:'json'};
import {migratePrivate} from '../portable/migrate-private.mjs';
import table from '../portable/migrate/table.json' with {type:'json'};

const T=1900000000000;
const publicFile=path=>fileURLToPath(new URL('../public'+path,import.meta.url));
const RESTORED={
 gildong:{name:'율도국 용선',captain:'홍길동',portName:'율도국',loot:'율도국 교역물자',kind:'소설'},
 flint:{name:'월러스 호',captain:'플린트 선장',portName:'베라크루스',loot:'보물섬에서 가져온 비밀들',kind:'소설'},
 jones:{name:'데비 존스의 유령선',captain:'데비 존스',portName:'말레',loot:'데비 존스 로커',kind:'전설'},
 mocha:{name:'모카 딕',captain:'태평양의 하얀 괴수',portName:'아카풀코',loot:'모카 딕의 정제 고래기름',kind:'역사'},
};
const RETIRED_IDS={baekrin:'gildong',cask:'flint',hale:'jones',whitecrest:'mocha'};
const RETIRED_TEXT=/하백린|청람도|카스크|가시고래|코윈|헤일|흰물마루|갈대 나침반 호|Corwin|Cask|Whitecrest/;

test('restored raid bosses carry their original names, lore labels and images',()=>{
 assert.equal(raidBosses.length,14);
 for(const [id,want] of Object.entries(RESTORED)){
  const b=raidBoss(id);assert.ok(b,id);
  for(const [k,v] of Object.entries(want))assert.equal(b[k],v,`${id}.${k}`);
  for(const path of [raidModel(b),raidPortrait(b)])assert.ok(existsSync(publicFile(path)),path);
 }
 for(const id of Object.keys(RETIRED_IDS))assert.equal(raidBoss(id),undefined,id);
 assert.equal(raidBoss('teach').name,'앤여왕의복수 호');
 assert.match(raidBoss('flint').description,/스티븐슨의 소설 『보물섬』\(1883\)에 나오는 가상의 해적 선장/);
 assert.match(raidBoss('gildong').description,/소설 『홍길동전』의 가상 주인공/);
 assert.match(raidBoss('jones').description,/영화 속 인물과도 관계가 없습니다/);
 assert.equal(raidBoss('mocha').description,'19세기 초 칠레 인근 해역에 서식하던 알비노 향유고래. 포악한 성질로 당시 선원들 사이에서 악명이 높았다. 1820년 포경선 에식스 호를 들이받아 침몰시킨 향유고래와 동일 개체라는 소문이 있다. 허먼 멜빌의 소설 『모비 딕』(1851)의 모티브로 알려져 있다. 등장 해역은 게임 설정.');
 for(const id of ['mocha','eltha'])assert.ok(existsSync(publicFile(bossSprite(id))),id);
 // ELTHA stays as it is: id, images and names.
 const eltha=raidBoss('eltha');assert.equal(eltha.name,'엘다 연합 · 엘리야급 초계함');assert.equal(raidBoss('eldar'),undefined);
 assert.ok(existsSync(publicFile(raidModel(eltha))));
 assert.equal(raidBoss('serpent').name,'바다뱀');assert.equal(raidBoss('kraken').name,'크라켄');
 const yuldo=portId('율도국');assert.deepEqual([ports[yuldo].lat,ports[yuldo].lon],[24.75,129.2]);
 assert.ok(courts.some(c=>c.city==='율도국'&&c.ruler==='홍길동'&&c.building==='율도국 왕궁'));
 for(const b of raidBosses.filter(b=>b.id!=='eltha'))assert.doesNotMatch(JSON.stringify(b),RETIRED_TEXT,b.id);
});

test('restored names, descriptions and the novel label are translated in every UI language',()=>{
 // The UI translates each name and description through this catalog (lib/ui-i18n/translate.ts).
 const en=s=>catalog[s]?.[0];
 assert.equal(en('플린트 선장'),'Captain Flint');assert.equal(en('월러스 호'),'Walrus');
 assert.equal(en('홍길동'),'Hong Gildong');assert.equal(en('율도국'),'Yuldo');assert.equal(en('율도국 용선'),'Yuldo dragon ship');
 assert.equal(en('데비 존스'),'Davy Jones');assert.equal(en('모카 딕'),'Mocha Dick');assert.equal(en('앤여왕의복수 호'),"Queen Anne's Revenge");
 assert.equal(en('엘다 연합 · 엘리야급 초계함'),'ELTHA Alliance · Elijah-class corvette');
 for(const [locale,index] of ['en-GB','es-ES','ja-JP','zh-CN','de-DE','fr-FR'].map((l,i)=>[l,i])){
  for(const b of raidBosses.filter(b=>b.id in RESTORED||b.id==='teach'))for(const text of [b.name,b.captain,b.portName,b.loot,b.description,b.kind]){
   const out=catalog[text]?.[index];assert.ok(out,`${locale}: ${text}`);assert.doesNotMatch(out,/[가-힣]/,`${locale}: ${text}`);
  }
 }
});

function oldPublicSave(){
 const s=gameReady();
 s.raidWeek=10;s.raidAttempts=2;
 s.raidDamage={baekrin:1200,cask:900,hale:700,whitecrest:500,eltha:300,orvesa:50,kraken:100};
 s.raidEntries=[{id:'raid-1',bossId:'baekrin',week:10,attempt:1,startedAt:T,finishedAt:T+1,damage:1200},{id:'raid-2',bossId:'cask',week:10,attempt:2,startedAt:T,finishedAt:T+1,damage:900}];
 s.lastRaid={id:'raid-2',bossId:'cask',week:10,rewardEligible:true,damage:900,finishedAt:T+1,rounds:3,ships:[]};
 s.log=['청람도 근해에서 하백린의 청람도 용선과 교전했습니다.','카스크 선장의 가시고래 호를 격파하고 카스크의 모래톱 비밀들을 얻었습니다.','코윈 헤일의 유령선이 사라졌습니다. 헤일의 해저 금고 획득.','흰물마루를 추적했습니다. 흰물마루의 정제 고래기름 획득.','갈대 나침반 호와 교전했습니다.','ELTHA Alliance corvette sighted.','오르베사 연합 초계함 목격.',...s.log].slice(0,40);
 s.fleets[0].name='청람도 원정대';
 return JSON.parse(JSON.stringify(s));
}
function checkRestored(g){
 assert.deepEqual(Object.keys(g.raidDamage).sort(),['eltha','flint','gildong','jones','kraken','mocha']);
 assert.equal(g.raidDamage.gildong,1200);assert.equal(g.raidDamage.flint,900);
 assert.deepEqual(g.raidEntries.map(e=>e.bossId),['gildong','flint']);
 const boss=raidBoss(g.lastRaid.bossId);
 assert.equal(boss.captain,'플린트 선장');assert.equal(boss.name,'월러스 호');
 assert.equal(raidPortrait(boss),'/images/v29/flint-portrait.webp');assert.ok(existsSync(publicFile(raidPortrait(boss))));
 const first=raidBoss(g.raidEntries[0].bossId);
 assert.equal(first.captain,'홍길동');assert.equal(first.portName,'율도국');
 assert.equal(raidModel(first),'/images/v29/gildong-model.webp');assert.ok(existsSync(publicFile(raidModel(first))));
 assert.ok(g.log.includes('율도국 근해에서 홍길동의 율도국 용선과 교전했습니다.'),g.log.join('\n'));
 assert.ok(g.log.includes('플린트 선장의 월러스 호를 격파하고 보물섬에서 가져온 비밀들을 얻었습니다.'));
 assert.ok(g.log.includes('데비 존스의 유령선이 사라졌습니다. 데비 존스 로커 획득.'));
 assert.ok(g.log.includes('모카 딕을 추적했습니다. 모카 딕의 정제 고래기름 획득.'));
 assert.ok(g.log.includes('앤여왕의복수 호와 교전했습니다.'));
 assert.ok(g.log.includes('ELTHA Alliance corvette sighted.'));assert.ok(g.log.includes('엘다 연합 초계함 목격.'));
 // A name the player typed is not partly rewritten.
 assert.equal(g.fleets[0].name,'청람도 원정대');
}

test('a save holding the retired public names and boss ids loads with the restored names and images',()=>{
 const g=schema.parse(oldPublicSave());
 checkRestored(g);
 // Loading again changes nothing (restored names are not mapped back).
 assert.deepEqual(schema.parse(JSON.parse(JSON.stringify(g))),g);
});

test('restored names and ids in a save are kept as they are',()=>{
 const kept={raidDamage:{gildong:1,flint:2,jones:3,mocha:4,eltha:5},log:['율도국에서 홍길동과 교역','플린트 선장과 월러스 호','데비 존스 로커','모카 딕','앤여왕의복수 호','Captain Flint','Hong Gildong','Davy Jones','Mocha Dick','ELTHA Alliance','엘다 연합'],img:'/images/v29/gildong-model.webp'};
 assert.deepEqual(applyPublicRenames(structuredClone(kept)),kept);
 // Other bosses and a whole typed name that equals a retired display name.
 assert.deepEqual(applyPublicRenames({raidDamage:{kraken:1,serpent:2,teach:3}}),{raidDamage:{kraken:1,serpent:2,teach:3}});
 assert.equal(applyPublicRenames({fleets:[{id:'fleet-1',name:'하백린'}]}).fleets[0].name,'홍길동');
});

test('a previous-edition save converts without renaming the restored bosses',async()=>{
 const ctx={origin:'private-v1',game:'azure-voyage',mode:'player',data:async()=>structuredClone(table),hash:async t=>createHash('sha256').update(t).digest('hex')};
 const state=gameReady();
 state.raidDamage={gildong:10,flint:9,jones:8,mocha:7,eldar:6};
 state.lastRaid={id:'raid-9',bossId:'gildong',week:3,rewardEligible:true,damage:10,finishedAt:T,rounds:2,ships:[]};
 state.log=['율도국에서 홍길동의 율도국 용선과 교전','플린트 선장의 월러스 호','데비 존스의 유령선','모카 딕의 정제 고래기름','앤여왕의복수 호 격파',...state.log].slice(0,40);
 const {payloads}=await migratePrivate({saves:[{payload:{game:'azure-voyage',mode:'player',title:'',savedAt:T,state:JSON.parse(JSON.stringify(state))}}]},ctx);
 const g=schema.parse(payloads[0].state);
 // The previous edition's eldar id still becomes eltha.
 assert.deepEqual(Object.keys(g.raidDamage).sort(),['eltha','flint','gildong','jones','mocha']);
 assert.equal(raidBoss(g.lastRaid.bossId).captain,'홍길동');
 for(const line of state.log.slice(0,5))assert.ok(g.log.includes(line),line);
});

test("the sandbox legendary Queen Anne's Revenge carries its historical name, and old saves follow",async()=>{
 const {hullById}=await import('../lib/ships.ts');
 const h=hullById('legendary-queen-annes-revenge');
 assert.ok(h);assert.equal(h.name,'앤여왕의복수 호');assert.equal(h.tier,21);assert.equal(h.legendaryArt,2);
 assert.match(h.history,/라 콩코르드/);assert.match(h.history,/1718년 노스캐롤라이나 보퍼트 해협/);assert.doesNotMatch(h.history,/영화|캐리비안/);
 assert.equal(hullById('legendary-reed-compass'),undefined);
 assert.equal(catalog['앤여왕의복수 호'][0],"Queen Anne's Revenge");
 for(let i=0;i<6;i++)assert.doesNotMatch(catalog[h.history][i],/[가-힣]/);
 // Film-only legendary ships stay renamed.
 for(const id of ['legendary-copper-meridian','legendary-ivory-delta','legendary-saffron-ferry','legendary-cedar-basin'])assert.ok(hullById(id),id);
 const old={ownedHulls:[{id:'ship-9',hull:'legendary-reed-compass'}],shipHP:{'legendary-reed-compass':620},log:['갈대 나침반 건조를 마쳤습니다.','갈대 나침반 호와 교전했습니다.','Reed Compass launched.']};
 const g=applyPublicRenames(structuredClone(old));
 assert.equal(g.ownedHulls[0].hull,'legendary-queen-annes-revenge');assert.deepEqual(Object.keys(g.shipHP),['legendary-queen-annes-revenge']);
 assert.deepEqual(g.log,['앤여왕의복수 호 건조를 마쳤습니다.','앤여왕의복수 호와 교전했습니다.',"Queen Anne's Revenge launched."]);
 assert.deepEqual(applyPublicRenames(structuredClone(g)),g);
});
