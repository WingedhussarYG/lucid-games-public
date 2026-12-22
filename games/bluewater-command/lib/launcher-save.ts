import { env } from 'cloudflare:workers';
import { modePlayerKey, projectFleet } from './fleet-mode';
import { identity } from './store.server';
import { CATALOG } from './catalog.server';
import { freshState, type GameState } from './state';
import { ledger } from './operations';
import { campaignSlot } from './campaign';
import { normalizeProgress } from './progress';
import { validatePortableState } from './portable-save-validate';
import { checkMode, checkRevision, commit, modeId, requireUser, valid, ImportError, type ImportRequest } from './launcher-save-common';

async function services(id: string) {
  const who = await identity(), user = requireUser(who.user), mode = modeId(id);
  checkMode(mode,mode === 'sandbox',who.developer);
  if (!env.DB) throw Error('Game storage unavailable');
  const db = env.DB, key = await modePlayerKey(user.userId, mode);
  const row = await db.prepare('SELECT state,revision FROM players WHERE id=?').bind(key).first<{state:string;revision:number}>();
  return {db,key,mode,row,developer:who.developer,revision:row ? String(row.revision) : null};
}
export async function importRevision(id: string) { return (await services(id)).revision; }
export async function importSave(input: ImportRequest) {
  const {db,key,mode,row,developer,revision} = await services(input.id);
  checkRevision(revision,input.expectedRevision);
  valid(() => validatePortableState(input.state));
  const candidate = input.state as GameState, sandbox = mode === 'sandbox';
  checkMode(input.mode,!!candidate.sandbox,developer);
  if (input.mode !== mode) throw new ImportError(400,'MODE_MISMATCH');
  const old:GameState = row ? normalizeProgress(JSON.parse(row.state),CATALOG) : freshState(CATALOG);
  projectFleet(old,mode);
  if (old.pvpRoomId) throw new ImportError(409,'MULTIPLAYER_SESSION');
  if (old.active && !!old.active.sandbox !== sandbox) throw new ImportError(409,'OTHER_MODE_BATTLE_IN_PROGRESS');
  if (candidate.active && (!!candidate.active.sandbox !== sandbox || candidate.active.mode === 'pvp'))
    throw new ImportError(422,'INVALID_BATTLE');
  const state = valid(() => {
    // The native game stores both fleets in one account row. Only replace
    // the requested fleet, its queued battles and its operations ledger.
    if (sandbox) candidate.progress = old.progress; else candidate.devProgress = old.devProgress;
    candidate.launcherFleetsSeparated = true;
    candidate.pvpRoomId = null;
    candidate.history = [...candidate.history.filter(v => !!v.sandbox === sandbox && v.mode !== 'pvp'),
      ...old.history.filter(v => !!v.sandbox !== sandbox || v.mode === 'pvp')];
    candidate.pending = [...(candidate.pending??[]).filter(v => !!v.report.sandbox === sandbox && v.report.mode !== 'pvp'),
      ...(old.pending??[]).filter(v => !!v.report.sandbox !== sandbox || v.report.mode === 'pvp')];
    candidate.battleJobs = [...(candidate.battleJobs??[]).filter(v => !!v.config.sandbox === sandbox && v.config.mode !== 'pvp'),
      ...(old.battleJobs??[]).filter(v => !!v.config.sandbox !== sandbox || v.config.mode === 'pvp')];
    ledger(candidate); ledger(old);
    if (sandbox) candidate.operations!.normal = old.operations!.normal;
    else candidate.operations!.sandbox = old.operations!.sandbox;
    campaignSlot(candidate); campaignSlot(old);
    if (sandbox) candidate.campaigns!.normal = old.campaigns!.normal;
    else candidate.campaigns!.sandbox = old.campaigns!.sandbox;
    return normalizeProgress(candidate,CATALOG);
  });
  const next = (row?.revision??0)+1, body = JSON.stringify(state), stamp = Date.now();
  await commit(row
    ? db.prepare('UPDATE players SET state=?,revision=?,updated_at=? WHERE id=? AND revision=?').bind(body,next,stamp,key,row.revision)
    : db.prepare('INSERT INTO players(id,state,revision,updated_at) VALUES(?,?,?,?) ON CONFLICT(id) DO NOTHING').bind(key,body,next,stamp));
  return {id:input.id,revision:String(next)};
}
