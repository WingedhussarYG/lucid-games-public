import expansion from './data/competition-expansion.json';
import data from './data/season-history.json';
import type {Game} from './game';
export type HistoricalRow={id:string;name:string;rank:number;group?:string;played?:number;w?:number;d?:number;l?:number;gf?:number;ga?:number;points?:number;result?:string};
export type SeasonHistory={season:string;source:string;champion?:string;rows:HistoricalRow[]};
export type SourceFixture={h:string;a:string;date:string;round?:string};
export type SeasonEntry={provisional?:boolean;source:string;season:string;teams:string[];fixtures:SourceFixture[]};
export const seasonData=data as unknown as {previous:Record<string,SeasonHistory>;current:Record<string,SeasonEntry>;teams:Record<string,{id:string;name:string;short:string;abbr:string;country:string}>;retrieved:string};
Object.assign(seasonData.current,expansion.current);
Object.assign(seasonData.teams,expansion.teams);
export const previousSeason=(id:string)=>seasonData.previous[id];
export function historicalTeamName(g:Game,id?:string){return g.teams.find(t=>t.id===id)?.name||(id?seasonData.teams[id]?.name:undefined)||'자료 미확인';}
export const previousTeamSeasons=(id:string)=>Object.entries(seasonData.previous).flatMap(([competition,s])=>s.rows.filter(r=>r.id===id).map(row=>({competition,...s,row})));
