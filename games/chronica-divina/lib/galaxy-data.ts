import {systems,planets,lanes} from './cosmos';
import type {Locale} from './i18n/locales';

export type GalaxyKind='spiral'|'barred'|'elliptical'|'lenticular'|'irregular'|'ring'|'legacy';
export type Galaxy={version:1;seed:number;kind:GalaxyKind;systems:typeof systems;planets:typeof planets;lanes:number[][];centralGates:number[];extraGates:number[];startPlanet:number};
export type GalaxyContext={galaxy?:Galaxy};
// Old saves retain their exact geography. Never change a module-level map for
// the current player: different accounts and multiplayer rooms share a worker.
export const legacyGalaxy:Galaxy={version:1,seed:0,kind:'legacy',systems,planets,lanes,centralGates:[],extraGates:[48,144],startPlanet:0};
export function galaxyOf(s?:GalaxyContext){return s?.galaxy??legacyGalaxy;}
export function galaxyDistance(s:GalaxyContext|undefined,a:number,b:number){const stars=galaxyOf(s).systems;return Math.hypot(stars[a].x-stars[b].x,stars[a].y-stars[b].y)/7;}
export const galaxyKinds:GalaxyKind[]=['spiral','barred','elliptical','lenticular','irregular','ring'];
export const galaxyKindNames:Record<GalaxyKind,string>={spiral:'나선 은하',barred:'막대나선 은하',elliptical:'타원 은하',lenticular:'렌즈 은하',irregular:'불규칙 은하',ring:'고리 은하',legacy:'기존 은하'};
const roots=[['아스테르','Aster'],['벨로라','Velora'],['케르나','Cerna'],['델피스','Delphis'],['에리스','Eris'],['파로스','Pharos'],['갈레온','Galeon'],['헬리아','Helia'],['이리스','Iris'],['야누스','Janus'],['칼렌','Kalen'],['리리아','Lyria'],['메리온','Merion'],['네리스','Neris'],['오리엘','Oriel'],['페르사','Persa'],['퀘리온','Querion'],['리벤','Riven'],['셀레나','Selena'],['탈라스','Thalas'],['우렌','Uren'],['베스페르','Vesper'],['위리온','Wirion'],['제리아','Xeria'],['이레온','Yreon'],['제니스','Zenith'],['아르카','Arca'],['보레아','Borea'],['카이론','Cairon'],['드라비스','Dravis'],['에올라','Eola'],['프레나','Frena']];

