// Mod hook test (node tools/mods/test-hooks.mjs e-champion-manager). Fictional sample mod only.
import {fakePage,noPage,manifest,CREST,check,done,clone,notices} from '../../../tools/mods/hook-kit';
import {createCareer,validateSave} from '../lib/engine';
import {CLUBS,PLAYERS,nameOf} from '../lib/catalog';
import {modGame,modCatalog} from '../lib/mod-hooks';
import {modText,modsOf,resetModsForTests} from '../lib/lucid-mods';
const [mine,rival]=CLUBS,stock={name:rival.name,short:rival.short,logo:rival.logo};
const player=PLAYERS.find(p=>p.team===mine.id)!,stockPlayer={name:player.name,handle:player.handle};
const mod=manifest('e-champion-manager',{
 clubs:{[rival.id]:{name:'Sample Mod Esports',short:'SME',crest:CREST,names:{'ko-KR':'샘플 모드 이스포츠'}}},
 people:{[player.id]:{name:'Alex Placeholder',short:'Placeholder'}},
});
const own=(s:any)=>s.players.find((p:any)=>p.id===player.id);
// 1. a career made without mods, with news that names the rival club
noPage();
let s:any=createCareer({club:mine.id,mode:'manager',manager:'Tester',national:null,sandbox:false,slot:1});
s.news=[{day:s.day,text:stock.name+' won the opening series.'}];
// 2. desktop launcher with the mod: catalog and career
fakePage('e-champion-manager',mod);resetModsForTests();
s=modGame(s);
check(nameOf(rival.id)==='Sample Mod Esports'&&CLUBS[1].logo===CREST&&CLUBS[1].short==='SME','catalog club renamed with the mod crest');
check(own(s).name==='Alex Placeholder'&&own(s).handle==='Placeholder','career player renamed (name and handle)');
check(PLAYERS.find(p=>p.id===player.id)!.name==='Alex Placeholder','catalog player renamed');
check(s.news[0].text.startsWith('Sample Mod Esports '),'text written with the stock club name follows the mod');
check(modText('Sample Mod Esports','ko-KR')==='샘플 모드 이스포츠','per-language names');
check(modsOf(s)[0]?.id==='sample-mod-fc'&&modsOf(s)[0]?.version==='1.0.0','the save records the mod (id + version)');
const before=JSON.stringify(s);check(JSON.stringify(modGame(s))===before,'applying again changes nothing');
check(validateSave(clone(s)),'the modded career passes save validation');
const saved=clone(s);
// 3. a new page without the mod (stock catalog) loads the save: stock data and a notice
const fresh=()=>{for(const c of CLUBS)if(c.id===rival.id)Object.assign(c,stock);const p=PLAYERS.find(x=>x.id===player.id)!;Object.assign(p,stockPlayer);};
fresh();fakePage('e-champion-manager');resetModsForTests();notices.length=0;
const plain:any=modGame(clone(saved));
check(nameOf(rival.id)===stock.name&&CLUBS[1].logo===stock.logo,'without the mod the stock club and crest are shown');
check(own(plain).name===stockPlayer.name&&own(plain).handle===stockPlayer.handle,'the stock player name comes back');
check(plain.news[0].text.startsWith(stock.name+' '),'text goes back to the stock club name');
check(!('lucidMods' in plain)&&notices.length===1&&notices[0].includes('Sample Mod Pack 1.0.0'),'the mod record is removed and a notice names the missing mod');
// 4. a new career started on a modded page remembers the stock values
fakePage('e-champion-manager',mod);resetModsForTests();modCatalog();
let s2:any=modGame(createCareer({club:mine.id,mode:'manager',manager:'Tester',national:null,sandbox:false,slot:2}));
check(own(s2).name==='Alex Placeholder'&&s2.lucidMods.original['person:'+player.id].name===stockPlayer.name,'a new career is modded and remembers the stock values');
fresh();fakePage('e-champion-manager');resetModsForTests();s2=modGame(s2);
check(own(s2).name===stockPlayer.name,'that career also falls back without the mod');
done('e-champion-manager');
