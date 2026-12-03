import type {State} from './empire-game';
import type {Bulletin} from './season-bulletin';
import {standingBulletin} from './season-bulletin';
import {standingFacts} from './standing-facts';
import {playerEventFacts} from './player-event-facts';
import {footballDate} from './football-rules';

export function leagueBulletins(s:State):Bulletin[]{
 const owned=new Set(s.clubs.filter(c=>!c.expired).map(c=>c.id));
 const feed=new Map((s.clubNews||[]).map(f=>[f.id,f]));
 for(const f of standingFacts(s).filter(f=>owned.has(f.teamId)).map(standingBulletin))feed.set(f.id,f);
 for(const f of playerEventFacts(s))feed.set(f.id,f);
 return [...feed.values()].sort((a,b)=>b.date.localeCompare(a.date)||a.id.localeCompare(b.id));
}
export function cacheLeagueBulletins(s:State){
 const cutoff=footballDate(Math.max(1,s.week-104));
 s.clubNews=leagueBulletins(s).filter(f=>f.date>=cutoff).slice(0,600);
}
