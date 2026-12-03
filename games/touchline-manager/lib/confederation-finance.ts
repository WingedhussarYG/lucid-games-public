import type {Game,Team} from './game';
import {CONFEDERATIONS} from './nation-catalog';

export type FinanceConfederation='EUFC'|'ASFC'|'AFFC'|'SAFC'|'NAFC'|'OCFC'|'UNASSIGNED';
type Policy={title:string;source:string;edition:string;requirements:string[];budgetYears:number;deadline?:{cutoff:string;settlement:string;previousYear?:boolean};debtControl:boolean};
export const FINANCE_POLICIES:Record<FinanceConfederation,Policy>={
 EUFC:{title:'EUFC 재정 지속가능성',edition:'2026',source:'',budgetYears:1,debtControl:true,requirements:['연간 재무제표·지급 채무 심사','선수단 비용 비율 70% 및 3년 손익 심사']},
 ASFC:{title:'ASFC 클럽 재정 규정',edition:'2026',source:'',budgetYears:1,debtControl:true,deadline:{cutoff:'12-31',settlement:'03-31',previousYear:true},requirements:['연간 재무제표·중간 결산·미래 재무 정보','전년도 12월 31일 기준 연체금: 3월 31일까지 정산']},
 AFFC:{title:'AFFC 클럽 재정 규정',edition:'2022',source:'',budgetYears:1,debtControl:true,deadline:{cutoff:'03-31',settlement:'05-31'},requirements:['연간 재무제표·구단 은행 계좌·연간 예산','3월 31일 기준 연체금: 5월 31일까지 정산']},
 SAFC:{title:'SAFC 클럽 재정 규정',edition:'F.01–F.02 · 2018/2019',source:'',budgetYears:1,debtControl:false,requirements:['연간 재무제표·독립 감사·연간 예산']},
 NAFC:{title:'Nafc 클럽 재정 규정',edition:'Champions Cup 2026 · §25',source:'',budgetYears:1,debtControl:false,requirements:['대회 재무 보고·입장 수입 정산·협회 채무 심사','AFD 샐러리캡·지정선수 규정은 별도 적용']},
 OCFC:{title:'OCFC 클럽 재정 규정',edition:'Professional League · 2026',source:'',budgetYears:4,debtControl:false,requirements:['구단 은행 계좌·4년 예산·연간 재무제표','직원·서비스 제공자 채무 심사·재무 전망 갱신']},
 UNASSIGNED:{title:'구단 재정 현황',edition:'',source:'',budgetYears:1,debtControl:false,requirements:['소속 협회 확인 전에는 대륙별 제한을 적용하지 않습니다.']},
};
const aliases:Record<string,string>={COD:'RDC',ZMB:'ZAM',FIJ:'FJI',KOR:'KORS',SAU:'KSA',ZAF:'RSA',RSA:'RSA',ROU:'ROM',SRB:'SBA',MNE:'MTG',NZ:'NZL',DEU:'GER',CHE:'SUI',PRT:'POR',GRC:'GRE'};
export function clubConfederation(team?:Team):FinanceConfederation{
 if(!team||team.id.startsWith('NT:')||['FREE','INT-POOL'].includes(team.id))return 'UNASSIGNED';
 const association=(team.association||team.league.replace('reserve:','').split('.')[0]).toUpperCase();
 const code=aliases[association]||association;
 // Registration association takes precedence over geography and the league host country.
 if(code==='RUS')return 'EUFC';
 return Object.entries(CONFEDERATIONS).find(([,members])=>members.includes(code))?.[0] as FinanceConfederation||'UNASSIGNED';
}
export function licensingDebt(g:Game,club:string,date=g.day){
 const conf=clubConfederation(g.teams.find(t=>t.id===club)),policy=FINANCE_POLICIES[conf];
 let cutoff=date,settlement=date;
 if(policy.deadline){
  const d=policy.deadline,year=Number(date.slice(0,4))-(date.slice(5)<d.settlement?1:0);
  cutoff=`${year-(d.previousYear?1:0)}-${d.cutoff}`;settlement=`${year}-${d.settlement}`;
 }
 const due=(g.finance?.payments||[]).filter(p=>p.club===club&&!p.paid&&p.due<date);
 const overdue=due.reduce((n,p)=>n+p.amount,0);
 // Only transfer liabilities are currently modelled. Do not invent tax or confederation debts.
 const assessable=policy.debtControl?due.filter(p=>p.due<=cutoff).reduce((n,p)=>n+p.amount,0):0;
 return {conf,policy,overdue,assessable,cutoff,settlement};
}
