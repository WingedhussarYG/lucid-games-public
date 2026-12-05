import type {Database,Game,Team} from './game';
import {defaultDesign,type TeamDesign} from './team-design';

export const THAMES_ID='ltfc';
export const THAMES_NAME='런던 템즈 FC';
export const THAMES_REVISION='thames-public-v1';
export const THAMES_OWNER='Thames Supporters Trust';
export const THAMES_CREST='/club-crests/d869b72d2e5f9a4f68b4.svg';
export const THAMES_BLUE='#1f4e9c';
export const THAMES_RED='#c8202f';
export const THAMES_KIT_SOURCE='';
export const THAMES_CREST_REFERENCE='';
export type ClubKit=TeamDesign&{centreStripe?:boolean;contrastSleeves?:boolean;collar?:string;crest?:string};
export const THAMES_HOME_KIT:ClubKit={...defaultDesign(),name:THAMES_NAME,short:'LTF',primary:THAMES_BLUE,secondary:THAMES_RED,accent:'#f4f1e8',kit:'halves',logo:THAMES_CREST,centreStripe:false,contrastSleeves:false,collar:'#f4f1e8',crest:THAMES_CREST};
// A club the player created in the Thames slot is not Thames, even under the same name.
export const isThames=(team?:Pick<Team,'id'|'name'>&{foundation?:unknown})=>team?.id===THAMES_ID&&team.name===THAMES_NAME&&!team.foundation;
export const clubKit=(team?:Team):ClubKit|undefined=>team?.foundation?.design||(isThames(team)?THAMES_HOME_KIT:team?{...defaultDesign(),name:team.name,short:team.abbr||team.short,primary:team.color||'#345e70',secondary:'#e8edee',accent:'#c4a76a',kit:'solid',logo:team.logo}:undefined);
export function thamesIdentity(team:Team):Team{
 const {foundation,...original}=team;
 return {...original,name:THAMES_NAME,short:'템즈',abbr:'LTF',color:THAMES_BLUE,logo:THAMES_CREST,stadium:'Thames Wharf',association:'eng'};
}
/** Upgrade v1 saves without re-running the squad/personnel replacement. */
export function applyThamesBranding(g:Game):Game{
 const needs=(t:Team)=>isThames(t)&&!t.foundation&&(t.logo!==THAMES_CREST||t.color!==THAMES_BLUE);
 const update=(t:Team)=>needs(t)?{...t,logo:THAMES_CREST,color:THAMES_BLUE}:t;
 const poolEntries=Object.values(g.world?.pools||{}).flat();
 if(!g.teams.some(needs)&&!g.leagues.some(l=>l.teams.some(needs))&&!poolEntries.some(p=>needs(p.team)))return g;
 const world=g.world?{...g.world,pools:Object.fromEntries(Object.entries(g.world.pools).map(([key,rows])=>[key,rows.map(row=>needs(row.team)?{...row,team:update(row.team)}:row)]))}:undefined;
 return {...g,teams:g.teams.map(update),leagues:g.leagues.map(l=>l.teams.some(needs)?{...l,teams:l.teams.map(update)}:l),world};
}
export function thamesDatabase(db:Database):Database{
 return {...db,leagues:db.leagues.map(l=>({...l,teams:l.teams.map(t=>t.id===THAMES_ID?thamesIdentity(t):t)}))};
}
// A club the player created in the Thames slot keeps the player's name. Clubs are created only in owner careers, so a
// summary saved before the `founded` flag existed keeps its stored name when it is an owner career.
export function thamesSummary<T extends {teamId:string;teamName:string;founded?:boolean;mode?:string;clubJob?:string|null}>(slot:T):T{
 return slot.teamId===THAMES_ID&&!slot.founded&&slot.mode!=='owner'&&(slot.clubJob===undefined||slot.clubJob===THAMES_ID)?{...slot,teamName:THAMES_NAME}:slot;
}
