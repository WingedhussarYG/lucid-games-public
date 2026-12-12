// The part of the 3D match view that lives in the main bundle: the viewer's choice (2D or 3D, camera, quality step),
// a WebGL check, and the dynamic import. three.js and the scene code are only downloaded when 3D is switched on.
export type MatchViewMode='2d'|'3d';
const KEY='lucid.gridiron3d.';
const read=(name:string)=>{try{return localStorage.getItem(KEY+name);}catch{return null;}};
const write=(name:string,value:string)=>{try{localStorage.setItem(KEY+name,value);}catch{/* storage can be unavailable */}};
export const match3dPrefs={
 view:():MatchViewMode=>read('view')==='3d'?'3d':'2d',
 setView:(mode:MatchViewMode)=>write('view',mode),
 camera:(fallback:string)=>read('camera')||fallback,
 setCamera:(name:string)=>write('camera',name),
 /** Quality step the last match ended on, so a slow device does not start at full detail every time. */
 tier:()=>Math.max(0,Math.min(2,Number(read('tier'))||0)),
 setTier:(tier:number)=>write('tier',String(tier)),
 /** Testing aids: 'keep' never gives the 3D view up however slow it draws; 'fixed' also keeps full quality. */
 keep:()=>read('debug')==='keep'||read('debug')==='fixed',
 fixed:()=>read('debug')==='fixed',
};
let supported:boolean|undefined;
export function webglSupported(){
 if(supported!==undefined)return supported;
 try{const canvas=document.createElement('canvas'),gl=canvas.getContext('webgl2')||canvas.getContext('webgl');supported=!!gl;(gl as WebGLRenderingContext|null)?.getExtension('WEBGL_lose_context')?.loseContext();}catch{supported=false;}
 return supported;
}
export const loadGridiron3D=()=>import('./gridiron/index');
