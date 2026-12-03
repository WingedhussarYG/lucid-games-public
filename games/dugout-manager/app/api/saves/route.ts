import { json, readGame, slotNumber, withSaveAccount } from '@/lib/save-api';
import { requireCareerAccess } from '@/lib/account-access';
export const dynamic = 'force-dynamic';
export async function GET(request: Request) {
  return withSaveAccount(request, async (store, user) => json({ slots: await store.list(user.userId), account: { displayName: user.displayName, isDeveloper: user.isDeveloper }, limit: 5 }));
}
export async function POST(request: Request) {
  return withSaveAccount(request, async (store, user) => {
    const chosen = new URL(request.url).searchParams.get('slot');
    const slot = chosen === null ? undefined : slotNumber(chosen);
    const game = await readGame(request);
    requireCareerAccess(game,user.isDeveloper);
    return json({ slot: await store.create(user.userId, game, slot) }, 201);
  });
}
