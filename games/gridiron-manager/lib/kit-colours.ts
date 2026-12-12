// Uniform colours for the 3D match view: helmet, jersey, pants and numbers for each club's dark (home) and white
// (road) uniform, a created club's chosen colours, and the clash rule: the hosts pick their uniform, and when the
// visitors' road whites look like it (a club that wears white at home) the visitors change into their colour jersey.
// The table holds colours only; clubs not in it are dressed from their club colour.
import table from './data/kit-colours.json';

export type Uniform={helmet:string;jersey:string;pants:string;socks:string;number:string;team:string};
export type TeamUniforms={home:Uniform;away:Uniform};
export type UniformChoice='away'|'home'|'plain';
export type KitDesign={primary:string;secondary:string;accent?:string};
type KitTeam={id:string;color?:string;foundation?:{design:KitDesign}};

const KITS=table as Record<string,string>;
const HEX=/^#?[0-9a-f]{6}$/i;
const norm=(css:string|undefined,fallback:string)=>css&&HEX.test(css)?'#'+css.replace('#','').toLowerCase():fallback;
const rgb=(css:string)=>[1,3,5].map(i=>parseInt(css.slice(i,i+2),16)/255).map(c=>c<=.04045?c/12.92:((c+.055)/1.055)**2.4);
export function luminance(css:string){const [r,g,b]=rgb(norm(css,'#808080'));return .2126*r+.7152*g+.0722*b;}
const lab=(css:string)=>{
 const [r,g,b]=rgb(norm(css,'#808080')),f=(t:number)=>t>.008856?Math.cbrt(t):7.787*t+16/116;
 const x=f((r*.4124+g*.3576+b*.1805)/.95047),y=f(r*.2126+g*.7152+b*.0722),z=f((r*.0193+g*.1192+b*.9505)/1.08883);
 return [116*y-16,500*(x-y),200*(y-z)];
};
/** CIE76 colour difference; under CLASH_DISTANCE two jerseys are easy to confuse on the field. */
export function colourDistance(a:string,b:string){const p=lab(a),q=lab(b);return Math.hypot(p[0]-q[0],p[1]-q[1],p[2]-q[2]);}
export const CLASH_DISTANCE=32;
const WHITE='#f4f4f2';
const readable=(css:string)=>luminance(css)>.4?'#14171c':'#ffffff';
const numberOn=(jersey:string,wanted:string)=>colourDistance(jersey,wanted)>40?wanted:readable(jersey);

function fromTable(spec:string,team:string):TeamUniforms{
 const [helmet,hj,hp,hn,aj,ap,an]=spec.split(',').map(c=>'#'+c);
 // socks follow the dark jersey (or the club colour on a white home jersey)
 const sock=luminance(hj)>.7?team:hj;
 return {home:{helmet,jersey:hj,pants:hp,socks:sock,number:numberOn(hj,hn),team},away:{helmet,jersey:aj,pants:ap,socks:luminance(aj)>.7?sock:aj,number:numberOn(aj,an),team}};
}
export function designUniforms(d:KitDesign):TeamUniforms{
 const primary=norm(d.primary,'#345e70'),secondary=norm(d.secondary,'#ffffff'),accent=norm(d.accent,secondary);
 // helmet and dark jersey in the first colour, pants in the second, numbers in the accent (whichever reads)
 const pants=colourDistance(secondary,primary)>20?secondary:WHITE;
 return {home:{helmet:primary,jersey:primary,pants,socks:primary,number:numberOn(primary,colourDistance(accent,primary)>40?accent:secondary),team:primary},
  away:{helmet:primary,jersey:WHITE,pants,socks:primary,number:numberOn(WHITE,primary),team:primary}};
}
export function teamUniforms(team:KitTeam|undefined):TeamUniforms{
 if(team?.foundation?.design)return designUniforms(team.foundation.design);
 const main=norm(team?.color,'#345e70'),spec=team&&KITS[team.id];
 if(spec)return fromTable(spec,main);
 const pants=luminance(main)>.5?'#1d2430':WHITE;
 return {home:{helmet:main,jersey:main,pants,socks:main,number:readable(main),team:main},away:{helmet:main,jersey:WHITE,pants,socks:main,number:numberOn(WHITE,main),team:main}};
}
/** Hosts wear their home uniform (normally dark); visitors their road whites, or their dark jersey when those clash. */
export function matchUniforms(home:TeamUniforms,away:TeamUniforms):{home:Uniform;away:Uniform;awayChoice:UniformChoice}{
 const h=home.home;
 for(const [choice,u] of [['away',away.away],['home',away.home]] as [UniformChoice,Uniform][])
  if(colourDistance(h.jersey,u.jersey)>=CLASH_DISTANCE)return {home:h,away:u,awayChoice:choice};
 const jersey=luminance(h.jersey)>.35?'#1d2430':WHITE;
 return {home:h,away:{...away.away,jersey,number:readable(jersey)},awayChoice:'plain'};
}
