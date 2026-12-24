'use client';
import {useEffect, useRef} from 'react';
import type {Game} from './game';
import {isRealtimeBattle} from './naval-combat';
import {activeDisaster} from './disasters';
import {admiralAt, ports} from './world';
import {pick, soundtrack, type Scene} from './soundtrack';

const port = (id: string): Scene => ({tracks: [`azure-port-${id}`, 'azure-horizon'], gap: 7});
const SCENES: Record<string, Scene> = {
 'port-europe': port('europe'), 'port-orient': port('orient'), 'port-eastasia': port('eastasia'), 'port-spice': port('spice'), 'port-newworld': port('newworld'),
 sea: {tracks: ['azure-fairwind', 'azure-horizon', 'azure-night'], gap: 5},
 storm: {tracks: ['azure-storm'], gap: 1, fade: 1.2},
 battle: {tracks: ['azure-battle'], gap: .6, fade: .8, rest: 8},
 siege: {tracks: ['azure-siege'], gap: .6, fade: .8, rest: 8},
 ruins: {tracks: ['azure-ruins'], gap: 6},
 court: {tracks: ['azure-court'], gap: 8},
};

function harbour(id: number) {
 const p = ports[id];
 if (!p) return 'port-europe';
 if (p.region === '남극') return 'ruins';
 if (p.region === '유럽') return 'port-europe';
 if (p.region === '동아시아') return 'port-eastasia';
 if (p.region === '동남아시아' || p.region === '인도양') return 'port-spice';
 if (p.region === '중동·인도') return p.lon > 62 ? 'port-spice' : 'port-orient';
 if (p.region === '아프리카') return p.lat > 19 ? 'port-orient' : 'port-newworld';
 return 'port-newworld';
}

type Seen = {revision: number; admiral: number | null; voyage: number; disaster: string; battle: string; battleEnd: string; raid: string; raidEnd: string; siege: string; siegeEnd: number; find: string};
const look = (s: Game): Seen => ({
 revision: s.saveControl.resetRevision, admiral: s.admiral, voyage: s.voyage?.startedAt ?? 0, disaster: activeDisaster(s)?.id ?? '',
 battle: isRealtimeBattle(s.battle) ? s.battle.id : '', battleEnd: s.lastBattle?.id ?? '', raid: s.raid?.id ?? '', raidEnd: s.lastRaid?.id ?? '',
 siege: s.siege?.id ?? '', siegeEnd: s.lastSiege?.finishedAt ?? 0, find: s.lastExploration?.success ? s.lastExploration.id : '',
});

/** Chooses the music from where the fleet is, and lets the admiral speak when something happens. */
export function useAzureSound({s, ready, tab, facility, locale, name, now}: {s: Game; ready: boolean; tab: string; facility: string | null; locale: string; name: (text: string) => string; now: () => number}) {
 const seen = useRef<Seen | null>(null), timers = useRef<ReturnType<typeof setTimeout>[]>([]);
 useEffect(() => { soundtrack.start(SCENES); return () => { for (const t of timers.current) clearTimeout(t); }; }, []);
 useEffect(() => soundtrack.language(locale), [locale]);

 const fighting = isRealtimeBattle(s.battle) || !!s.raid, disaster = activeDisaster(s)?.id;
 const scene = !ready ? 'port-europe' : fighting ? 'battle' : s.siege ? 'siege' : disaster === 'storm' || disaster === 'mutiny' ? 'storm'
  : facility === 'ruins' || s.exploration ? 'ruins' : facility === 'palace' || facility === 'office' || tab === 'diplomacy' || tab === 'strategy' ? 'court'
  : s.voyage ? 'sea' : harbour(s.port);
 useEffect(() => soundtrack.play(scene), [scene]);

 useEffect(() => {
  if (!ready) return;
  const old = seen.current, now_ = look(s);
  seen.current = now_;
  // The first snapshot is the saved game being opened, not something that just happened.
  if (!old || old.revision !== now_.revision) return;
  const id = s.admiral, who = name(admiralAt(id)?.name ?? '');
  const admiral = (line: string, level: 1 | 2 | 3 = 2) => { if (id !== null) soundtrack.say(`az-${id}-${line}`, {who, level}); };
  const crew = (line: string) => soundtrack.say(`crew-${line}`, {level: 2, rest: 3});
  const later = (ms: number, act: () => void) => { timers.current.push(setTimeout(act, ms)); };
  const end = (won: boolean | null, group = '') => {
   for (const t of timers.current) clearTimeout(t);
   timers.current = [];
   if (won === null) { admiral('retreat', 3); return; }
   void soundtrack.sting(won ? 'azure-sting-win' : 'azure-sting-loss');
   admiral(group || (won ? 'win' : 'loss'), 3);
   if (won) crew('cheer');
  };
  const fight = (seconds: number) => {
   admiral('battle', 3); crew('charge');
   // Orders follow the course of the fight; a fight that is called off early clears them.
   if (seconds > 14) later(8500, () => { admiral('fire'); crew('aye'); });
   if (seconds > 20) later(16000, () => admiral(pick('azure-close', ['board', 'hold'])));
  };

  if (old.admiral !== now_.admiral && id !== null && !now_.battle) admiral('sign');
  if (now_.voyage && now_.voyage !== old.voyage) { void soundtrack.sting('azure-sting-depart'); admiral(pick('azure-depart', ['depart', 'depart', 'sign']), 3); crew('go'); }
  if (now_.battle && now_.battle !== old.battle) fight(isRealtimeBattle(s.battle) ? (s.battle.endsAt - now()) / 1000 : 0);
  if (now_.raid && now_.raid !== old.raid) fight(s.raid ? (s.raid.endsAt - now()) / 1000 : 0);
  if (now_.siege && now_.siege !== old.siege) { admiral('battle', 3); crew('charge'); later(9000, () => admiral('board')); }
  if (now_.battleEnd && now_.battleEnd !== old.battleEnd && s.lastBattle) end(s.lastBattle.outcome === 'retreat' ? null : s.lastBattle.outcome === 'win');
  if (now_.raidEnd && now_.raidEnd !== old.raidEnd) end(true);
  if (now_.siegeEnd && now_.siegeEnd !== old.siegeEnd && s.lastSiege) end(s.lastSiege.success);
  if (now_.disaster && now_.disaster !== old.disaster) { if (now_.disaster === 'mutiny') { soundtrack.say('crew-mutiny', {level: 3}); admiral('mutiny'); } else if (now_.disaster === 'storm') admiral('storm', 3); else admiral('hold'); }
  if (now_.find && now_.find !== old.find) { void soundtrack.sting('azure-sting-discover'); admiral('discover', 3); crew('cheer'); }
 }, [s, ready, name, now]);
}
