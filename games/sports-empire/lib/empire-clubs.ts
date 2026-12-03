import {areSportingRivals} from './contextual-match';
import {portfolioWeek} from './portfolio-season';
import {footballDate} from './football-rules';
import {leaguePayout,periodShare} from './league-payouts';
import type {State,NativeClub} from './empire-game';
import {SPONSORS,money} from './empire-game';
import {brandMultiplier,CITIES,rivalLeaguePressure} from './enterprise';
import {distributionRate} from './empire-sandbox';
import {ensureBrand,recognitionMultiplier} from './empire-brand';
import {footballLeague,type FootballLeague} from './football-rules';
import {settleFootballClub} from './football-finance';

export type ClubReport={merit?:number;week:number;opponent:string;result:'win'|'loss'|'draw'|'bye'|'offseason';resultLabel:string;attendance:number;fans:number;popularity:number;awareness:number;gate:number;merchandise:number;advertising:number;sponsorship:number;broadcast:number;revenue:number;cost:number;profit:number;groupProfit:number;openingCash:number;closingCash:number;football?:{league:FootballLeague;season:number;round:string;matchId?:string;home:boolean;neutral:boolean;paidAttendance:number;seasonTicketAdmissions:number;membership:number;members:number;payroll:number;department:number;softCapLevy:number;travel:number;stadium:number;administration:number;leagueDistribution:number;finalsDistribution:number;rank:number;marketingReach:number;capUsed:number;capLimit:number}};
export type ClubOperations={version:1;retainedEarnings:number;support:number;distributed:number;popularity:number;reports:ClubReport[];transfers:{week:number;kind:'support'|'distribution'|'sponsor';amount:number;gross:number}[]};
export function ensureClubOperations(c:NativeClub):ClubOperations{
 c.treasury??=0;ensureBrand(c);
 return c.operations??={version:1,retainedEarnings:0,support:0,distributed:0,popularity:Math.min(90,45+c.fans/6000),reports:[],transfers:[]};
}
export function clubReserve(c:NativeClub){return Math.ceil(c.operations?.reports[0]?.cost??(c.price*.0009+c.facilities*52000+c.staff*75000+c.academy*35000));}
export function clubDistribution(c:NativeClub){
 const o=ensureClubOperations(c),rate=distributionRate(c),gross=Math.max(0,Math.min(o.retainedEarnings,(c.treasury??0)-clubReserve(c)));
 return {amount:c.expired?0:Math.floor(gross*rate),gross,rate,reserve:clubReserve(c)};
}
export function settleClub(s:State,c:NativeClub,catalog:NativeClub[],random:()=>number){
 if(footballLeague(c))return settleFootballClub(s,c,catalog);
 const o=ensureClubOperations(c),openingCash=c.treasury!,kind=c.acquisition?.kind||'full',pressure=rivalLeaguePressure(s,c,catalog);
 if(o.reports[0]?.week===s.week)return 0;
 const season=portfolioWeek(s,c,catalog,random);
 const opponents=catalog.filter(x=>x.id!==c.id&&x.sport===c.sport&&(c.league?x.league===c.league:true));
 const opponent=season?.opponent??opponents[Math.floor(random()*opponents.length)],win=season?.win??(random()<Math.max(.08,Math.min(.9,.23+c.strength/200+(c.staff-1)*.025-pressure)));
 const played=!season||season.win!==undefined;
 if(played){c.played++;if(win)c.wins++;}
 if(season?.opponent&&season.win!==undefined){
  const rival=season.opponent,id=(value:string)=>value.replace(/^(?:touchline|dugout|gridiron|e-champion|pit)-manager:/,'');
  const kind=!win&&areSportingRivals(c.sport,id(c.id),id(rival.id))?'rivalLoss':win&&rival.strength-c.strength>=8?'upset':'';
  if(kind){
   const id='portfolio-match:'+s.week+':'+c.id;
   const news=s.clubNews??=[];
   if(!news.some(n=>n.id===id))news.push({id,kind,date:footballDate(s.week),teamId:c.id,fields:[c.name,rival.name,season.p.label]});
  }
 }
 const attendance=played?Math.round(c.fans*.26*Math.max(.45,1-(c.ticket-50)/160)*(.7+c.morale/200)*(.8+.2*ensureBrand(c).awareness/100)):0;
 const city=CITIES.find(x=>c.city.includes(x.name)),cityBoost=city?1+(s.enterprise!.cityGrowth[city.id]||0):1,holding=kind==='holding'?1+Math.min(.24,(s.clubs.length-1)*.04):1;
 const marketing=brandMultiplier(s)*recognitionMultiplier(c)*Math.max(.5,1-pressure)*holding*cityBoost;
 const gate=attendance*c.ticket,merchandise=Math.round((c.commercial*60000+c.fans*.65)*marketing),advertising=Math.round(c.commercial*25000*marketing);
 const plan=leaguePayout({sport:c.sport,league:c.league||'',team:c.name,market:o.popularity,currency:'USD',clubs:season?.p.members.length,rank:1});
 const sponsorship=Math.round((c.contractWeeks>0?(SPONSORS.find(p=>p.id===c.sponsor)?.pay||0):0)*marketing),broadcast=periodShare(plan.annualMedia+plan.annualDigital,(s.week-1)%52,52);
 const merit=(season?.p.facts||[]).filter(f=>f.teamId===c.id&&f.date===footballDate(s.week)).reduce((sum,f)=>
  sum+(f.kind==='trophy'?plan.championshipAward:f.kind==='clinch'?(f.award==='league'?plan.regularAward+plan.championshipAward:plan.regularAward):0),0);
 const revenue=gate+merchandise+advertising+sponsorship+broadcast+merit;
 const cost=Math.round((c.price*.0009+c.facilities*52000+c.staff*75000+c.academy*35000)*(kind==='subsidiary'?.95:1)+(kind==='lease'?c.price*.0004:0)+(kind==='franchise'?revenue*.03:0));
 const profit=revenue-cost,groupProfit=Math.round((kind==='management'?Math.max(0,profit):profit)*distributionRate(c));
 c.treasury=Math.round(c.treasury!+profit);o.retainedEarnings+=profit;c.lastProfit=groupProfit;
 o.popularity=Math.max(5,Math.min(100,o.popularity+(played?(win?1.2:-.7):0)-(c.treasury<0?1:0)));
 c.fans=Math.max(5000,Math.round(c.fans*(played?(win?1.007:.997):1)*(1-pressure*.006)*(c.treasury<0?.998:1)));c.morale=Math.max(20,Math.min(95,c.morale+(played?(win?3:-2):0)-(c.treasury<0?2:0)));
 c.strength=Math.max(20,Math.min(95,c.strength+c.academy*.045+(c.facilities-1)*.025-(c.treasury<0?.2:0)));if(c.contractWeeks>0)c.contractWeeks--;
 if(kind==='minority'&&s.week%8===0&&c.commercial<5)c.commercial++;
 if(kind==='foundation'){s.reputation=Math.min(100,s.reputation+.3);s.enterprise!.trust=Math.min(100,s.enterprise!.trust+.2);}
 const resultLabel=!played?'휴식':c.sport==='racing'?(win?'우승':`${season?.position||2+Math.floor(random()*18)}위`):(win?'승리':'패배');
 o.reports.unshift({merit,week:s.week,opponent:!played?'휴식':c.sport==='racing'?(c.league||'레이싱 대회'):(s.clubs.find(x=>x.id===opponent?.id)?.name||opponent?.name||'리그 상대'),result:!played?'bye':win?'win':'loss',resultLabel,attendance,fans:c.fans,popularity:o.popularity,awareness:ensureBrand(c).awareness,gate,merchandise,advertising,sponsorship,broadcast,revenue,cost,profit,groupProfit,openingCash,closingCash:c.treasury});o.reports=o.reports.slice(0,52);
 s.reports.unshift({week:s.week,text:`${c.name} · ${resultLabel} · 팬 ${c.fans.toLocaleString('ko-KR')}명 · 티켓 ${money(gate)} / 상품 ${money(merchandise)} · 구단 손익 ${money(profit)} · 운영자금 ${money(c.treasury)}${c.treasury<0?' · 자금 지원 필요':''}`});
 return groupProfit;
}
