import {visible, type BattleConfig, type Sim} from './engine';
import {pick, soundtrack, type Scene} from './soundtrack';

export const SCENES: Record<string, Scene> = {
 port: {tracks: ['blue-harbor', 'blue-plot'], gap: 6, after: 4, fade: 4},
 campaign: {tracks: ['blue-plot', 'blue-harbor'], gap: 6, after: 4, fade: 4},
 hunt: {tracks: ['blue-silence'], gap: 3, fade: 4},
 modern: {tracks: ['blue-contact', 'blue-bearing'], gap: 2, fade: 4},
 historical: {tracks: ['blue-convoy', 'blue-bearing'], gap: 2, fade: 4},
 boss: {tracks: ['blue-leviathan'], gap: 2, fade: 4},
 deep: {tracks: ['blue-fathom'], gap: 3, fade: 4},
};
type Role = 'captain' | 'radar' | 'gunner' | 'weapons' | 'air' | 'officer' | 'damage' | 'lookout' | 'staff';
const ROLES: Record<string, Record<Role, string>> = {
 ko: {captain: '함장', radar: '레이더', gunner: '포술장', weapons: '무장관', air: '항공 지휘관', officer: '부장', damage: '응급반', lookout: '견시', staff: '참모'},
 en: {captain: 'Captain', radar: 'Radar', gunner: 'Gunnery', weapons: 'Weapons', air: 'Air operations', officer: 'Executive officer', damage: 'Damage control', lookout: 'Lookout', staff: 'Staff'},
 de: {captain: 'Kapitän', radar: 'Radar', gunner: 'Artillerie', weapons: 'Waffen', air: 'Flugleitung', officer: 'Erster Offizier', damage: 'Lecksicherung', lookout: 'Ausguck', staff: 'Stab'},
 fr: {captain: 'Capitaine', radar: 'Radar', gunner: 'Artillerie', weapons: 'Armes', air: 'Opérations aériennes', officer: 'Second', damage: 'Sécurité', lookout: 'Vigie', staff: 'État-major'},
 es: {captain: 'Capitán', radar: 'Radar', gunner: 'Artillería', weapons: 'Armas', air: 'Operaciones aéreas', officer: 'Segundo', damage: 'Control de daños', lookout: 'Vigía', staff: 'Estado Mayor'},
 ja: {captain: '艦長', radar: 'レーダー', gunner: '砲術長', weapons: '水雷長', air: '飛行長', officer: '副長', damage: '応急班', lookout: '見張り', staff: '参謀'},
 zh: {captain: '舰长', radar: '雷达', gunner: '枪炮长', weapons: '武器官', air: '航空指挥', officer: '副长', damage: '损管', lookout: '瞭望员', staff: '参谋'},
};
export function report(line: string, locale: string, options: {level?: 1 | 2 | 3; rest?: number} = {}) {
 const role = line.split('-')[0] as Role;
 soundtrack.say(`bw-${line}`, {who: (ROLES[locale.toLowerCase().split('-')[0]] ?? ROLES.en)[role], ...options});
}

/** A muffled gun: a low thump with a burst of filtered noise. */
let noise: AudioBuffer | null = null;
function gun(weapon: number) {
 soundtrack.effect((ac, out) => {
  const t = ac.currentTime, big = weapon === 0 ? 1 : .55;
  if (!noise || noise.sampleRate !== ac.sampleRate) { noise = ac.createBuffer(1, ac.sampleRate * .6, ac.sampleRate); const d = noise.getChannelData(0); for (let i = 0; i < d.length; i++) d[i] = (Math.random() * 2 - 1) * (1 - i / d.length) ** 3; }
  const src = ac.createBufferSource(), low = ac.createBiquadFilter(), g = ac.createGain();
  src.buffer = noise; low.type = 'lowpass'; low.frequency.setValueAtTime(900 * big + 250, t); low.frequency.exponentialRampToValueAtTime(110, t + .45);
  g.gain.setValueAtTime(.24 * big, t); g.gain.exponentialRampToValueAtTime(.001, t + .55);
  src.connect(low).connect(g).connect(out); src.start(t);
  const o = ac.createOscillator(), h = ac.createGain();
  o.frequency.setValueAtTime(96, t); o.frequency.exponentialRampToValueAtTime(30, t + .2); h.gain.setValueAtTime(.21 * big, t); h.gain.exponentialRampToValueAtTime(.001, t + .26);
  o.connect(h).connect(out); o.start(t); o.stop(t + .28);
 });
}

