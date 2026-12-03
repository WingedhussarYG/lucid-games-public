import type {Game} from './game';
import type {StandingFact} from './standing-math';
import {features} from './manager-features';
import {officeEntry} from './club-office';
import {ensureGameOffice,officePort} from './office-adapter';
import {clubPayout} from './club-payout';

export function settleStandingAwards(g:Game,facts:StandingFact[]){
 const account=g.managerFeatures?.accounts;
 if(!account||!facts.length) return;
 const port=officePort(g);
 const f=features(g),receipts=f.paidAwards??={};
 for (const event of facts){
  if(event.teamId!==port.teamId||event.national||event.date<account.from||event.date>g.day||receipts[event.id]!==undefined)continue;
  if(event.kind!=='clinch'&&event.kind!=='trophy')continue;
  const team=g.teams.find(t=>t.id===event.teamId);
  if(!team||event.competitionId.split(':')[0]!==team.league)continue;
  const terms=clubPayout(g,event.rank||1,event.teamId);
  const award=event.kind==='trophy'?terms.championshipAward:terms.regularAward;
  if(!award)continue;
  const category=terms.meritAccount,label=category==='sponsor'?'우승 계약 보너스':event.kind==='trophy'?'우승 성과 수입':'정규시즌 순위 성과금';
  const office=ensureGameOffice(g);
  officeEntry(office,{...port,day:event.date},award,category,label);
  receipts[event.id]=event.season;
 }
 for (const [key,season] of Object.entries(receipts))if(season<g.year-3)delete receipts[key];
}
