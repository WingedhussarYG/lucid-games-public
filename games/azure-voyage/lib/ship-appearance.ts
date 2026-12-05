import {hullDesignId,hullArt,type Hull} from './ships.ts';
export type ShipAppearance={beam:number;depth:number;masts:number;rig:'square'|'lateen'|'gaff'|'junk'|'longship'|'elven';guns:number;rows:number;castle:number;wood:string;sails:string;trim:string;stripe:string;oars:boolean;ornament:boolean;torn:boolean};
type Design=Partial<ShipAppearance>;
// Visual identities, independent of grades, prices and combat statistics.
export const namedShipAppearance:Record<string,Design>={
 'renowned-golden-hind':{masts:3,beam:.94,castle:.22,rows:1,guns:5,wood:'#6b4128',trim:'#bf9f57',stripe:'#854a3b'},

 'renowned-mary-rose':{masts:4,beam:1.22,depth:.23,castle:.28,rows:2,guns:6,wood:'#77492d',trim:'#ad7244',stripe:'#8b3931'},



 'renowned-constitution':{masts:3,beam:.93,castle:.075,rows:1,guns:11,wood:'#242a28',stripe:'#e7e0cd',trim:'#c6b18b'},
 'renowned-indefatigable':{masts:3,beam:1.04,castle:.05,rows:1,guns:12,wood:'#35312a',stripe:'#c6a868'},
 'renowned-vasa':{masts:3,beam:1.04,depth:.24,castle:.27,rows:2,guns:9,wood:'#713b2c',stripe:'#9e3831',trim:'#d1a553',ornament:true},



 'renowned-royal-sovereign':{masts:3,beam:1.25,depth:.31,castle:.17,rows:3,guns:12,wood:'#272b2b',stripe:'#d4ae67',trim:'#ceae68',ornament:true},

 'renowned-victory':{masts:3,beam:1.28,depth:.30,castle:.15,rows:3,guns:13,wood:'#292b26',stripe:'#c6a16a',trim:'#d6bb80'},
 'renowned-soleil-royal':{masts:3,beam:1.32,depth:.32,castle:.28,rows:3,guns:12,wood:'#4d3529',stripe:'#2c557e',trim:'#d3aa4b',ornament:true},
 'renowned-santisima-trinidad':{masts:3,beam:1.46,depth:.38,castle:.18,rows:4,guns:13,wood:'#722e27',stripe:'#e3cbb1',trim:'#aa894c'},
 'renowned-sovereign-of-the-seas':{masts:3,beam:1.27,depth:.33,castle:.30,rows:3,guns:11,wood:'#493723',stripe:'#8d713c',trim:'#dfb64c',ornament:true},


 'harbor-needlequay':{masts:1,beam:0.79,depth:.17,rig:'gaff',castle:0.02,guns:4,rows:1,oars:true,torn:false,ornament:false,wood:'#654737',sails:'#a3beba',trim:'#d2bc8d',stripe:'#397b80'},
 'harbor-fallowbell':{masts:2,beam:0.87,depth:.17,rig:'lateen',castle:0.07,guns:5,rows:2,oars:false,torn:false,ornament:false,wood:'#654737',sails:'#e4b782',trim:'#d2bc8d',stripe:'#397b80'},
 'harbor-tin-lantern':{masts:3,beam:0.95,depth:.17,rig:'junk',castle:0.12,guns:6,rows:1,oars:false,torn:false,ornament:false,wood:'#654737',sails:'#7f9ab7',trim:'#d2bc8d',stripe:'#397b80'},
 'harbor-salt-inlet':{masts:1,beam:1.03,depth:.17,rig:'square',castle:0.17,guns:7,rows:2,oars:false,torn:false,ornament:false,wood:'#654737',sails:'#d3a0a7',trim:'#d2bc8d',stripe:'#397b80'},
 'harbor-reed-cabinet':{masts:2,beam:1.11,depth:.17,rig:'gaff',castle:0.02,guns:8,rows:1,oars:true,torn:false,ornament:false,wood:'#654737',sails:'#bcb680',trim:'#d2bc8d',stripe:'#397b80'},
 'harbor-inlaid-kite':{masts:3,beam:1.19,depth:.17,rig:'gaff',castle:0.07,guns:9,rows:2,oars:false,torn:false,ornament:false,wood:'#654737',sails:'#a3beba',trim:'#d2bc8d',stripe:'#397b80'},
 'harbor-glass-tally':{masts:1,beam:0.79,depth:.17,rig:'lateen',castle:0.12,guns:10,rows:1,oars:false,torn:false,ornament:false,wood:'#654737',sails:'#e4b782',trim:'#d2bc8d',stripe:'#397b80'},
 'harbor-moss-bank':{masts:2,beam:0.87,depth:.17,rig:'junk',castle:0.17,guns:11,rows:2,oars:false,torn:false,ornament:false,wood:'#654737',sails:'#7f9ab7',trim:'#d2bc8d',stripe:'#397b80'},
 'harbor-wrenclock':{masts:3,beam:0.95,depth:.17,rig:'square',castle:0.02,guns:4,rows:1,oars:true,torn:false,ornament:false,wood:'#654737',sails:'#d3a0a7',trim:'#d2bc8d',stripe:'#397b80'},
 'harbor-twelfth-dock':{masts:1,beam:1.03,depth:.17,rig:'gaff',castle:0.07,guns:5,rows:2,oars:false,torn:false,ornament:false,wood:'#654737',sails:'#bcb680',trim:'#d2bc8d',stripe:'#397b80'},
 'legendary-copper-meridian':{masts:2,beam:1.11,depth:.17,rig:'gaff',castle:0.12,guns:6,rows:1,oars:false,torn:false,ornament:false,wood:'#654737',sails:'#a3beba',trim:'#d2bc8d',stripe:'#397b80'},
 'legendary-ivory-delta':{masts:3,beam:1.19,depth:.17,rig:'lateen',castle:0.17,guns:7,rows:2,oars:false,torn:false,ornament:false,wood:'#654737',sails:'#e4b782',trim:'#d2bc8d',stripe:'#397b80'},
 'legendary-queen-annes-revenge':{masts:3,beam:1.05,depth:.2,rig:'square',castle:0.12,guns:10,rows:2,oars:false,torn:false,ornament:true,wood:'#3b2c22',sails:'#d9cfb4',trim:'#b8955a',stripe:'#2b2b2b'},
 'legendary-saffron-ferry':{masts:2,beam:0.87,depth:.17,rig:'square',castle:0.07,guns:9,rows:2,oars:false,torn:false,ornament:false,wood:'#654737',sails:'#d3a0a7',trim:'#d2bc8d',stripe:'#397b80'},
 'legendary-cedar-basin':{masts:3,beam:0.95,depth:.17,rig:'gaff',castle:0.12,guns:10,rows:1,oars:false,torn:false,ornament:false,wood:'#654737',sails:'#bcb680',trim:'#d2bc8d',stripe:'#397b80'},
 'boss-teach':{masts:3,beam:1.07,depth:.22,rows:2,guns:8,castle:.18,wood:'#4c3329',stripe:'#9e7650',sails:'#c7b991'},
 'boss-tew':{masts:1,beam:.80,depth:.14,rig:'gaff',rows:1,guns:4,castle:.055,wood:'#704b30',stripe:'#afa082'},
 'boss-hornigold':{masts:2,beam:.84,rig:'gaff',rows:1,guns:5,castle:.09,wood:'#443b2e',stripe:'#878662'},
 'boss-bellamy':{masts:3,beam:1.15,rows:2,guns:8,castle:.15,wood:'#754728',stripe:'#dbb776',sails:'#d4c59b'},
 'boss-vane':{masts:2,beam:.78,rig:'gaff',rows:1,guns:6,castle:.08,wood:'#43332e',sails:'#b6b29c',stripe:'#a34636'},
 'boss-flint':{masts:3,beam:1.18,rows:2,guns:10,castle:.22,wood:'#302c2a',stripe:'#9d8351',sails:'#afa483',ornament:true},
 'boss-jones':{masts:3,beam:1.12,rows:2,guns:8,castle:.22,wood:'#3e5b4f',sails:'#a1afa0',stripe:'#576f5c',torn:true},
 'boss-hayreddin':{masts:3,beam:.71,depth:.15,rig:'lateen',rows:1,guns:5,castle:.16,oars:true,wood:'#613d28',sails:'#cda45c',trim:'#cbaa58'},
 'boss-wangzhi':{masts:4,beam:1.32,depth:.25,rig:'junk',rows:2,guns:9,castle:.24,wood:'#684328',sails:'#ab8651',stripe:'#994437'},
 'boss-gildong':{masts:2,beam:1.35,depth:.24,rig:'junk',rows:2,guns:9,castle:.24,oars:true,wood:'#6b4929',sails:'#d3b26d',trim:'#c7a44c',stripe:'#547365',ornament:true},
};
export function shipAppearance(hull:Hull):ShipAppearance{
 const id=hullDesignId(hull.id),art=hullArt(hull),east=art.category==='east'||hull.buildRegion==='동아시아',galley=/galley|galleass|xebec/.test(id),turtle=id.includes('turtle');
 const base:ShipAppearance={beam:turtle?1.30:east?1.18:galley?.75:1,depth:.14+Math.min(10,hull.tier)*.009,masts:turtle?2:hull.tier<3?1:hull.tier<7?2:3,rig:east?'junk':galley?'lateen':/cutter|schooner|felucca/.test(id)?'gaff':'square',guns:Math.min(12,3+hull.tier),rows:hull.tier>=10?3:hull.tier>=8?2:1,castle:east?.17:hull.tier>=8?.16:.10,wood:east?'#795231':'#70462d',sails:east?'#c3a367':'#e6dcc0',trim:'#bc955c',stripe:'#b79d6b',oars:galley||turtle||id.includes('panokseon'),ornament:false,torn:false};
 return {...base,...namedShipAppearance[id]};
}
