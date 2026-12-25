// Orchestra and recorded voices for the two real-time games (World of Realms and Colliding Worlds use this same file).
// The Go engine asks for a scene or a line through window.lucidSound. When a file cannot be had, the answer is false and
// the engine plays its own generated sound instead, exactly as before.
// Nothing is fetched before the first click or key, and then only the current tune and one language of voices.
export function createSoundtrack({base, tag, scenes, music = 1}) {
  let ac = null, out = null, scene = '', playing = null, turn = 0, timer = 0, bag = [], last = '', disposed = false;
  let volume = {music: .6, voice: .8}, talking = 0, want = '', waiting = null;
  const shared = 'sf-summon'; // spoken in English whatever the language of the game; kept beside the pack of that language
  const packs = new Map(), broken = new Set(), clips = new Map(), abort = new AbortController();
  const url = path => `${base}${path}?v=${encodeURIComponent(tag)}`;
  async function bytes(path) {
    const r = await fetch(url(path), {signal: abort.signal});
    if (!r.ok) throw Object.assign(new Error(`${r.status} ${path}`), {missing: r.status === 404});
    return r.arrayBuffer();
  }
  function open() {
    if (disposed) return;
    if (ac) { if (ac.state !== 'running' && !document.hidden) void ac.resume().catch(() => {}); return; }
    try {
      ac = new AudioContext();
      out = {music: ac.createGain(), duck: ac.createGain(), voice: ac.createGain()};
      out.duck.connect(out.music); out.music.connect(ac.destination); out.voice.connect(ac.destination);
      level();
      if (ac.state !== 'running') void ac.resume().catch(() => {});
      if (scene) void next();
      if (want) void pack(want);
    } catch { ac = null; }
  }
  const gestures = ['pointerup', 'keydown', 'touchend'];
  for (const type of gestures) addEventListener(type, open, {capture: true, passive: true});
  function visible() {
    if (!ac) return;
    if (document.hidden) void ac.suspend().catch(() => {}); else void ac.resume().catch(() => {});
  }
  document.addEventListener('visibilitychange', visible);
  function level() {
    if (!ac) return;
    // At the default faders a line is as loud as the music under it, never louder.
    out.music.gain.setTargetAtTime(volume.music * volume.music * 1.125 * music, ac.currentTime, .05);
    out.voice.gain.setTargetAtTime(volume.voice * .42, ac.currentTime, .03);
  }
  function duck(on) { if (ac) out.duck.gain.setTargetAtTime(on ? .8 : 1, ac.currentTime, on ? .05 : .4); }
  function fade(seconds) {
    const p = playing;
    if (!p) return;
    playing = null; p.src.onended = null;
    p.gain.gain.cancelScheduledValues(ac.currentTime);
    p.gain.gain.setTargetAtTime(0, ac.currentTime, seconds / 3);
    p.src.stop(ac.currentTime + seconds * 1.4);
  }
  // Decoding at 32 kHz keeps everything these files hold and a third less memory than the device rate.
  const decode = data => new OfflineAudioContext(2, 1, 32000).decodeAudioData(data);
  // Every tune is heard once before any returns, and none twice in a row.
  function draw(tracks) {
    if (!bag.length) {
      bag = [...tracks];
      for (let i = bag.length - 1; i > 0; i--) { const j = Math.floor(Math.random() * (i + 1)); [bag[i], bag[j]] = [bag[j], bag[i]]; }
      if (bag.length > 1 && bag.at(-1) === last) bag.unshift(bag.pop());
    }
    return last = bag.pop();
  }
  async function next() {
    const me = ++turn, name = scene, s = scenes[name];
    clearTimeout(timer);
    if (!s) { fade(2.5); return; }
    const id = draw(s.tracks);
    fade(s.fade ?? 2.5);
    try {
      const buffer = await decode(await bytes(`music/${id}.mp3`));
      if (me !== turn || disposed) return;
      const src = ac.createBufferSource(), gain = ac.createGain();
      src.buffer = buffer;
      gain.gain.setValueAtTime(0, ac.currentTime);
      gain.gain.linearRampToValueAtTime(1, ac.currentTime + .5);
      src.connect(gain).connect(out.duck);
      src.onended = () => {
        if (playing?.src !== src) return;
        playing = null;
        if (!s.once) timer = setTimeout(() => { if (me === turn) void next(); }, (s.gap ?? 7) * 1000);
      };
      src.start();
      playing = {id, src, gain};
    } catch (e) {
      if (me !== turn || disposed) return;
      if (e?.missing) s.tracks = s.tracks.filter(t => t !== id);
      if (!s.tracks.length) broken.add(name); // the engine takes this scene back
      else timer = setTimeout(() => { if (me === turn) void next(); }, e?.missing ? 0 : 20000);
    }
  }
  function pack(lang) {
    let job = packs.get(lang);
    if (job?.failed && performance.now() > job.retry) job = null; // a lost connection is not the end of the voices
    if (!job) {
      job = {ready: false};
      if (lang !== shared) { for (const k of [...packs.keys()]) if (k !== shared) packs.delete(k); clips.clear(); }
      packs.set(lang, job);
      job.wait = (async () => {
        const [index, data] = await Promise.all([fetch(url(`voice/${lang}.json`), {signal: abort.signal}).then(r => { if (!r.ok) throw new Error(String(r.status)); return r.json(); }), bytes(`voice/${lang}.pack`)]);
        Object.assign(job, {index, data, ready: true});
        // The order given while the voices were still on their way is answered now, unless the moment has passed.
        const w = waiting; waiting = null;
        if (w && w.lang === lang && performance.now() - w.at < 6000) utter(job, w);
      })().catch(() => { job.failed = true; job.retry = performance.now() + 15000; });
    }
    return job;
  }
  async function speak(job, key, gain, pan, rate) {
    let buffer = clips.get(key);
    if (!buffer) {
      const [at, length] = job.index[key];
      buffer = await decode(job.data.slice(at, at + length));
      clips.set(key, buffer);
      if (clips.size > 60) clips.delete(clips.keys().next().value);
    }
    if (disposed) return;
    const src = ac.createBufferSource(), g = ac.createGain(), p = ac.createStereoPanner();
    src.buffer = buffer; src.playbackRate.value = rate; g.gain.value = gain; p.pan.value = Math.max(-1, Math.min(1, pan));
    src.connect(g).connect(p).connect(out.voice);
    talking++; duck(true);
    src.onended = () => { if (--talking === 0) duck(false); };
    src.start();
  }
  function utter(job, {keys, gain, pan, rate}) {
    const key = keys.split('|').find(k => job.index[k]);
    if (!key) return false;
    if (ac.state !== 'running' && !document.hidden) void ac.resume().catch(() => {});
    if (!document.hidden) void speak(job, key, gain, pan, rate).catch(() => {});
    return true;
  }
  return {
    /** Which music belongs to this moment. False: not available here, please play your own. */
    scene(name) {
      if (name && (!scenes[name] || broken.has(name))) return false;
      if (name === scene) return true;
      scene = name; bag = []; clearTimeout(timer);
      if (ac) void next();
      return true;
    },
    /** One spoken line; several keys separated by '|' are tried in order. */
    say(lang, keys, gain, pan, rate) {
      const job = ac ? pack(lang) : null;
      if (job?.failed) return false;
      const line = {lang, keys, gain, pan, rate, at: performance.now()};
      if (!job?.ready) { if (lang !== shared) want = lang; waiting = line; return true; } // still on its way: spoken when it arrives
      return utter(job, line);
    },
    voices(lang) { want = lang; if (ac && lang) void pack(lang); },
    volume(m, v) { volume = {music: m, voice: v}; level(); },
    get state() { return {context: ac?.state ?? 'none', scene, track: playing?.id ?? '', talking, voices: [...packs.keys()].find(k => k !== shared) ?? '', broken: [...broken]}; },
    dispose() {
      disposed = true; abort.abort(); clearTimeout(timer); turn++;
      for (const type of gestures) removeEventListener(type, open, {capture: true});
      document.removeEventListener('visibilitychange', visible);
      try { void ac?.close().catch(() => {}); } catch {}
      packs.clear(); clips.clear();
    },
  };
}
