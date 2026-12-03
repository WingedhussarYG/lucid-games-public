import { env } from 'cloudflare:workers';
import { getPlayerUser } from '@/app/player-identity';
import { SaveError, SaveStore } from './save-store';
import { validateGame } from './saves';
import { developerAccount } from './account-access';

export function json(value: unknown, status = 200) {
  return Response.json(value, { status, headers: { 'Cache-Control': 'private, no-store', 'Vary': 'Cookie', 'X-Content-Type-Options': 'nosniff' } });
}
export async function withSaveAccount(request: Request, action: (store: SaveStore, user: NonNullable<Awaited<ReturnType<typeof getPlayerUser>>> & { isDeveloper: boolean }) => Promise<Response>) {
  try {
    const user = await getPlayerUser();
    if (!user) throw new SaveError(401, '저장 프로필을 사용할 수 없습니다.');
    if (!['GET', 'HEAD'].includes(request.method)) {
      const origin = request.headers.get('origin');
      if ((origin && origin !== new URL(request.url).origin) || request.headers.get('sec-fetch-site') === 'cross-site'
        || request.headers.get('x-dugout-save') !== '1') throw new SaveError(403, '허용되지 않은 저장 요청입니다.');
    }
    if (!env.DB || !env.BUCKET) throw new SaveError(503, '웹 저장 연결을 준비 중입니다. 잠시 후 다시 시도하세요.');
    return await action(new SaveStore(env.DB, env.BUCKET), { ...user, isDeveloper: await developerAccount(user) });
  } catch (error) {
    if (error instanceof SaveError) return json({ error: error.message }, error.status);
    console.error('Career storage request failed.', {path:new URL(request.url).pathname,method:request.method,name:error instanceof Error?error.name:'UnknownError',category:/D1|database/i.test(String(error))?'database':/R2|bucket/i.test(String(error))?'object-storage':/timeout/i.test(String(error))?'storage-timeout':'internal'});
    return json({ error: '웹 저장에 연결하지 못했습니다. 진행상황을 유지하고 다시 시도하세요.' }, 503);
  }
}
export function slotNumber(value: string) {
  if (!/^[1-5]$/.test(value)) throw new SaveError(400, '슬롯 번호는 1~5입니다.');
  return Number(value);
}
export function revisionOf(request: Request) {
  const revision = request.headers.get('if-match');
  if (!revision || !/^[a-f0-9-]{36}$/.test(revision)) throw new SaveError(400, '저장 버전이 필요합니다. 슬롯을 다시 불러오세요.');
  return revision;
}
export async function readGame(request: Request) {
  if (request.headers.get('content-type')?.split(';')[0] !== 'application/json') throw new SaveError(415, 'JSON 저장 데이터가 필요합니다.');
  const limit = 25_000_000;
  if (Number(request.headers.get('content-length')) > limit) throw new SaveError(413, '저장 데이터는 최대 25MB입니다.');
  const reader = request.body?.getReader();
  if (!reader) throw new SaveError(400, '저장 데이터가 비어 있습니다.');
  const chunks: Uint8Array[] = []; let size = 0;
  try {
    for (;;) { const { done, value } = await reader.read(); if (done) break; size += value.byteLength;
      if (size > limit) { await reader.cancel(); throw new SaveError(413, '저장 데이터는 최대 25MB입니다.'); }
      chunks.push(value);
    }
  } finally { reader.releaseLock(); }
  const bytes = new Uint8Array(size); let offset = 0;
  for (const chunk of chunks) { bytes.set(chunk, offset); offset += chunk.length; }
  try { return validateGame(JSON.parse(new TextDecoder().decode(bytes))); }
  catch { throw new SaveError(400, '저장 데이터의 형식이 올바르지 않습니다.'); }
}
