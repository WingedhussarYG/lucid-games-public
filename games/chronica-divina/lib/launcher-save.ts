import { headers } from 'next/headers';
import { campaignIdentity, existingCampaignKey } from './identity';
import { accountScope, developerAccess } from './account';
import { database } from './storage';
import { ensureCommand, refreshSandbox } from './command';
import { advance, type State } from './engine';
import { validatePortableState } from './portable-save-validate';
import { checkMode, checkRevision, commit, modeId, requireUser, valid, ImportError, type ImportRequest } from './launcher-save-common';

async function services(id: string) {
  const h = await headers(), who = requireUser(await campaignIdentity(h)), mode = modeId(id);
  const developer = developerAccess(h), db = database();
  checkMode(mode,mode === 'sandbox',developer);
  const scope = accountScope(who,mode,developer);
  const key = await existingCampaignKey(scope.identity,async key => !!await db.prepare('SELECT 1 FROM campaigns WHERE user_id=?').bind(key).first());
  const row = await db.prepare('SELECT revision,updated_at FROM campaigns WHERE user_id=?').bind(key).first<{revision:number;updated_at:number}>();
  return {db,key,row,mode,developer,revision:row ? row.revision+'.'+row.updated_at : null};
}
export async function importRevision(id: string) { return (await services(id)).revision; }
export async function importSave(input: ImportRequest) {
  const {db,key,row,mode,developer,revision} = await services(input.id);
  checkRevision(revision,input.expectedRevision);
  valid(() => validatePortableState(input.state));
  const state = input.state as State;
  checkMode(input.mode,!!state.sandbox,developer);
  if (input.mode !== mode) throw new ImportError(400,'MODE_MISMATCH');
  if (state.multiplayer) throw new ImportError(422,'MULTIPLAYER_SESSION');
  const migrated = valid(() => { ensureCommand(state); return advance(refreshSandbox(state),state.lastAt); });
  const body = JSON.stringify(migrated), next = (row?.revision??0)+1, stamp = Math.max(Date.now(),(row?.updated_at??0)+1);
  await commit(row
    ? db.prepare('UPDATE campaigns SET state=?,revision=?,updated_at=? WHERE user_id=? AND revision=? AND updated_at=?').bind(body,next,stamp,key,row.revision,row.updated_at)
    : db.prepare('INSERT INTO campaigns(user_id,state,revision,updated_at) VALUES(?,?,?,?) ON CONFLICT(user_id) DO NOTHING').bind(key,body,next,stamp));
  return {id:input.id,revision:next+'.'+stamp};
}
