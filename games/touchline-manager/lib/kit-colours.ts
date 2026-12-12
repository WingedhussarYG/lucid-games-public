// Kit colours for the 3D match view: each club's home / away (/ third) strip, a created club's chosen colours,
// and the clash rule that sends the visitors into their change strip when the two shirts look alike.
// The table holds colours only; clubs that are not in it get a strip built from their club colour.
import table from './data/kit-colours.json';

export type Kit={shirt:string;sleeves:string;shorts:string;socks:string;number:string};
export type TeamKits={home:Kit;away:Kit;third?:Kit};
export type KitChoice='home'|'away'|'third'|'plain';
/** Colours a club picked for itself (club creation or a special identity). */
export type KitDesign={primary:string;secondary:string;accent?:string};
type KitTeam={id:string;color?:string;foundation?:{design:KitDesign}};

const KITS=table as Record<string,string>;
const HEX=/^#?[0-9a-f]{6}$/i;
const norm=(css:string|undefined,fallback:string)=>css&&HEX.test(css)?'#'+css.replace('#','').toLowerCase():fallback;
const rgb=(css:string)=>[1,3,5].map(i=>parseInt(css.slice(i,i+2),16)/255);
/** Relative luminance (sRGB). */
export function luminance(css:string){const [r,g,b]=rgb(norm(css,'#808080')).map(c=>c<=.04045?c/12.92:((c+.055)/1.055)**2.4);return .2126*r+.7152*g+.0722*b;}
const lab=(css:string)=>{
 const [r,g,b]=rgb(norm(css,'#808080')).map(c=>c<=.04045?c/12.92:((c+.055)/1.055)**2.4);
 const f=(t:number)=>t>.008856?Math.cbrt(t):7.787*t+16/116;
 const x=f((r*.4124+g*.3576+b*.1805)/.95047),y=f(r*.2126+g*.7152+b*.0722),z=f((r*.0193+g*.1192+b*.9505)/1.08883);
 return [116*y-16,500*(x-y),200*(y-z)];
};
/** CIE76 colour difference: about 2 is just noticeable, under ~30 two shirts are easy to confuse at match distance. */
export function colourDistance(a:string,b:string){const p=lab(a),q=lab(b);return Math.hypot(p[0]-q[0],p[1]-q[1],p[2]-q[2]);}
export const CLASH_DISTANCE=32;
/** How alike two strips look: mostly the shirt, a little the shorts. */
export function kitDistance(a:Kit,b:Kit){return Math.min(colourDistance(a.shirt,b.shirt),colourDistance(a.shirt,b.shirt)*.8+colourDistance(a.shorts,b.shorts)*.2);}
export const readable=(css:string)=>luminance(css)>.4?'#14171c':'#ffffff';

