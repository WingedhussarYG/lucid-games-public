import {CLUBS,club} from './catalog';
import type {GameState} from './types';
import {leaguePayout} from './league-payouts';
export function clubPayout(g:GameState,rank?:number,id=g.club,regionalStage=3){
 const team=club(id),league=team?.league||'';
 return leaguePayout({sport:'esports',league,team:team?.name,clubs:CLUBS.filter(t=>!t.guest&&t.league===league).length,market:g.finance?.brand,rank,season:g.year,regionalStage,partner:!team?.guest});
}
