import names from './data/person-names.json';
export const PEOPLE_REVISION = '2026-09-30.2';
export function personHash(s:string){let n=2166136261;for(const c of s)n=Math.imul(n^c.charCodeAt(0),16777619);return n>>>0;}
export function personRandom(key:string){let n=personHash(key);return()=>{n=(Math.imul(n,1664525)+1013904223)>>>0;return n/4294967296;};}
const FLAGS:Record<string,string>={'🇬🇧':'ENG','🇫🇷':'FRA','🇮🇹':'ITA','🇩🇪':'GER','🇯🇵':'JPN','🇰🇷':'KOR','🇧🇷':'BRA','🇺🇸':'USA','🇪🇸':'ESP','🇦🇷':'ARG','🇳🇱':'NED','🇦🇺':'AUS','🇨🇦':'CAN','🇫🇮':'FIN','🇲🇽':'MEX','🇹🇭':'THA','🇨🇳':'CHN','🇦🇹':'AUT','🇳🇿':'NZL','🇲🇨':'MON'};
const COUNTRY_CODES:Record<string,string>={'REPUBLIC OF KOREA':'KOR',TWN:'TPE',NLD:'NED',DEU:'GER',PRI:'PUR',PHL:'PHI',KORS:'KOR',KOREA:'KOR',TAIWAN:'TPE','SOUTH KOREA':'KOR','UNITED STATES':'USA','UNITED STATES OF AMERICA':'USA','UNITED KINGDOM':'GBR',ENGLAND:'ENG',JAPAN:'JPN',CANADA:'CAN',AUSTRALIA:'AUS','DOMINICAN REPUBLIC':'DOM',VENEZUELA:'VEN',MEXICO:'MEX','PUERTO RICO':'PUR',NCA:'NIC',SBA:'SRB',CRM:'CMR',RDC:'COD',MTG:'MNE',RSA:'ZAF',KSA:'SAU',ZAM:'ZMB',VIE:'VNM',TAN:'TZA',HON:'HND',GUA:'GTM',MAS:'MYS',MYA:'MMR',CAM:'KHM',BAN:'BGD',NEP:'NPL',OMA:'OMN',SIN:'SGP',SOL:'SLB',TAH:'PYF',VAN:'VUT'};
export function countryCode(n:string){const upper=n.trim().toUpperCase();return FLAGS[n]??COUNTRY_CODES[upper]??upper;}
export function generatedName(nation:string,key:string,used?:Set<string>){
 const code=countryCode(nation),culture=(names.countries as Record<string,string>)[code]??'en';
 const [first,last,order]=(names.cultures as unknown as Record<string,[string[],string[],string]>)[culture];const rng=personRandom(key+':name');
 let name='';for(let attempt=0;attempt<256;attempt++){const a=first[Math.floor(rng()*first.length)],b=last[Math.floor(rng()*last.length)].replaceAll('-',' ');const extra=attempt>32?first[Math.floor(rng()*first.length)]:'';
 name=order==='family'?b+a+(extra||''):order==='family-spaced'?b+' '+a+(extra?' '+extra:''):order==='spanish'?a+' '+b+(extra?' '+last[Math.floor(rng()*last.length)]:''):a+(extra?' '+extra:'')+' '+b;
 if(!used?.has(name))break;}used?.add(name);return name;
}
/** Independent bucket roll: 89% 40–79, 10% 80–89, 1% 90–100. Environment affects only the ordinary bucket. */
export function generatedAbility(key:string,environment=50){const rng=personRandom(key+':ability'),tier=rng(),e=Math.max(0,Math.min(100,environment))/100;
 const potential=tier<.01?90+Math.floor(rng()*11):tier<.11?80+Math.floor(rng()*10):40+Math.min(39,Math.floor((rng()*.8+e*.2)*40));
 const rating=Math.min(potential,30+Math.floor(rng()*31));return {rating,potential,tier:potential>=90?'exceptional':potential>=80?'elite':'regular'};
}
export function youthAge(key:string,racing=false){return racing?18:12+personHash(key+':age')%4;}
export function skillProfile(key:string,overall:number,keys:string[],weights:Record<string,number|undefined>={}){const rng=personRandom(key+':skills');const offsets=keys.map(k=>(weights[k]??0)+(rng()-.5)*8);const avg=offsets.reduce((a,b)=>a+b,0)/keys.length;return Object.fromEntries(keys.map((k,i)=>[k,Math.max(1,Math.min(100,Math.round(overall+offsets[i]-avg)))]));}
export function retainedYouthIds<T extends {id:string;age:number;generated?:boolean}>(people:T[],year:number,racing=false){const generated=people.filter(p=>p.generated),eligible=generated.filter(p=>p.age-Math.max(0,year-2026)<=(racing?18:15)&&(racing?p.age-Math.max(0,year-2026)>=18:true));const count=Math.min(eligible.length,Math.round(generated.length*.2));return new Set(eligible.sort((a,b)=>personHash(a.id)-personHash(b.id)).slice(0,count).map(p=>p.id));}

