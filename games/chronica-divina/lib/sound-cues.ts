'use client';
import {useEffect, useRef} from 'react';
import type {State} from './engine';
import {soundtrack, type Scene} from './soundtrack';

const SCENES: Record<string, Scene> = {
 galaxy: {tracks: ['chron-hymn', 'chron-quiet'], gap: 10, after: 5},
 city: {tracks: ['chron-city', 'chron-quiet'], gap: 9, after: 5},
 unknown: {tracks: ['chron-unknown', 'chron-quiet'], gap: 9, after: 5},
 accord: {tracks: ['chron-accord', 'chron-quiet'], gap: 9, after: 5},
 maker: {tracks: ['chron-maker', 'chron-hymn'], gap: 9, after: 5},
 war: {tracks: ['chron-crusade'], gap: .8, fade: 1.2},
 swarm: {tracks: ['chron-swallowed'], gap: .8, fade: 1.2},
};
const ADVISOR: Record<string, string> = {ko: '보좌관', en: 'Advisor', de: 'Beratung', fr: 'Conseil', es: 'Consejo', ja: '補佐官', zh: '顾问'};
/** Races whose arrival is a devouring tide rather than a war: the Kabila swarm and the Kingdom vanguard. */
const SWARM = new Set([4, 8]);

const look = (s: State) => ({
 realm: `${s.campaignOrigin ?? ''}:${s.emigrations}:${s.activeRealm}:${s.sandbox}`, day: s.day, started: s.started, journey: !!s.journey, surveyed: s.stats.surveyed, resolved: s.stats.resolved,
 combat: s.combat?.id ?? 0, ground: s.surface?.operation?.battle.id ?? 0, reports: s.surface?.reports.length ?? 0, battle: s.battle, research: s.research?.key ?? '', tech: Object.values(s.tech).reduce((a, b) => a + b, 0),
 colonies: s.worlds.filter(w => w.owner === 0).length, revolt: s.worlds.filter(w => w.rebellion).length, mega: s.megastructures.filter(m => m.stage === 3 && (m.ownerRealm ?? s.activeRealm) === s.activeRealm).length,
 weapon: s.superweapons.reduce((a, w) => a + (w.owned ? w.readyDay : 0), 0), owned: s.superweapons.filter(w => w.owned).length, incursions: s.invasions.length, outcome: s.outcome,
 diplomacy: s.diplomacy.map(d => ({treaty: d.treaty, relation: d.relation})),
});

/** Chooses the music from what is on screen and what is at stake, and gives the advisor and the envoys their lines. */
export function useChronicaSound({s, tab, selected, locale, faction}: {s: State | undefined; tab: string; selected: number; locale: string; faction: (index: number) => string}) {
 const seen = useRef<ReturnType<typeof look> | null>(null), greeted = useRef(new Set<number>()), names = useRef(faction);
 names.current = faction;
 useEffect(() => soundtrack.start(SCENES), []);
 useEffect(() => soundtrack.language(locale), [locale]);

 let scene = 'galaxy';
 if (s?.started) {
  const world = s.worlds[selected], foe = s.combat?.kind === 'invasion' ? s.factions[(s.worlds[s.combat.planet]?.owner ?? 0) - 1]?.race : undefined;
  if (s.combat || s.surface?.operation) scene = (foe !== undefined && SWARM.has(foe)) || world?.native === 'monsters' && !!s.surface?.operation ? 'swarm' : 'war';
  else if (s.invasions.length && tab === 'galaxy') scene = 'swarm';
  else if (tab === 'planet') scene = world?.owner === 0 ? 'city' : world && world.owner > 0 ? 'accord' : 'unknown';
  else if (tab === 'trade' || tab === 'fleet') scene = 'city';
  else if (tab === 'empire') scene = 'accord';
  else if (tab === 'science') scene = 'unknown';
  else if (tab === 'mega') scene = 'maker';
  if (s.outcome === 'won') scene = 'maker';
 }
 useEffect(() => soundtrack.play(scene), [scene]);

 useEffect(() => {
  if (!s) return;
  const old = seen.current, now = look(s);
  seen.current = now;
  const voice = s.admiral.portrait % 2 ? 'm' : 'f', lang = locale.toLowerCase().split('-')[0];
  const advise = (line: string, level: 1 | 2 | 3 = 2, rest = 12) => soundtrack.say(`hc-${voice}-${line}`, {who: ADVISOR[lang] ?? ADVISOR.en, level, rest});
  // The first snapshot is the saved campaign being opened; another realm or a new galaxy is not an event either.
  if (!old) return;
  if (!old.started && now.started || now.started && old.realm !== now.realm && now.day < 1) { greeted.current.clear(); advise('start', 3); return; }
  if (old.realm !== now.realm || now.day < old.day) { greeted.current.clear(); return; }

  if (now.outcome !== old.outcome && now.outcome !== 'playing') { advise(now.outcome === 'won' ? 'end' : 'fall', 3); return; }
  if (now.weapon !== old.weapon && now.owned === old.owned && now.owned > 0) advise('weapon', 3);
  if (now.combat && now.combat !== old.combat || now.ground && now.ground !== old.ground) advise('fleet', 3);
  else if (now.battle && now.battle !== old.battle && (now.battle.id !== old.battle?.id || now.battle.day !== old.battle?.day) && now.battle.victory) advise('victory');
  else if (now.reports > old.reports && s.surface?.reports.some(r => r.day >= old.day - 1 && r.actor === s.activeRealm && r.status === 'won')) advise('victory');
  if (now.incursions > old.incursions) advise('swarm', 3);
  if (now.revolt > old.revolt) advise('revolt', 3);
  if (now.mega > old.mega) advise('mega');
  if (now.resolved > old.resolved) advise('rite');
  if (old.research && !now.research && now.tech > old.tech) advise('research');
  if (now.colonies > old.colonies && !old.combat) advise('colony');
  if (now.surveyed > old.surveyed) advise('survey', 1, 25);
  if (now.journey && !old.journey) advise('jump', 1, 15);
  if (!now.journey && old.journey) advise('arrive', 1, 15);

  now.diplomacy.forEach((d, i) => {
   const was = old.diplomacy[i], race = s.factions[i]?.race;
   if (!was || race === undefined) return;
   const envoy = (line: string, level: 1 | 2 | 3 = 2) => { greeted.current.add(i); soundtrack.say(`hc-r${race}-${line}`, {who: names.current(i), level, rest: 20}); };
   if (d.treaty !== was.treaty) {
    if (d.treaty === 'war') envoy('war', 3);
    else if (d.treaty === 'trade' || d.treaty === 'alliance') { envoy('friend'); advise('treaty'); }
   } else if (d.relation - was.relation >= 10 && d.treaty !== 'war') envoy(greeted.current.has(i) ? 'friend' : 'greet');
   else if (was.relation > -50 && d.relation <= -50 && d.treaty !== 'war') envoy('hostile', 1);
  });
 }, [s, locale]);
}
