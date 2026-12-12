// Uniform colours for the 3D game view: home whites, road greys (or a club's coloured road top), caps and batting
// helmets in the club colour, and the clash rule that puts the visitors in their alternate top when the two
// jerseys look alike. The table holds colours only; clubs that are not in it are dressed from their club colour,
// and a created club from the colours chosen at its founding.
import table from './data/kit-colours.json';

export type Uniform={cap:string;helmet:string;jersey:string;pants:string;sleeves:string;socks:string;number:string};
export type TeamUniforms={home:Uniform;road:Uniform;alt?:Uniform};
export type UniformChoice='road'|'alt'|'plain';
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
export const ROAD_GREY='#8f949b';
const readable=(css:string)=>luminance(css)>.4?'#14171c':'#ffffff';
/** Lettering on a top: the club colour on whites and greys, white (or dark) on a coloured top. */
const lettering=(jersey:string,accent:string)=>colourDistance(jersey,accent)>40?accent:readable(jersey);

function dress(cap:string,accent:string,jersey:string,pants:string):Uniform{
 return {cap,helmet:cap,jersey,pants,sleeves:accent,socks:accent,number:lettering(jersey,accent)};
}
function fromTable(spec:string):TeamUniforms{
 const [cap,accent,home,homePants,road,roadPants,alt]=spec.split(',').map(c=>c?'#'+c:'');
 return {home:dress(cap,accent,home,homePants),road:dress(cap,accent,road,roadPants),...(alt?{alt:dress(cap,accent,alt,roadPants)}:{})};
}
export function designUniforms(d:KitDesign):TeamUniforms{
 const primary=norm(d.primary,'#345e70'),secondary=norm(d.secondary,'#ffffff'),accent=norm(d.accent,primary);
 // home whites (the second colour when it is light) trimmed in the first colour, the road top in the first colour
 const home=luminance(secondary)>.75?secondary:'#f4f4f2';
 return {home:{...dress(primary,primary,home,home),number:lettering(home,colourDistance(accent,home)>40?accent:primary)},road:{...dress(primary,primary,primary,ROAD_GREY),number:lettering(primary,secondary)},alt:dress(primary,primary,ROAD_GREY,ROAD_GREY)};
}
// national sides (WBC style): cap / trim colour and road top, keyed by nation code
const NATIONS:Record<string,string>={KOR:'0d2b6b,c8102e,1d3f8a',JPN:'0a1a3d,0a1a3d,0a1a3d',USA:'0a2240,c8102e,0a2240',TPE:'1c3e8d,1c3e8d,1c3e8d',
 DOM:'002d62,c8102e,002d62',VEN:'7a1f3d,7a1f3d,7a1f3d',MEX:'006847,006847,006847',PUR:'c8102e,0a2240,c8102e',CUB:'c8102e,0a2240,0a2240',
 NED:'f36c21,f36c21,f36c21',ITA:'1f5fb4,1f5fb4,1f5fb4',AUS:'006847,fcd116,006847',CAN:'c8102e,c8102e,c8102e'};
export function teamUniforms(team:KitTeam|undefined):TeamUniforms{
 if(team?.foundation?.design)return designUniforms(team.foundation.design);
 const spec=team&&KITS[team.id];if(spec)return fromTable(spec);
 const nation=team?.id.startsWith('NAT_')&&NATIONS[team.id.split('_').pop()||''];
 if(nation){const [cap,accent,road]=nation.split(',').map(c=>'#'+c);return {home:dress(cap,accent,'#f4f4f2','#f4f4f2'),road:dress(cap,accent,road,ROAD_GREY),alt:dress(cap,accent,ROAD_GREY,ROAD_GREY)};}
 const main=norm(team?.color,'#345e70');
 return {home:dress(main,main,'#f4f4f2','#f4f4f2'),road:dress(main,main,ROAD_GREY,ROAD_GREY),alt:dress(main,main,main,ROAD_GREY)};
}
/** Hosts wear their home uniform; visitors their road one, switching to the alternate top when the jerseys clash. */
export function matchUniforms(home:TeamUniforms,away:TeamUniforms):{home:Uniform;away:Uniform;awayChoice:UniformChoice}{
 const h=home.home;
 for(const [choice,u] of [['road',away.road],['alt',away.alt]] as [UniformChoice,Uniform|undefined][])
  if(u&&colourDistance(h.jersey,u.jersey)>=CLASH_DISTANCE)return {home:h,away:u,awayChoice:choice};
 const jersey=luminance(h.jersey)>.35?'#28303c':'#f4f4f2';
 return {home:h,away:{...away.road,jersey,number:readable(jersey)},awayChoice:'plain'};
}
