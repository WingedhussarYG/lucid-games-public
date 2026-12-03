export type StandingKind = 'clinch' | 'bottom' | 'relegation' | 'trophy';
export type StandingAward = 'league' | 'regular' | 'playoff' | 'driver' | 'constructor' | 'none';
export type StandingFact = {
  id: string;
  kind: StandingKind;
  date: string;
  teamId: string;
  competitionId: string;
  season: number;
  rank?: number;
  fields: [string, string];
  award: StandingAward;
  national?: boolean;
  participantId?: string;
};

// Maximum and actual additions in this fixture. A baseball draw removes a game
// from the schedule but adds neither a win nor a loss to either percentage.
export type RankEvent = {
  date: string;
  entrants: string[];
  max: number;
  earned?: number[];
  ignoredDraw?: boolean;
};
export function versus(date: string, home: string, away: string, score: readonly number[] | null | undefined,
                       win: number, draw = 0, excludeDraw = false): RankEvent {
  const event: RankEvent = { date, entrants: [home, away], max: win };
  if (score && Number.isFinite(score[0]) && Number.isFinite(score[1])) {
    const [a,b] = score;
    event.earned = a > b ? [win,0] : a < b ? [0,win] : [draw,draw];
    event.ignoredDraw = a === b && excludeDraw;
  }
  return event;
}
type Plan = {
  season: number; id: string; label: string; ids: string[]; events: RankEvent[];
  name: (id: string) => string; award: StandingAward;
  percentage?: boolean; last?: boolean; down?: number;
  // Unscheduled but certain remaining fixtures, e.g. before a league split.
  pending?: number;
  pendingGames?: number;
  prior?: (id: string) => {points:number; games:number};
  // A split-group membership becomes known at the end of round one.
  notBefore?: string;
  // This is called only at a terminal tie. Reuse the game's own tiebreak.
  order?: () => string[];
  allowFirstTie?: boolean;
  allowDropTie?: boolean;
  only?: string;
};
type Row = { id: string; min: number; max: number; games: number; left: number };
export function standingFact(kind: StandingKind, award: StandingAward, season: number,
                             competitionId: string, title: string, teamId: string,
                             name: string, date: string, rank?: number): StandingFact {
  const id = [season, competitionId, kind, teamId].join(':');
  return { id, kind, award, season, competitionId, teamId, date, rank, fields: [name,title] };
}

/** Rebuild the earliest guaranteed date from stored results. Saving, UI
 * refreshes, auto-progress, a second device and rewinding share the same IDs.
 * Binary search is valid because a team's worst case can only improve while
 * its opponents' best cases can only worsen. Use strict comparisons until
 * every fixture is played (score differences may change while games remain).
 */
export function tableFacts(p: Plan): StandingFact[] {
  const ids = new Set(p.ids);
  if (ids.size < 2 || (p.only && !ids.has(p.only))) return [];
  const es = p.events.filter(e => e.entrants.some(id => ids.has(id)));
  const dates = [...new Set(es.filter(e => e.earned).map(e => e.date))].sort();
  if (!dates.length) return [];
  const memo = new Map<number, Row[]>();
  const rowsAt = (index: number): Row[] => {
    const hit = memo.get(index);
    if (hit) return hit;
    const date = dates[index], pending = p.pending ?? 0;
    const rows = new Map([...ids].map(id => {
      const prior=p.prior?.(id);
      return [id,{id,min:prior?.points||0,max:0,games:prior?.games||0,left:pending,open:p.pendingGames??pending}];
    }));
    for (const e of es) {
      const settled = e.earned && e.date <= date;
      for (let i=0;i<e.entrants.length;i++) {
        const row = rows.get(e.entrants[i]);
        if (!row) continue;
        if (settled) {
          row.min += e.earned![i] || 0;
          if (!e.ignoredDraw) row.games++;
        } else {
          row.left += e.max;
          row.open++;
        }
      }
    }
    for (const row of rows.values()) {
      row.max = row.min + row.left;
      if (p.percentage) {
        const total = Math.max(1,row.games + row.open);
        row.min /= total;
        row.max /= total;
      }
    }
    const values = [...rows.values()];
    memo.set(index,values);
    return values;
  };
  const lastDay = dates.length-1, current = rowsAt(lastDay);
  // Missing fixtures for any entered participant cannot prove a title.
  if ([...ids].some(id => !es.some(e => e.entrants.includes(id)))) return [];
  let finalOrder: string[] | undefined;
  function fixed(rows: Row[], id: string, kind: 'clinch'|'bottom'|'relegation'): boolean {
    const row=rows.find(r=>r.id===id)!;
    const others=rows.filter(r=>r.id!==id);
    if (kind==='clinch' && others.every(r=>row.min>r.max)) return true;
    if (kind==='bottom' && others.every(r=>row.max<r.min)) return true;
    if (kind==='relegation' && others.filter(r=>row.max<r.min).length>=ids.size-(p.down??0)) return true;
    if (!p.order || rows.some(r=>r.left>0) || kind==='clinch' && p.allowFirstTie===false || kind==='relegation' && p.allowDropTie===false) return false;
    finalOrder ??= p.order().filter(x=>ids.has(x));
    const place=finalOrder.indexOf(id);
    if (place<0 || finalOrder.length!==ids.size) return false;
    return kind==='clinch' ? place===0 : kind==='bottom' ? place===ids.size-1 : place>=ids.size-(p.down??0);
  }
  const facts: StandingFact[]=[];
  const kinds: Array<'clinch'|'bottom'|'relegation'>=[];
  if(p.award!=='none') kinds.push('clinch');
  if(p.last) kinds.push('bottom');
  if(p.down && p.down<ids.size) kinds.push('relegation');
  for(const row of current) {
    if (p.only && p.only!==row.id) continue;
    for(const kind of kinds) {
      if(!fixed(current,row.id,kind)) continue;
      let lo=0, hi=lastDay;
      while(lo<hi){
        const mid=Math.floor((lo+hi)/2);
        if(fixed(rowsAt(mid),row.id,kind)) hi=mid; else lo=mid+1;
      }
      const date=p.notBefore && dates[lo]<p.notBefore?p.notBefore:dates[lo];
      const rank=kind==='clinch'?1:kind==='bottom'?ids.size:undefined;
      facts.push(standingFact(kind,kind==='clinch'?p.award:'none',p.season,p.id,p.label,row.id,p.name(row.id),date,rank));
    }
  }
  return facts;
}