export type PeopleAudit={revision:string;before:number;retained:number;removed:number;date:string};
export function normalizeGenerated(p:any,sport:'football'|'baseball'|'football-us'|'racing',year:number,environment=50,used?:Set<string>){
 if(!p.generated)return p;const id=String(p.id),nation=countryCode(p.nation||p.country||'USA'),a=generatedAbility(id,environment);p.name=generatedName(nation,id,used);p.age=youthAge(id,sport==='racing');p.potential=a.potential;
 if(sport==='football'){p.short=p.name;p.rating=a.rating;p.dob=(year-p.age)+'-01-01';p.abilityBasis='generated';p.abilityBase=a.rating;p.abilityRevision=PEOPLE_REVISION;p.abilitySource='국가별 생성 규칙 · 2026 개편';p.wage=Math.max(300,Math.round(a.rating*a.rating/4));p.value=Math.round((a.rating+a.potential)**2*55);const pos=p.pos||'CM';p.generatedSkills=skillProfile(id,a.rating,['pace','shooting','passing','defending','physical','goalkeeping'],pos==='GK'?{goalkeeping:15}:['CB','LB','RB','DF','DM'].includes(pos)?{defending:10,physical:5}:['ST','RW','LW','FW'].includes(pos)?{shooting:10,pace:5}:{passing:10});}
 if(sport==='baseball'){const keys=['contact','power','eye','speed','fielding','stuff','control','stamina'],pitcher=['SP','RP'].includes(p.pos),w=pitcher?{stuff:9,control:7,stamina:p.pos==='SP'?10:-4}:p.pos==='C'?{fielding:10,power:4}:['CF','SS','2B'].includes(p.pos)?{speed:8,fielding:7}:{power:8,contact:6};Object.assign(p,skillProfile(id,a.rating,keys,w));const weighted=()=>pitcher?p.stuff*.4+p.control*.35+p.stamina*.25:p.contact*.35+p.power*.25+p.eye*.2+p.fielding*.1+p.speed*.1;const delta=a.rating-weighted();for(const k of keys)p[k]=Math.max(1,Math.round(p[k]+delta));p.service=0;}
 if(sport==='football-us'){p.nation=nation;p.rating=a.rating;Object.assign(p,skillProfile(id,a.rating,['speed','power','skill'],['OT','OG','C','DL'].includes(p.pos)?{power:10}:['WR','RB','CB','S'].includes(p.pos)?{speed:10}:{skill:10}));p.skills={[p.pos]:100};}
 if(sport==='racing'){p.short=p.name.slice(0,3).toUpperCase();Object.assign(p,skillProfile(id,a.rating,['pace','qualifying','racecraft','tyreManagement','wet','consistency']));p.birthYear=year-18;}
 return p;
}
