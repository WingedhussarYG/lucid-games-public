import type {Ship} from './naval';
import {shipModel} from './ship-model';
import {modernVisual} from './modern-designs';
// Shared dimensions for the visible hull and its collision capsule.
// Stable class-specific design parameters; upgrades never resize a ship.
const cache=new Map<string,ReturnType<typeof makeGeometry>>();
function makeGeometry(s:Ship){
 const design=modernVisual(s);if(design)return {length:design.length,beam:design.beam,width:design.length*design.beam/100,code:0,variation:0,freeboard:design.freeboard,bridgeX:design.bridgeX,bridgeHeight:design.bridgeHeight,funnels:design.funnels.length,forwardOnly:false,modern:true,carrier:!!design.carrier,sub:!!design.submarine,turrets:design.guns};
 const model=shipModel(s),modern=s.era==='modern',carrier=s.classId==='CV',sub=s.classId==='SS';
 let code=2166136261;for(const c of `${s.era}:${s.english}`)code=Math.imul(code^c.charCodeAt(0),16777619)>>>0;
 const variation=(code%17)/16,forwardOnly=['Nelson','Richelieu'].includes(s.english);
 const length=model.length*(.97+variation*.06),beam=model.beam*(.94+((code>>>8)%9)*.015);
 const freeboard=sub?1.4:carrier?6.5:modern?4.4:s.classId==='BB'?5.2:3.3;
 const bridgeX=sub?5+variation*7:carrier?-4+variation*17:forwardOnly?-12:8+variation*6;
 const bridgeHeight=sub?5+variation*3:carrier?10+variation*5:modern?9+s.tier*.2+variation*3:7+s.tier*.12+variation*3;
 const funnels=modern?(s.classId==='FF'?1:1+code%2):s.classId==='BB'?(s.tier<8?2:1):s.english==='Clemson'?4:2+code%2;
 return {length,beam,width:length*beam/100,code,variation,freeboard,bridgeX,bridgeHeight,funnels,forwardOnly,modern,carrier,sub,turrets:model.turrets};
}
export function shipGeometry(s:Ship){const key=`${s.designId||'legacy'}:${s.era}:${s.classId}:${s.english}:${s.tier}`;let g=cache.get(key);if(!g){g=makeGeometry(s);cache.set(key,g);}return g;}
export function hullDimensions(s:Ship){
 if(s.id.startsWith('raid-serpent-'))return {length:180,width:46};
 if(s.id.startsWith('raid-eltha-'))return {length:225,width:64};
 const g=shipGeometry(s);return {length:g.length,width:g.width};
}
