// Lucid Games Public: one unified save file for all games.
// File: {"format":"lucid-public-save","version":1,"edition":"public","games":{<id>:{"saves":[slot envelopes]} | {"files":{<name>:<base64>}}}}
// Every game runs on this one address, so a hidden frame of the game can read and write that game's saves directly.
const I = window.lgpI18n, D = window.__LGP_HOME__.data, FORMAT = 'lucid-public-save';
const ready = Object.keys(D.games).filter(id => D.games[id].status === 'ready');
const name = id => I.title(id), status = document.getElementById('save-status'), say = t => { status.textContent = t; };
const isRts = id => D.games[id].kind === 'static';
function runJob(id, mode, job) {
  return new Promise((resolve, reject) => {
    const frame = document.createElement('iframe'); frame.hidden = true; frame.src = '/play/' + id + '/transfer/?mode=' + mode;
    const timer = setTimeout(() => finish(Error(I.t('svTimeout'))), 300000);
    function finish(error, value) { clearTimeout(timer); removeEventListener('message', onMessage); frame.remove(); error ? reject(error) : resolve(value); }
    function onMessage(e) {
      if (e.source !== frame.contentWindow || e.origin !== location.origin) return;
      if (e.data?.lgpTransfer === 'ready') frame.contentWindow.postMessage({ lgpJob: job }, location.origin);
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
async function validateGame(id, entry) { if (isRts(id)) return void rtsFiles(entry); for (const [mode, list] of parts(entry)) await runJob(id, mode, { action: 'validate', saves: list }); }
async function importGame(id, entry) {
  if (isRts(id)) return window.lgpRts.store(id, rtsFiles(entry).map(([n, b]) => [n, fromB64(b)]));
  for (const [mode, list] of parts(entry)) await runJob(id, mode, { action: 'import', saves: list });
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
  if (data?.format !== FORMAT || data.version !== 1 || data.edition !== 'public' || !data.games || typeof data.games !== 'object' || Array.isArray(data.games)) throw Error(I.t('svInvalid'));
  const filled = e => e && (Array.isArray(e.saves) ? e.saves.length > 0 : !!e.files && typeof e.files === 'object' && Object.keys(e.files).length > 0);
  const ids = Object.keys(data.games).filter(id => ready.includes(id) && filled(data.games[id]));
  if (!ids.length) throw Error(I.t('svEmpty'));
  const bad = await each(ids, id => validateGame(id, data.games[id])), good = ids.filter(id => !bad.some(b => b.startsWith(name(id) + ':')));
  if (!good.length) throw Error(bad.join(' / '));
  if (!confirm(I.t('svConfirm') + '\n\n' + good.map(id => '· ' + name(id)).join('\n'))) return say('');
  const failed = await each(good, id => importGame(id, data.games[id])), done = good.filter(id => !failed.some(b => b.startsWith(name(id) + ':')));
  const problems = [...bad, ...failed];
  say((done.length ? I.t('svUploaded') + done.map(name).join(', ') : '') + (problems.length ? ' · ' + I.t('svFailed') + problems.join(' / ') : ''));
});
document.getElementById('save-download').disabled = false; document.getElementById('save-upload').disabled = false; document.getElementById('saves').dataset.ready = '1';
