// Mod hook test (node tools/mods/test-hooks.mjs sports-empire). Fictional sample mod only.
// Sports Empire's server owns the group, so mods change only what the page shows.
import {fakePage,noPage,manifest,CREST,check,done,clone,notices} from '../../../tools/mods/hook-kit';
import {SANDBOX_CLUBS} from '../lib/empire-sandbox';
import {modView,crestSource} from '../lib/mod-hooks';
import {modText,resetModsForTests} from '../lib/lucid-mods';
const [a,b]=SANDBOX_CLUBS,stock={name:a.name,logo:a.logo},stockB=b.name;
const [game,slotTeam]=a.id.split(':');
// linked manager careers: one with the dataset club, one created team in that club's slot (snapshot marked founded),
// and one created team with a founded-<hash> id (Pit Manager)
const links=[{id:'l1',game,syncedAt:'',snapshot:{teamId:slotTeam,name:stock.name,slot:1,sourceOwner:'local-player'}},
 {id:'l2',game,syncedAt:'',snapshot:{founded:true,teamId:slotTeam,name:stock.name,logo:stock.logo,slot:2,sourceOwner:'local-player'}},
 {id:'l3',game:'pit-manager',syncedAt:'',snapshot:{teamId:'founded-abc123',name:stock.name,slot:3,sourceOwner:'local-player'}}];
const server={revision:3,savedAt:'',state:{name:'Test Group',brand:{awareness:100,previousName:'Old Group Name'},week:1,cash:0,debt:0,reputation:50,seed:1,links,ledger:[],history:[],pending:[],
 clubs:[clone(a),{...clone(b),brand:{awareness:100,previousName:b.name},name:'My Rebranded Club'},{...clone(b),id:'custom:test',source:'custom',name:'Created Test Club'}],
 reports:[{week:1,text:stock.name+' signed a sponsor.'}]}} as any;
const mod=manifest('sports-empire',{clubs:{[a.id]:{name:'Sample Mod FC',crest:CREST,stadium:'Sample Park',names:{'ko-KR':'샘플 모드 FC'}},[b.id]:{name:'Should Not Apply'},'custom:test':{name:'Should Not Apply'}}});
const saved=JSON.stringify(server);
noPage();
check(modView(clone(server)).state.clubs[0].name===stock.name,'no page (server code): nothing changes');
fakePage('sports-empire',mod);resetModsForTests();
const view=modView(clone(server));
check(view.state.clubs[0].name==='Sample Mod FC'&&view.state.clubs[0].logo===CREST&&view.state.clubs[0].stadium==='Sample Park','mod renames an owned club, its crest and stadium');
check(view.state.clubs[1].name==='My Rebranded Club'&&view.state.clubs[2].name==='Created Test Club','rebranded and created clubs keep their own names');
check(view.state.reports[0].text.startsWith('Sample Mod FC '),'report text follows the mod');
check(view.state.links[0].snapshot.name==='Sample Mod FC','a linked career with the dataset club follows the mod');
check(view.state.links[1].snapshot.name===stock.name&&view.state.links[1].snapshot.logo===stock.logo,'a linked created team (snapshot marked founded) in that club slot keeps its own name and crest');
check(view.state.links[2].snapshot.name===stock.name,'a linked created team with a founded-<hash> id keeps its own name');
check(!('lucidMods' in view.state),'the view carries no mod record (the server save never holds mod data)');
check(SANDBOX_CLUBS[0].name==='Sample Mod FC'&&SANDBOX_CLUBS[1].name==='Should Not Apply','the acquisition market shows the mod');
check(crestSource(CREST)&&crestSource('/club-crests/x.svg')&&!crestSource('https://example.invalid/x.png')&&!crestSource('/__lucid_mods/a/assets/../x.png')&&!crestSource('/__lucid_mods/a/assets/x.svg'),'crest images: public crests and mod images only');
check(modText('Sample Mod FC','ko-KR')==='샘플 모드 FC','per-language names');
check(JSON.stringify(server)===saved,'the server copy is never changed');
// without the mod: a fresh page shows stock data and no notice
SANDBOX_CLUBS[0].name=stock.name;SANDBOX_CLUBS[1].name=stockB;
fakePage('sports-empire');resetModsForTests();notices.length=0;
const plain=modView(clone(server));
check(plain.state.clubs[0].name===stock.name&&plain.state.clubs[0].logo===stock.logo&&notices.length===0,'without the mod the page shows stock data');
done('sports-empire');