const endings=[['',''],['라','ra'],['온','on'],['리스','ris'],['아르','ar'],['에아','ea'],['오르','or'],['움','um']];
// Korean and Latin spellings of every generated star name; maps stored in Korean show the Latin spelling in other languages.
export const starNamePairs:[string,string][]=roots.flatMap(([ko,en])=>endings.map(([suffix,latin])=>[ko+suffix,en+latin] as [string,string]));
// Shapes follow the morphological families described by NASA:
// https://science.nasa.gov/universe/galaxies/types/ . Coordinates are gameplay
// abstractions, not a simulation of real stellar density or astronomical scale.
export function generateGalaxy(seed:number,locale:Locale='ko',forcedKind?:Exclude<GalaxyKind,'legacy'>):Galaxy{
 let value=seed>>>0;const random=()=>{value=(Math.imul(value,1664525)+1013904223)>>>0;return value/4294967296;};
 const shuffle=<T,>(a:T[])=>{for(let i=a.length-1;i>0;i--){const j=Math.floor(random()*(i+1));[a[i],a[j]]=[a[j],a[i]];}return a;};
 const kind=forcedKind??galaxyKinds[Math.floor(random()*galaxyKinds.length)] as Exclude<GalaxyKind,'legacy'>;
 const rotation=random()*Math.PI*2,arms=2+Math.floor(random()*3),flatten=.64+random()*.3;
 const positions:{x:number;y:number}[]=[];
 const orient=(x:number,y:number)=>({x:500+(x*Math.cos(rotation)-y*Math.sin(rotation))*440,y:365+(x*Math.sin(rotation)+y*Math.cos(rotation))*310});
 const candidate=(i:number)=>{
  // Every form has a core, intermediate region and outskirts. Uniform random
// capital selection is independent of these regions and of the system IDs.
  const band=i%8,r=band===0?.04+random()*.18:band<=3?.25+random()*.35:.61+random()*.35;
  let a=random()*Math.PI*2,x:number,y:number;
  if(kind==='spiral'||kind==='barred'){
   a=Math.floor(random()*arms)*Math.PI*2/arms+r*3.8+(random()-.5)*.65;
   x=Math.cos(a)*r;y=Math.sin(a)*r;
   if(kind==='barred'&&i%4===0){x=(random()-.5)*1.05;y=(random()-.5)*.14;}
  }else if(kind==='elliptical'||kind==='lenticular'){
   x=Math.cos(a)*r;y=Math.sin(a)*r*(kind==='lenticular'?.43:flatten);
  }else if(kind==='ring'){
   const radius=band===0?r:.65+random()*.28;x=Math.cos(a)*radius;y=Math.sin(a)*radius;
  }else{
   const clump=i%3,cx=[-.43,.34,.12][clump],cy=[-.2,-.28,.43][clump];
   x=band===0?Math.cos(a)*r:cx+Math.cos(a)*random()*.48;
   y=band===0?Math.sin(a)*r:cy+Math.sin(a)*random()*.48;
  }
  const norm=Math.max(1,Math.hypot(x,y)/.96);return orient(x/norm,y/norm);
 };
 for(let i=0;i<64;i++){
  let p=candidate(i),tries=0;
  while(positions.some(q=>Math.hypot(p.x-q.x,p.y-q.y)<29)&&tries++<400)p=candidate(i);
  positions.push({x:Math.round(p.x),y:Math.round(p.y)});
 }
 // Permute coordinates as well as names; low IDs never imply the core.
 shuffle(positions);
 const names=shuffle(roots.flatMap(([ko,en])=>endings.map(([suffix,latin])=>[ko+suffix,en+latin]))).slice(0,64);
 const generatedSystems=positions.map((p,id)=>({id,...p,name:names[id][locale==='ko'?0:1],sector:(p.y>=365?2:0)+(p.x>=500?1:0),spectral:['G2 V','F5 IV','K3 V','A0 V','M2 III'][Math.floor(random()*5)]}));
 const biomes=shuffle(Array.from({length:192},(_,i)=>i%15));
 const generatedPlanets=generatedSystems.flatMap(st=>Array.from({length:3},(_,n)=>({id:st.id*3+n,system:st.id,name:`${st.name} ${['I','II','III'][n]}`,biome:biomes[st.id*3+n],population:Math.round((.8+random()*8)*10)/10})));
 const distance=(a:number,b:number)=>Math.hypot(generatedSystems[a].x-generatedSystems[b].x,generatedSystems[a].y-generatedSystems[b].y);
 const edges=new Map<string,number[]>(),add=(a:number,b:number)=>edges.set([a,b].sort((a,b)=>a-b).join(':'),[a,b]);
 // A spanning tree plus local links provides a connected visible network.
 const visited=new Set([0]);while(visited.size<64){let best=[0,0],d=Infinity;for(const a of visited)for(let b=0;b<64;b++)if(!visited.has(b)&&distance(a,b)<d){best=[a,b];d=distance(a,b);}// Bridge sparse pockets with a nearby system inside the starter range.
 // This moves geometry, rather than granting invisible unlimited-range travel.
 if(d>84){const a=generatedSystems[best[0]],b=generatedSystems[best[1]],ratio=84/d;b.x=Math.round(a.x+(b.x-a.x)*ratio);b.y=Math.round(a.y+(b.y-a.y)*ratio);}add(best[0],best[1]);visited.add(best[1]);}
 for(let a=0;a<64;a++)for(const b of generatedSystems.filter(s=>s.id!==a).sort((x,y)=>distance(a,x.id)-distance(a,y.id)).slice(0,3))add(a,b.id);
 const core=[...generatedSystems].sort((a,b)=>Math.hypot(a.x-500,a.y-365)-Math.hypot(b.x-500,b.y-365))[0].id;
 const centralGates=[core*3,core*3+1,core*3+2];
 const extraGates=shuffle(generatedPlanets.filter(p=>p.system!==core).map(p=>p.id)).slice(0,4+Math.floor(random()*5));
 return {version:1,seed:seed>>>0,kind,systems:generatedSystems,planets:generatedPlanets,lanes:[...edges.values()],centralGates,extraGates,startPlanet:Math.floor(random()*64)*3};
}
