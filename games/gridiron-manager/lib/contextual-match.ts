type Voice = { event: 'rivalLoss' | 'nationalExit' | 'underdog' | 'upset'; fields: string[] };

type Result = {
  id: string; date: string; competition: string; home: string; away: string;
  homeName: string; awayName: string; winner?: string; round?: string; score: [number, number];
  /** Optional historical facts captured for this fixture, in home/away order. */
  ratings?: readonly [number, number]; seedRanks?: readonly [number, number]; fieldSize?: number;
  eliminatedTeam?: string; topFinishTeam?: string; topFinish?: number;
};
type Competition = { id: string; name: string; national: boolean; complete: boolean; championId?: string };
type Snapshot = {
  sport?: string; seasonStart: string; date: string; club: string; national: string[];
  matches: Result[]; competitions: Competition[];
  /** Fixed season-entry ratings on a 0–100 scale; never today's changing roster valuations. */
  teamRatings?: Readonly<Record<string, number>>;
  fixtures?: readonly {competition: string; home: string; away: string}[];
};

// Exact catalog IDs keep a renamed club's identity and avoid matching unrelated clubs by name.
const rivalPairs: Record<string, readonly (readonly [string,string])[]> = {
  football: [
    ['359','367'], ['364','368'], ['360','364'], ['83','86'], ['103','110'], ['124','132'],
    ['160','176'], ['256','257'], ['5','16'], ['kd-bcfd0ede','kd-a57e9510'], ['kd-2ffaf9dd','kd-eae2013f'],
  ],
  baseball: [
    ['GLB_BOB','GLB_NET'], ['GLB_CHH','GLB_STN'], ['GLB_LOR','GLB_SAL'],
    ['KDL_WNR','KDL_XYH'], ['KDL_BDA','KDL_MCP'], ['JDL_NMM','JDL_NRV'],
    ['TDL_CBU','TDL_BJB'],
  ],
  'football-us': [
    ['agl-3','agl-9'], ['agl-23','agl-33'], ['agl-25','agl-26'],
    ['agl-6','agl-21'], ['cfb-130','cfb-194'], ['cfb-2','cfb-333'],
  ],
  esports: [
    ['esports:de549c580020','esports:9efd15a2ed43'], ['esports:de549c580020','esports:720912f94606'],
    ['esports:2e0934d8a4ac','esports:afd15d9ea6e5'],
  ],
  racing: [['woking','maranello']],
};

export function areSportingRivals(sport: string | undefined, a: string, b: string) {
  return !!sport && (rivalPairs[sport] || []).some(([left,right]) =>
    (a === left && b === right) || (a === right && b === left));
}

// Only exact title-bracket round names count. Group rounds, two-leg ties, losers' brackets,
// preliminary events and bronze matches have their own progression rules.
function knockoutPlaces(round: string | undefined) {
  switch (round) {
    case '결승': case 'final': return 1;
    case '준결승': case '4강': case 'semi': return 2;
    case '8강': case 'quarter': return 4;
    case '16강': case 'round16': return 8;
    case '32강': case 'round32': return 16;
    default: return 0;
  }
}
const footballKnockouts = new Map([
  ['wfa.world',true], ['eufc.nations_cup',false], ['asfc.nations_cup',false],
  ['safc.nations_cup',true], ['affc.nations_cup',true], ['nafc.nations_cup',false], ['ocfc.nations',true],
]);

function nationalBracket(sport: string | undefined, id: string): { bronze: boolean } | undefined {
  if (sport === 'football' && footballKnockouts.has(id)) return {bronze: footballKnockouts.get(id)!};
  if (sport === 'baseball' && /^WDC_\d{4}$/.test(id)) return {bronze:false};
  if (sport === 'esports' && (id === 'Pan-Asian' || id === 'NCX')) return {bronze:id === 'Pan-Asian'};
  return undefined;
}
const regular = (r?: string) => !!r && /^(?:정규리그|정규시즌|정규 시즌|정규|리그|regular(?: season)?)(?:$|\s+\d+R$)/i.test(r);
const nameOf = (m:Result,id:string) => id===m.home?m.homeName:m.awayName;
const nation = (name:string) => name.replace(/\s*대표팀$/,'');
const finiteRating = (v:unknown): v is number => typeof v==='number' && Number.isFinite(v) && v>=0 && v<=100;

type Form = { points: number; games: number; results: number; earlyWeak?: boolean };
const empty = ():Form => ({points:0,games:0,results:0});
const rate = (f:Form) => f.results / f.games;
const tally = (f:Form,result:number) => {
  f.games++; f.results+=result; f.points+=result===1?3:result===0.5?1:0;
  if(f.games===5)f.earlyWeak=rate(f)<=0.4;
};
const tableValue=(f:Form,sport?:string)=>sport==='football'?f.points:rate(f);
function topAfterRound(table:Map<string,Form>,team:string,sport:string|undefined,fieldSize:number){
  const row=table.get(team);
  if(!row||row.games<5||fieldSize<6||table.size<fieldSize*.75)return false;
  const values=[...table.values()];
  if(values.filter(r=>r.games>=4).length<fieldSize*.75)return false;
  const score=tableValue(row,sport);
  // All ties go above us; a sporting tiebreaker cannot demote us below this bound.
  const worst=values.filter(r=>tableValue(r,sport)>=score).length;
  return worst<=Math.min(4,Math.max(2,Math.floor(fieldSize/4)));
}

