import type {Game} from './types';
import {leaguePayout} from './league-payouts';
export function clubPayout(g:Game,rank?:number,id=g.teamId){
 const team=g.teams.find(t=>t.id===id);
 const league='Grand Prix One',clubs=g.teams.length;
 return leaguePayout({sport:'racing',league,team:team?.name,clubs,market:g.office?.brand,rank,});
}
