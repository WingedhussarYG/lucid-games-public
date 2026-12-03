import type {LeagueId,Player,Position} from './baseball-types';
import type {Employee} from './club-office';
export type DraftCandidate={player:Player;school:string;path:'고졸'|'대졸'|'전문대'|'대학 조기 참가'|'사회인';bonus:number;selectedBy:string|null};
export type DraftPick={team:string;round:number;overall:number;player:string|null;name:string;bonus:number;status:'signed'|'passed'|'unsigned';lottery?:string[]};
export type Draft={id:string;year:number;league:LeagueId;date:string;deadline:string;order:string[];queue:{team:string;round:number}[];cursor:number;candidates:DraftCandidate[];picks:DraftPick[];complete:boolean;started:boolean;passed:string[];bonusSpent:Record<string,number>;bonusPools:Record<string,number>;lottery:string[]};
export type RelationKind='cooperation'|'funding'|'development'|'ownership'|'minor';
export type Affiliation={id:string;from:string;to:string;kind:RelationKind;start:string;end:string;annualFee:number;payer:string;setupCost:number;annualBusiness:number;official:boolean;source:string;lastReport:string};
export type Partner={id:string;name:string;nation:string;league:string;level:string;parent:string;stadium:string;official:boolean;source:string};
export type ClubFinance={payrollBudget:number;draftBudget:number;approach:'contend'|'balanced'|'rebuild';commercial:'community'|'balanced'|'premium';development:number;cbtYears:number;surchargeYears:number;settledYear:number;taxPaid:number;payrollSum:number;payrollDays:number;lastAccrual:string;lastMonthly:string;draftPenalty:number;lotteryYears:number;revenueSharing:boolean;lastRevenue:number;lastCosts:number;fanTrust:number;draftForfeit:number};
export type AffiliationReport={id:string;date:string;affiliation:string;team:string;partner:string;income:number;cost:number;cash:number;payroll:number;board:string;players:{id:string;name:string;pos:Position;current:number;potential:number;age:number}[]};
export type TradeOffer={id:string;seller:string;buyer:string;target:string;offer:string[];cash:number;score:number;expires:string;status:'open'|'accepted'|'expired'|'outbid'};
export type Transaction={id:string;date:string;kind:'trade'|'posting'|'fa'|'retirement';from:string;to:string;players:string[];names:string[];cash:number;ai:boolean};
export type RecordGame={for:number;against:number;opponent:string;date:string;competition:string};
export type CareerRecords={maxWin:RecordGame|null;maxLoss:RecordGame|null;streak:number;streakStart:string;winStreak:{count:number;from:string;to:string};lossStreak:{count:number;from:string;to:string};lastFixture:string;wins:number;losses:number;ties:number};
// A retired player keeps only a name: id (never reused), year and day, the last club while news may cite it, and a staff job if one was taken. Older saves carried age and origin; those fields are optional.
export type Retirement={id:string;name:string;year:number;day?:string;team?:string;age?:number;generated?:boolean;job?:'coach'|'scout'|'operations';employer?:string};
export type WorldState={version:1;sequence:number;drafts:Draft[];affiliations:Affiliation[];finances:Record<string,ClubFinance>;reports:AffiliationReport[];offers:TradeOffer[];transactions:Transaction[];retired:Retirement[];appointments?:Record<string,{employee:Employee;until:number}[]>;records:Record<string,CareerRecords>;lastMarket:string;lastYear:number};
