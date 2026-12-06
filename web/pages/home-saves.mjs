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
  if (isRts(id)) { const files = {}, times = {}, at = window.lgpRts.times(id); for (const [n, bytes] of await window.lgpRts.files(id)) if (safeName(n)) { files[n] = await toB64(bytes); if (at[n]) times[n] = at[n]; } return Object.keys(files).length ? { files, times } : null; }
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
  await driveAfterImport(await applyUnified(data));
});
// writes the games of one unified save file into this browser (asks first unless told the visitor already agreed);
// before: run after the visitor agreed and before anything is written (Google Drive keeps its backups then)
async function applyUnified(data, asked = false, before = null) {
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
  if (!asked && !confirm(I.t('svConfirm') + '\n\n' + good.map(({ id }) => '· ' + name(id)).join('\n'))) { say(''); return []; }
  if (before) await before(good.map(({ id }) => id));
  const done = [], failed = []; let dropped = 0;
  try {
    for (const [i, { id, entry }] of good.entries()) {
      const report = (part, step, count) => show(i, good.length, id, part, step, count);
      report(0);
      try {
        if (isRts(id)) {
          const r = previous ? await convertRts(id, entry) : { files: entry.files, dropped: 0 };
          report(0.5, 'svStepApply'); await window.lgpRts.store(id, rtsFiles(r).map(([n, b]) => [n, fromB64(b)]), previous ? null : entry.times); dropped += r.dropped;
        } else dropped += await applyPortable(id, entry, previous, report);
        done.push(id);
      } catch (e) { failed.push(name(id) + ': ' + (e.message === 'NO_MIGRATION' ? I.t('svNoMigration') : e.message)); }
    }
  } finally { bar.hidden = true; }
  const problems = [...bad, ...failed];
  const note = previous && done.length ? I.t('svConverted').replace('{n}', done.length).replace('{m}', dropped) + ' ' : '';
  say(note + (done.length ? I.t('svUploaded') + done.map(name).join(', ') : '') + (problems.length ? ' · ' + I.t('svFailed') + problems.join(' / ') : ''));
  return done;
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
    else if (entry?.files && typeof entry.files === 'object') games[id] = { files: { ...(games[id]?.files || {}), ...entry.files }, times: { ...(games[id]?.times || {}), ...(entry.times || {}) } };
  }
  return games;
}
async function folderLoadAll(asked) { const games = await folderMerged(); if (!Object.keys(games).length) return say(I.t('folderEmpty')); await driveAfterImport(await applyUnified({ format: FORMAT, version: 1, edition: 'public', games }, asked)); }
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
// Google Drive (only when site.config.json names a googleClientId): the same files as the save folder, in the visitor's Drive.
// Nothing of Google is loaded until the visitor connects (or connected before in this browser). One button, "Sync with
// Drive", compares each game file slot by slot: a slot saved later in this browser goes up, one saved later on Drive comes
// down (after the usual confirmation and checks). A Drive file with a newer slot is never replaced without the warning
// "Drive has a newer save than this device. Overwrite it anyway?", and what is replaced is kept as a backup first when it
// held progress the other side had not seen (runtime/drive.mjs).
const drive = document.getElementById('drive'), ds = document.getElementById('drive-status'), db = id => document.getElementById('drive-' + id);
let DR = null, driveNote = '';
const locale = () => I.lang() === 'zh' ? 'zh-Hans' : I.lang();
const when = iso => { const d = new Date(iso); return iso && Number.isFinite(d.getTime()) ? d.toLocaleString(locale()) : ''; };
// a short time: hh:mm today, else with the day
const short = iso => {
  const d = new Date(iso); if (!iso || !Number.isFinite(d.getTime())) return iso === '?' ? '?' : I.t('driveNone');
  return d.toLocaleString(locale(), d.toDateString() === new Date().toDateString() ? { hour: '2-digit', minute: '2-digit' } : { month: 'numeric', day: 'numeric', hour: '2-digit', minute: '2-digit' });
};
const label = (id, mode) => name(id) + (mode === 'sandbox' ? ' (' + I.t('sandboxBadge') + ')' : '');
function driveShow() {
  if (!DR) return;
  const linked = DR.linked(), live = DR.live(), m = DR.memory(), at = when(m?.at);
  db('connect').hidden = linked; db('match').hidden = !linked; db('disconnect').hidden = !linked;
  const state = I.t(!linked ? 'driveOff' : live ? 'driveOn' : 'driveAsk') + (linked ? ' ' + (at ? I.t('driveLast').replace('{time}', at) : I.t('driveNever')) : '');
  ds.textContent = state + (driveNote ? ' · ' + driveNote : ''); drive.dataset.state = !linked ? 'off' : live ? 'on' : 'ask';
  // per game and mode: the newest slot on each side when last seen, which side is newer, and the backup on Drive
  const rows = Object.values(m?.rows || {}), backups = m?.usage?.backups || [];
  for (const b of backups) if (!rows.some(r => r.id === b.game && r.mode === b.mode)) rows.push({ id: b.game, mode: b.mode });
  const list = db('games');
  list.replaceChildren(...rows.filter(r => ready.includes(r.id)).sort((a, b) => ready.indexOf(a.id) - ready.indexOf(b.id) || (a.mode < b.mode ? -1 : 1)).map(r => {
    const li = document.createElement('li'), backup = backups.filter(x => x.game === r.id && x.mode === r.mode).map(x => x.at).sort().pop(), parts = [];
    if (r.side) parts.push(I.t('driveRow').replace('{drive}', short(r.drive)).replace('{local}', short(r.local)), I.t({ drive: 'driveNewerDrive', local: 'driveNewerHere', same: 'driveEqual' }[r.side]));
    if (backup) parts.push(I.t('driveBackup').replace('{date}', when(backup)));
    li.textContent = label(r.id, r.mode) + ': ' + parts.join(' · '); li.dataset.game = r.id; li.dataset.mode = r.mode; li.dataset.side = r.side || ''; li.dataset.backup = backup || '';
    return li;
  }));
  db('usage').textContent = m?.usage ? I.t('driveUsage').replace('{mb}', (m.usage.bytes ? Math.max(0.01, m.usage.bytes / 1048576) : 0).toFixed(2)).replace('{n}', backups.length) : '';
  db('state').hidden = !linked || (!list.children.length && !m?.usage);
}
const driveSay = text => { driveNote = text; driveShow(); };
const split = (id, entry) => isRts(id) ? [['player', entry]] : ['player', 'sandbox'].map(mode => { const saves = entry?.saves.filter(s => s.payload.mode === mode); return [mode, saves?.length ? { saves } : null]; });
// Matches the given games with Drive, each game and mode on its own.
async function driveMatch(only = ready) {
  const kept = only === ready ? '' : status.textContent;    // after an import: its result stays shown
  driveSay(I.t('driveWorking'));
  const dir = await DR.folder(); await DR.tidy(dir);
  const remote = new Map((await DR.files(dir)).map(f => [f.name, f])), looks = [], failed = [];
  await each(only, async id => {
    let entry; try { entry = await exportGame(id); } catch (e) { failed.push(name(id) + ': ' + e.message); return; }
    for (const [mode, local] of split(id, entry)) {
      const file = remote.get(F.fileName(id, mode)) || null;
      if (local || file) looks.push(await DR.look(id, mode, local, file));
    }
  });
  say(kept);
  const sent = [], backups = [], down = [], risky = []; let declined = false;
  // writes one result to Drive (keeping its backup first); a full Drive or another error stops only that game
  const up = async (p, o) => {
    try { const r = await DR.push(dir, p.id, p.mode, o.result, p.file, o.backup); if (r.backup) backups.push(r.backup); if (o.toDrive) sent.push(label(p.id, p.mode)); DR.record(p.id, p.mode, o.result, o.result); }
    catch (e) { if (e.code === 'expired' || e.code === 'network') throw e; failed.push(label(p.id, p.mode) + ': ' + DR.message(e)); DR.record(p.id, p.mode, p.local, p.remote); }
  };
  for (const p of looks) {
    if (p.same) { DR.agree(p.name, p.remoteSig); DR.record(p.id, p.mode, p.local, p.remote); }
    else if (p.diff.remote.length) down.push(p);       // Drive saved some slot later: offered for download below
    else if (p.diff.tied.length) risky.push(p);        // not known which is newer: overwriting Drive needs the warning
    else await up(p, DR.outcome(p));                   // only this browser is newer
  }
  if (down.length) {
    // each slot from the side that saved it later: Drive's newer slots come in through the usual confirmation and checks
    const plans = down.map(p => ({ p, o: DR.outcome(p) })), games = {};
    for (const { p, o } of plans) { const inc = o.incoming; if (inc.files) games[p.id] = inc; else (games[p.id] ||= { saves: [] }).saves.push(...inc.saves); }
    let done = [];
    try {
      done = await applyUnified({ format: FORMAT, version: 1, edition: 'public', games }, false, async ids => {
        // agreed: before this browser's slots are replaced, keep the side not chosen when it held unseen progress
        for (const { p, o } of plans) if (ids.includes(p.id) && o.backup) { backups.push(await DR.keepBackup(dir, p.id, p.mode, o.backup)); o.backup = null; }
      });
    } catch (e) { if (e.code) throw e; failed.push(e.message); }
    for (const { p, o } of plans) {
      if (!done.includes(p.id)) { DR.record(p.id, p.mode, p.local, p.remote); continue; }
      if (o.toDrive) await up(p, o); else { DR.agree(p.name, await DR.sig(o.result)); DR.record(p.id, p.mode, o.result, o.result); }
    }
    // declined: this browser keeps its saves, and Drive is overwritten only after the warning below
    if (!done.length && !failed.length) risky.push(...down);
  }
  const can = risky.filter(p => p.local);
  if (can.length && confirm(I.t('driveOverwrite') + '\n' + I.t('driveOverwriteNote') + '\n\n' + can.map(p => '· ' + label(p.id, p.mode)).join('\n'))) {
    for (const p of can) await up(p, DR.outcome(p, 'local'));
  } else if (risky.length) { declined = true; for (const p of risky) DR.record(p.id, p.mode, p.local, p.remote); }
  try { DR.recordUsage(await DR.overview(dir)); } catch (e) { console.warn(e); }
  DR.touched();
  const parts = [];
  if (sent.length) parts.push(I.t('driveSent') + [...new Set(sent)].join(', '));
  if (backups.length) parts.push(I.t('driveBackupMade').replace('{files}', backups.join(', ')));
  if (declined) parts.push(I.t('driveDeclined'));
  if (failed.length) parts.push(I.t('svFailed') + failed.join(' / '));
  driveSay(parts.join(' · ') || (down.length ? '' : I.t('driveSame')));
}
const driveRun = guard(async () => { try { await driveMatch(); } catch (e) { console.warn(e); say(''); driveSay(DR.message(e)); } });
// "Connect Google Drive" and "Sync with Drive": without a live sign-in the same click signs in first, then matches
async function driveButton() {
  if (busy) return;
  if (!DR.live()) { driveSay(I.t('driveWorking')); try { await DR.connect(D.googleClientId, DR.linked()); } catch (e) { console.warn(e); return driveSay(DR.message(e)); } }
  await driveRun();
}
// After saves were imported on this page (a file or the save folder): those games are matched with Drive at once, so a
// Drive file with newer slots is not replaced without the warning. Without a live sign-in: at the next "Sync with Drive".
async function driveAfterImport(done) {
  if (!DR?.linked() || !DR.live() || !done?.length) return;
  try { await driveMatch(done); } catch (e) { console.warn(e); driveSay(DR.message(e)); }
}
if (D.googleClientId) {
  DR = await import('/_site/drive.mjs'); drive.hidden = false;
  db('connect').onclick = db('match').onclick = driveButton;
  db('disconnect').onclick = guard(async () => { const revoked = await DR.disconnect(); driveSay(I.t(revoked ? 'driveDisconnected' : 'driveForgot')); });
  addEventListener('lgp:drive', () => { if (!DR.live() && DR.linked() && !busy) driveSay(I.t('driveErrExpired')); else driveShow(); });
  document.addEventListener('lgp:language', driveShow);
  // connected before: Google's script is loaded now, so the click can open Google's window at once
  if (DR.linked()) DR.load().catch(e => driveSay(DR.message(e)));
  // signed in earlier in this tab: what Drive holds now (usage and backups), without changing anything
  if (DR.live()) DR.folder().then(dir => DR.overview(dir)).then(o => { DR.recordUsage(o); driveShow(); }).catch(e => console.warn(e));
  driveShow();
}
document.getElementById('save-download').disabled = false; document.getElementById('save-upload').disabled = false; document.getElementById('saves').dataset.ready = '1';
