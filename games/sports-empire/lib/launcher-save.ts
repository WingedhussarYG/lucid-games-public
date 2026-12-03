import { getPlayerUser } from '@/app/player-identity';
import { accountScope } from './empire-access';
import { database, updateStatement } from './empire-store';
import { ensureState, type State } from './empire-game';
import { decodeEmpireState, encodeEmpireState } from './empire-state-codec';
import { validatePortableState } from './portable-save-validate';
import { requireUser, modeId, checkMode, checkRevision, valid, ImportError, type ImportRequest } from './launcher-save-common';

async function services(id: string) {
  const who = requireUser(await getPlayerUser()), mode = modeId(id);
  const scope = await accountScope(who,mode === 'player' ? 'normal' : 'sandbox');
  const db = database(), key = scope.key;
  const row = await db.prepare('SELECT state,revision FROM empire_profiles WHERE owner=?').bind(key).first<{state:string;revision:number}>();
  return {scope,db,key,row,revision:row ? String(row.revision) : null};
}
export async function importRevision(id: string) { return (await services(id)).revision; }
export async function importSave(input: ImportRequest) {
  const {scope,db,key,row,revision} = await services(input.id);
  checkRevision(revision,input.expectedRevision);
  valid(() => validatePortableState(input.state));
  const state = input.state as State, sandbox = scope.mode === 'sandbox';
  checkMode(input.mode,!!state.sandbox,scope.isDeveloper);
  if (!!state.sandbox !== sandbox) throw new ImportError(400,'MODE_MISMATCH');
  // A portable file has no authority to add bridge claims, issue refunds, or
  // replay a receipt. Preserve only authenticated links already held by this profile.
  const old = row ? await decodeEmpireState(row.state) : null;
  if (old?.pending.length || await db.prepare("SELECT 1 FROM empire_operations WHERE owner=? AND status='pending' LIMIT 1").bind(key).first())
    throw new ImportError(409,'BRIDGE_TRANSACTION_IN_PROGRESS');
  state.links = old?.links ?? [];
  state.pending = [];
  state.runId = crypto.randomUUID();
  valid(() => ensureState(state));
  const changed = row
    ? !!(await (await updateStatement(key,row.revision,state)).first())
    : (await db.prepare('INSERT INTO empire_profiles(owner,state,revision,updated_at) VALUES(?,?,1,?) ON CONFLICT(owner) DO NOTHING')
        .bind(key,await encodeEmpireState(state),new Date().toISOString()).run()).meta.changes === 1;
  if (!changed) throw new ImportError(409,'SAVE_CHANGED');
  return {id:input.id, revision:String((row?.revision??0)+1)};
}
