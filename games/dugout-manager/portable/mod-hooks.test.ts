// Mod hook test (node tools/mods/test-hooks.mjs dugout-manager). Fictional sample mod only.
import fs from 'node:fs';
import path from 'node:path';
import {fakePage,noPage,manifest,CREST,check,done,clone,notices} from '../../../tools/mods/hook-kit';
import {createGame,type Database} from '../lib/game';
import {defaultDesign} from '../lib/team-design';
import {validateGame} from '../lib/saves';
import {modGame,modDatabase,modCrests} from '../lib/mod-hooks';
import {modText,modsOf,resetModsForTests} from '../lib/lucid-mods';
import crestPaths from '../lib/public-crest-paths.json';
const raw=JSON.parse(fs.readFileSync(path.join(process.env.GAME_ROOT!,'public','data','baseball.json'),'utf8')) as Database;
const glb=raw.teams.filter(t=>t.league==='GLB'),[mine,rival,other]=glb;
const stock={name:rival.name,short:rival.short},player=raw.players.find(p=>p.team===rival.id)!;
const setup=(teamId:string)=>({manager:'Tester',title:'Mod test',teamId,mode:'manager' as const,sandbox:false,job:'club' as const,nation:'USA',wealth:2,ownerStyle:'balanced'});
const mod=manifest('dugout-manager',{
 clubs:{[rival.id]:{name:'Sample Mod FC',short:'SMF',crest:CREST,names:{'ko-KR':'샘플 모드 FC'}},[mine.id]:{name:'Should Not Apply',crest:CREST}},
 people:{[player.id!]:{name:'Alex Placeholder'}},
 text:{'en-GB':{'저장':'Store'}},
});
const team=(g:any,id:string)=>g.teams.find((t:any)=>t.id===id);
const person=(g:any,id:string)=>g.players.find((p:any)=>p.id===id);
// 1. a career whose own club is a created club (foundation marker), made without mods
noPage();
let g:any=createGame(clone(raw),setup(mine.id),7);
const created=team(g,mine.id);created.foundation={design:{...defaultDesign(),name:'Created Test Club',short:'CTC'},year:g.year,slotName:created.name,real:13,generated:13};created.name='Created Test Club';
g.news=[{date:g.day,text:stock.name+' won the opening game.'}];
// 2. the desktop launcher passes the mod
fakePage('dugout-manager',mod);resetModsForTests();
g=modGame(g);
check(team(g,rival.id).name==='Sample Mod FC'&&team(g,rival.id).short==='SMF','mod renames the club by id');
check(modCrests()[rival.id]===CREST&&modCrests()[other.id]===(crestPaths as any)[other.id],'mod crest replaces the public crest of that club only');
check(person(g,player.id!).name==='Alex Placeholder','mod renames a person by id');
check(team(g,mine.id).name==='Created Test Club','a created club stays untouched');
check(g.news[0].text.startsWith('Sample Mod FC '),'text written with the stock name follows the mod');
check(modText('Sample Mod FC','ko-KR')==='샘플 모드 FC'&&modText('저장','en-GB')==='Store','per-language names and text overrides');
check(modsOf(g).length===1&&modsOf(g)[0].id==='sample-mod-fc'&&modsOf(g)[0].version==='1.0.0','the save records the mod (id + version)');
const before=JSON.stringify(g);check(JSON.stringify(modGame(g))===before,'applying again changes nothing');
// 3. the save path (server validation and migrations)
noPage();
const saved=validateGame(clone(g));
check((saved as any).lucidMods?.mods?.[0]?.id==='sample-mod-fc'&&team(saved,rival.id).name==='Sample Mod FC'&&person(saved,player.id!).name==='Alex Placeholder','the save keeps the mod record and names through validation and migrations');
// 4. loading it without the mod: stock data and a notice
fakePage('dugout-manager');resetModsForTests();notices.length=0;
const plain=modGame(clone(saved));
check(team(plain,rival.id).name===stock.name&&team(plain,rival.id).short===stock.short,'without the mod the stock club comes back');
check(person(plain,player.id!).name===player.name,'the stock person name comes back');
check(plain.news[0].text.startsWith(stock.name+' '),'text goes back to the stock name');
check(modCrests()[rival.id]===(crestPaths as any)[rival.id],'the stock crest comes back');
check(team(plain,mine.id).name==='Created Test Club','the created club is still untouched');
check(!('lucidMods' in plain)&&notices.length===1&&notices[0].includes('Sample Mod Pack 1.0.0'),'the mod record is removed and a notice names the missing mod');
// 5. the website (no mods) shows stock data
fakePage('dugout-manager');resetModsForTests();
check(team(modGame(clone(saved)),rival.id).name===stock.name,'website: stock data');
// 6. a new career from mod-renamed stock data remembers the stock values
fakePage('dugout-manager',mod);resetModsForTests();
const db=modDatabase(clone(raw));
check(db.teams.find(t=>t.id===rival.id)!.name==='Sample Mod FC','the club list before a career shows the mod');
let g2:any=modGame(createGame(db,setup(other.id),9));
check(team(g2,rival.id).name==='Sample Mod FC'&&g2.lucidMods.original['club:'+rival.id].name===stock.name,'a new career is modded and remembers the stock values');
fakePage('dugout-manager');resetModsForTests();g2=modGame(g2);
check(team(g2,rival.id).name===stock.name,'that career also falls back without the mod');
done('dugout-manager');
