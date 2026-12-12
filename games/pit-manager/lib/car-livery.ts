// Car liveries: how each team's car is painted in the race views (3D cars and the 2D map tokens).
// A grid team uses a colour scheme laid out the way a modern grand-prix car is painted (zones for the nose,
// sidepods, engine cover, lower body, wings and pinstripes). A team the player founded uses the livery drawn in
// the team-creation editor (pattern, three car colours and the balance slider), so the race shows the same car
// as the editor preview. Colours only: no names, logos or sponsor marks.
import type {Team} from './types';
import type {TeamDesign} from './team-design';
import {teamDesign} from './racing-design';

/** Paint zones of one car. Waist heights are metres above the ground at the nose, the middle and the rear. */
export type CarScheme={
 base:string;
 /** Body below the waist line (lower chassis, sidepod flanks). */
 lower?:string;waist?:[number,number,number];
 /** Pinstripe along the waist line. */
 pin?:string;
 /** Nose forward of `noseTo` (metres from the car centre, front positive). */
 nose?:string;noseTo?:number;
 /** Sidepod tops and flanks. */
 pods?:string;
 /** Engine cover and shark fin. */
 cover?:string;
 /** Centre stripe along the top of the car, `spineWidth` metres wide. */
 spine?:string;spineWidth?:number;
 /** Band across the car between two x positions (e.g. around the cockpit). */
 band?:string;bandAt?:[number,number];
 /** Asymmetric livery: the left and right halves of the car in different colours. */
 left?:string;right?:string;
 /** Front wing flaps, front wing main plane, rear wing main plane, DRS flap, wing endplates. */
 fwing:string;fmain:string;rwing:string;rflap:string;endplate:string;
 halo:string;mirror:string;helmet:string;number:string;
};
export type CarLivery={key:string;scheme:CarScheme;design?:TeamDesign};

const CARBON='#1b1e22';
// The grid's base teams. Same zones and colours in both editions; the ids are this edition's.
const SCHEMES:Record<string,CarScheme>={
 // papaya with an anthracite lower body
 woking:{base:'#ff8000',lower:'#1d1f23',waist:[.18,.42,.36],nose:'#ff8000',pin:'#47c7fc',fwing:'#ff8000',fmain:CARBON,rwing:CARBON,rflap:'#ff8000',endplate:'#ff8000',halo:'#1d1f23',mirror:'#ff8000',helmet:'#ff8000',number:'#111316'},
 // silver over black with teal pinstripes
 brackley:{base:'#c5cbd2',lower:'#0f1113',waist:[.30,.55,.62],cover:'#c5cbd2',pin:'#00d7b6',spine:'#0f1113',spineWidth:.05,fwing:'#0f1113',fmain:CARBON,rwing:'#0f1113',rflap:'#00d7b6',endplate:'#0f1113',halo:'#0f1113',mirror:'#c5cbd2',helmet:'#c5cbd2',number:'#0f1113'},
 // red with a black lower body and white accents
 maranello:{base:'#dc0021',lower:'#151515',waist:[.16,.34,.30],pin:'#ffffff',fwing:'#dc0021',fmain:CARBON,rwing:'#dc0021',rflap:'#dc0021',endplate:'#dc0021',halo:'#dc0021',mirror:'#dc0021',helmet:'#ffd800',number:'#ffffff'},
 // matte navy with red on the sidepods and a yellow nose tip
 miltonkeynes:{base:'#1b2349',pods:'#1b2349',nose:'#ffcc00',noseTo:2.45,band:'#e1062c',bandAt:[-.05,-.55],lower:'#141a36',waist:[.18,.30,.30],pin:'#e1062c',fwing:'#1b2349',fmain:CARBON,rwing:'#1b2349',rflap:'#e1062c',endplate:'#e1062c',halo:'#1b2349',mirror:'#1b2349',helmet:'#1b2349',number:'#ffffff'},
 // white over royal blue with red accents
 faenza:{base:'#f3f5f8',lower:'#1d3fc9',waist:[.30,.52,.50],nose:'#f3f5f8',cover:'#f3f5f8',pin:'#e5002b',fwing:'#1d3fc9',fmain:CARBON,rwing:'#1d3fc9',rflap:'#f3f5f8',endplate:'#1d3fc9',halo:'#1d3fc9',mirror:'#f3f5f8',helmet:'#1d3fc9',number:'#1d3fc9'},
 // blue with a pink nose and engine cover
 enstone:{base:'#0c5fd3',nose:'#ff7ab8',noseTo:1.25,cover:'#ff7ab8',lower:'#0b1733',waist:[.16,.30,.28],pin:'#ffffff',fwing:'#ff7ab8',fmain:CARBON,rwing:'#0c5fd3',rflap:'#ff7ab8',endplate:'#0c5fd3',halo:'#0b1733',mirror:'#0c5fd3',helmet:'#ff7ab8',number:'#ffffff'},
 // white over black with red accents
 kannapolis:{base:'#f3f4f6',lower:'#141518',waist:[.26,.46,.48],pin:'#da291c',spine:'#da291c',spineWidth:.04,fwing:'#141518',fmain:CARBON,rwing:'#141518',rflap:'#da291c',endplate:'#da291c',halo:'#141518',mirror:'#f3f4f6',helmet:'#da291c',number:'#141518'},
 // titanium silver, black and a red band around the cockpit
 hinwil:{base:'#b9bec4',pods:'#141516',lower:'#141516',waist:[.18,.34,.36],band:'#f50537',bandAt:[.55,-.35],fwing:'#141516',fmain:CARBON,rwing:'#141516',rflap:'#b9bec4',endplate:'#f50537',halo:'#141516',mirror:'#b9bec4',helmet:'#f50537',number:'#141516'},
 // dark blue with a light-blue waist stripe
 grove:{base:'#06265e',lower:'#041736',waist:[.20,.36,.34],pin:'#00a3e0',nose:'#00a3e0',noseTo:2.40,spine:'#00a3e0',spineWidth:.03,fwing:'#06265e',fmain:CARBON,rwing:'#06265e',rflap:'#00a3e0',endplate:'#00a3e0',halo:'#06265e',mirror:'#06265e',helmet:'#00a3e0',number:'#ffffff'},
 // racing green with lime accents
 northants:{base:'#00665a',lower:'#0e1413',waist:[.16,.32,.30],pin:'#cedc00',spine:'#cedc00',spineWidth:.035,fwing:'#cedc00',fmain:CARBON,rwing:'#00665a',rflap:'#cedc00',endplate:'#00665a',halo:'#00665a',mirror:'#00665a',helmet:'#cedc00',number:'#ffffff'},
 // black and white halves with silver accents
 fishers:{base:'#111214',left:'#f2f3f4',right:'#111214',lower:'#111214',waist:[.14,.24,.24],pin:'#c9ced6',fwing:'#111214',fmain:CARBON,rwing:'#111214',rflap:'#c9ced6',endplate:'#f2f3f4',halo:'#111214',mirror:'#c9ced6',helmet:'#f2f3f4',number:'#c9ced6'},
};

