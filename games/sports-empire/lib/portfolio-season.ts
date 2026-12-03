import type {NativeClub,State} from './empire-game';
import {footballDate} from './football-rules';
import {standingFact,tableFacts,type RankEvent,type StandingFact} from './standing-math';

type Entrant={id:string;name:string;strength:number};
type GameResult={home:string;away:string;winner:string};
type WeekResult={matches:GameResult[];order?:string[]};
export type PortfolioSeason={
 key:string;label:string;start:number;year:number;members:Entrant[];sport:NativeClub['sport'];
 regular:number;playoff:boolean;weeks:Record<number,WeekResult>;final?:string;semi?:string[];
 facts:StandingFact[];
};

function pairs(members:Entrant[],round:number):[string,string][]{
 const ids=members.map(c=>c.id);
 if(ids.length%2)ids.push('');
 const other=ids.slice(1),rotation=(round-1)%other.length;
 const order=[ids[0],...other.slice(rotation),...other.slice(0,rotation)];
 const out:[string,string][]=[];
 for(let i=0;i<order.length/2;i++){
  const a=order[i],b=order[order.length-1-i];
  if(a&&b)out.push(round%2?[a,b]:[b,a]);
 }
 return out;
}
const racingPoints=[25,18,15,12,10,8,6,4,2,1];
function scorebook(p:PortfolioSeason){
 const scores=new Map(p.members.map(c=>[c.id,0]));
 const events:RankEvent[]=[];
 for(let n=1;n<=p.regular;n++){
  const date=footballDate(p.start+n-1),r=p.weeks[n];
  if(p.sport==='racing'){
   const entrants=p.members.map(c=>c.id),earned=r?.order&&entrants.map(id=>racingPoints[r.order!.indexOf(id)]||0);
   events.push({date,entrants,max:25,earned});
   if(earned)entrants.forEach((id,i)=>scores.set(id,scores.get(id)!+earned[i]));
  }else{
   const points=p.sport==='football'?3:1;
   const ms=new Map(r?.matches.map(m=>[m.home,m]));
   for(const [a,b] of pairs(p.members,n)){
    const match=ms.get(a);
    events.push({date,entrants:[a,b],max:points,earned:match?[match.winner===a?points:0,match.winner===b?points:0]:undefined});
    if(match)scores.set(match.winner,scores.get(match.winner)!+points);
   }
  }
 }
 const ranking=[...scores].sort((a,b)=>b[1]-a[1]||a[0].localeCompare(b[0])).map(row=>row[0]);
 return {events,ranking};
}
function keyFor(c:NativeClub){return c.sport+'|'+(c.league||c.source||c.sport);}
export function portfolioWeek(s:State,club:NativeClub,catalog:NativeClub[],random:()=>number){
 const key=keyFor(club),leagues=s.portfolioSeasons??={};
 let p=leagues[key];
 if(!p||s.week>=p.start+52){
  const now=new Map(catalog.filter(x=>keyFor(x)===key).map(x=>[x.id,x]));
  for(const c of s.clubs.filter(x=>keyFor(x)===key))now.set(c.id,c);
  const members=[...now.values()].map(({id,name,strength})=>({id,name,strength})).sort((a,b)=>a.id.localeCompare(b.id));
  if(members.length<2)return;
  const playoff=club.sport!=='racing'&&(club.sport!=='football'||/afd|australia|mexic/i.test(club.league||''));
  const regular=club.sport==='racing'?24:Math.min(48,2*((members.length%2?members.length+1:members.length)-1));
  p=leagues[key]={key,label:club.league||club.sport,sport:club.sport,start:s.week,year:Number(footballDate(s.week).slice(0,4)),members,regular,playoff,weeks:{},facts:[]};
 }
 const week=s.week-p.start+1;
 if(week<1||week>p.regular+(p.playoff?2:0))return {p,week};
 if(!p.weeks[week]){
  const strengths=new Map(p.members.map(t=>[t.id,s.clubs.find(c=>c.id===t.id)?.strength??t.strength]));
  const play=([home,away]:[string,string]):GameResult=>({home,away,winner:random()<1/(1+10**(((strengths.get(away)||50)-(strengths.get(home)||50))/45))?home:away});
  if(week<=p.regular){
   if(p.sport==='racing'){
    const order=p.members.map(t=>[t.id,Number(strengths.get(t.id))+random()*65] as const).sort((a,b)=>b[1]-a[1]).map(t=>t[0]);
    p.weeks[week]={matches:[],order};
   }else p.weeks[week]={matches:pairs(p.members,week).map(play)};
   const {events,ranking}=scorebook(p),name=(id:string)=>p.members.find(c=>c.id===id)?.name||id;
   p.facts=tableFacts({season:p.year,id:'portfolio:'+key,label:p.label,ids:p.members.map(c=>c.id),events,
    award:p.playoff?'regular':'league',name,order:()=>ranking,last:true});
   if(week===p.regular&&p.playoff)p.semi=ranking.slice(0,4);
  }else{
   const seeds=p.semi||[];
   if(week===p.regular+1&&seeds.length>=4){
    const matches=[play([seeds[0],seeds[3]]),play([seeds[1],seeds[2]])];
    p.weeks[week]={matches};p.semi=matches.map(m=>m.winner);
   }else if(week===p.regular+2&&seeds.length>=2){
    const match=play([seeds[0],seeds[1]]);p.weeks[week]={matches:[match]};p.final=match.winner;
    p.facts.push(standingFact('trophy','playoff',p.year,'portfolio:'+key+':final',p.label,p.final,p.members.find(c=>c.id===p.final)!.name,footballDate(s.week),1));
   }else p.weeks[week]={matches:[]};
  }
 }
 const row=p.weeks[week],match=row.matches.find(m=>m.home===club.id||m.away===club.id);
 const opposite=match&&(match.home===club.id?match.away:match.home);
 const position=row.order?row.order.indexOf(club.id)+1:undefined;
 return {p,week,opponent:p.members.find(t=>t.id===opposite),win:position?position===1:match?match.winner===club.id:undefined,position};
}
