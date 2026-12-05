// Mod hook test (node tools/mods/test-hooks.mjs pit-manager). Fictional sample mod only.
// Pit Manager's server owns the career, so mods change only what the page shows.
import {fakePage,noPage,manifest,CREST,check,done,clone,notices} from '../../../tools/mods/hook-kit';
import {createGame} from '../lib/game';
import {TEAM_CHOICES} from '../lib/data';
import {defaultDesign} from '../lib/team-design';
import {modView,modChoices,modCrests} from '../lib/mod-hooks';
import {modText,resetModsForTests} from '../lib/lucid-mods';
import crestPaths from '../lib/public-crest-paths.json';
const [mine,rival]=TEAM_CHOICES,stock={name:rival.name,short:rival.short};
noPage();
const server=createGame({manager:'Tester',team:mine.id,mode:'manager'},11);
const driver=server.drivers.find(d=>d.team===rival.id)!,staff=server.staff.find(s=>s.team===rival.id)??server.staff[0];
const ownTeam=server.teams.find(t=>t.id===mine.id)!;
ownTeam.foundation={design:{...defaultDesign(),name:'Created Test Team',short:'CTT'},year:server.year,slotName:ownTeam.name,real:13,generated:13} as any;ownTeam.name='Created Test Team';
server.news=[{day:server.day,text:stock.name+' took pole position.'}];
const foundedTeam={...JSON.parse(JSON.stringify(server.teams.find(t=>t.id===rival.id)!)),id:'founded-abc123',name:'Founded Test Team'};server.teams.push(foundedTeam);
const mod=manifest('pit-manager',{
 clubs:{[rival.id]:{name:'Sample Mod Racing',short:'SMR',crest:CREST,names:{'ko-KR':'샘플 모드 레이싱'}},[mine.id]:{name:'Should Not Apply'},'founded-abc123':{name:'Should Not Apply'}},
 people:{[driver.id]:{name:'Alex Placeholder',short:'PLA'}},staff:{[staff.id]:{name:'Sam Placeholder'}},
});
const team=(g:any,id:string)=>g.teams.find((t:any)=>t.id===id);
const saved=JSON.stringify(server);
// desktop launcher with the mod: the page shows the mod
fakePage('pit-manager',mod);resetModsForTests();
const view:any=modView(clone(server));
check(team(view,rival.id).name==='Sample Mod Racing'&&team(view,rival.id).short==='SMR','mod renames the team by id');
check(view.drivers.find((d:any)=>d.id===driver.id).name==='Alex Placeholder'&&view.staff.find((s:any)=>s.id===staff.id).name==='Sam Placeholder','mod renames a driver and a staff member by id');
check(team(view,mine.id).name==='Created Test Team','a created team (foundation) in a dataset slot ignores that slot club override');
check(team(view,'founded-abc123').name==='Founded Test Team','a created team with a founded-<hash> id stays untouched');
check(view.news[0].text.startsWith('Sample Mod Racing '),'text written with the stock name follows the mod');
check(!('lucidMods' in view),'the view carries no mod record (the server save never holds mod data)');
check((modChoices().find(t=>t.id===rival.id)!.name as string)==='Sample Mod Racing'&&TEAM_CHOICES.find(t=>t.id===rival.id)!.name===stock.name,'setup team list shows the mod; the stock list is unchanged');
check(modCrests()[rival.id]===CREST&&modCrests()[mine.id]===(crestPaths as any)[mine.id],'mod crest replaces the public crest of that team only');
check(modText('Sample Mod Racing','ko-KR')==='샘플 모드 레이싱','per-language names');
check(JSON.stringify(server)===saved,'the server copy of the career is never changed');
// without the mod (or on the website): stock data, no notice needed
fakePage('pit-manager');resetModsForTests();notices.length=0;
const plain:any=modView(clone(server));
check(team(plain,rival.id).name===stock.name&&modChoices().find(t=>t.id===rival.id)!.name===stock.name&&modCrests()[rival.id]===(crestPaths as any)[rival.id],'without the mod the page shows stock data');
check(notices.length===0&&!('lucidMods' in plain),'no record, no notice');
done('pit-manager');
