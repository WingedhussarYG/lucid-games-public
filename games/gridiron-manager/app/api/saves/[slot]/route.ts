import {advanceRealtime} from '@/lib/match-clock';
import {keepReceipts} from '@/lib/parent-support';
import { json, readGame, revisionOf, slotNumber, withSaveAccount } from '@/lib/save-api';
import { requireCareerAccess, requireSameCareerMode } from '@/lib/account-access';
export const dynamic = 'force-dynamic';
type Context = { params: Promise<{ slot: string }> };
export async function GET(request: Request, context: Context) {
  return withSaveAccount(request, async (store, user) => {
    const loaded=await store.load(user.userId,slotNumber((await context.params).slot));
    requireCareerAccess(loaded.game,user.isDeveloper);
    return json({...loaded,game:advanceRealtime(loaded.game)});
  });
}
export async function PUT(request: Request, context: Context) {
  return withSaveAccount(request, async (store, user) => {
    const slot=slotNumber((await context.params).slot),revision=revisionOf(request),game=await readGame(request);
    const prior=await store.load(user.userId,slot);
    requireCareerAccess(game,user.isDeveloper);requireCareerAccess(prior.game,user.isDeveloper);requireSameCareerMode(prior.game,game);
    keepReceipts(prior.game,game);
    const op=request.headers.get('x-gridiron-operation');const operation=op&&/^[a-f0-9-]{36}$/.test(op)?op:undefined;
    return json({slot:await store.update(user.userId,slot,revision,game,operation)});
  });
}
export async function DELETE(request: Request, context: Context) {
  return withSaveAccount(request, async (store, user) => { await store.remove(user.userId, slotNumber((await context.params).slot), revisionOf(request)); return json({ deleted: true }); });
}
