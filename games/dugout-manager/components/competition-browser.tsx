'use client';
import {StandingNotices} from './standing-notices';
import {participatingLeagues,participatingNationalTournaments} from '@/lib/competition-access';
import type {Game} from '@/lib/game';
import {teamName} from '@/lib/rules';
import {TournamentBrowser,type TournamentView} from './tournament-browser';
export function CompetitionBrowser({g,national=false}:{g:Game;national?:boolean}){
 const match=(f:Game['fixtures'][number])=>({id:f.id,date:f.date,stage:f.stage+(f.group?' · '+f.group:''),home:teamName(g,f.home),away:teamName(g,f.away),score:f.score?.join(' : '),winner:f.winner?teamName(g,f.winner):undefined});
 const competitions:TournamentView[]=participatingNationalTournaments(g).map(c=>({id:c.id,name:c.name,start:c.date,end:c.end,national:true,knockout:true,champion:c.champion?teamName(g,c.champion):undefined,matches:g.fixtures.filter(f=>f.tournament===c.id).map(match),planned:!g.fixtures.some(f=>f.tournament===c.id)}));
 for(const league of national?[]:participatingLeagues(g)){const fs=g.fixtures.filter(f=>f.league===league.id&&!f.tournament&&f.stage!=='정규시즌'&&f.stage!=='정규리그'&&f.stage!=='regular'),playoff=g.playoffs.find(p=>p.league===league.id);competitions.push({id:league.id+'-postseason',name:league.name+' · 포스트시즌',start:fs[0]?.date||g.year+'-10-01',end:fs.at(-1)?.date||g.year+'-11-30',national:false,knockout:true,champion:playoff?.champion?teamName(g,playoff.champion):undefined,matches:fs.map(match),planned:!fs.length});}
 return <><StandingNotices media={g.managerFeatures?.media} competitions={competitions.map(c=>c.id)}/><TournamentBrowser competitions={competitions} onlyNational={national}/></>;
}