function parse(spec:string):Kit{const [shirt,sleeves,shorts,socks,number]=spec.split(',').map(c=>'#'+c);return {shirt,sleeves,shorts,socks,number};}
function plain(shirt:string,second:string):Kit{
 const shorts=colourDistance(shirt,second)>20?second:shirt;
 return {shirt,sleeves:shirt,shorts,socks:shirt,number:readable(shirt)};
}
/** A strip in the other colour family: white for dark clubs, near-black for light ones. */
function change(main:string):Kit{const light=luminance(main)>.35,shirt=light?'#1d2430':'#f4f4f2';return {shirt,sleeves:shirt,shorts:light?'#1d2430':main,socks:shirt,number:light?'#ffffff':main};}
export function designKits(d:KitDesign):TeamKits{
 const primary=norm(d.primary,'#345e70'),secondary=norm(d.secondary,'#ffffff'),accent=norm(d.accent,readable(primary));
 const number=colourDistance(accent,primary)>35?accent:readable(primary),awayNumber=colourDistance(accent,secondary)>35?accent:readable(secondary);
 const home:Kit={shirt:primary,sleeves:primary,shorts:colourDistance(secondary,primary)>20?secondary:primary,socks:primary,number};
 const away:Kit={shirt:secondary,sleeves:secondary,shorts:primary,socks:secondary,number:awayNumber};
 return {home,away:colourDistance(primary,secondary)<CLASH_DISTANCE?change(primary):away};
}
// national sides: home shirt, shorts, socks / change shirt, shorts, socks (colours only)
const NATIONS:Record<string,string>={
 KORS:'c8102e 111111 c8102e|ffffff 111111 ffffff',JPN:'1c2f6e ffffff 1c2f6e|ffffff ffffff ffffff',ENG:'ffffff 14213d ffffff|c8102e c8102e c8102e',
 ESP:'c60b1e 14213d c60b1e|f2e6c8 f2e6c8 f2e6c8',GER:'ffffff 111111 ffffff|14213d 14213d 14213d',ITA:'1f5fb4 ffffff 1f5fb4|ffffff 1f5fb4 ffffff',
 FRA:'1c2f6e ffffff c8102e|ffffff 1c2f6e ffffff',BRA:'ffdc02 1f5fb4 ffffff|1f5fb4 ffffff 1f5fb4',ARG:'75aadb 111111 ffffff|1c2f6e 1c2f6e 1c2f6e',
 POR:'c8102e 0b5e2f c8102e|ffffff ffffff ffffff',NED:'f36c21 f36c21 f36c21|14213d 14213d 14213d',BEL:'c8102e c8102e c8102e|ffffff ffffff ffffff',
 URU:'5cbfeb 111111 111111|ffffff ffffff ffffff',CRO:'e0e0e0 ffffff 1f5fb4|1c2f6e 1c2f6e 1c2f6e',USA:'ffffff 14213d ffffff|14213d 14213d 14213d',
 MEX:'006847 ffffff c8102e|ffffff ffffff ffffff',DEN:'c8102e ffffff c8102e|ffffff ffffff ffffff',SUI:'c8102e ffffff c8102e|ffffff ffffff ffffff',
 SCO:'14213d ffffff 14213d|ffffff 14213d ffffff',WAL:'c8102e c8102e c8102e|ffffff ffffff ffffff',SWE:'fecc02 1f5fb4 fecc02|1f5fb4 1f5fb4 1f5fb4',
 NOR:'c8102e ffffff 14213d|ffffff 14213d ffffff',POL:'ffffff c8102e ffffff|c8102e c8102e c8102e',AUS:'fcd116 006847 fcd116|006847 006847 006847',
 KSA:'ffffff ffffff ffffff|006c35 006c35 006c35',COL:'fcd116 14213d ffffff|14213d 14213d 14213d',SEN:'ffffff ffffff ffffff|006b3f 006b3f 006b3f',
 MOR:'c1272d 006233 c1272d|ffffff ffffff ffffff',NGA:'008751 ffffff 008751|ffffff ffffff ffffff',EGY:'c8102e ffffff c8102e|ffffff 111111 ffffff',
 CHN:'c8102e c8102e c8102e|ffffff ffffff ffffff',IRN:'ffffff ffffff ffffff|c8102e c8102e c8102e',QAT:'8a1538 8a1538 8a1538|ffffff ffffff ffffff',
};
function nationKits(code:string):TeamKits|undefined{
 const spec=NATIONS[code];if(!spec)return undefined;
 const [home,away]=spec.split('|').map(k=>{const [shirt,shorts,socks]=k.split(' ').map(c=>'#'+c);return {shirt,sleeves:shirt,shorts,socks,number:readable(shirt)};});
 return {home,away};
}
/** Every strip a club owns, best first. A created club uses the colours chosen at creation; `special` is a fixed identity kit. */
export function teamKits(team:KitTeam|undefined,special?:KitDesign):TeamKits{
 if(team?.foundation?.design)return designKits(team.foundation.design);
 if(special)return designKits(special);
 const spec=team&&KITS[team.id];
 if(spec){const [home,away,third]=spec.split('|').map(parse);return {home,away:away||change(home.shirt),...(third?{third}:{})};}
 const nation=team?.id.startsWith('NT:')?nationKits(team.id.slice(3)):undefined;if(nation)return nation;
 const main=norm(team?.color,'#345e70');
 return {home:plain(main,luminance(main)>.5?'#1d2430':'#f2f2f2'),away:change(main)};
}
/** The strips worn in a match. The hosts wear their first strip; the visitors keep theirs unless it clashes, then
 *  change to the alternate (away, then third), and only when every strip clashes to a plain white / dark one. */
export function matchKits(home:TeamKits,away:TeamKits):{home:Kit;away:Kit;awayChoice:KitChoice}{
 const h=home.home;
 const options:[KitChoice,Kit][]=[['home',away.home],['away',away.away],...(away.third?[['third',away.third] as [KitChoice,Kit]]:[])];
 for(const [choice,kit] of options)if(kitDistance(h,kit)>=CLASH_DISTANCE)return {home:h,away:kit,awayChoice:choice};
 const fallback=change(h.shirt);
 return {home:h,away:fallback,awayChoice:'plain'};
}
