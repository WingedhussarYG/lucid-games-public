import type {State} from './empire-game';
import reference from './data/thames-club.json';

const oldNames=new Set<string>(reference.legacyNames as string[]);
/** Preserve the source ID, purchase agreement, accounts and user rebrands. */
export function migrateThamesClubs(s:State){
 for(const club of s.clubs)if(club.id===reference.id){
  if(oldNames.has(club.name)&&club.brand?.changedWeek===undefined)club.name=reference.name;
  if(!club.brand?.emblem)club.logo=reference.logo;
  club.source=reference.source;club.sourceId=reference.sourceId;
  club.searchNames=reference.searchNames;club.legacyNames=[...oldNames];
  club.nation=reference.nation;club.city=reference.city;
  club.sourceUrl='';club.catalogNote=reference.catalogNote;
  if(!club.stadium)club.stadium=reference.stadium;
 }
 for(const link of s.links)if(link.game===reference.source){
  if(link.snapshot.teamId===reference.sourceId&&!link.snapshot.founded&&oldNames.has(link.snapshot.name))link.snapshot.name=reference.name;
  for(const affiliate of link.snapshot.affiliates||[])if(affiliate.teamId===reference.sourceId&&oldNames.has(affiliate.name))affiliate.name=reference.name;
 }
 for(const campaign of s.enterprise?.campaigns||[])if(campaign.club===reference.id&&oldNames.has(campaign.name))campaign.name=s.clubs.find(c=>c.id===reference.id)?.name||reference.name;
 return s;
}
