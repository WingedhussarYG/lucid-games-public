// Music, spoken lines and short stings. The same file is used by Azure Voyage, Bluewater Command and Chronica Divina;
// each game's own scene and line choices live in lib/sound-cues.ts.
export type Volume = {on: boolean; music: number; voice: number; fx: number; captions: boolean};
export type Caption = {who?: string; text: string} | null;
export type Scene = {
 tracks: string[];
 /** Seconds of silence between two tracks. */
 gap?: number;
 /** Seconds to stay on the previous scene before this one takes over (used when a fight ends). */
 after?: number;
 /** Seconds of quiet when leaving this scene, so that a sting can be heard on its own. */
 rest?: number;
 fade?: number;
};
type Clip = [offset: number, length: number, text: string];
type Pack = {bytes: ArrayBuffer; clips: Record<string, Clip>};
type Line = {key: string; who?: string; level: number; until: number};

const KEY = 'lucid-sound:v1';
const BASE = '/audio/';
export const defaults: Volume = {on: true, music: .6, voice: .9, fx: .7, captions: true};
// At the default faders a line is as loud as the music under it, never louder. Trims rather than defaults, so that saved faders follow too.
const TRIM = {music: .75, voice: .24, duck: .8};
const clamp = (n: unknown, d: number) => typeof n === 'number' && Number.isFinite(n) ? Math.min(1, Math.max(0, n)) : d;

function load(): Volume {
 try {
  const v = JSON.parse(localStorage.getItem(KEY) || '{}');
  return {on: v.on !== false, music: clamp(v.music, defaults.music), voice: clamp(v.voice, defaults.voice), fx: clamp(v.fx, defaults.fx), captions: v.captions !== false};
 } catch { return {...defaults}; }
}

class Soundtrack {
 private ac: AudioContext | null = null;
 private bus!: {music: GainNode; duck: GainNode; voice: GainNode; fx: GainNode};
 private vol: Volume = defaults;
 private started = false;
 private scenes: Record<string, Scene> = {};
 private scene = '';
 private playing: {id: string; scene: string; src: AudioBufferSourceNode; gain: GainNode} | null = null;
 private turn = 0;
 private timer = 0;
 private heard: string[] = [];
 private lang = 'ko';
 private packs = new Map<string, Promise<Pack | null>>();
 private queue: Line[] = [];
 private speaking: {src: AudioBufferSourceNode; level: number} | null = null;
 private busy = false;
 private last = new Map<string, number>();
 private watchers = new Set<() => void>();
 private caption: Caption = null;

 /** Called once by the game. Nothing is fetched or played before the visitor's first click or key. */
 start(scenes: Record<string, Scene>) {
  this.scenes = scenes;
  if (this.started || typeof window === 'undefined') return;
  this.started = true;
  this.vol = load();
  this.tell();
  const wake = () => { if (this.vol.on) this.open(); };
  for (const type of ['pointerup', 'keydown', 'touchend']) addEventListener(type, wake, {capture: true, passive: true});
  document.addEventListener('visibilitychange', () => {
   if (!this.ac) return;
   if (document.hidden) void this.ac.suspend().catch(() => {});
   else if (this.vol.on) void this.ac.resume().catch(() => {});
  });
 }

 private open() {
  if (this.ac) { if (this.ac.state !== 'running' && !document.hidden) void this.ac.resume().catch(() => {}); return; }
  try {
   const ac = this.ac = new AudioContext(), node = () => ac.createGain();
   this.bus = {music: node(), duck: node(), voice: node(), fx: node()};
   this.bus.duck.connect(this.bus.music);
   for (const g of [this.bus.music, this.bus.voice, this.bus.fx]) g.connect(ac.destination);
   this.levels(0);
   if (ac.state !== 'running') void ac.resume().catch(() => {});
   if (this.scene) this.next();
   void this.pack(this.lang);
  } catch { this.ac = null; }
 }

 private levels(time = .08) {
  if (!this.ac) return;
  // The faders follow loudness, not raw amplitude.
  const at = this.ac.currentTime, set = (g: GainNode, v: number, trim = 1) => g.gain.setTargetAtTime(this.vol.on ? v * v * trim : 0, at, Math.max(.001, time));
  set(this.bus.music, this.vol.music, TRIM.music); set(this.bus.voice, this.vol.voice, TRIM.voice); set(this.bus.fx, this.vol.fx);
 }

