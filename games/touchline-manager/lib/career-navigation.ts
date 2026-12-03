import type {Game} from './game';
import {careerOf,hasClub,isOwner} from './career';

export type View='competitions'|'inbox'|'office'|'directory'|'affiliations'|'records'|'home'|'squad'|'tactics'|'training'|'transfers'|'schedule'|'league'|'saves'|'data'|'match'|'jobs'|'national'|'national-squad'|'owner'|'finance';

// Both explicit navigation and career changes must apply the same access rules.
// Owners can inspect tactics; the rendered OwnerTactics view supplies no editing actions.
export function resolveCareerView(g:Game|null,view:View):View {
 if(!g)return view;
 if(isOwner(g)&&['home','jobs','national','training'].includes(view))return 'owner';
 if(!hasClub(g)&&['home','squad','tactics','training','transfers','schedule','match'].includes(view))return careerOf(g).nationalJob?'national':'jobs';
 return view;
}
