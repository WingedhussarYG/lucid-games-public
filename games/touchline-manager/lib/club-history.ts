import data from './data/histories.json';
import identity from './data/identity.json';
export type HistoricalFacts={name:string;source:string;recordSource?:string;retrieved:string;founded?:string;ground?:string;fullName?:string;formerNames?:string;honours:{competition:string;count:number;years:string[]}[];records:Record<string,string>};
export const histories=data as Record<string,HistoricalFacts>;
export const competitionIdentity=(id:string)=>(identity as Record<string,{src:string;source:string;note?:string}>)[id];
export const historicalLabels:Record<string,string>={biggestWin:'최다 점수차 승리',biggestLoss:'최다 점수차 패배',winningStreak:'최다 연승 · 기간',losingStreak:'최다 연패 · 기간',recordSigning:'최고 이적료 영입'};
