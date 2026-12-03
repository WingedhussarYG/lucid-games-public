import {leaguePayout,periodShare} from './league-payouts';
import type {NativeClub,State} from './empire-game';
import {SPONSORS,money} from './empire-game';
import {brandMultiplier} from './enterprise';
import {recognitionMultiplier,ensureBrand} from './empire-brand';
import {distributionRate} from './empire-sandbox';
import {ensureClubOperations,type ClubReport} from './empire-clubs';
import {FOOTBALL_RULES,footballCalendar,footballGovernance,footballFictional,footballLeague,clamp} from './football-rules';
import {footballClubContext,footballCapacity,footballScoreLabel,footballStandings} from './football-season';
import {capSummary} from './football-roster';

export function footballValuation(c:NativeClub){
 if(!footballLeague(c))return c.price;
 const reports=(c.operations?.reports??[]).filter(r=>r.football),profit=reports.length?reports.reduce((n,r)=>n+r.profit,0)/reports.length*52:0;
 const goodwill=clamp((c.operations?.popularity??60)/60,.6,1.5),facilities=1+(c.facilities-1)*.04;
 // Game valuation, with no stadium ownership assumed and no capital support treated as revenue.
 return Math.round(c.price*clamp(.65+.35*goodwill+clamp(profit/Math.max(c.price,1),-.2,.2),.5,1.8)*facilities);
}
export function settleFootballClub(s:State,c:NativeClub,catalog:NativeClub[]):number{
 const context=footballClubContext(s,c);if(!context)throw Error('리그 시즌을 준비하지 못했습니다.');
 const {league,season,team}=context,rules=FOOTBALL_RULES[league],calendar=footballCalendar(s.week),o=ensureClubOperations(c);
 if(o.reports.some(r=>r.week===s.week))return 0;
 const matches=season.fixtures.filter(m=>m.week===calendar.week&&(m.home===c.id||m.away===c.id)&&m.result),match=matches[0],result=match?.result;
 const openingCash=c.treasury!,isHome=!!match&&match.home===c.id&&!match.neutral,isFinal=!!match?.neutral;
 const win=!!result&&result.winner===c.id,draw=!!result&&result.winner===null;
 if(result){c.played++;if(win)c.wins++;}
 const awareness=ensureBrand(c).awareness,marketing=brandMultiplier(s)*recognitionMultiplier(c)*(c.acquisition?.kind==='holding'?1+Math.min(.24,(s.clubs.length-1)*.04):1),capacity=footballCapacity(c),attendance=result?.attendance??0;
 const seasonTicketAdmissions=isHome&&match?.phase==='regular'?Math.min(attendance,Math.round(team.seasonTicketHolders*.83)):0;
 const paidAttendance=isHome?Math.max(0,attendance-seasonTicketAdmissions):0;
 const gate=Math.round(paidAttendance*c.ticket*(match?.phase==='playoff'?.5:1));
 // Membership fees are collected once per season; a mid-season purchase gets only the remaining service period.
 let membership=0;
 if(team.lastMembershipSeason!==season.season&&calendar.week>=rules.startWeek-3){
  const remaining=season.fixtures.filter(m=>m.phase==='regular'&&m.week>=calendar.week&&(m.home===c.id||m.away===c.id)).length;
  const proration=clamp(remaining/rules.games,0,1);
  membership=Math.round(team.members*team.policy.membershipPrice*rules.fxUSD*proration*(.65+.35*awareness/100));
  team.lastMembershipSeason=season.season;
 }
 const merchandise=Math.round((c.fans*(match?.phase==='playoff'?.55:result?.3:.12)+c.commercial*4500)*marketing);
 const advertising=Math.round((league==='ARF'?21000:9000)*c.commercial*marketing);
 const sponsorship=Math.round((c.contractWeeks>0?(SPONSORS.find(p=>p.id===c.sponsor)?.pay??0):0)*marketing);
 const plan=leaguePayout({sport:rules.sport,league,team:c.name,market:o.popularity,rank:1,currency:'USD'});
 const leagueDistribution=periodShare(plan.annualMedia,calendar.week-1,52);
 const finalsGate=result&&match?.phase==='playoff'?Math.round((isFinal?league==='CGL'?260000:700000:league==='CGL'?70000:180000)*rules.fxUSD):0;
 const merit=season.champion===c.id&&match?.id.endsWith(':FINAL')?plan.championshipAward:0;
 const finalsDistribution=finalsGate;
 const broadcast=leagueDistribution+finalsDistribution,cap=capSummary(team,league);
 const payroll=Math.round((cap.salary+cap.asa)*rules.fxUSD/52),department=Math.round(cap.department*rules.fxUSD/52),softCapLevy=Math.round(cap.levy*rules.fxUSD/52);
 const travel=result&&!isHome?Math.round((league==='CGL'?60000:90000)*rules.fxUSD):0;
 const stadium=isHome?Math.round((league==='CGL'?85000:160000)*rules.fxUSD+attendance*2):0;
 const baseAdministration=((league==='CGL'?1700000:3800000)*rules.fxUSD/52+(c.facilities-1)*7000+c.academy*4500)*(c.acquisition?.kind==='subsidiary'?.95:1);
 const administration=Math.round(baseAdministration+(c.acquisition?.kind==='lease'?c.price*.0004:0)+(c.acquisition?.kind==='franchise'?(gate+membership+merchandise+advertising+sponsorship+broadcast)*.03:0));
 const revenue=gate+membership+merchandise+advertising+sponsorship+broadcast+merit,cost=payroll+department+softCapLevy+travel+stadium+administration;
 const profit=revenue-cost,kind=c.acquisition?.kind??'full',rate=distributionRate(c),groupProfit=Math.round((kind==='management'?Math.max(0,profit):profit)*rate);
 c.treasury=Math.round(openingCash+profit);o.retainedEarnings+=profit;c.lastProfit=groupProfit;
 team.cashFloorWeeks=c.treasury<0?team.cashFloorWeeks+1:0;
 if(team.cashFloorWeeks===4)s.reports.unshift({week:s.week,text:`${c.name} · 4주 운영자금 부족으로 리그 관리 경고. 지원 전까지 신규 운영 예산 증액이 제한됩니다.`});
 const sentiment=result?(win?1.1:draw?0:-.7):0,brandPenalty=footballGovernance(c)!=='private'&&!footballFictional(c)&&awareness<80?.15:0;
 o.popularity=clamp(o.popularity+sentiment-(c.treasury<0?.4:0)-brandPenalty,5,100);
 c.fans=Math.max(5000,Math.round(c.fans*(1+sentiment*.003-brandPenalty*.001)));c.morale=clamp(c.morale+sentiment*2-(c.treasury<0?.5:0),20,95);
 if(c.contractWeeks>0)c.contractWeeks--;
 if(kind==='foundation'||kind==='supporters'){s.reputation=clamp(s.reputation+.08,0,100);s.enterprise!.trust=clamp(s.enterprise!.trust+.05,0,100);}
 const resultKind:ClubReport['result']=result?(win?'win':draw?'draw':'loss'):calendar.week>=rules.startWeek&&calendar.week<rules.startWeek+rules.rounds?'bye':'offseason';
 const resultLabel=result?`${win?'승리':draw?'무승부':'패배'} · ${footballScoreLabel(match!,league,c.id)}`:resultKind==='bye'?'휴식주':'비시즌 / 파이널 휴식';
 const rank=footballStandings(season).findIndex(r=>r.id===c.id)+1;
 const opponent=match?(s.clubs.find(x=>x.id===(match.home===c.id?match.away:match.home))?.name??catalog.find(x=>x.id===(match.home===c.id?match.away:match.home))?.name??'리그 상대'):'경기 없음';
 const report:ClubReport={merit,week:s.week,opponent,result:resultKind,resultLabel,attendance,fans:c.fans,popularity:o.popularity,awareness,gate,merchandise,advertising,sponsorship,broadcast,revenue,cost,profit,groupProfit,openingCash,closingCash:c.treasury,football:{league,season:season.season,round:match?.round??'휴식',matchId:match?.id,home:isHome,neutral:isFinal,paidAttendance,seasonTicketAdmissions,membership,members:team.members,payroll,department,softCapLevy,travel,stadium,administration,leagueDistribution,finalsDistribution,rank,marketingReach:Math.round(c.fans*(.6+.4*awareness/100)),capUsed:cap.charge,capLimit:rules.playerCap}};
 o.reports.unshift(report);o.reports=o.reports.slice(0,104);
 if(calendar.week%4===0){const recent=o.reports.filter(r=>r.week>s.week-4),net=recent.reduce((n,r)=>n+r.profit,0);s.reports.unshift({week:s.week,text:`${c.name} 월간 보고 · ${rank}위 · 구단 손익 ${money(net)} · 회원 ${team.members.toLocaleString()}명 · 선수 캡 ${(cap.charge/rules.playerCap*100).toFixed(1)}% · 홍보 도달 ${report.football!.marketingReach.toLocaleString()}명 (매출과 별도)`});}
 if(calendar.week===rules.finalWeek&&season.champion){s.reports.unshift({week:s.week,text:`${c.name} 시즌 결산 · ${rank}위${season.champion===c.id?' · 우승':''} · 회원 유지 ${(team.memberRetention*100).toFixed(1)}% · 다음 시즌 계약·신인 수급은 단장이 처리합니다.`});}
 s.reports.unshift({week:s.week,text:`${c.name} · ${resultLabel} · ${match?(isFinal?'중립':isHome?'홈':'원정'):'휴식'} · 구단 손익 ${money(profit)} · 운영자금 ${money(c.treasury)}`});
 return groupProfit;
}