 get volume() { return this.vol; }
 get subtitle() { return this.caption; }
 set(change: Partial<Volume>) {
  const was = this.vol.on;
  this.vol = {...this.vol, ...change};
  try { localStorage.setItem(KEY, JSON.stringify(this.vol)); } catch {}
  this.levels();
  if (this.vol.on && !was) { this.open(); void this.ac?.resume().catch(() => {}); }
  if (!this.vol.on) { this.queue = []; this.hush(); const ac = this.ac; if (ac) setTimeout(() => { if (!this.vol.on) void ac.suspend().catch(() => {}); }, 400); }
  this.tell();
 }
 watch = (fn: () => void) => { this.watchers.add(fn); return () => { this.watchers.delete(fn); }; };
 private tell() { for (const fn of this.watchers) fn(); }
 private show(c: Caption) { this.caption = c; this.tell(); }

 private async bytes(path: string) {
  const r = await fetch(BASE + path);
  if (!r.ok) throw new Error(`${r.status} ${path}`);
  return r.arrayBuffer();
 }

 // ---------------------------------------------------------------- music
 play(name: string) {
  if (name === this.scene) return;
  const from = this.scene;
  this.scene = name;
  if (!this.ac) return;
  clearTimeout(this.timer);
  const quiet = this.playing ? this.scenes[from]?.rest ?? 0 : 0, wait = quiet || (from && this.playing ? this.scenes[name]?.after ?? 0 : 0);
  if (quiet) { this.turn++; this.fade(1.6); }
  if (wait) this.timer = window.setTimeout(() => this.next(), wait * 1000);
  else this.next();
 }

 private fade(seconds: number) {
  const p = this.playing, ac = this.ac;
  if (!p || !ac) return;
  this.playing = null;
  p.src.onended = null;
  const at = ac.currentTime;
  p.gain.gain.cancelScheduledValues(at);
  p.gain.gain.setTargetAtTime(0, at, seconds / 3);
  p.src.stop(at + seconds * 1.4);
 }

 private async next() {
  const ac = this.ac, name = this.scene, scene = this.scenes[name], turn = ++this.turn;
  if (!ac || !scene?.tracks.length) { this.fade(2.5); return; }
  // Two scenes may share a track: let it play on.
  if (this.playing && this.playing.scene !== name && scene.tracks.includes(this.playing.id)) { this.playing.scene = name; return; }
  const fresh = scene.tracks.filter(t => !this.heard.includes(t));
  const pool = fresh.length ? fresh : scene.tracks.filter(t => t !== this.heard.at(-1)).concat(scene.tracks.length === 1 ? scene.tracks : []);
  const id = pool[Math.floor(Math.random() * pool.length)] ?? scene.tracks[0];
  this.fade(scene.fade ?? 2.5);
  try {
   const buffer = await ac.decodeAudioData(await this.bytes(`music/${id}.mp3`));
   if (turn !== this.turn || this.ac !== ac) return;
   const src = ac.createBufferSource(), gain = ac.createGain();
   src.buffer = buffer;
   gain.gain.setValueAtTime(0, ac.currentTime);
   gain.gain.linearRampToValueAtTime(1, ac.currentTime + .6);
   src.connect(gain).connect(this.bus.duck);
   src.onended = () => {
    if (this.playing?.src !== src) return;
    this.playing = null;
    const gap = this.scenes[this.scene]?.gap ?? 6;
    this.timer = window.setTimeout(() => { if (!this.playing) void this.next(); }, gap * 1000);
   };
   src.start();
   this.playing = {id, scene: name, src, gain};
   this.heard = [...this.heard.filter(t => t !== id), id].slice(-6);
  } catch {
   if (turn === this.turn) this.timer = window.setTimeout(() => { if (turn === this.turn) void this.next(); }, 30000);
  }
 }

 /** A short flourish over the music: the music steps back until it is over. */
 async sting(id: string) {
  const ac = this.ac;
  if (!ac || !this.vol.on || document.hidden) return;
  try {
   const buffer = await ac.decodeAudioData(await this.bytes(`music/${id}.mp3`)), src = ac.createBufferSource();
   src.buffer = buffer; src.connect(this.bus.music);
   this.duck(.12, .25);
   src.onended = () => { if (!this.speaking) this.duck(1, 1.2); };
   src.start();
  } catch {}
 }