export function buildContextualMatchVoices(snapshot:Snapshot):Map<string,Voice> {
  const output=new Map<string,Voice>();
  const own=new Set([snapshot.club,...snapshot.national].filter(Boolean));
  const competition=new Map(snapshot.competitions.map(c=>[c.id,c]));
  const entrants=new Map<string,Set<string>>();
  const all=snapshot.matches.filter(m=>m.home&&m.away&&m.date>=snapshot.seasonStart&&m.date<=snapshot.date)
    .sort((a,b)=>a.date.localeCompare(b.date)||a.id.localeCompare(b.id));
  for(const f of snapshot.fixtures??all){
    let row=entrants.get(f.competition);
    if(!row){row=new Set();entrants.set(f.competition,row);}
    if(f.home)row.add(f.home);
    if(f.away)row.add(f.away);
  }
  const forms=new Map<string,Map<string,Form>>(),tables=new Map<string,Map<string,Form>>();
  function leagueRows(map:Map<string,Map<string,Form>>,id:string) {
    let rows=map.get(id); if(!rows){rows=new Map();map.set(id,rows);}return rows;
  }
  function book(map:Map<string,Map<string,Form>>,m:Result) {
    const rows=leagueRows(map,m.competition);
    for(const team of [m.home,m.away]){
      const f=rows.get(team)??empty(); tally(f,!m.winner?.length?0.5:m.winner===team?1:0); rows.set(team,f);
    }
  }
  const settled=new Set<string>();
  for(let start=0;start<all.length;){
    let end=start+1;while(end<all.length&&all[end].date===all[start].date)end++;
    const today=all.slice(start,end);
    // League position is assessed once all results on the date are known. Pre-match form
    // is updated only after all articles on this date have been classified.
    for(const m of today)if(regular(m.round))book(tables,m);
    for(const m of today){
      const team=own.has(m.home)?m.home:own.has(m.away)?m.away:'';
      const c=competition.get(m.competition);
      if(!c||!team||!m.winner||![m.home,m.away].includes(m.winner))continue;
      const opponent=team===m.home?m.away:m.home, name=nameOf(m,team), rival=nameOf(m,opponent);
      const win=team===m.winner,place=knockoutPlaces(m.round),bracket=c.national?nationalBracket(snapshot.sport,c.id):undefined;
      if(!win){
        const ousted=m.eliminatedTeam===team || (bracket&&place>0&&!(place===2&&bracket.bronze)) ||
          (place===1&&c.complete&&c.championId===m.winner);
        if(c.national&&ousted)output.set(m.id,{event:'nationalExit',fields:[nation(name),c.name]});
        else if(areSportingRivals(snapshot.sport,team,opponent))output.set(m.id,{event:'rivalLoss',fields:[name,rival,c.name]});
        continue;
      }
      const rows=leagueRows(forms,c.id),ours=rows.get(team)??empty(),theirs=rows.get(opponent)??empty(),side=team===m.home?0:1;
      const myRating=m.ratings?.[side]??snapshot.teamRatings?.[team];
      const theirRating=m.ratings?.[1-side]??snapshot.teamRatings?.[opponent];
      const clearRatings=finiteRating(myRating)&&finiteRating(theirRating);
      const isUpset=clearRatings?theirRating-myRating>=8:
        ours.games>=5&&theirs.games>=5&&rate(theirs)-rate(ours)>=.3;
      const fieldSize=m.fieldSize??entrants.get(c.id)?.size??0, seed=m.seedRanks?.[side];
      let weak=ours.earlyWeak===true;
      if(seed!==undefined&&fieldSize>0)weak=seed>fieldSize/2;
      else if(finiteRating(myRating)&&snapshot.teamRatings){
        const stronger=[...(entrants.get(c.id)??[])].filter(id=>
          finiteRating(snapshot.teamRatings![id]) && snapshot.teamRatings![id]>myRating).length;
        if(fieldSize>=4)weak=stronger>=Math.ceil(fieldSize/2);
      }
      const locked=m.topFinishTeam===team&&m.topFinish!==undefined&&m.topFinish>=1&&m.topFinish<=4;
      const advances=(!!bracket&&place>=1&&place<=4)||
        (snapshot.sport==='football-us'&&['디비저널','CCP 8강','CCP 준결승','CCP 결승','크라운볼'].includes(m.round??''));
      const upper=regular(m.round)&&topAfterRound(leagueRows(tables,c.id),team,snapshot.sport,fieldSize);
      const key=c.id+'|'+team;
      if(weak&&(locked||advances||upper)&&!settled.has(key)){
        output.set(m.id,{event:'underdog',fields:[name,c.name]});settled.add(key);
      } else if(isUpset)output.set(m.id,{event:'upset',fields:[name,rival,c.name]});
    }
    for(const m of today)book(forms,m);
    start=end;
  }
  return output;
}

/** A constructor finishing behind a rival elsewhere in the field did not necessarily contest the win. */
export function contextualRaceVoice(own:{id:string;name:string}, race:{
  name:string; ownPosition?:number; winnerTeamId?:string; winnerTeamName?:string;
}):Voice|undefined{
  if(race.ownPosition===2 && race.winnerTeamId && race.winnerTeamName &&
     areSportingRivals('racing',own.id,race.winnerTeamId))
    return {event:'rivalLoss',fields:[own.name,race.winnerTeamName,race.name]};
  return undefined;
}
