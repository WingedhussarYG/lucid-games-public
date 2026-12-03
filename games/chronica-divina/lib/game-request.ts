export class GameRequestError extends Error {
 status:number;
 constructor(message:string,status=0){super(message);this.name='GameRequestError';this.status=status;}
}
type GameSnapshot={revision:number;serverNow:number;syncVersion?:number};
export function olderGameSnapshot(next:GameSnapshot,current:GameSnapshot|null){
 return !!current&&(next.revision<current.revision||(next.revision===current.revision&&(next.syncVersion??next.serverNow)<(current.syncVersion??current.serverNow)));
}

// A command waits for the complete refresh (including state acceptance). While
// it is pending, polling is skipped and another command cannot enter the queue.
export class GameRequestQueue {
 private loading:Promise<void>|null=null;
 private saving=false;
 get busy(){return this.saving||!!this.loading;}
 get writing(){return this.saving;}
 read(task:()=>Promise<void>):Promise<void>{
  if(this.saving)return Promise.resolve();
  if(!this.loading)this.loading=Promise.resolve().then(task).finally(()=>{this.loading=null;});
  return this.loading;
 }
 async write<T>(task:()=>Promise<T>):Promise<T|undefined>{
  if(this.saving)return undefined;
  this.saving=true;
  try{await this.loading;return await task();}finally{this.saving=false;}
 }
}
export async function gameRequest<T>(init:RequestInit={},timeoutMs=12000,mode:'player'|'sandbox'='player',endpoint?:string):Promise<T>{
 const controller=new AbortController();
 const timeout=setTimeout(()=>controller.abort(),timeoutMs);
 try{
  const response=await fetch(endpoint??(mode==='sandbox'?'/api/game?mode=sandbox':'/api/game'),{...init,cache:'no-store',credentials:'same-origin',signal:controller.signal});
  if(!response.headers.get('content-type')?.includes('application/json')){
   if(response.status===401||response.redirected)throw new GameRequestError('플레이어 정보를 확인한 뒤 원정을 다시 불러오세요.',401);
   throw new GameRequestError('서버에서 원정 정보를 받지 못했습니다. 다시 연결해 주세요.',response.status);
  }
  let payload:unknown;
  try{payload=await response.json();}catch{throw new GameRequestError('원정 응답을 읽지 못했습니다. 다시 연결해 주세요.',response.status);}
  const result=payload&&typeof payload==='object'&&!Array.isArray(payload)?payload as Record<string,unknown>:null;
  if(!response.ok)throw new GameRequestError(typeof result?.error==='string'?result.error:'서버에 연결하지 못했습니다.',response.status);
  if(!result?.state||!Number.isInteger(result.revision)||!Number.isFinite(result.serverNow))throw new GameRequestError('원정 정보가 올바르지 않습니다. 다시 연결해 주세요.');
  return result as T;
 }catch(e){
  if(controller.signal.aborted)throw new GameRequestError('연결 응답이 지연되고 있습니다. 다시 연결해 주세요.');
  if(e instanceof GameRequestError)throw e;
  throw new GameRequestError('서버에 연결하지 못했습니다. 인터넷 연결을 확인한 뒤 다시 시도해 주세요.');
 }finally{clearTimeout(timeout);}
}
