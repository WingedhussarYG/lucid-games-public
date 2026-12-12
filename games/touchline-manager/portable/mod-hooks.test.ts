// Mod hook test (node tools/mods/test-hooks.mjs touchline-manager). Fictional sample mod only.
import fs from 'node:fs';
import path from 'node:path';
import {fakePage,noPage,manifest,CREST,check,done,clone,notices} from '../../../tools/mods/hook-kit';
import {createGame,type Database} from '../lib/game';
import {thamesDatabase} from '../lib/thames-identity';
import {defaultDesign} from '../lib/team-design';
import {validateGame} from '../lib/saves';
import {packGame,unpackGame} from '../lib/save-wire';
import {modGame,modDatabase} from '../lib/mod-hooks';
import {modText,modsOf,resetModsForTests} from '../lib/lucid-mods';
import {addPublicRenameForTests} from '../lib/public-renames';
const raw=JSON.parse(fs.readFileSync(path.join(process.env.GAME_ROOT!,'public','data','football.json'),'utf8')) as Database;
const fresh=()=>thamesDatabase(clone(raw));
const league=raw.leagues[0],[mine,rival,other]=league.teams;
const stock={name:rival.name,logo:rival.logo},player=raw.rosters[rival.id][0];
const mod=manifest('touchline-manager',{
 clubs:{[rival.id]:{name:'Sample Mod FC',short:'Sample Mod',abbr:'SMF',crest:CREST,names:{'ko-KR':'샘플 모드 FC'}},[mine.id]:{name:'Should Not Apply',crest:CREST}},
 people:{[player.id]:{name:'Alex Placeholder'}},
 text:{'en-GB':{'저장':'Store'}},
});
const team=(g:any,id:string)=>g.teams.find((t:any)=>t.id===id);
// 1. a career with the player's own club turned into a created club (foundation marker), made without mods
noPage();
let g:any=createGame(fresh(),mine.id,'Tester','Mod test');
const created=team(g,mine.id);created.foundation={design:{...defaultDesign(),name:'Created Test Club',short:'CTC'},year:g.year,slotName:created.name,real:13,generated:13};created.name='Created Test Club';created.logo='';
g.messages=[{id:'m1',day:g.day,title:'Report',body:stock.name+' won the opening match.'}];
// 2. the desktop launcher passes the mod: rename + crest by id, text, created club untouched
fakePage('touchline-manager',mod);resetModsForTests();
g=modGame(g);
check(team(g,rival.id).name==='Sample Mod FC'&&team(g,rival.id).logo===CREST,'mod renames the club and replaces its crest by id');
check(g.leagues.flatMap((l:any)=>l.teams).find((t:any)=>t.id===rival.id).name==='Sample Mod FC','league copies of the club follow');
check(g.players.find((p:any)=>p.id===player.id).name==='Alex Placeholder','mod renames a person by id');
check(team(g,mine.id).name==='Created Test Club'&&team(g,mine.id).logo==='','a created club stays untouched');
check(g.messages[0].body.startsWith('Sample Mod FC '),'text written with the stock name follows the mod');
check(modText('Sample Mod FC','ko-KR')==='샘플 모드 FC'&&modText('저장','en-GB')==='Store','per-language names and text overrides');
check(JSON.stringify(modsOf(g))===JSON.stringify([{id:'sample-mod-fc',version:'1.0.0',name:'Sample Mod Pack'}]),'the save records the mod (id + version)');
const before=JSON.stringify(g);check(JSON.stringify(modGame(g))===before,'applying again changes nothing');
// 3. the save survives the save path (column packing, server validation with its public-rename table)
noPage();
const saved=validateGame(unpackGame(clone(packGame(g))));
check((saved as any).lucidMods?.mods?.[0]?.id==='sample-mod-fc'&&team(saved,rival.id).name==='Sample Mod FC','the save keeps the mod record and names through validation and public renames');
// 4. loading it without the mod falls back to stock data, with a notice
fakePage('touchline-manager');resetModsForTests();
const plain=modGame(clone(saved));
check(team(plain,rival.id).name===stock.name&&team(plain,rival.id).logo===stock.logo,'without the mod the stock name and crest come back');
check(plain.players.find((p:any)=>p.id===player.id)!.name===player.name,'the stock person name comes back');
check(plain.messages[0].body.startsWith(stock.name+' '),'text goes back to the stock name');
check(team(plain,mine.id).name==='Created Test Club','the created club is still untouched');
check(!('lucidMods' in plain)&&notices.length===1&&notices[0].includes('Sample Mod Pack 1.0.0'),'the mod record is removed and a notice names the missing mod');
// 5. the website (no mods in the page) shows the same stock data
fakePage('touchline-manager');resetModsForTests();
check(team(modGame(clone(saved)),rival.id).name===stock.name,'website: stock data');
// 6. a new career started from mod-renamed stock data still knows the stock values
fakePage('touchline-manager',mod);resetModsForTests();
const db=modDatabase(fresh());
check(db.leagues[0].teams[1].name==='Sample Mod FC'&&db.leagues[0].teams[1].logo===CREST,'the club list before a career shows the mod');
let g2:any=modGame(createGame(db,other.id,'Tester','New career'));
check(team(g2,rival.id).name==='Sample Mod FC'&&g2.lucidMods.original['club:'+rival.id].name===stock.name,'a new career is modded and remembers the stock values');
fakePage('touchline-manager');resetModsForTests();
g2=modGame(g2);
check(team(g2,rival.id).name===stock.name&&team(g2,rival.id).logo===stock.logo,'that career also falls back without the mod');
// 7. a value the game changed after the mod (not the mod's value any more) is kept when the mod is removed
fakePage('touchline-manager',mod);resetModsForTests();
let g3:any=modGame(createGame(fresh(),other.id,'Tester','Edited'));team(g3,rival.id).short='Edited By Game';
fakePage('touchline-manager');resetModsForTests();g3=modGame(g3);
check(team(g3,rival.id).short==='Edited By Game'&&team(g3,rival.id).name===stock.name,'only values that still hold the mod value are restored');
// 8. order with the public rename table: mod data out → public renames → mod data in. The table never undoes a mod
// name, and a stock name the table renames is renamed once the mod is gone. (The test adds one entry itself:
// "mod-test-person" named "Stock Person Old" becomes "Stock Person New".)
addPublicRenameForTests('mod-test-person','Stock Person Old','Stock Person New');
noPage();
let g4:any=createGame(fresh(),other.id,'Tester','Renames');g4.players.push({...clone(g4.players[0]),id:'mod-test-person',name:'Stock Person Old',short:'Stock Person Old',teamId:rival.id});
const renameMod=manifest('touchline-manager',{people:{'mod-test-person':{name:'Modded Person Name'}}},{id:'rename-order-test'});
fakePage('touchline-manager',renameMod);resetModsForTests();g4=modGame(g4);
check(g4.players.find((p:any)=>p.id==='mod-test-person').name==='Modded Person Name','mod name is applied over the old stock name');
noPage();g4=validateGame(unpackGame(clone(packGame(g4))));
check(g4.players.find((p:any)=>p.id==='mod-test-person').name==='Modded Person Name','the public rename table (run on every load) does not undo the mod name');
fakePage('touchline-manager');resetModsForTests();g4=modGame(g4);
check(g4.players.find((p:any)=>p.id==='mod-test-person').name==='Stock Person New','without the mod the stock name comes back and the public rename table renames it');
done('touchline-manager');
