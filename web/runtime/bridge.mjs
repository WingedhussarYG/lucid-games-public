// Lucid Games Public web runtime: runs a game's API routes inside the browser tab.
// The game's database is SQLite (sql.js, WebAssembly) and lives only in this browser's IndexedDB.
// There is no account and no server-side storage; the unified save file is the way to move progress.
const realFetch = globalThis.fetch.bind(globalThis);
const realStorage = globalThis.localStorage;
const boot = globalThis.__PORTABLE__, BASE = boot.base, slug = boot.slug, mode = boot.mode;
const SITE = '/_site/';
const json = (obj, status = 200) => Response.json(obj, { status });
const hex = b => Array.from(new Uint8Array(b), n => n.toString(16).padStart(2, '0')).join('');
const say = key => globalThis.lgpI18n ? globalThis.lgpI18n.t(key) : key;
const fail = e => { const o = document.createElement('pre'); o.style.cssText = 'position:fixed;inset:0;margin:0;padding:24px;background:#fbf8f1;color:#8a2c14;font:15px/1.6 system-ui;white-space:pre-wrap;z-index:99999'; o.textContent = say('startFailed') + '\n\n' + (e?.userMessage || e?.stack || e); document.body.append(o); };
const notify = state => { try { if (!boot.transfer) parent.postMessage({ lgpSave: state }, location.origin); } catch {} };
const script = src => new Promise((res, rej) => { const s = document.createElement('script'); s.src = src; s.onload = res; s.onerror = () => rej(Error('Failed to load ' + src)); document.head.append(s); });
const reply = out => parent.postMessage({ lgpTransfer: 'done', ...out }, location.origin);
try {
// One tab at a time per game and mode: a second copy would overwrite the first one's database.
const NAME = 'lgp-game-' + slug + '-' + mode;
if (navigator.locks) {
  const got = await new Promise(resolve => { navigator.locks.request(NAME, { ifAvailable: true }, lock => { resolve(!!lock); return lock ? new Promise(() => {}) : undefined; }); });
  if (!got) throw Object.assign(Error('Open in another tab'), { userMessage: say('openElsewhere') });
}
await script(SITE + 'sql-wasm.js');
const idb = await new Promise((res, rej) => { const r = indexedDB.open(NAME, 1); r.onupgradeneeded = () => { r.result.createObjectStore('kv'); r.result.createObjectStore('objects'); }; r.onsuccess = () => res(r.result); r.onerror = () => rej(r.error); });
const tx = (store, m, fn) => new Promise((res, rej) => { const t = idb.transaction(store, m), q = fn(t.objectStore(store)); t.oncomplete = () => res(q?.result); t.onabort = t.onerror = () => rej(t.error); });
const SQL = await globalThis.initSqlJs({ locateFile: f => SITE + f });
// ---------- save safety (`safe` holds the few hooks that are set further down)
// A game replaces a save by writing a new object, pointing its database row at it and deleting the old object. The
// database image used to reach this browser's storage a moment later than the object changes, so a tab that died in
// between was left with a row pointing at a deleted object. Now a deleted object only becomes invisible to the game;
// it leaves storage in the same transaction as the database image that no longer refers to it. One earlier image that
// loaded cleanly (`backup`) is kept with every object it refers to, so that a save that will not load can be put back.
const SAFE_T = {
  title: { ko: '저장 데이터를 불러오는 데 문제가 있습니다', en: 'There is a problem loading the saved data', ja: 'セーブデータの読み込みに問題があります', zh: '读取存档时出现问题', es: 'Hay un problema al cargar los datos guardados', de: 'Beim Laden der Speicherdaten ist ein Problem aufgetreten', fr: 'Un problème est survenu au chargement de la sauvegarde' },
  manual: { ko: '저장 복구 · 내보내기', en: 'Save recovery · export', ja: 'セーブの復元・書き出し', zh: '存档恢复 · 导出', es: 'Recuperar · exportar partida', de: 'Spielstand wiederherstellen · exportieren', fr: 'Récupérer · exporter la sauvegarde' },
  body: { ko: '저장 기록이 가리키는 데이터 일부가 이 브라우저에 없습니다. 아무것도 지워지지 않았습니다. 아래에서 복구 방법을 고르세요.', en: 'Part of the data the save record points to is missing from this browser. Nothing has been deleted. Choose how to recover below.', ja: 'セーブ記録が指すデータの一部がこのブラウザーにありません。何も削除されていません。下から復元方法を選んでください。', zh: '存档记录指向的部分数据不在此浏览器中。没有删除任何内容。请在下方选择恢复方式。', es: 'Falta en este navegador parte de los datos a los que apunta el registro de guardado. No se ha borrado nada. Elige abajo cómo recuperarlos.', de: 'Ein Teil der Daten, auf die der Speichereintrag verweist, fehlt in diesem Browser. Es wurde nichts gelöscht. Wähle unten, wie wiederhergestellt werden soll.', fr: 'Une partie des données visées par la sauvegarde est absente de ce navigateur. Rien n’a été supprimé. Choisissez ci-dessous comment récupérer.' },
  manualBody: { ko: '저장이 열리지 않을 때 직전 정상본으로 되돌리거나, 지금 저장 데이터를 그대로 파일로 내보낼 수 있습니다.', en: 'If a save will not open, you can go back to the last good copy or export the saved data as it is to a file.', ja: 'セーブが開けないときは、直前の正常なコピーに戻すか、現在のセーブデータをそのままファイルに書き出せます。', zh: '存档无法打开时，可以恢复到上一个正常副本，或将当前存档数据原样导出为文件。', es: 'Si una partida no se abre, puedes volver a la última copia correcta o exportar los datos guardados tal cual a un archivo.', de: 'Wenn sich ein Spielstand nicht öffnen lässt, kannst du zur letzten intakten Kopie zurückkehren oder die Speicherdaten unverändert in eine Datei exportieren.', fr: 'Si une sauvegarde ne s’ouvre pas, vous pouvez revenir à la dernière copie saine ou exporter les données telles quelles dans un fichier.' },
  restore: { ko: '직전 정상본으로 복구 ({time})', en: 'Restore the last good copy ({time})', ja: '直前の正常なコピーに復元（{time}）', zh: '恢复到上一个正常副本（{time}）', es: 'Restaurar la última copia correcta ({time})', de: 'Letzte intakte Kopie wiederherstellen ({time})', fr: 'Restaurer la dernière copie saine ({time})' },
  noBackup: { ko: '보관된 직전 정상본이 아직 없습니다.', en: 'No earlier good copy has been kept yet.', ja: '保管された直前の正常なコピーはまだありません。', zh: '尚未保留更早的正常副本。', es: 'Todavía no se ha guardado una copia correcta anterior.', de: 'Es wurde noch keine frühere intakte Kopie aufbewahrt.', fr: 'Aucune copie saine antérieure n’a encore été conservée.' },
  useCloud: { ko: '서버 저장본으로 복구 ({time})', en: 'Restore the copy on the server ({time})', ja: 'サーバーのコピーに復元（{time}）', zh: '恢复为服务器上的副本（{time}）', es: 'Restaurar la copia del servidor ({time})', de: 'Kopie vom Server wiederherstellen ({time})', fr: 'Restaurer la copie du serveur ({time})' },
  exportRaw: { ko: '현재 저장 데이터 그대로 내보내기', en: 'Export the saved data as it is', ja: '現在のセーブデータをそのまま書き出す', zh: '原样导出当前存档数据', es: 'Exportar los datos guardados tal cual', de: 'Speicherdaten unverändert exportieren', fr: 'Exporter les données telles quelles' },
  close: { ko: '닫기', en: 'Close', ja: '閉じる', zh: '关闭', es: 'Cerrar', de: 'Schließen', fr: 'Fermer' },
  confirm: { ko: '지금 저장 데이터는 따로 보관해 두고 선택한 사본으로 되돌립니다. 계속할까요?', en: 'The current saved data is set aside and the chosen copy is put back. Continue?', ja: '現在のセーブデータを別に保管し、選んだコピーに戻します。続けますか？', zh: '当前存档数据将另行保留，并恢复为所选副本。是否继续？', es: 'Los datos guardados actuales se apartan y se restaura la copia elegida. ¿Continuar?', de: 'Die aktuellen Speicherdaten werden beiseitegelegt und die gewählte Kopie wird zurückgespielt. Fortfahren?', fr: 'Les données actuelles sont mises de côté et la copie choisie est rétablie. Continuer ?' },
  quota: { ko: '브라우저 저장 공간이 부족해 저장하지 못했습니다. 진행은 이 탭에 남아 있으니 탭을 닫지 마세요. 다른 사이트 데이터나 쓰지 않는 세이브를 지워 공간을 확보하면 자동으로 다시 저장합니다.', en: 'Saving failed because the browser is out of storage space. Your progress is still in this tab, so do not close it. Free some space (other sites’ data, saves you no longer use) and saving is retried by itself.', ja: 'ブラウザーの保存容量が足りず保存できませんでした。進行はこのタブに残っているので閉じないでください。他サイトのデータや不要なセーブを消して容量を空けると自動で再保存します。', zh: '浏览器存储空间不足，未能保存。进度仍在此标签页中，请不要关闭。清理其他网站数据或不用的存档以腾出空间后会自动重新保存。', es: 'No se pudo guardar porque el navegador se quedó sin espacio. Tu progreso sigue en esta pestaña: no la cierres. Libera espacio (datos de otros sitios, partidas que no uses) y se volverá a guardar solo.', de: 'Speichern fehlgeschlagen: Der Browser hat keinen Speicherplatz mehr. Dein Fortschritt ist noch in diesem Tab, schließe ihn nicht. Gib Platz frei (Daten anderer Seiten, alte Spielstände), dann wird automatisch erneut gespeichert.', fr: 'Échec de l’enregistrement : le navigateur n’a plus d’espace de stockage. Votre progression reste dans cet onglet, ne le fermez pas. Libérez de l’espace (données d’autres sites, sauvegardes inutiles) et l’enregistrement reprendra tout seul.' },
  low: { ko: '브라우저 저장 공간이 얼마 남지 않았습니다(약 {n}MB). 세이브 파일을 내보내 두고 공간을 확보하세요.', en: 'The browser is running out of storage space (about {n} MB left). Export a save file and free some space.', ja: 'ブラウザーの保存容量が残りわずかです（約{n}MB）。セーブファイルを書き出し、容量を空けてください。', zh: '浏览器存储空间所剩不多（约 {n}MB）。请导出存档文件并腾出空间。', es: 'Al navegador le queda poco espacio (unos {n} MB). Exporta un archivo de guardado y libera espacio.', de: 'Der Speicherplatz des Browsers wird knapp (noch etwa {n} MB). Exportiere eine Speicherdatei und gib Platz frei.', fr: 'Le navigateur manque d’espace de stockage (environ {n} Mo restants). Exportez un fichier de sauvegarde et libérez de l’espace.' },
  writeFailed: { ko: '이 브라우저에 저장하지 못했습니다. 진행은 이 탭에 남아 있으니 탭을 닫지 마세요. 잠시 뒤 자동으로 다시 저장합니다.', en: 'Saving to this browser failed. Your progress is still in this tab, so do not close it. Saving is retried shortly.', ja: 'このブラウザーに保存できませんでした。進行はこのタブに残っているので閉じないでください。しばらくすると自動で再保存します。', zh: '未能保存到此浏览器。进度仍在此标签页中，请不要关闭。稍后会自动重新保存。', es: 'No se pudo guardar en este navegador. Tu progreso sigue en esta pestaña: no la cierres. Se volverá a intentar en breve.', de: 'Speichern in diesem Browser fehlgeschlagen. Dein Fortschritt ist noch in diesem Tab, schließe ihn nicht. Es wird gleich erneut versucht.', fr: 'Échec de l’enregistrement dans ce navigateur. Votre progression reste dans cet onglet, ne le fermez pas. Une nouvelle tentative suit sous peu.' },
  working: { ko: '처리 중…', en: 'Working…', ja: '処理中…', zh: '处理中…', es: 'Procesando…', de: 'Wird ausgeführt …', fr: 'En cours…' },
};
let safe = { elsewhere: async () => false, offers: async () => [], stop() {}, afterRestore: () => () => {} };
// a stored database image that SQLite cannot read (cut short, overwritten) must never replace one that it can
const imageOpens = bytes => { try { const d = new SQL.Database(new Uint8Array(bytes)); try { d.exec('SELECT count(*) FROM sqlite_master'); } finally { d.close(); } return true; } catch { return false; } };
const safeLang = () => { let l = ''; try { l = globalThis.lgpI18n?.lang?.() || realStorage.getItem('lgp.lang') || ''; } catch {} if (!SAFE_T.close[l]) l = (navigator.languages || [navigator.language || 'en']).map(s => String(s).toLowerCase().split('-')[0]).find(c => SAFE_T.close[c]) || 'en'; return l; };
const safeSay = (key, vars = {}) => { let s = SAFE_T[key][safeLang()] || SAFE_T[key].en; for (const [k, v] of Object.entries(vars)) s = s.replace('{' + k + '}', v); return s; };
const safeTime = t => { try { return new Date(t).toLocaleString(safeLang()); } catch { return new Date(t).toISOString(); } };
// one write transaction over both stores; resolves only when the browser has committed it
const commit = fn => new Promise((res, rej) => { const t = idb.transaction(['kv', 'objects'], 'readwrite'); t.oncomplete = () => res(); t.onabort = t.onerror = () => rej(t.error || Error('Storage write failed')); fn(t.objectStore('kv'), t.objectStore('objects')); try { t.commit?.(); } catch {} });
const isQuota = e => /quota/i.test(String(e?.name) + ' ' + String(e?.message));
function safeToast(key, vars) {
  let box = document.getElementById('lgp-safe-toast');
  if (!box) { box = document.createElement('div'); box.id = 'lgp-safe-toast'; box.setAttribute('role', 'alert'); box.style.cssText = 'position:fixed;left:50%;bottom:18px;transform:translateX(-50%);max-width:min(640px,92vw);padding:12px 16px;border-radius:10px;background:#3a1d14;color:#ffe2d6;border:1px solid #c96a4a;font:14px/1.55 system-ui,sans-serif;z-index:2147483646;box-shadow:0 8px 30px rgba(0,0,0,.45);cursor:pointer'; box.onclick = () => box.remove(); (document.body || document.documentElement).append(box); }
  box.dataset.key = key; box.textContent = safeSay(key, vars);
}
const safeToastOff = (...keys) => { const box = document.getElementById('lgp-safe-toast'); if (box && keys.includes(box.dataset.key)) box.remove(); };
// columns that hold object names: object_key, base_key, work_key, and a state column that names its object
function objectRefs(database) {
  const refs = [];
  for (const [table] of database.exec("SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'")[0]?.values || []) {
    const q = '"' + String(table).replace(/"/g, '""') + '"';
    for (const r of database.exec('PRAGMA table_info(' + q + ')')[0]?.values || []) {
      const c = '"' + String(r[1]).replace(/"/g, '""') + '"';
      if (/^(object|base|work)_key$/.test(r[1])) for (const [v] of database.exec('SELECT ' + c + ' FROM ' + q + ' WHERE typeof(' + c + ")='text' AND " + c + "<>''")[0]?.values || []) refs.push(v);
      else if (r[1] === 'state') for (const [v] of database.exec('SELECT substr(' + c + ',18) FROM ' + q + ' WHERE typeof(' + c + ")='text' AND substr(" + c + ",1,17)='career-object-v1:'")[0]?.values || []) refs.push(v);
    }
  }
  return [...new Set(refs.map(String))];
}
async function missingObjects(database = db) {
  const refs = objectRefs(database); if (!refs.length) return [];
  const have = new Set((await tx('objects', 'readonly', s => s.getAllKeys())).map(String));
  const out = []; for (const k of refs) if (!have.has(k) && !(await safe.elsewhere(k))) out.push(k);
  return out;
}
const b64 = bytes => { const a = new Uint8Array(bytes); let s = ''; for (let i = 0; i < a.length; i += 0x8000) s += String.fromCharCode.apply(null, a.subarray(i, i + 0x8000)); return btoa(s); };
// everything this browser holds for the game, untouched, as one gzip file (for support and for later repair)
async function exportRaw() {
  const kv = {}; for (const k of ['sqlite', 'time', 'backup', 'aside', 'trash', 'pending']) { const v = await tx('kv', 'readonly', s => s.get(k)); if (v === undefined) continue; kv[k] = v instanceof Uint8Array || v instanceof ArrayBuffer ? { b64: b64(v) } : v?.bytes ? { time: v.time, b64: b64(v.bytes) } : v; }
  const parts = ['{"format":"lgp-raw-store","version":1,"game":' + JSON.stringify(slug) + ',"mode":' + JSON.stringify(mode) + ',"exportedAt":' + JSON.stringify(new Date().toISOString()) + ',"kv":' + JSON.stringify(kv) + ',"objects":{'];
  const keys = await tx('objects', 'readonly', s => s.getAllKeys());
  for (let i = 0; i < keys.length; i++) { const rec = await tx('objects', 'readonly', s => s.get(keys[i])); parts.push((i ? ',' : '') + JSON.stringify(String(keys[i])) + ':{"time":' + (Number(rec?.time) || 0) + ',"b64":"', b64(rec?.bytes || new ArrayBuffer(0)), '"}'); }
  parts.push('}}');
  const blob = await new Response(new Blob(parts).stream().pipeThrough(new CompressionStream('gzip'))).blob();
  const a = document.createElement('a'); a.href = URL.createObjectURL(new Blob([blob], { type: 'application/gzip' })); a.download = 'lgp-raw-' + slug + '-' + mode + '-' + new Date().toISOString().slice(0, 19).replace(/[:T]/g, '') + '.json.gz'; document.body.append(a); a.click(); a.remove(); setTimeout(() => URL.revokeObjectURL(a.href), 60000);
  return blob.size;
}
// put an earlier database image back; the current one is set aside (kv 'aside'), nothing is deleted
async function restoreImage(bytes, more = () => {}) {
  const current = await tx('kv', 'readonly', s => s.get('sqlite')), time = await tx('kv', 'readonly', s => s.get('time'));
  safe.stop();
  await commit(kv => { if (current) kv.put({ bytes: current, time: time || 0 }, 'aside'); kv.put(bytes, 'sqlite'); kv.put(Date.now(), 'time'); kv.put([], 'trash'); more(kv); });
  location.reload();
}
let safePanelOpen = false;
async function openRecovery(reason = 'manual') {
  if (safePanelOpen || boot.transfer) return; safePanelOpen = true;
  const backup = await tx('kv', 'readonly', s => s.get('backup')).catch(() => null), offers = await safe.offers();
  const wrap = document.createElement('div'); wrap.id = 'lgp-safe-panel'; wrap.setAttribute('role', 'dialog'); wrap.setAttribute('aria-modal', 'true');
  wrap.style.cssText = 'position:fixed;inset:0;z-index:2147483647;display:flex;align-items:center;justify-content:center;background:rgba(8,10,16,.72);font:15px/1.6 system-ui,sans-serif';
  const card = document.createElement('div'); card.style.cssText = 'width:min(520px,92vw);background:#161b27;color:#e9edf5;border:1px solid #39435a;border-radius:14px;padding:22px;box-shadow:0 20px 60px rgba(0,0,0,.5)';
  const h = document.createElement('h2'); h.style.cssText = 'margin:0 0 8px;font-size:18px'; h.textContent = safeSay(reason === 'manual' ? 'manual' : 'title');
  const p = document.createElement('p'); p.style.cssText = 'margin:0 0 14px;color:#b8c2d6'; p.textContent = safeSay(reason === 'manual' ? 'manualBody' : 'body');
  const note = document.createElement('p'); note.style.cssText = 'margin:10px 0 0;color:#ffb4a8;min-height:1.6em'; note.setAttribute('role', 'status');
  const button = (label, primary, fn) => { const b = document.createElement('button'); b.type = 'button'; b.textContent = label; b.style.cssText = 'display:block;width:100%;margin:8px 0 0;padding:10px 14px;border-radius:9px;font:inherit;cursor:pointer;text-align:left;border:1px solid ' + (primary ? '#d8b25a;background:#d8b25a;color:#1a1408;font-weight:600' : '#39435a;background:#1e2534;color:#e9edf5'); b.onclick = async () => { for (const x of card.querySelectorAll('button')) x.disabled = true; note.textContent = safeSay('working'); try { await fn(); note.textContent = ''; } catch (e) { note.textContent = String(e?.message || e); } for (const x of card.querySelectorAll('button')) x.disabled = false; }; return b; };
  card.append(h, p);
  if (backup?.bytes) card.append(button(safeSay('restore', { time: safeTime(backup.time) }), reason !== 'manual', async () => { if (reason === 'manual' && !confirm(safeSay('confirm'))) return; await restoreImage(backup.bytes, safe.afterRestore(backup.bytes)); }));
  else { const n = document.createElement('p'); n.style.cssText = 'margin:0;color:#8f9bb3'; n.textContent = safeSay('noBackup'); card.append(n); }
  for (const o of offers) card.append(button(safeSay(o.label, { time: safeTime(o.time) }), !backup?.bytes && reason !== 'manual', async () => { if (reason === 'manual' && !confirm(safeSay('confirm'))) return; await o.run(); }));
  card.append(button(safeSay('exportRaw'), false, exportRaw), button(safeSay('close'), false, async () => { wrap.remove(); safePanelOpen = false; }));
  card.append(note); wrap.append(card); (document.body || document.documentElement).append(wrap);
}
// Save bodies nothing refers to any more (a tab that died between writing a body and storing the row that points at
// it, or what a restore set aside and a later kept copy released) are removed once they are ten minutes old.
async function sweepOrphans(extra = []) {
  try {
    const live = new Set([...objectRefs(db), ...extra.map(String)]);
    for (const name of ['backup', 'aside']) { const v = await tx('kv', 'readonly', s => s.get(name)); if (!v?.bytes) continue; try { const d = new SQL.Database(new Uint8Array(v.bytes)); try { for (const k of objectRefs(d)) live.add(k); } finally { d.close(); } } catch { return; } }
    for (const k of (await tx('kv', 'readonly', s => s.get('trash'))) || []) live.add(String(k));
    const old = Date.now() - 10 * 60 * 1000, drop = [];
    for (const key of await tx('objects', 'readonly', s => s.getAllKeys())) { if (live.has(String(key)) || !/^(careers|simulations)\/[0-9a-f-]{36}\.json$/.test(String(key))) continue; const rec = await tx('objects', 'readonly', s => s.get(key)); if (rec && (Number(rec.time) || 0) < old) drop.push(key); }
    if (drop.length) { await commit((_kv, objects) => { for (const k of drop) objects.delete(k); }); console.info('lgp: removed ' + drop.length + ' unreferenced save bodies'); }
    return drop;
  } catch (e) { console.warn(e); }
}
// warn before storage runs out: room for a few more copies of the largest save body
let lowWarned = false;
async function checkSpace(size = 0) {
  try { const e = await navigator.storage?.estimate?.(); if (!e?.quota) return; const left = e.quota - (e.usage || 0); if (left < Math.max(32 * 1024 * 1024, size * 4)) { if (!lowWarned) { lowWarned = true; safeToast('low', { n: String(Math.max(0, Math.floor(left / 1048576))) }); } } else lowWarned = false; } catch {}
}
globalThis.lgpRecovery = { open: () => openRecovery('manual'), exportRaw, missing: () => missingObjects() };
// the status text in the bar above the game opens the recovery panel
try { const find = w => w.document.getElementById('lgp-status'), el = parent !== self && (find(parent) || find(top)); if (el && !boot.transfer) { el.style.cursor = 'pointer'; el.title = safeSay('manual'); el.addEventListener('click', () => openRecovery('manual')); } } catch {}
// ---------- end of save safety

const manifest = await (await realFetch(BASE + '/../manifest.json', { cache: 'no-cache' })).json();
const saved = await tx('kv', 'readonly', s => s.get('sqlite'));
// an image SQLite cannot read (cut short, overwritten) is not opened: the recovery panel offers the kept copy and the export
if (saved && !imageOpens(saved)) { console.warn('lgp: the stored database cannot be read'); setTimeout(() => openRecovery('missing'), 0); throw Object.assign(Error('Stored save data cannot be read'), { userMessage: safeSay('title') }); }
const db = new SQL.Database(saved ? new Uint8Array(saved) : undefined);
// Save safety state: `hidden` objects are deleted for the game but still stored (the kept copy may refer to them),
// `gone` are the ones deleted since the last stored image, `recent` were written after the kept copy was taken.
const BACKUP_MS = 20 * 60 * 1000, kept0 = await tx('kv', 'readonly', s => s.get('backup'));
let backupTime = kept0?.time || 0, backupRefs = kept0 ? kept0.refs ?? -1 : 0, healthy = false, loadFailed = false, stopped = false, writing = 0;
const hidden = new Set(((await tx('kv', 'readonly', s => s.get('trash'))) || []).map(String)), gone = new Set(), recent = new Set();
safe = { elsewhere: async () => false, offers: async () => [], stop() { stopped = true; clearTimeout(timer); }, afterRestore: () => () => {} };
const pragma = () => db.run('PRAGMA foreign_keys=ON');
pragma();
db.run('CREATE TABLE IF NOT EXISTS _portable_migrations (name TEXT PRIMARY KEY, sha TEXT NOT NULL)');
for (const m of manifest.migrations) {
  const digest = hex(await crypto.subtle.digest('SHA-256', new TextEncoder().encode(m.sql)));
  const row = db.exec('SELECT sha FROM _portable_migrations WHERE name=?', [m.name])[0];
  if (row) { if (row.values[0][0] !== digest) throw Error('Migration changed: ' + m.name); continue; }
  db.run('BEGIN'); try { db.exec(m.sql); db.run('INSERT INTO _portable_migrations VALUES (?,?)', [m.name, digest]); db.run('COMMIT'); } catch (e) { db.run('ROLLBACK'); throw e; }
}
let dirty = !saved, saving = Promise.resolve(), timer = 0, failed = false;
// Another tab's Sports Empire re-reads linked careers when a manager game saves (sent only by the manager games).
const channel = typeof BroadcastChannel === 'function' ? new BroadcastChannel('lgp-saves') : null;
// Sports Empire announces its saves too, so an open manager game can refresh its parent-company support coupons.
const announce = () => { try { if (['touchline-manager', 'dugout-manager', 'court-manager','gridiron-manager', 'pit-manager', 'e-champion-manager', 'sports-empire'].includes(slug) && !boot.transfer) channel?.postMessage({ slug, mode }); } catch {} };
if (channel) channel.onmessage = e => { const from = e.data?.slug; if (slug === 'sports-empire' && from !== 'sports-empire') dispatchEvent(new Event('lgp:careers-changed')); else if (slug !== 'sports-empire' && from === 'sports-empire' && e.data?.mode === mode) dispatchEvent(new Event('lgp:support-changed')); };
const persist = () => saving = saving.then(async () => {
  if (!dirty || stopped) return; dirty = false; notify('stSaving');
  const image = db.export(); pragma();
  // objects deleted before this image was taken are not referred to by it
  const doomed = [...gone], now = Date.now(), refs = objectRefs(db).length;
  // the kept copy is renewed every BACKUP_MS of healthy play, and at once when it is still the one from before the first save
  const rotate = healthy && !loadFailed && (now - backupTime >= BACKUP_MS || backupRefs === 0 && refs > 0);
  const drop = rotate ? [...hidden] : doomed.filter(k => recent.has(k)), keep = rotate ? [] : [...hidden].filter(k => !drop.includes(k));
  await commit((kv, objects) => { kv.put(image, 'sqlite'); kv.put(now, 'time'); kv.put(keep, 'trash'); if (rotate) { kv.put({ bytes: image, time: now, refs }, 'backup'); kv.delete('aside'); } for (const k of drop) objects.delete(k); });
  for (const k of doomed) gone.delete(k); for (const k of drop) { hidden.delete(k); recent.delete(k); } if (rotate) { backupTime = now; backupRefs = refs; recent.clear(); }
  failed = false; safeToastOff('quota', 'writeFailed'); notify('stSaved'); announce();
}).catch(e => { dirty = true; failed = true; notify('stFailed'); console.error(e); safeToast(isQuota(e) ? 'quota' : 'writeFailed'); clearTimeout(timer); timer = setTimeout(persist, 15000); });
const touch = () => { dirty = true; clearTimeout(timer); timer = setTimeout(persist, 300); };
// A save imported before the import kept the stored revision at or above the state's action guard
// (saveControl.lastActionRevision) refuses every action as stale. Raise such a revision to the guard on load; a row at
// or above it is left alone, so this runs once per stuck row and changes nothing afterwards.
{
  let lifted = 0;
  for (const [table] of db.exec("SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'")[0]?.values || []) {
    const q = '"' + String(table).replace(/"/g, '""') + '"', cols = (db.exec('PRAGMA table_info(' + q + ')')[0]?.values || []).map(r => r[1]);
    if (!cols.includes('state') || !cols.includes('revision')) continue;
    const rows = db.exec('SELECT rowid, revision, state FROM ' + q + " WHERE typeof(revision)='integer' AND typeof(state)='text' AND instr(state, '\"lastActionRevision\"') > 0")[0]?.values || [];
    for (const [rowid, revision, state] of rows) {
      let guard; try { guard = JSON.parse(state)?.saveControl?.lastActionRevision; } catch { continue; }
      if (Number.isSafeInteger(guard) && guard > revision) { db.run('UPDATE ' + q + ' SET revision=? WHERE rowid=? AND revision=?', [guard, rowid, revision]); lifted++; }
    }
  }
  if (lifted) { console.info('lgp: raised ' + lifted + ' saved revision(s) to the game\'s action guard'); touch(); }
}
const bind = v => v === undefined ? null : typeof v === 'boolean' ? (v ? 1 : 0) : v instanceof ArrayBuffer ? new Uint8Array(v) : ArrayBuffer.isView(v) && !(v instanceof Uint8Array) ? new Uint8Array(v.buffer, v.byteOffset, v.byteLength) : typeof v === 'bigint' ? Number(v) : v;
function runOne(sql, args) {
  const st = db.prepare(sql);
  try {
    if (args.length) st.bind(args.map(bind));
    const columns = st.getColumnNames(), results = [];
    while (st.step()) results.push(st.getAsObject());
    const changes = db.getRowsModified(), id = db.exec('SELECT last_insert_rowid()')[0].values[0][0];
    if (!/^\s*(select|pragma|explain)\b/i.test(sql) || changes) touch();
    return { success: true, columns, results, meta: { changes, last_row_id: id, duration: 0, rows_read: results.length, rows_written: changes } };
  } finally { st.free(); }
}
class Statement {
  constructor(sql, args = []) { this.sql = sql; this.args = args; }
  bind(...args) { return new Statement(this.sql, args); }
  async all() { return runOne(this.sql, this.args); }
  run() { return this.all(); }
  async first(column) { const row = (await this.all()).results[0]; return column ? row?.[column] ?? null : row ?? null; }
  async raw(options = {}) { const res = await this.all(); const rows = res.results.map(r => res.columns.map(c => r[c])); return options.columnNames ? [res.columns, ...rows] : rows; }
}
const d1 = {
  prepare: q => new Statement(q),
  async batch(ops) { db.run('BEGIN'); try { const out = ops.map(o => runOne(o.sql, o.args)); db.run('COMMIT'); touch(); return out; } catch (e) { db.run('ROLLBACK'); throw e; } },
  async exec(sqlText) { db.exec(sqlText); touch(); return { duration: 0, count: 1 }; },
};
// Large save bodies are kept as separate IndexedDB records.
async function getObject(key, head = false) {
  if (hidden.has(String(key))) return null;
  const rec = await tx('objects', 'readonly', s => s.get(key)); if (!rec) return null;
  const bytes = rec.bytes, blob = () => new Response(bytes);
  return { key, size: bytes.byteLength, etag: rec.etag, httpEtag: '"' + rec.etag + '"', uploaded: new Date(rec.time || 0), body: head ? null : blob().body,
    text: () => blob().text(), json: () => blob().json(), arrayBuffer: () => blob().arrayBuffer(), writeHttpMetadata(h) { h.set('Content-Type', 'application/json'); } };
}
const bucket = {
  get: key => getObject(key), head: key => getObject(key, true),
  async put(key, value) { const bytes = await new Response(value).arrayBuffer(), etag = hex(await crypto.subtle.digest('SHA-256', bytes)); notify('stSaving'); writing++; try { await commit((_kv, objects) => objects.put({ bytes, etag, time: Date.now() }, key)); } catch (e) { notify('stFailed'); safeToast(isQuota(e) ? 'quota' : 'writeFailed'); throw e; } finally { writing--; } hidden.delete(String(key)); gone.delete(String(key)); recent.add(String(key)); checkSpace(bytes.byteLength); notify('stSaved'); return { key, size: bytes.byteLength, etag, httpEtag: '"' + etag + '"' }; },
  // a deleted object only disappears for the game here; it leaves storage together with the database image that no longer refers to it
  async delete(keys) { for (const k of Array.isArray(keys) ? keys : [keys]) { hidden.add(String(k)); gone.add(String(k)); } touch(); },
  async list(options = {}) { const prefix = options.prefix || '', names = await tx('objects', 'readonly', s => s.getAllKeys()); return { objects: names.filter(k => String(k).startsWith(prefix) && !hidden.has(String(k))).map(key => ({ key })), truncated: false }; },
};
// The game modules take the player from request headers and environment bindings.
// Offline there is exactly one local player per mode.
const localMail = 'sandbox@portable.local';
const PLAYER = 'x-lucid-player-';
// Sports Empire links the owner careers of the other manager games. They live in this same browser storage, so their
// saves are read here directly, read-only: each game's stored database snapshot is opened in memory (never written back)
// and its save objects are only read. The result is the unified-save data the home page exports for those games.
const CAREER_GAMES = ['touchline-manager', 'dugout-manager', 'court-manager','gridiron-manager', 'pit-manager', 'e-champion-manager'];
function peerDatabase(name) {
  return new Promise(resolve => {
    let r; try { r = indexedDB.open(name); } catch { return resolve(null); }
    r.onupgradeneeded = () => { r.transaction.abort(); };   // that game has no saves here: do not create its database
    r.onsuccess = () => { const peer = r.result; if (!peer.objectStoreNames.contains('kv') || !peer.objectStoreNames.contains('objects')) { peer.close(); resolve(null); } else resolve(peer); };
    r.onerror = r.onblocked = () => resolve(null);
  });
}
async function localCareers() {
  const { transfer } = await import(SITE + 'saves.mjs'), games = {};
  for (const game of CAREER_GAMES) for (const peerMode of ['player', 'sandbox']) {
    const peer = await peerDatabase('lgp-game-' + game + '-' + peerMode); if (!peer) continue;
    let mem;
    try {
      const get = (store, key) => new Promise((res, rej) => { const q = peer.transaction(store, 'readonly').objectStore(store).get(key); q.onsuccess = () => res(q.result); q.onerror = () => rej(q.error); });
      const image = await get('kv', 'sqlite'); if (!image) continue;
      mem = new SQL.Database(new Uint8Array(image));
      const select = (sql, args = []) => { if (!/^\s*select\b/i.test(sql)) throw Error('Read-only'); const st = mem.prepare(sql); try { if (args.length) st.bind(args.map(bind)); const results = []; while (st.step()) results.push(st.getAsObject()); return { success: true, results, meta: { changes: 0 } }; } finally { st.free(); } };
      class Peer { constructor(sql, args = []) { this.sql = sql; this.args = args; } bind(...a) { return new Peer(this.sql, a); } async all() { return select(this.sql, this.args); } async first(c) { const row = select(this.sql, this.args).results[0]; return c ? row?.[c] ?? null : row ?? null; } }
      const peerD1 = { prepare: q => new Peer(q) };
      const peerBucket = { async get(key) { const rec = await get('objects', key); if (!rec) return null; return { arrayBuffer: async () => rec.bytes, text: () => new Response(rec.bytes).text(), json: () => new Response(rec.bytes).json() }; } };
      const { saves } = await transfer({ action: 'export' }, { boot: { slug: game, mode: peerMode, title: game }, d1: peerD1, bucket: peerBucket });
      if (saves.length) (games[game] ||= { saves: [] }).saves.push(...saves);
    } catch (e) { console.warn('lgp: careers of ' + game + ' not read: ' + (e?.message || e)); }
    finally { try { mem?.close(); } catch {} peer.close(); }
  }
  return games;
}
// Parent-company support coupons, the other direction: a manager game reads Sports Empire's save of the same mode in this
// browser, read-only, and gets only the pending coupons issued to this game and mode (scratch/shared-sports/support-coupon-spec.md
// 5.1). Sports Empire's state is one row of empire_profiles; nothing else of that save is handed over.
const EDITION = 'public';
function supportFeed(state, game, peerMode) {
  const list = Array.isArray(state?.coupons?.list) ? state.coupons.list : [];
  const coupons = list.filter(c => c && typeof c === 'object' && c.status === 'pending' && c.edition === EDITION && c.game === game && c.mode === peerMode && typeof c.id === 'string' && c.id.startsWith('sc-pub-') && c.id.length <= 120).slice(0, 200).map(({ se, ...c }) => c);
  return { format: 'lucid-support-coupons', version: 1, edition: EDITION, issuer: { runId: String(state?.runId || 'legacy').slice(0, 80), company: String(state?.name || '').slice(0, 120), week: Number.isSafeInteger(state?.week) ? state.week : 0 }, coupons };
}
async function decodeEmpire(text) {
  const PREFIX = 'empire-gzip-v1:';
  if (!text.startsWith(PREFIX)) return JSON.parse(text);
  const bytes = Uint8Array.from(atob(text.slice(PREFIX.length)), c => c.charCodeAt(0));
  return JSON.parse(await new Response(new Blob([bytes]).stream().pipeThrough(new DecompressionStream('gzip'))).text());
}
async function parentSupport() {
  const peer = await peerDatabase('lgp-game-sports-empire-' + mode); if (!peer) return null;
  let mem;
  try {
    const image = await new Promise((res, rej) => { const q = peer.transaction('kv', 'readonly').objectStore('kv').get('sqlite'); q.onsuccess = () => res(q.result); q.onerror = () => rej(q.error); });
    if (!image) return null;
    mem = new SQL.Database(new Uint8Array(image));
    const rows = mem.exec('SELECT owner, state FROM empire_profiles')[0]?.values || [];
    // this runtime's local player (dispatch below): 'portable-<mode>', with the 'sandbox:' prefix Sports Empire puts on sandbox profiles
    const own = mode === 'sandbox' ? 'sandbox:portable-sandbox' : 'portable-player';
    const row = rows.find(r => r[0] === own) || rows.find(r => String(r[0]).startsWith('sandbox:') === (mode === 'sandbox'));
    if (!row || typeof row[1] !== 'string') return null;
    return supportFeed(await decodeEmpire(row[1]), slug, mode);
  } catch (e) { console.warn('lgp: support coupons not read: ' + (e?.message || e)); return null; }
  finally { try { mem?.close(); } catch {} peer.close(); }
}
const context = { headers: new Headers(), mode, env: { ...(slug === 'sports-empire' ? { LOCAL_CAREERS: localCareers } : {}), ...(CAREER_GAMES.includes(slug) && !boot.transfer ? { PARENT_SUPPORT: parentSupport } : {}), DB: d1, BUCKET: bucket, DEVELOPER_BOOTSTRAP_EMAIL: localMail, AZURE_DEVELOPER_EMAIL: localMail, CHRONICA_DEVELOPER_EMAIL: localMail, DEVELOPER_EMAILS: localMail } };
globalThis.__portableContext = { getStore: () => context, run: (_s, fn) => fn() };
const api = await import(BASE + '/../routes.mjs');
let queue = Promise.resolve(), flush = async () => {};
globalThis.lucidDesktop = { onBeforeClose: fn => { flush = fn; } };
globalThis.lgpDrain = async () => { await flush(); await queue; clearTimeout(timer); await persist(); await saving; if (failed) throw Error(say('stFailed')); };
const prefsKey = 'lgp.prefs.' + slug + '.' + mode;
async function dispatch(req) {
  const url = new URL(req.url), h = new Headers(req.headers);
  // the local player, in the x-lucid-player-* headers the game modules read (anything a page sent under that prefix is replaced)
  for (const key of [...h.keys()]) if (key.startsWith(PLAYER)) h.delete(key);
  const who = { 'id': 'portable-' + mode, 'email': mode === 'sandbox' ? localMail : 'player@portable.local', 'full-name': encodeURIComponent('Local player'), 'full-name-encoding': 'percent-encoded-utf-8' };
  for (const [k, v] of Object.entries(who)) h.set(PLAYER + k, v);
  context.headers = h;
  if (url.pathname.startsWith('/api/portable') || url.pathname === '/api/bridge' || url.pathname === '/api/empire' && slug !== 'sports-empire' || url.pathname.startsWith('/api/pvp')) return json({ error: 'Online feature' }, 409);
  if (url.pathname === '/api/config') return json({ googleClientId: '' });
  if (['azure-voyage', 'chronica-divina'].includes(slug)) url.searchParams.set('mode', mode);
  if (slug === 'sports-empire') url.searchParams.set('mode', mode === 'sandbox' ? 'sandbox' : 'normal');
  let body;
  if (!['GET', 'HEAD'].includes(req.method)) {
    body = await req.arrayBuffer();
    if (h.get('x-touchline-encoding') === 'gzip') { body = await new Response(new Blob([body]).stream().pipeThrough(new DecompressionStream('gzip'))).arrayBuffer(); h.delete('x-touchline-encoding'); }
    if (body.byteLength && h.get('content-type')?.includes('application/json')) {
      const value = JSON.parse(new TextDecoder().decode(body)), career = slug === 'e-champion-manager' && url.pathname === '/api/careers' ? value.state : value.format === 'touchline-columns-1' ? value.game : value;
      const flag = career?.career?.sandbox ?? career?.sandbox;
      if ((url.pathname.startsWith('/api/saves') || url.pathname === '/api/careers') && typeof flag === 'boolean' && flag !== (mode === 'sandbox')) return json({ error: 'Save mode mismatch' }, 409);
      if (slug === 'sports-empire') value.mode = mode === 'sandbox' ? 'sandbox' : 'normal';
      if (slug === 'pit-manager' && url.pathname === '/api/saves' && req.method === 'POST') value.sandbox = mode === 'sandbox';
      if (slug === 'bluewater-command' && value.action === 'sandbox') value.enabled = mode === 'sandbox';
      // only these three games change the body above; for the others the bytes that came in are passed on as they are
      if (['sports-empire', 'pit-manager', 'bluewater-command'].includes(slug)) body = JSON.stringify(value);
      h.delete('content-length');
    }
  }
  if (api.bootstrap) await api.bootstrap(mode);
  // A page cannot put Origin on a Request it builds, but the game routes reject writes without a same-origin
  // Origin (their CSRF guard). Every call reaching this point came from this page, so supply it here.
  h.set('origin', location.origin);
  const out = new Request(url, { method: req.method, headers: h, body });
  Object.defineProperty(out, 'headers', { value: h });
  if (req.method !== 'GET') { writing++; try { return await api.dispatch(out); } finally { writing--; } }
  const res = await api.dispatch(out);
  // a load that fails because a save body is missing: offer the kept copy
  if (res.status >= 500) { if ((await missingObjects().catch(() => [])).length) { loadFailed = true; openRecovery('missing'); } }
  else if (res.ok && !loadFailed) healthy = true;
  return res;
}
// Requests the game makes with a root address (/images/x, /locales/y) belong to this game's own folder.
const shared = p => p.startsWith(SITE) || p.startsWith('/play/');
globalThis.fetch = (input, init) => {
  const req = new Request(input instanceof Request ? input : new URL(input, location.href), init), u = new URL(req.url);
  if (u.origin !== location.origin) return Promise.reject(new Error('Offline game boundary'));
  if (u.pathname.endsWith('/__portable/preferences')) { return req.text().then(text => { try { if (req.method === 'POST') realStorage.setItem(prefsKey, text); } catch {} return json({ ok: true }); }); }
  if (u.pathname.startsWith('/api/') || slug === 'azure-voyage' && u.pathname.startsWith('/data/')) { const job = queue.then(() => dispatch(req)); queue = job.catch(() => {}); return job; }
  if (shared(u.pathname)) return realFetch(req);
  u.pathname = BASE + u.pathname; return realFetch(new Request(u, req));
};
navigator.sendBeacon = (u, data) => { try { if (String(u).includes('/__portable/preferences')) new Response(data).text().then(text => realStorage.setItem(prefsKey, text)); } catch {} return true; };
addEventListener('visibilitychange', () => { if (document.visibilityState === 'hidden') { clearTimeout(timer); persist(); } });
addEventListener('pagehide', () => { clearTimeout(timer); persist(); });
addEventListener('beforeunload', e => { if (stopped) return; if (dirty || writing) { clearTimeout(timer); persist(); e.preventDefault(); e.returnValue = ''; } });
try { navigator.storage?.persist?.(); } catch {}
if (!boot.transfer) { const broken = await missingObjects().catch(() => []); if (broken.length) { loadFailed = true; console.warn('lgp: stored save refers to missing objects', broken); setTimeout(() => openRecovery('missing'), 1500); } else { sweepOrphans(); checkSpace(); } }
globalThis.__lgpWeb = { ready: true, db, drain: globalThis.lgpDrain };
if (boot.transfer) {
  const { transfer } = await import(SITE + 'saves.mjs');
  const job = await new Promise(res => { addEventListener('message', e => { if (e.origin === location.origin && e.source === parent && e.data?.lgpJob) res(e.data.lgpJob); }); parent.postMessage({ lgpTransfer: 'ready' }, location.origin); });
  let out;
  const near = name => new URL(BASE + '/../' + name, location.href).href, progress = p => parent.postMessage({ lgpTransfer: 'progress', ...p }, location.origin);
  try { out = { result: await transfer(job, { boot, api, d1, bucket, hook: near('migrate-private.mjs'), routes: near('routes.mjs'), progress }) }; if (job.action === 'import' || job.apply) await globalThis.lgpDrain(); } catch (e) { out = { error: String(e?.message || e) }; }
  reply(out);
} else {
  // the play page asks for this to mirror the saves into the visitor's save folder
  globalThis.lgpExport = async () => { const { transfer } = await import(SITE + 'saves.mjs'), near = name => new URL(BASE + '/../' + name, location.href).href; return transfer({ action: 'export' }, { boot, api, d1, bucket, hook: near('migrate-private.mjs'), routes: near('routes.mjs') }); };
  // User mods (runtime/mods.js): the play page checked the mods this visitor switched on for this game, in this browser
  // only, and holds the manifest. The game reads it as window.__PORTABLE__.mods, as on the desktop launcher. Its
  // pictures come from the service worker (/__lucid_mods/...), so without the worker over this frame the game gets no mods.
  try {
    const m = parent.lgpModsManifest;
    if (m && m.schema === 1 && m.game === slug) { if (navigator.serviceWorker?.controller) boot.mods = structuredClone(m); else parent.postMessage({ lgpMods: 'off' }, location.origin); }
  } catch (e) { console.warn(e); }
  notify('stSaved'); if (boot.locales?.length) await script(SITE + 'translate.js'); await import(BASE + '/_portable/game.js'); }
} catch (e) { console.error(e); if (boot?.transfer) reply({ error: String(e?.userMessage || e?.message || e) }); else fail(e); }
