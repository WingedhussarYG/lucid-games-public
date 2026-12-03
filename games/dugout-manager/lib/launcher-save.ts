import { env } from 'cloudflare:workers';
import { getPlayerUser } from '@/app/player-identity';
import { SaveStore } from './save-store';
import { validateGame } from './saves';
import { developerAccount, requireCareerAccess } from './account-access';
import { ensureGameOffice, officePort } from './office-adapter';
import { requireUser, slotNumber, ImportError, checkMode, checkRevision, valid, type ImportRequest } from './launcher-save-common';

async function services(id: string) {
  const who = requireUser(await getPlayerUser()), slot = slotNumber(id);
  if (!env.DB || !env.BUCKET) throw Error('Game storage unavailable');
  const store = new SaveStore(env.DB, env.BUCKET);
  const item = (await store.list(who.userId)).find(x => x.slot === slot);
  const developer = await developerAccount(who);
  if (item?.sandbox) checkMode('sandbox', true, developer);
  return { who, store, developer, slot, item };
}
export async function importRevision(id: string) {
  return (await services(id)).item?.revision ?? null;
}
export async function importSave(input: ImportRequest) {
  const { who, store, developer, slot, item } = await services(input.id);
  checkRevision(item?.revision ?? null, input.expectedRevision);
  if (input.mode === 'sandbox') checkMode('sandbox', true, developer);
  const game = valid(() => validateGame(input.state));
  checkMode(input.mode, !!game.career?.sandbox, developer);
  requireCareerAccess(game, developer);
  if (item) {
    if (!!item.sandbox !== !!game.career?.sandbox || (item.mode || 'manager') !== (game.career?.mode || 'manager'))
      throw new ImportError(409, 'CAREER_MODE_CHANGED');
    // Touchline also guards club affiliations using a server-owned digest.
    // The other career stores persist all of their access fields in slot metadata.
    if ('assertUpdateAccess' in store && typeof store.assertUpdateAccess === 'function')
      await store.assertUpdateAccess(who.userId, slot, game, developer);
  }
  // Imported balances are opening capital, never a source of immediately
  // distributable profit for the independently signed Sports Empire bridge.
  ensureGameOffice(game).capitalBasis = Math.max(0, officePort(game).balance);
  const saved = item
    ? await store.update(who.userId, slot, item.revision, game)
    : await store.create(who.userId, game, slot);
  return {id: input.id, revision: saved.revision};
}
