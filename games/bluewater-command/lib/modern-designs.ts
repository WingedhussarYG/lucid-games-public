import roster from './modern-roster.json';
import type {Ship,ClassId} from './naval';
import type {Turret} from './ship-model';

export const CATALOG_VERSION=2;
export type ModernRecord={id:string;designId:string;classId:ClassId;tier:number;name:string;english:string;nation:string;year:string;lengthM:number;beamM:number;cues:string;source?:string;configuration?:string};
export const MODERN_ROSTER=roster as ModernRecord[];
export type Launcher={x:number;y?:number;kind:'vls'|'rail'|'single'|'box'|'canister';count?:number};
export type ModernVisual={
 length:number;beam:number;freeboard:number;bridgeX:number;bridgeHeight:number;bridgeSpan:number;
 funnels:number[];mast:'lattice'|'pole'|'aegis'|'sphere'|'integrated'|'box'|'apar'|'mack'|'none';
 guns:Turret[];launchers:Launcher[];hangar:number;helipad:boolean;tumblehome?:boolean;
 carrier?:{ramp:boolean;angled:boolean;islands:number[];funnels:number;catapults:number;kiev?:boolean};
 submarine?:{sailLength:number;sailPlanes:boolean;bowPlanes:boolean;tail:'cross'|'x';pump?:boolean;vls?:number;pod?:boolean};
};
type Variant=Partial<ModernVisual>;
const gun=(x:number,barrels=1,size=3.2,y=0):Turret=>({x,y,barrels,size,facing:x<0?Math.PI:0});
const rail=(x:number,y=0):Launcher=>({x,y,kind:'rail'}),vls=(x:number,count=4):Launcher=>({x,kind:'vls',count}),box=(x:number,y=0,count=4):Launcher=>({x,y,kind:'box',count}),tubes=(x:number,y:number,count=4):Launcher=>({x,y,kind:'canister',count}),single=(x:number):Launcher=>({x,kind:'single'});
// Coordinates use bow +X, stern -X. These are representative selected fits,
// not a claim that every ship in a class carried the same refit. No random parts.
const variants:Record<string,Variant>={
 'DD-1':{guns:[gun(35),gun(-22),gun(-36)],funnels:[3,-11],mast:'lattice',launchers:[],hangar:0,helipad:false},
 'DD-2':{guns:[gun(35),gun(-25)],funnels:[2,-12],mast:'lattice',launchers:[rail(-39)],hangar:0,helipad:false},
 'DD-3':{guns:[gun(34,2,2.8),gun(-33,2,2.8)],funnels:[13,3,-9,-19],mast:'lattice',bridgeX:22,launchers:[rail(25),rail(-23)],hangar:0,helipad:false},
 'DD-4':{guns:[gun(36)],funnels:[-5],mast:'pole',launchers:[rail(25)],bridgeX:11,bridgeHeight:10,hangar:1},
 'DD-5':{guns:[gun(26),gun(-29)],funnels:[3,-11],mast:'lattice',launchers:[single(39)],hangar:0},
 'DD-6':{guns:[gun(36),gun(-31)],funnels:[2,-16],mast:'pole',launchers:[box(25)],hangar:2},
 'DD-7':{guns:[gun(36,2,4.1),gun(-36,2,4.1)],funnels:[-5],mast:'lattice',launchers:[tubes(21,-5),tubes(21,5),rail(27),rail(-24)],hangar:1,helipad:false,bridgeHeight:13},
 'DD-8':{guns:[gun(36),gun(25)],funnels:[1,-13],mast:'lattice',launchers:[tubes(15,-5,4),tubes(15,5,4),vls(-22)],hangar:2,bridgeX:12},
 'DD-9':{guns:[gun(36)],funnels:[-2,-13],mast:'pole',launchers:[vls(25,2),tubes(-6,-4),tubes(-6,4)],bridgeHeight:9},
 'DD-10':{guns:[gun(36)],funnels:[0,-14],mast:'pole',launchers:[vls(25,4),vls(-17,3),tubes(-8,-4),tubes(-8,4)],bridgeHeight:10},
 'DD-11':{mast:'aegis',funnels:[-2,-15],bridgeX:12,bridgeHeight:12,hangar:0,launchers:[vls(25,4),vls(-30,6)]},
 'DD-12':{guns:[gun(36,1,2.6,-2.5),gun(36,1,2.6,2.5)],mast:'sphere',bridgeX:11,bridgeHeight:12,launchers:[vls(25,4)],funnels:[-1,-15],hangar:1},
 'DD-13':{mast:'integrated',bridgeX:11,bridgeHeight:13,funnels:[-2,-15],launchers:[vls(26,4),vls(-22,5)],hangar:1},
 'DD-14':{mast:'sphere',bridgeX:10,bridgeHeight:16,funnels:[-4,-17],launchers:[vls(26,4)],hangar:1},
 'DD-15':{mast:'integrated',bridgeX:13,bridgeHeight:13,funnels:[-3,-15],launchers:[vls(27,4),vls(-21,4)],hangar:1},
 'DD-16':{mast:'aegis',bridgeHeight:14,bridgeSpan:.71,funnels:[-2,-15],launchers:[vls(26,6),vls(-23,6)],hangar:2},
 'DD-17':{mast:'aegis',bridgeHeight:11,bridgeX:12,funnels:[-4,-17],launchers:[vls(27,4),vls(-30,6)],hangar:0},
 'DD-18':{mast:'integrated',bridgeHeight:14,bridgeX:12,bridgeSpan:.70,funnels:[-4,-17],launchers:[vls(27,4),vls(-22,6)],hangar:2},
 'DD-19':{tumblehome:true,mast:'none',guns:[gun(34,1,4.4),gun(22,1,4.4)],bridgeX:-1,bridgeHeight:18,bridgeSpan:.78,funnels:[],launchers:[{...vls(19,6),y:-5.7},{...vls(19,6),y:5.7},{...vls(-26,4),y:-5.7},{...vls(-26,4),y:5.7}],hangar:2},
 'DD-20':{mast:'integrated',guns:[gun(36,1,3.8)],bridgeX:11,bridgeHeight:15,bridgeSpan:.76,funnels:[-5,-18],launchers:[vls(26,7),vls(-24,5)],hangar:2},
 'CA-1':{guns:[gun(36,2,3.2),gun(24,2,3.2),gun(-24,2,3.2),gun(-37,2,3.2),...[-1,1].flatMap(y=>[gun(12,2,2.4,y*5.1),gun(-13,2,2.4,y*5.1)])],mast:'lattice',funnels:[-3],launchers:[],hangar:0,helipad:false,bridgeX:14,bridgeHeight:11},
 'CA-2':{guns:[gun(34,2,4.3),gun(-35,2,4.3),gun(22,2,2.5),gun(-18,2,2.5,-5),gun(-18,2,2.5,5)],mast:'lattice',funnels:[1,-11],launchers:[],hangar:0,helipad:false},
 'CA-3':{guns:[gun(35,2,4),gun(21,2,4),gun(-23,2,4),gun(-37,2,4)],mast:'lattice',funnels:[2,-12],launchers:[],hangar:0,helipad:false,bridgeX:11},
 'CA-4':{guns:[gun(36),gun(25)],mast:'lattice',funnels:[-6],launchers:[rail(-34)],hangar:0,helipad:false},
 'CA-5':{guns:[gun(35,3,5),gun(20,3,5)],mast:'lattice',funnels:[-3],launchers:[rail(-23),rail(-37)],hangar:0,helipad:false,bridgeX:8},
 'CA-6':{guns:[gun(36,3,4.5),gun(23,3,4.5)],mast:'lattice',funnels:[0,-12],launchers:[rail(-36)],hangar:0,helipad:false},
 'CA-7':{guns:[gun(35,3,4.5)],mast:'lattice',bridgeHeight:15,bridgeX:16,bridgeSpan:.75,funnels:[-2,-15],launchers:[rail(-35)],hangar:0,helipad:false},
 'CA-8':{guns:[gun(-24,2,2.6,-5),gun(-24,2,2.6,5)],mast:'lattice',bridgeX:11,funnels:[-1,-13],launchers:[box(32,0,4),box(-35,0,4),rail(22)],hangar:0,helipad:false},
 'CA-9':{guns:[],mast:'mack',funnels:[10,-10],launchers:[rail(36),box(25),rail(-36)],hangar:0,helipad:false},
 'CA-10':{guns:[gun(-34)],mast:'mack',funnels:[7,-12],launchers:[rail(36)],hangar:0,helipad:false},
 'CA-11':{guns:[gun(-21,2,2.4,-4.5),gun(-21,2,2.4,4.5)],mast:'lattice',funnels:[1,-12],launchers:[tubes(16,-5),tubes(16,5),rail(31),rail(-28)],hangar:1},
 'CA-12':{guns:[gun(1,2,2.5,-5),gun(1,2,2.5,5)],mast:'lattice',bridgeHeight:15,funnels:[2,-13],launchers:[tubes(20,-5),tubes(20,5),rail(33),rail(-25)],hangar:1},
 'CA-13':{guns:[],mast:'mack',bridgeHeight:20,bridgeSpan:.68,bridgeX:14,funnels:[6,-14],launchers:[rail(35),rail(-36),rail(-4,-6),rail(-4,6)],hangar:0,helipad:false},
 'CA-14':{guns:[],mast:'lattice',bridgeX:11,bridgeHeight:13,funnels:[],launchers:[rail(35),box(24),rail(-35)],hangar:0,helipad:false},
 'CA-15':{guns:[gun(-7,1,3,-5),gun(-7,1,3,5)],mast:'box',bridgeX:10,bridgeHeight:22,bridgeSpan:.80,funnels:[],launchers:[rail(37),rail(26),rail(-35)],hangar:0,helipad:false},
 'CA-16':{guns:[gun(29),gun(-28)],mast:'lattice',bridgeHeight:13,funnels:[],launchers:[single(39),single(-39),box(20)],hangar:0,helipad:false},
 'CA-17':{guns:[gun(36),gun(-30)],mast:'lattice',bridgeHeight:14,funnels:[],launchers:[rail(24),rail(-19)],hangar:0},
 'CA-18':{guns:[gun(37,2,4.4)],mast:'lattice',bridgeHeight:15,funnels:[0,-14],launchers:[tubes(24,-5.4,8),tubes(24,5.4,8),vls(-22,6)],hangar:1},
 'CA-19':{guns:[gun(38),gun(-36)],mast:'aegis',bridgeHeight:16,bridgeSpan:.75,funnels:[1,-15],launchers:[rail(27),rail(-25)],hangar:2},
 'CA-20':{guns:[gun(-32,2,4.5)],mast:'lattice',bridgeHeight:21,bridgeX:6,bridgeSpan:.77,funnels:[-12],launchers:[vls(35,4),vls(22,7),vls(-22,3)],hangar:0},
 'FF-1':{guns:[gun(34,2,3.4)],mast:'lattice',bridgeHeight:9,funnels:[-1],launchers:[box(-26,0,3),box(-37,0,3)],hangar:0,helipad:false},
 'FF-2':{guns:[gun(34,2,3.4)],mast:'lattice',bridgeHeight:10,funnels:[-2],launchers:[],hangar:1},
 'FF-3':{guns:[gun(36)],mast:'mack',bridgeX:13,bridgeHeight:13,funnels:[0],launchers:[box(25)],hangar:1},
 'FF-4':{guns:[gun(35,1,2.7),gun(-33,1,2.7)],mast:'lattice',bridgeHeight:8,funnels:[2,-11],launchers:[tubes(-16,-4),tubes(-16,4)],hangar:0,helipad:false},
 'FF-5':{guns:[gun(-5,1,2.7)],mast:'lattice',bridgeX:18,bridgeHeight:12,funnels:[-13],launchers:[single(36)],hangar:2},
 'FF-6':{guns:[],mast:'pole',bridgeHeight:11,funnels:[-1],launchers:[box(35,0,4),box(24,0,6),box(-24,0,6)],hangar:1},
 'FF-7':{guns:[gun(35,1,3.6)],mast:'lattice',bridgeHeight:10,funnels:[-4],launchers:[box(25,0,8),tubes(-15,-4),tubes(-15,4)],hangar:2},
 'FF-8':{guns:[gun(36)],mast:'lattice',bridgeHeight:12,funnels:[-4],launchers:[vls(-24,2)],hangar:1},
 'FF-9':{guns:[gun(36,1,2.8)],mast:'lattice',bridgeHeight:12,funnels:[-3,-16],launchers:[vls(26,3),tubes(-10,-4),tubes(-10,4)],hangar:2},
 'FF-10':{guns:[gun(36)],mast:'integrated',bridgeX:12,bridgeHeight:10,funnels:[-9],launchers:[tubes(-5,-4),tubes(-5,4),box(-26,0,8)],hangar:1},
 'FF-11':{guns:[gun(36)],mast:'pole',bridgeHeight:12,funnels:[-7],launchers:[vls(26,4),tubes(-12,-4),tubes(-12,4)],hangar:1},
 'FF-12':{guns:[gun(36,1,2.8)],mast:'lattice',bridgeHeight:13,funnels:[-8],launchers:[vls(26,4),tubes(-2,-4),tubes(-2,4)],hangar:1},
 'FF-13':{guns:[gun(36)],mast:'integrated',bridgeHeight:11,funnels:[-9],launchers:[vls(26,2),tubes(-5,-4),tubes(-5,4)],hangar:1},
 'FF-14':{guns:[gun(36,1,3.6)],mast:'apar',bridgeHeight:14,funnels:[-14],launchers:[tubes(-4,-5),tubes(-4,5)],hangar:2},
 'FF-15':{guns:[gun(36,1,3.5)],mast:'integrated',bridgeHeight:16,bridgeSpan:.80,bridgeX:10,funnels:[-11],launchers:[tubes(-9,-4),tubes(-9,4)],hangar:1},
 'FF-16':{guns:[gun(36,1,3.5)],mast:'aegis',bridgeHeight:13,bridgeX:12,funnels:[-7],launchers:[vls(26,6),tubes(-14,-4),tubes(-14,4)],hangar:1},
 'FF-17':{guns:[gun(36,1,2.7),gun(25,1,2.7)],mast:'apar',bridgeHeight:15,funnels:[-10],launchers:[vls(-8,6)],hangar:1},
 'FF-18':{guns:[gun(36,1,3.5)],mast:'apar',bridgeHeight:16,funnels:[-3,-16],launchers:[vls(26,5),tubes(-8,-4),tubes(-8,4)],hangar:1},
 'FF-19':{guns:[gun(36,1,2.8)],mast:'integrated',bridgeHeight:14,bridgeSpan:.77,funnels:[-5,-17],launchers:[vls(26,4),tubes(-11,-5),tubes(-11,5)],hangar:1},
 'FF-20':{guns:[gun(36,1,3.8)],mast:'integrated',bridgeHeight:15,bridgeSpan:.72,funnels:[-8],launchers:[vls(27,5),vls(19,4)],hangar:1},
};
// Carrier rows: ramp, angled deck, island centres, funnels, catapults, aviation cruiser.
const carriers:[boolean,boolean,number[],number,number,boolean?][]=[
 [false,true,[1],1,2],[true,false,[2],2,0],[true,true,[4],1,0],[true,false,[3],2,0],[true,false,[2],1,0],
 [false,true,[8],2,0,true],[false,true,[1],1,2],[false,true,[1],1,2],[true,false,[0],2,0],[false,true,[-1],1,4],
 [false,true,[-3],1,4],[true,true,[6],1,0],[true,true,[7],1,0],[true,true,[5],1,0],[true,true,[2],2,0],
 [false,true,[16],0,2],[true,false,[15,-13],2,0],[false,true,[2],0,4],[false,true,[-3],0,4],[false,true,[-21],0,4],
];
// Submarine rows: sail centre/length/height, sail planes, bow planes, X tail,
// pump jet, VLS cells, stern sonar pod. No imaginary missiles on early SSNs.
const submarines:[number,number,number,boolean,boolean,boolean,boolean?,number?,boolean?][]=[
 [9,15,6,false,true,false],[12,11,9,true,false,false],[6,17,7,false,true,false],[17,12,10,true,false,false],
 [15,13,9,true,false,false],[13,15,11,true,false,false],[16,11,7,false,true,false],[10,12,7,true,false,false],
 [11,19,9,false,true,false],[16,12,9,true,false,false],[14,12,9,false,true,false],[10,18,10,false,true,false,false,0,true],
 [15,11,10,false,true,false],[11,12,8,true,false,true],[13,14,10,true,false,true],[13,17,8,false,true,false,true],
 [12,12,8,false,true,true,true],[14,12,8,false,true,false,true,12],[13,12,10,false,true,false,true],[14,17,8,false,true,false,false,8],
];
const visuals=new Map<string,ModernVisual>();
for(const r of MODERN_ROSTER){
 const v:ModernVisual={length:30+r.lengthM*.30,beam:r.beamM/r.lengthM*100,freeboard:3.8,bridgeX:12,bridgeHeight:11,bridgeSpan:.65,funnels:[-4],mast:'pole',guns:[gun(36)],launchers:[vls(25)],hangar:1,helipad:true,...variants[`${r.classId}-${r.tier}`]};
 if(r.classId==='CV'){
  const [ramp,angled,islands,funnels,catapults,kiev]=carriers[r.tier-1];
  Object.assign(v,{freeboard:5.8,bridgeX:islands[0],bridgeHeight:r.tier===18?17:12,bridgeSpan:.6,guns:[],launchers:[],funnels:[],mast:'none',hangar:0,helipad:false,carrier:{ramp,angled,islands,funnels,catapults,kiev}});
  if(kiev){v.guns=[gun(32,2,3,2.5)];v.launchers=[box(39,2.5),rail(23,2.5)];}
 }else if(r.classId==='SS'){
  const [x,len,h,sailPlanes,bowPlanes,xtail,pump,vlsCells,pod]=submarines[r.tier-1];
  Object.assign(v,{freeboard:1.1,bridgeX:x,bridgeHeight:h,guns:[],launchers:[],funnels:[],mast:'none',hangar:0,helipad:false,submarine:{sailLength:len,sailPlanes,bowPlanes,tail:xtail?'x':'cross',pump,vls:vlsCells,pod}});
 }
 visuals.set(r.designId,v);
}
const records=new Map(MODERN_ROSTER.map(r=>[r.id,r]));
export const modernRecord=(id:string)=>records.get(id);
// Old in-flight/replay snapshots have no designId and retain their original mesh
// and collision dimensions. Tier, custom boss name and upgrades cannot change a fit.
export const modernVisual=(ship:Ship)=>ship.era==='modern'&&ship.designId?visuals.get(ship.designId):undefined;
