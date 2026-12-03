import type {StandingFact} from './standing-math';

export type Bulletin={id:string;kind:string;date:string;fields:string[];teamId:string;competitionId?:string;national?:boolean};
export function standingBulletin(f:StandingFact):Bulletin {
 let kind:string;
 if(f.kind==='bottom') kind=f.competitionId==='drivers'?'driverLast':'lastPlace';
 else if(f.kind==='relegation') kind='relegation';
 else if(f.kind==='trophy') kind=f.national?'nationalTitle':'majorTitle';
 else if(f.award==='regular') kind='regularFirst';
 else if(f.award==='driver') kind='driverClinch';
 else kind='clinch';
 const fields=f.national?[f.fields[0].replace(/ 대표팀$/, ''),f.fields[1]]:f.fields;
 return {...f,kind,fields};
}
