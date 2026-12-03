import { currentIdentity } from './access';
import { gameScope } from './access-policy';
import { schema, initial } from './game';
import { database } from './storage';
import { restorePayload, preserveRestoreLimits } from './verified-backup';
import { prepareCargoNavigation } from './cargo-navigation';
import { checkState, checkMode, checkRevision, commit, modeId, requireUser, valid, ImportError, type ImportRequest } from './launcher-save-common';

async function services(id: string) {
  const who = requireUser(await currentIdentity()), mode = modeId(id);
  checkMode(mode,mode === 'sandbox',who.developer);
  const {key} = gameScope(who,mode), db = database();
  const row = await db.prepare('SELECT revision,state FROM saves WHERE user_id=?').bind(key).first<{revision:number;state:string}>();
  return {mode,key,db,row,developer:who.developer,revision:row ? String(row.revision) : null};
}
export async function importRevision(id: string) { return (await services(id)).revision; }
export async function importSave(input: ImportRequest) {
  const {mode,key,db,row,developer,revision} = await services(input.id);
  checkRevision(revision,input.expectedRevision);
  const raw = checkState(input.state), sandbox = mode === 'sandbox';
  checkMode(input.mode,!!raw.sandbox,developer);
  if (input.mode !== mode) throw new ImportError(400,'MODE_MISMATCH');
  const old = row ? schema.parse({...JSON.parse(row.state),sandbox}) : initial();
  old.sandbox = sandbox;
  const value = row ? restorePayload(old,raw) : {...raw,sandbox};
  const state = valid(() => schema.parse({...value,backupProof:null,saveControl:old.saveControl}));
  if (row) preserveRestoreLimits(state,old);
  const next = (row?.revision ?? 0) + 1;
  state.saveControl = {...old.saveControl,lastActionRevision:next,resetRevision:next,receipts:[]};
  prepareCargoNavigation(state);
  const body = JSON.stringify(state), now = new Date().toISOString();
  await commit(row
    ? db.prepare('UPDATE saves SET state=?,revision=?,updated_at=? WHERE user_id=? AND revision=?').bind(body,next,now,key,row.revision)
    : db.prepare('INSERT INTO saves(user_id,state,revision,updated_at) VALUES(?,?,?,?) ON CONFLICT(user_id) DO NOTHING').bind(key,body,next,now));
  return {id:input.id, revision:String(next)};
}
