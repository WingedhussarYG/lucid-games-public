import type {Tactics} from './football-types';
import type {Employee} from './club-office';

export type Assignment={role:'balanced'|'block'|'short'|'deep'|'contain'|'rush';usage:1|2|3;aggression:'safe'|'normal'|'aggressive'};
export type SavedPlaybook={slot:number;name:string;savedAt:string;tactics:Tactics};
export type AffiliationKind='cooperation'|'camp'|'commercial'|'education'|'funding'|'ownership';
export type Affiliation={id:string;club:string;partner:string;kind:AffiliationKind;start:string;end:string;annualFee:number;direction:'pay'|'receive'|'none';frequency:'weekly'|'monthly';lastReport:string;status:'active'|'ended';origin:'board'|'owner';note:string};
export type AffiliateReport={id:string;affiliation:string;date:string;club:string;partner:string;cash:number;payroll:number;manager:string;board:string;revenue:number;cost:number;players:{id:string;name:string;pos:string;rating:number;potential:number;fitness:number;sharpness:number}[]};
export type BusinessPolicy={ticketPrice:number;sponsorship:'community'|'balanced'|'premium';investment:'stability'|'growth'|'winning';monthlyDevelopment:number;fans:number;lastMonth:string};
export type LedgerEntry={date:string;team:string;category:string;amount:number;description:string};
export type TradeOffer={id:string;player:string;seller:string;buyer:string;givePlayer:string|null;givePick:string|null;value:number;created:string;expires:string};
export type TradeLog={date:string;buyer:string;seller:string;player:string;playerName:string;exchange:string;value:number;ai:boolean};
export type ResultRecord={date:string;opponent:string;for:number;against:number};
export type TeamRecords={win:ResultRecord|null;loss:ResultRecord|null;streak:number;streakStart:string;bestWins:{count:number;from:string;to:string};bestLosses:{count:number;from:string;to:string}};
export type Management={version:1;affiliations:Affiliation[];reports:AffiliateReport[];policies:Record<string,BusinessPolicy>;ledger:LedgerEntry[];offers:TradeOffer[];trades:TradeLog[];lastAI:string;lastFinance:string;records:Record<string,TeamRecords>;retired:Retirement[];appointments?:Record<string,Appointment[]>;generatorSerial:number};
/** A retired player keeps a name only; job/employer are set for those who joined a club's staff. Older saves carried team on every record. */
export type Retirement={id:string;name:string;year:number;day?:string;team?:string;job?:'coach'|'operations';employer?:string};
export type Appointment={employee:Employee;until:number};
