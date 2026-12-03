import {hash,type Game,type Player,type Team} from './game';
import {ruleFor} from './competition-rules';

export type FreeAgency={since:string;league:string;deadline:string;previousClub?:string;lastWage:number};
export const primeEnd=(p:Player)=>p.pos==='GK'?32:['CB','DM'].includes(p.pos)?30:28;
export const veteranAge=(p:Player)=>p.pos==='GK'?38:35;
export const retirementAge=(p:Player)=>veteranAge(p)+hash(p.id+':retire')%6;
export const playingClub=(t:Team)=>!t.inactive&&!['FREE','INT-POOL','kd-351474c4'].includes(t.id)&&!t.id.startsWith('NT:')&&t.league!=='international';
export function offeredWage(p:Player){
 const prior=p.freeAgency?.lastWage||p.wage||Math.round(Math.max(12,p.rating-35)**2*16);
 const afterPeak=Math.max(0,p.age-primeEnd(p));
 const ratio=afterPeak?Math.max(.53,.99-.046*afterPeak):1.12;
 return Math.max(300,Math.round(prior*ratio));
}
export function contractWage(p:Player){
 return p.teamId==='FREE'||p.age>primeEnd(p)?offeredWage(p):Math.ceil(p.wage*1.1);
}
export function marketDeadline(day:string,league:string){
 const year=Number(day.slice(0,4));
 // Every opportunity ends with the current or next registration window of the player's last league.
 const dates=ruleFor(league).windows.flatMap(([,end])=>[year,year+1].map(y=>y+'-'+end));
 return dates.filter(end=>end>=day).sort()[0];
}
export function freeAgencyAt(g:Game,p:Player,since:string,previousClub?:string):FreeAgency{
 const previousPlayer=g.thames?.original.players.find(v=>v.id===p.id);
 const former=previousClub||previousPlayer?.teamId||g.transfers.find(x=>x.player===p.name&&x.to==='FREE')?.from;
 const countries:Record<string,string>={KORS:'kor',KOR:'kor',JPN:'jpn',GER:'ger',DEU:'ger',ENG:'eng',ESP:'esp',ITA:'ita',FRA:'fra',BRA:'bra',ARG:'arg',USA:'usa',NED:'ned',POR:'por',AUS:'aus',SCO:'sco'};
 const country=countries[p.nation]||p.nation.toLowerCase();
 const league=g.teams.find(t=>t.id===former)?.league||g.leagues.find(l=>l.id===country+'.1')?.id||g.teams.find(t=>t.id===g.teamId)?.league||g.leagues[0]?.id||'eng.1';
 return {since,league,deadline:marketDeadline(since,league),previousClub:former,lastWage:p.wage||previousPlayer?.wage||0};
}