 private duck(level: number, time: number) {
  if (!this.ac) return;
  const g = this.bus.duck.gain, at = this.ac.currentTime;
  g.cancelScheduledValues(at); g.setTargetAtTime(level, at, time / 3);
 }

 // ---------------------------------------------------------------- voices
 language(locale: string) {
  const lang = locale.toLowerCase().split('-')[0];
  if (lang === this.lang) return;
  this.lang = lang; this.queue = []; this.hush();
  if (this.ac) void this.pack(lang);
 }

 private pack(lang: string) {
  let job = this.packs.get(lang);
  if (!job) {
   job = (async () => {
    const [clips, bytes] = await Promise.all([fetch(`${BASE}voice/${lang}.json`).then(r => { if (!r.ok) throw new Error(String(r.status)); return r.json() as Promise<Record<string, Clip>>; }), this.bytes(`voice/${lang}.pack`)]);
    return {clips, bytes};
   })().catch(() => { this.packs.delete(lang); return null; });
   this.packs.clear();
   this.packs.set(lang, job);
  }
  return job;
 }

 /**
  * Speak a line. level 3 cuts in, 2 waits its turn, 1 is dropped when someone is already talking.
  * `rest` is how many seconds must pass before the same line may be heard again.
  */
 say(key: string, {who, level = 2, rest = 6}: {who?: string; level?: 1 | 2 | 3; rest?: number} = {}) {
  if (!this.ac || !this.vol.on || document.hidden) return;
  const now = performance.now();
  if (now - (this.last.get(key) ?? -1e9) < rest * 1000) return;
  if (level === 1 && (this.busy || this.queue.length)) return;
  if (level === 3) { this.queue = this.queue.filter(l => l.level === 3); if (this.speaking && this.speaking.level < 3) this.hush(); }
  this.last.set(key, now);
  this.queue.push({key, who, level, until: now + 5000});
  this.queue.sort((a, b) => b.level - a.level);
  this.queue.length = Math.min(this.queue.length, 3);
  void this.talk();
 }

 private hush() {
  const s = this.speaking;
  if (s) { try { s.src.stop(); } catch {} }
 }

 private async talk() {
  if (this.busy) return;
  this.busy = true;
  try {
   for (let line = this.queue.shift(); line; line = this.queue.shift()) {
    const ac = this.ac, lang = this.lang;
    if (!ac || performance.now() > line.until) continue;
    const pack = await this.pack(lang), clip = pack?.clips[line.key];
    if (!pack || !clip || lang !== this.lang) continue;
    const buffer = await ac.decodeAudioData(pack.bytes.slice(clip[0], clip[0] + clip[1])), src = ac.createBufferSource();
    src.buffer = buffer; src.connect(this.bus.voice);
    this.duck(TRIM.duck, .12);
    this.speaking = {src, level: line.level};
    if (clip[2]) this.show({who: line.who, text: clip[2]});
    await new Promise<void>(done => {
     // A suspended page never fires onended, so there is a timer as well.
     const guard = window.setTimeout(done, buffer.duration * 1000 + 4000);
     src.onended = () => { clearTimeout(guard); done(); };
     src.start();
    });
    this.speaking = null;
    this.show(null);
    await new Promise(r => setTimeout(r, 160));
   }
  } catch {} finally {
   this.speaking = null; this.busy = false;
   if (this.caption) this.show(null);
   this.duck(1, .9);
   if (this.queue.length) void this.talk();
  }
 }

 // ---------------------------------------------------------------- effects
 /** Gives a game's own generated effect the shared context and the effects volume. */
 effect(make: (ac: AudioContext, out: AudioNode) => void) {
  if (this.ac?.state === 'running' && this.vol.on && this.vol.fx > 0) try { make(this.ac, this.bus.fx); } catch {}
 }

 get state() { return {context: this.ac?.state ?? 'none', scene: this.scene, track: this.playing?.id ?? '', speaking: !!this.speaking, language: this.lang}; }
}

export const soundtrack = new Soundtrack();
declare global { interface Window { __soundtrack?: Soundtrack } }
if (typeof window !== 'undefined') window.__soundtrack = soundtrack;
/** Picks one of several takes without repeating the one used last time. */
const lastPick = new Map<string, number>();
export function pick<T>(group: string, options: readonly T[]): T {
 let i = Math.floor(Math.random() * options.length);
 if (options.length > 1 && i === lastPick.get(group)) i = (i + 1) % options.length;
 lastPick.set(group, i);
 return options[i];
}