const hex=/^#[0-9a-fA-F]{6}$/;
const safe=(c:string|undefined,fallback:string)=>c&&hex.test(c)?c:fallback;
function luminance(c:string){const n=parseInt(c.slice(1),16),f=(v:number)=>{v/=255;return v<=.03928?v/12.92:((v+.055)/1.055)**2.4;};return .2126*f(n>>16&255)+.7152*f(n>>8&255)+.0722*f(n&255);}
/** Black or white, whichever reads better on `c`. */
export const contrastOn=(c:string)=>luminance(c)>.34?'#111316':'#ffffff';

/** Zones for a livery drawn in the team-creation editor: the pattern itself covers the bodywork. */
export function designScheme(d:TeamDesign):CarScheme{
 const a=safe(d.carPrimary,'#2463eb'),b=safe(d.carSecondary,'#ffffff'),c=safe(d.carAccent??d.accent,b);
 return {base:a,fwing:b,fmain:CARBON,rwing:a,rflap:b,endplate:c,halo:a,mirror:a,helmet:c,number:hex.test(d.accent)&&d.accent.toLowerCase()!==a.toLowerCase()?d.accent:contrastOn(a)};
}
/** A team with neither a scheme nor a design (e.g. added by a later update): its team colour over a dark lower body. */
export function colourScheme(colour:string):CarScheme{
 const a=safe(colour,'#8894a4');
 return {base:a,lower:'#181b20',waist:[.18,.36,.34],pin:contrastOn(a)==='#ffffff'?'#ffffff':'#111316',fwing:a,fmain:CARBON,rwing:CARBON,rflap:a,endplate:a,halo:'#181b20',mirror:a,helmet:a,number:contrastOn(a)};
}

const byDesign=new WeakMap<TeamDesign,CarLivery>();
/** The livery a team's cars race in. A founded team (or any team with a livery design) uses its own design. */
export function carLivery(team:Pick<Team,'id'|'color'>,design?:TeamDesign):CarLivery{
 if(design){
  const known=byDesign.get(design);if(known)return known;
  const scheme=designScheme(design),made:CarLivery={key:'design:'+[design.livery,design.carPrimary,design.carSecondary,design.carAccent??design.accent,design.accent,design.liveryBalance??50].join(':'),scheme,design};
  byDesign.set(design,made);return made;
 }
 const scheme=SCHEMES[team.id];
 return scheme?{key:'team:'+team.id,scheme}:{key:'colour:'+team.color,scheme:colourScheme(team.color)};
}
/** Livery of a team in a game, including a founded team's saved design. */
export const teamLivery=(team:Team)=>carLivery(team,teamDesign(team));
