import type {Match,Stats} from './baseball-types';
// Reconciles one finished game: club totals against the players' box-score lines (BB-01 / QA-01).
// Returns a list of mismatches; an empty list means the game is consistent.
// Known scoring exceptions that are checked as rules rather than equalities:
//  · RBI can be lower than runs (errors, double plays, steals of home are not credited),
//  · earned runs can be lower than runs (errors and extra-inning placed runners are unearned),
//  · plate appearances can exceed AB + BB (sacrifice bunts and flies).
const zero=():Stats=>({pa:0,ab:0,h:0,hr:0,r:0,rbi:0,bb:0,so:0,sb:0,outs:0,er:0,ha:0,bba:0,ks:0,w:0,l:0,sv:0});
export function boxTotals(m:Match,side:0|1){
 const total=zero(),ids=new Set(m.used[side]);
 for(const id of ids){const box=m.box[id];if(box)for(const key of Object.keys(total) as (keyof Stats)[])total[key]+=box[key]||0;}
 return total;
}
export function boxIssues(m:Match,decided=true):string[]{
 const issues:string[]=[],bat=[boxTotals(m,0),boxTotals(m,1)];
 const stray=Object.keys(m.box).filter(id=>!m.used[0].includes(id)&&!m.used[1].includes(id));
 if(stray.length)issues.push('box line for a player who never appeared: '+stray.join(','));
 for(const side of [0,1] as const){
  const us=bat[side],them=bat[1-side],name=side===0?'home':'away';
  if(us.r!==m.score[side])issues.push(`${name} runs ${m.score[side]} != batters' runs ${us.r}`);
  if(us.h!==m.hits[side])issues.push(`${name} hits ${m.hits[side]} != batters' hits ${us.h}`);
  if(us.h!==them.ha)issues.push(`${name} hits ${us.h} != hits allowed ${them.ha}`);
  if(us.bb!==them.bba)issues.push(`${name} walks ${us.bb} != walks allowed ${them.bba}`);
  if(us.so!==them.ks)issues.push(`${name} strikeouts ${us.so} != pitchers' strikeouts ${them.ks}`);
  if(them.er>m.score[side])issues.push(`${name} runs ${m.score[side]} < earned runs charged ${them.er}`);
  if(us.rbi>us.r)issues.push(`${name} RBI ${us.rbi} > runs ${us.r}`);
  if(us.hr>us.h||us.h>us.ab||us.ab+us.bb>us.pa)issues.push(`${name} batting line is impossible`);
  const line=(m.innings[side]||[]).reduce((n,v)=>n+(v||0),0);
  if(line!==m.score[side])issues.push(`${name} line score ${line} != runs ${m.score[side]}`);
 }
 if(m.finished){
  // The home staff pitches every top half in full; the away staff's last half can be short or unplayed.
  if(bat[0].outs!==3*m.inning&&!(m.bottom===false&&bat[0].outs===3*m.inning))issues.push(`home pitchers' outs ${bat[0].outs} != ${3*m.inning}`);
  if(bat[1].outs<3*(m.inning-1)||bat[1].outs>3*m.inning)issues.push(`away pitchers' outs ${bat[1].outs} outside ${3*(m.inning-1)}..${3*m.inning}`);
  if(decided){
   const tied=m.score[0]===m.score[1],winner=m.score[0]>m.score[1]?0:1;
   const w=[bat[0].w,bat[1].w],l=[bat[0].l,bat[1].l],sv=[bat[0].sv,bat[1].sv];
   if(tied){if(w[0]+w[1]+l[0]+l[1]+sv[0]+sv[1])issues.push('a tie has a pitching decision');}
   else{
    if(w[winner]!==1||w[1-winner]!==0)issues.push('winning pitcher is not exactly one on the winning club');
    if(l[1-winner]!==1||l[winner]!==0)issues.push('losing pitcher is not exactly one on the losing club');
    if(sv[winner]>1||sv[1-winner])issues.push('save credited wrongly');
    for(const id of m.used[winner]){const b=m.box[id];if(b&&b.w&&b.sv)issues.push('one pitcher has both the win and the save');}
   }
  }
 }
 return issues;
}
// Test hook: called for every committed game (user, assistant and background alike).
export const matchAudit:{hook?:(m:Match)=>void}={};
