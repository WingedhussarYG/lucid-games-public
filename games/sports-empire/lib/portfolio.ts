import type {State,NativeClub,Link,Sport} from './empire-game';
import type {ClubSnapshot} from './empire-protocol';
export const GAME_SPORT:Record<string,Sport>={'court-manager':'basketball','touchline-manager':'football','dugout-manager':'baseball','gridiron-manager':'football-us','pit-manager':'racing','e-champion-manager':'esports'};
export type PortfolioEntry={id:string;name:string;sport:Sport;league:string;native?:NativeClub;link?:Link;affiliate?:NonNullable<ClubSnapshot['affiliates']>[number];sources:Link[]};
/** Presentation only: linked clubs stay in their original careers, never in the weekly cash ledger. */
export function portfolioEntries(s:State):PortfolioEntry[]{const rows=new Map<string,PortfolioEntry>();
 for(const c of s.clubs){const id=c.source&&c.sourceId?c.source+':'+c.sourceId:'native:'+c.id;rows.set(id,{id,name:c.name,sport:c.sport,league:c.league||'',native:c,sources:[]});}
 const links=[...s.links].sort((a,b)=>b.syncedAt.localeCompare(a.syncedAt));
 for(const link of links){const snap=link.snapshot,id=link.game+':'+snap.teamId+(snap.founded?':'+snap.sourceOwner+':'+snap.slot:'');const existing=rows.get(id);if(existing?.link){existing.sources.push(link);continue;}rows.set(id,{...existing,id,name:snap.name,sport:GAME_SPORT[link.game]||'football',league:snap.league,link,affiliate:undefined,sources:[link,...(existing?.sources||[])]});}
 for(const link of links)for(const affiliate of link.snapshot.affiliates||[]){const id=link.game+':'+affiliate.teamId;if(affiliate.teamId===link.snapshot.teamId)continue;const existing=rows.get(id);if(existing?.link){if(!existing.sources.some(l=>l.id===link.id))existing.sources.push(link);continue;}rows.set(id,{...existing,id,name:affiliate.name,sport:GAME_SPORT[link.game]||'football',league:affiliate.league,link,affiliate,sources:[link]});}
 return [...rows.values()];}
