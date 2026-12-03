import type {Game} from './baseball-types';
import {leaguePayout} from './league-payouts';
export function clubPayout(g:Game,rank?:number,id=g.teamId){
 const team=g.teams.find(t=>t.id===id);
 const league=team?.league||'',clubs=g.teams.filter(t=>t.league===league).length;
 return leaguePayout({sport:'baseball',league,team:team?.name,clubs,market:g.office?.brand,rank,});
}
