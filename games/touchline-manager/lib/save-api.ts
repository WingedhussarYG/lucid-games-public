import {SaveValidationError} from './save-validation';
import {packGame} from './save-wire';
import { env } from 'cloudflare:workers';
import { getPlayerUser } from '@/app/player-identity';
import { SaveError, SaveStore } from './save-store';
import { validateGame } from './saves';
import { developerAccount } from './account-access';

export function json(value: unknown, status = 200) {
  return Response.json(value, { status, headers: { 'Cache-Control': 'private, no-store', 'Vary': 'Cookie', 'X-Content-Type-Options': 'nosniff' } });
}
export function gameJson(request:Request,value:{game:import('./game').Game;slot:unknown}){return json({...value,game:request.headers.get('x-touchline-format')==='columns'?packGame(value.game):value.game});}
export async function withSaveAccount(request: Request, action: (store: SaveStore, user: NonNullable<Awaited<ReturnType<typeof getPlayerUser>>> & { isDeveloper: boolean }) => Promise<Response>) {
  try {
    const user = await getPlayerUser();
    if (!user) throw new SaveError(401, '저장 프로필을 사용할 수 없습니다.');
    if (!['GET', 'HEAD'].includes(request.method)) {
      const origin = request.headers.get('origin');
      if ((origin && origin !== new URL(request.url).origin) || request.headers.get('sec-fetch-site') === 'cross-site'
        || request.headers.get('x-touchline-save') !== '1') throw new SaveError(403, '허용되지 않은 저장 요청입니다.');
    }
    if (!env.DB || !env.BUCKET) throw new SaveError(503, '웹 저장 연결을 준비 중입니다. 잠시 후 다시 시도하세요.');
    return await action(new SaveStore(env.DB, env.BUCKET), { ...user, isDeveloper: await developerAccount(user) });
  } catch (error) {
    if (error instanceof SaveError) return json({ error: error.message }, error.status);
    console.error('Career storage request failed.', error instanceof Error ? error.name : 'UnknownError');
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
  const limit = 100_000_000;
  if (Number(request.headers.get('content-length')) > limit) throw new SaveError(413, '저장 데이터는 최대 100MB입니다.');
  if(!request.body)throw new SaveError(400,'저장 데이터가 비어 있습니다.');
  const encoding=request.headers.get('x-touchline-encoding');
  if(encoding&&encoding!=='gzip')throw new SaveError(415,'지원하지 않는 저장 압축입니다.');
  const stream=encoding==='gzip'?request.body.pipeThrough(new DecompressionStream('gzip')):request.body;
  const reader=stream.getReader(),decoder=new TextDecoder();let size=0,text='';
  try {for(;;){const {done,value}=await reader.read();if(done)break;size+=value.byteLength;if(size>limit){await reader.cancel();throw new SaveError(413,'저장 데이터는 압축 해제 후 최대 100MB입니다.');}text+=decoder.decode(value,{stream:true});}text+=decoder.decode();}
  catch(e){if(e instanceof SaveError)throw e;throw new SaveError(400,'저장 압축을 읽지 못했습니다.');}finally{reader.releaseLock();}
  try { return validateGame(JSON.parse(text)); }
  catch (error) {
    if(error instanceof SaveValidationError){console.warn('Career save validation failed.',error.section);throw new SaveError(400,error.message);}
    throw new SaveError(400, '저장 데이터의 형식이 올바르지 않습니다.');
  }
}