/** Follows one battle frame by frame. It only reads the simulation, so replays and scoring are not affected. */
export class BattleSound {
 private shot; private kill; private signal; private hp; private burn; private repair; private boost; private smoke; private sub; private cooldown; private focus = -1;
 private contacts = new Set<number>();
 private met = false;
 private critical; private retreat; private result; private salvos = 0; private begun = false; private lastGun = 0;
 constructor(private config: BattleConfig, s: Sim, private locale: string) {
  const u = s.units[0];
  this.shot = s.shotId; this.kill = Math.max(-1, ...s.log.map(e => e.id)); this.signal = Math.max(-1, ...(s.signals ?? []).map(x => x.tick));
  this.hp = u.hp; this.burn = u.burn; this.repair = u.repair; this.boost = u.boost; this.smoke = u.smoke; this.sub = u.sub; this.cooldown = u.abilityCd;
  this.critical = u.hp < u.ship.hp * .3; this.retreat = s.retreatAt !== undefined; this.result = s.result;
 }
 private say(line: string, level: 1 | 2 | 3 = 2, rest = 8) { report(line, this.locale, {level, rest}); }
 private fightScene() { return this.config.mode === 'raid' ? 'boss' : this.config.mode === 'campaign' || this.config.era === 'historical' ? 'historical' : 'modern'; }

 frame(s: Sim, focus: number) {
  const u = s.units[0], max = u.ship.hp;
  if (!this.begun) { this.begun = true; soundtrack.play('hunt'); if (this.config.mode === 'raid') this.say('staff-boss', 3); else this.say(this.config.mode === 'campaign' ? 'captain-stations2' : pick('bw-start', ['captain-stations1', 'captain-stations2']), 3); }

  // guns first: they are what everyone hears
  if (s.shotId > this.shot) {
   const mine = s.shots.find(p => p.owner === 0 && p.id > this.shot), at = performance.now();
   if (at - this.lastGun > 90) { this.lastGun = at; gun(mine?.weapon ?? 1); }
   if (mine) {
    const w = mine.weapon;
    if (w === 0) { if (this.salvos++ % 5 === 0) this.say(pick('bw-guns', ['gunner-guns1', 'gunner-guns2']), 1, 20); }
    else if (w === 1) this.say('gunner-secondary', 1, 60);
    else if (w === 2) this.say(pick('bw-torp', ['weapons-torpedo1', 'weapons-torpedo2']), 1, 18);
    else if (w === 3) this.say(pick('bw-missile', ['weapons-missile1', 'weapons-missile2']), 1, 18);
    else this.say(pick('bw-air', ['air-launch1', 'air-launch2']), 1, 25);
   }
   this.shot = s.shotId;
  }

  for (const e of s.units) if (e.team === 1 && e.hp > 0 && !this.contacts.has(e.id) && visible(s, e)) {
   this.contacts.add(e.id);
   if (!this.met) { this.met = true; this.say('radar-contact1', 2); } else this.say('radar-contact2', 1, 45);
  }
  if (this.met) soundtrack.play(u.sub > 0 && u.hp > 0 ? 'deep' : this.fightScene());

  if (focus !== this.focus) { this.focus = focus; if (focus > 0 && s.units[focus]?.hp > 0) this.say(pick('bw-target', ['gunner-target1', 'gunner-target2']), 1, 14); }
  for (const e of [...s.log].reverse()) if (e.id > this.kill) {
   this.kill = e.id;
   if (e.victim.team === 1) this.say(pick('bw-sunk', ['lookout-sunk1', 'lookout-sunk2']), e.attacker.id === 0 ? 2 : 1, e.attacker.id === 0 ? 4 : 14);
   else if (e.victim.id !== 0) this.say('lookout-lost', 1, 25);
  }
  for (const x of [...(s.signals ?? [])].reverse()) if (x.tick > this.signal) { this.signal = x.tick; if (x.kind === 'reinforce' && x.team === 0) this.say('radar-reinforce', 2, 20); }

  const lost = (this.hp - u.hp) / max;
  if (u.hp > 0) {
   if (lost > .11) this.say('damage-flood', 1, 40); else if (lost > .045) this.say('damage-hit', 1, 30);
   if (!this.critical && u.hp < max * .3) { this.critical = true; this.say(pick('bw-critical', ['officer-critical1', 'officer-critical2']), 3); }
   if (u.hp > max * .5) this.critical = false;
   if (u.burn > 0 && this.burn <= 0) this.say(pick('bw-fire', ['damage-fire1', 'damage-fire2']), 1, 25);
   if (u.repair > 0 && this.repair <= 0) this.say('damage-repair', 2, 4);
   if (u.repair <= 0 && this.repair > 0) this.say('damage-repaired', 1, 20);
   if (u.boost > 0 && this.boost <= 0) this.say('officer-boost', 2, 4);
   if (u.abilityCd > this.cooldown) this.say(u.sub > this.sub ? 'officer-dive' : u.smoke > this.smoke ? 'officer-smoke' : 'officer-decoy', 2, 4);
  }
  this.hp = u.hp; this.burn = u.burn; this.repair = u.repair; this.boost = u.boost; this.smoke = u.smoke; this.sub = u.sub; this.cooldown = u.abilityCd;
  if (!this.retreat && s.retreatAt !== undefined) { this.retreat = true; this.say('captain-retreat', 3); }
  if (s.result && !this.result) { this.result = s.result; if (s.result === 'victory') this.say(pick('bw-win', ['captain-win1', 'captain-win2']), 3); else if (s.result === 'defeat' && s.retreatAt === undefined) this.say(pick('bw-lose', ['captain-lose1', 'captain-lose2']), 3); }
 }
}
