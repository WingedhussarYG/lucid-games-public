import { getPlayerUser } from '@/app/player-identity';
import { developerAccount } from './account-access';
import { readCareer, writeCareer, database } from './storage';
import { validateSave } from './engine';
import { normaliseStaff } from './staff';
import { ensureFinance } from './finance';
import { syncMedia } from './media-adapter';
import { checkMode, checkRevision, requireUser, slotNumber, ImportError, type ImportRequest } from './launcher-save-common';

async function services(id: string) {
  const who = requireUser(await getPlayerUser()), slot = slotNumber(id);
  const saved = await readCareer(who.userId, slot), developer = await developerAccount(who);
  if (saved?.state.sandbox) checkMode('sandbox', true, developer);
  return {who, saved, slot, developer, revision: saved ? String(saved.row.revision) : null};
}
export async function importRevision(id: string) { return (await services(id)).revision; }
export async function importSave(input: ImportRequest) {
  const {who, saved, slot, developer, revision} = await services(input.id);
  checkRevision(revision, input.expectedRevision);
  const state = (input.state);
  if (!validateSave(state) || state.slot !== slot) throw new ImportError(422, 'INVALID_SAVE');
  checkMode(input.mode, !!state.sandbox, developer);
  if (saved && (saved.state.mode !== state.mode || !!saved.state.sandbox !== !!state.sandbox))
    throw new ImportError(409, 'CAREER_MODE_CHANGED');
  normaliseStaff(state); ensureFinance(state); syncMedia(state);
  state.empireCapitalBasis = Math.max(0, state.cash);
  const owner = who.userId, version = saved?.row.revision ?? 0;
  const now = new Date().toISOString(), mutation = crypto.randomUUID(), name = state.name.slice(0,120);
  const savedOk = await writeCareer(state, saved?.row.state, async value => {
    const db = database();
    const sql = saved
      ? db.prepare('UPDATE careers SET name=?,state=?,revision=revision+1,updated_at=?,mutation=? WHERE user_id=? AND slot=? AND revision=?').bind(name,value,now,mutation,owner,slot,version)
      : db.prepare('INSERT INTO careers(user_id,slot,name,state,revision,updated_at,mutation) VALUES(?,?,?,?,1,?,?) ON CONFLICT(user_id,slot) DO NOTHING').bind(owner,slot,name,value,now,mutation);
    return (await sql.run()).meta.changes === 1;
  });
  if (!savedOk) throw new ImportError(409,'SAVE_CHANGED');
  return {id:input.id, revision:String(version+1)};
}
