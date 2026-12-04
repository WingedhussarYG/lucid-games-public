// Lucid Games Public: one unified save file for all games.
// File: {"format":"lucid-public-save","version":1,"edition":"public","games":{<id>:{"saves":[slot envelopes]} | {"files":{<name>:<base64>}}}}
// Every game runs on this one address, so a hidden frame of the game can read and write that game's saves directly.
import { PREVIOUS, migrationKey, migrationData, sha256hex } from '/_site/saves.mjs';
const I = window.lgpI18n, D = window.__LGP_HOME__.data, FORMAT = 'lucid-public-save';
const ready = Object.keys(D.games).filter(id => D.games[id].status === 'ready');
const name = id => I.title(id), status = document.getElementById('save-status'), say = t => { status.textContent = t; };
const isRts = id => D.games[id].kind === 'static';
function runJob(id, mode, job, onProgress = () => {}) {
  return new Promise((resolve, reject) => {
    const frame = document.createElement('iframe'); frame.hidden = true; frame.src = '/play/' + id + '/transfer/?mode=' + mode;
    const timer = setTimeout(() => finish(Error(I.t('svTimeout'))), 300000);
    function finish(error, value) { clearTimeout(timer); removeEventListener('message', onMessage); frame.remove(); error ? reject(error) : resolve(value); }
    function onMessage(e) {
      if (e.source !== frame.contentWindow || e.origin !== location.origin) return;
      if (e.data?.lgpTransfer === 'ready') frame.contentWindow.postMessage({ lgpJob: job }, location.origin);
      if (e.data?.lgpTransfer === 'progress') onProgress(e.data);
      if (e.data?.lgpTransfer === 'done') e.data.error ? finish(Error(e.data.error)) : finish(null, e.data.result);
    }
    addEventListener('message', onMessage); document.body.append(frame);
  });
}
const toB64 = async bytes => { const url = await new Promise(r => { const f = new FileReader(); f.onload = () => r(f.result); f.readAsDataURL(new Blob([bytes])); }); return url.slice(url.indexOf(',') + 1); };
const fromB64 = s => Uint8Array.from(atob(s), c => c.charCodeAt(0));
const safeName = n => typeof n === 'string' && n.length > 0 && n.length <= 220 && !/[\\/<>:"|?*\x00-\x1f]/.test(n) && !n.startsWith('.') && !/[. ]$/.test(n);
function parts(entry) {
  const saves = entry?.saves; if (!Array.isArray(saves) || saves.length > 10) throw Error(I.t('svInvalid'));
  if (saves.some(s => !['player', 'sandbox'].includes(s?.payload?.mode))) throw Error(I.t('svInvalid'));
  return ['player', 'sandbox'].map(mode => [mode, saves.filter(s => s.payload.mode === mode)]).filter(([, list]) => list.length);
}
function rtsFiles(entry) {
  const files = entry?.files; if (!files || typeof files !== 'object' || Array.isArray(files)) throw Error(I.t('svInvalid'));
  const list = Object.entries(files); if (list.length > 5000 || list.some(([n, b]) => !safeName(n) || typeof b !== 'string' || !/^[A-Za-z0-9+/]*={0,2}$/.test(b))) throw Error(I.t('svInvalid'));
  return list;
}
async function exportGame(id) {
  if (isRts(id)) { const files = {}; for (const [n, bytes] of await window.lgpRts.files(id)) if (safeName(n)) files[n] = await toB64(bytes); return Object.keys(files).length ? { files } : null; }
  const saves = []; for (const mode of ['player', 'sandbox']) saves.push(...(await runJob(id, mode, { action: 'export' })).saves); return saves.length ? { saves } : null;
}
// progress of an upload: the bar runs over the games of the file, and within a game over its modes and steps
const bar = document.getElementById('save-progress');
function show(i, n, id, part = 0, step = '', count = '') {
  bar.hidden = false; bar.value = Math.min(1, (i + part) / n);
  say(`${name(id)} (${i + 1}/${n}) · ${step ? I.t(step) : I.t('svWorking')}${count ? ' ' + count : ''}`);
}
const STEP = { convert: 'svStepConvert', check: 'svStepCheck', apply: 'svStepApply' };
// one portable game: each mode in one transfer frame, which checks every slot (converting previous-edition slots first)
// and writes them only when all pass
async function applyPortable(id, entry, previous, report) {
  const modes = parts(entry); let dropped = 0;
  for (const [k, [mode, list]] of modes.entries()) {
    const job = previous ? { action: 'convert', origin: 'private-v1', apply: true, saves: list } : { action: 'import', saves: list };
    const r = await runJob(id, mode, job, p => report((k + (p.step === 'apply' ? 0.9 : 0.85 * p.done / Math.max(1, p.total))) / modes.length, STEP[p.step], p.step === 'apply' ? '' : `${p.done}/${p.total}`));
    dropped += r?.dropped || 0;
  }
  return dropped;
}
// a strategy game from the previous edition: its app/migrate-private.mjs converts the files here
async function convertRts(id, entry) {
  const hook = new URL('/play/' + id + '/app/migrate-private.mjs', location.href).href;
  rtsFiles(entry); let migrate; try { migrate = (await import(hook)).migratePrivate; } catch {}
  if (typeof migrate !== 'function') throw Error('NO_MIGRATION');
  const out = await migrate({ files: entry.files }, { origin: 'private-v1', game: id, hash: sha256hex, data: migrationData(hook) });
  rtsFiles(out); return { files: out.files, dropped: Number.isInteger(out.dropped) && out.dropped > 0 ? out.dropped : 0 };
}
async function each(ids, fn) { let i = 0; const failed = []; for (const id of ids) { say(`${name(id)} · ${I.t('svWorking')} (${++i}/${ids.length})`); try { await fn(id); } catch (e) { failed.push(name(id) + ': ' + e.message); } } return failed; }
let busy = false; const guard = fn => async (...a) => { if (busy) return; busy = true; document.body.classList.add('busy'); try { await fn(...a); } catch (e) { say(I.t('svFailed') + e.message); } finally { busy = false; document.body.classList.remove('busy'); } };
document.getElementById('save-download').onclick = guard(async () => {
  const out = {}, failed = await each(ready, async id => { const entry = await exportGame(id); if (entry) out[id] = entry; });
  const names = Object.keys(out); if (!names.length) return say(failed.length ? I.t('svFailed') + failed.join(' / ') : I.t('svNone'));
  const a = document.createElement('a'); a.href = URL.createObjectURL(new Blob([JSON.stringify({ format: FORMAT, version: 1, edition: 'public', games: out })], { type: 'application/json' }));
  a.download = 'Lucid-Public-Saves-' + new Date().toISOString().slice(0, 10) + '.lpsave.json'; a.click(); setTimeout(() => URL.revokeObjectURL(a.href), 1000);
  say(I.t('svDownloaded') + names.map(name).join(', ') + (failed.length ? ' · ' + I.t('svFailed') + failed.join(' / ') : ''));
});
document.getElementById('save-upload').onchange = guard(async event => {
  const file = event.target.files[0]; event.target.value = ''; if (!file) return;
  say(I.t('svWorking'));
  let data; try { data = JSON.parse(await file.text()); } catch { throw Error(I.t('svInvalid')); }
  await applyUnified(data);
});
// writes the games of one unified save file into this browser (asks first unless told the visitor already agreed)
async function applyUnified(data, asked = false) {
  if (!data || typeof data !== 'object' || data.version !== 1 || !data.games || typeof data.games !== 'object' || Array.isArray(data.games)) throw Error(I.t('svInvalid'));
  // a file of this edition, or a unified file from the previous edition (recognised by its hashed format name)
  const previous = data.format !== FORMAT && await migrationKey('format', data.format) === PREVIOUS.format;
  if (!previous && (data.format !== FORMAT || data.edition !== 'public')) throw Error(I.t('svInvalid'));
  const filled = e => e && typeof e === 'object' && (Array.isArray(e.saves) ? e.saves.length > 0 : !!e.files && typeof e.files === 'object' && Object.keys(e.files).length > 0);
  const list = [];
  for (const [raw, entry] of Object.entries(data.games)) {
    const id = previous ? PREVIOUS.games[await migrationKey('game', raw)] || raw : raw;
    if (ready.includes(id) && filled(entry) && !list.some(x => x.id === id)) list.push({ id, entry });
  }
  if (!list.length) throw Error(I.t('svEmpty'));
  // quick shape checks before asking; each game's slots are checked in full right before they are written
  const bad = [], good = list.filter(({ id, entry }) => { try { isRts(id) ? rtsFiles(entry) : parts(entry); return true; } catch (e) { bad.push(name(id) + ': ' + e.message); return false; } });
  if (!good.length) throw Error(bad.join(' / '));
  if (!asked && !confirm(I.t('svConfirm') + '\n\n' + good.map(({ id }) => '· ' + name(id)).join('\n'))) return say('');
  const done = [], failed = []; let dropped = 0;
  try {
    for (const [i, { id, entry }] of good.entries()) {
      const report = (part, step, count) => show(i, good.length, id, part, step, count);
      report(0);
      try {
        if (isRts(id)) {
          const r = previous ? await convertRts(id, entry) : { files: entry.files, dropped: 0 };
          report(0.5, 'svStepApply'); await window.lgpRts.store(id, rtsFiles(r).map(([n, b]) => [n, fromB64(b)])); dropped += r.dropped;
        } else dropped += await applyPortable(id, entry, previous, report);
        done.push(id);
      } catch (e) { failed.push(name(id) + ': ' + (e.message === 'NO_MIGRATION' ? I.t('svNoMigration') : e.message)); }
    }
  } finally { bar.hidden = true; }
  const problems = [...bad, ...failed];
  const note = previous && done.length ? I.t('svConverted').replace('{n}', done.length).replace('{m}', dropped) + ' ' : '';
  say(note + (done.length ? I.t('svUploaded') + done.map(name).join(', ') : '') + (problems.length ? ' · ' + I.t('svFailed') + problems.join(' / ') : ''));
}
// Save folder (Chrome and Edge on desktop): the same saves as files in a folder the visitor chooses.
const F = await import('/_site/save-folder.mjs'), fs = document.getElementById('folder-status'), fb = id => document.getElementById('folder-' + id);
let folder = null, folderState = 'folderNone';
function folderShow() {
  fs.textContent = I.t(F.supported ? folderState : 'folderUnsupported').replace('{name}', folder?.name || '');
  fb('pick').hidden = !F.supported; fb('allow').hidden = folderState !== 'folderAsk';
  for (const id of ['write', 'load']) fb(id).hidden = folderState !== 'folderOn'; fb('clear').hidden = !folder;
}
async function folderRead() { folderState = !folder ? 'folderNone' : (await F.permission(folder)) === 'granted' ? 'folderOn' : 'folderAsk'; folderShow(); }
async function folderWriteAll() {
  const wrote = [], failed = await each(ready, async id => {
    const entry = await exportGame(id); if (!entry) return;
    if (entry.files) await F.write(folder, id, 'player', entry);
    else for (const mode of ['player', 'sandbox']) { const saves = entry.saves.filter(s => s.payload.mode === mode); if (saves.length) await F.write(folder, id, mode, { saves }); }
    wrote.push(id);
  });
  say((wrote.length ? I.t('folderWrote') + wrote.map(name).join(', ') : I.t('svNone')) + (failed.length ? ' · ' + I.t('svFailed') + failed.join(' / ') : ''));
}
// all files of the folder as one unified file: a game's player and sandbox files are joined
async function folderMerged() {
  const games = {};
  for (const { data } of await F.readAll(folder)) for (const [id, entry] of Object.entries(data.games)) {
    if (Array.isArray(entry?.saves)) (games[id] ||= { saves: [] }).saves?.push(...entry.saves);
    else if (entry?.files && typeof entry.files === 'object') games[id] = { files: { ...(games[id]?.files || {}), ...entry.files } };
  }
  return games;
}
async function folderLoadAll(asked) { const games = await folderMerged(); if (!Object.keys(games).length) return say(I.t('folderEmpty')); await applyUnified({ format: FORMAT, version: 1, edition: 'public', games }, asked); }
fb('pick').onclick = guard(async () => {
  let handle; try { handle = await F.pick(); } catch { return; }
  if ((await F.permission(handle, true)) !== 'granted') return;
  folder = handle; await F.set(handle); await folderRead();
  const n = (await F.readAll(folder)).length;
  if (n && confirm(I.t('folderFound').replace('{n}', n))) await folderLoadAll(true); else await folderWriteAll();
});
fb('allow').onclick = guard(async () => { await F.permission(folder, true); await folderRead(); });
fb('write').onclick = guard(folderWriteAll);
fb('load').onclick = guard(() => folderLoadAll(false));
fb('clear').onclick = guard(async () => { await F.clear(); folder = null; await folderRead(); });
folder = await F.get(); await folderRead(); document.addEventListener('lgp:language', folderShow);
document.getElementById('save-download').disabled = false; document.getElementById('save-upload').disabled = false; document.getElementById('saves').dataset.ready = '1';
