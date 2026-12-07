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


 'harbor-needlequay':{masts:3,beam:.82,depth:.15,castle:.06,rows:1,guns:5,wood:'#5a4330',stripe:'#7a5a3a'},
 'harbor-fallowbell':{masts:3,beam:1.0,depth:.2,castle:.24,rows:2,guns:7,wood:'#6b4128',trim:'#c69a52',stripe:'#d47a2a',ornament:true},
 'harbor-tin-lantern':{masts:3,beam:.9,depth:.15,castle:.07,rows:1,guns:9,wood:'#2a2826',stripe:'#9a3b2c'},
 'harbor-salt-inlet':{masts:2,beam:.7,depth:.12,rig:'gaff',castle:.03,rows:1,guns:3,wood:'#2b2f2c',stripe:'#c9b98f'},
 'harbor-reed-cabinet':{masts:3,beam:1.15,depth:.24,castle:.12,rows:2,guns:11,wood:'#2c2d2a',stripe:'#c8a45e'},
 'harbor-inlaid-kite':{masts:3,beam:1.18,depth:.26,castle:.24,rows:2,guns:11,wood:'#5a3a26',stripe:'#8a3a2a',trim:'#d5ac52',ornament:true},
 'harbor-glass-tally':{masts:2,beam:.72,depth:.15,rig:'lateen',castle:.16,rows:1,guns:5,oars:true,wood:'#2f4a37',sails:'#e2d6b6',trim:'#c9a24c',ornament:true},
 'harbor-moss-bank':{masts:3,beam:.9,depth:.16,castle:.08,rows:1,guns:9,oars:true,wood:'#3a2c24',stripe:'#8c3328'},
 'harbor-wrenclock':{masts:3,beam:.78,depth:.14,castle:.03,rows:0,guns:0,wood:'#161616',stripe:'#c9a54e'},
 'harbor-twelfth-dock':{masts:2,beam:.78,depth:.16,rig:'lateen',castle:.2,rows:1,guns:5,oars:true,wood:'#7a2a22',sails:'#e4d8bc',trim:'#d6af55',ornament:true},
 'legendary-copper-meridian':{masts:3,beam:1.0,depth:.18,castle:.1,rows:2,guns:9,wood:'#3a2a22',stripe:'#8e2a26'},
 'legendary-ivory-delta':{masts:3,beam:1.3,depth:.32,castle:.28,rows:3,guns:12,wood:'#5a3a26',stripe:'#8a2e26',trim:'#d3aa4b',ornament:true},
 'legendary-queen-annes-revenge':{masts:3,beam:1.05,depth:.2,rig:'square',castle:0.12,guns:10,rows:2,oars:false,torn:false,ornament:true,wood:'#3b2c22',sails:'#d9cfb4',trim:'#b8955a',stripe:'#2b2b2b'},
 'legendary-saffron-ferry':{masts:3,beam:1.08,depth:.22,castle:.12,rows:2,guns:10,wood:'#262422',stripe:'#7a2422'},
 'legendary-cedar-basin':{masts:3,beam:1.34,depth:.34,castle:.16,rows:3,guns:13,wood:'#2a2a28',stripe:'#b5683a',trim:'#d6b06a'},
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
