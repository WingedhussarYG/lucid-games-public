/** Read API responses defensively: dispatch can return HTML during a reconnect. */
export class HttpError extends Error {
  status:number;retryable:boolean;
  constructor(message:string,status:number,retryable=false){super(message);this.name='HttpError';this.status=status;this.retryable=retryable;}
}
function abortError(){return new DOMException('The request was cancelled.','AbortError');}
function retryDelay(ms:number,signal?:AbortSignal|null){
 return new Promise<void>((resolve,reject)=>{
  const abort=()=>{clearTimeout(timer);reject(abortError());};
  const timer=setTimeout(()=>{signal?.removeEventListener('abort',abort);resolve();},ms);
  if(signal?.aborted)abort();else signal?.addEventListener('abort',abort,{once:true});
 });
}
export async function requestJson<T>(url:string,init:RequestInit={},retries=0,options:{timeoutMs?:number}={}):Promise<T>{
  for(let attempt=0;;attempt++){
    if(init.signal?.aborted)throw abortError();
    const controller=new AbortController();
    const abort=()=>controller.abort();
    init.signal?.addEventListener('abort',abort,{once:true});
    const timer=setTimeout(()=>controller.abort(),options.timeoutMs??60_000);
    try{
      const response=await fetch(url,{...init,cache:init.cache??'no-store',credentials:'same-origin',signal:controller.signal});
      const raw=await response.text();let body:any;
      if(!response.ok&&/\b1102\b|exceeded.{0,40}(?:CPU|resource)|CPU.{0,40}(?:limit|exceeded)/i.test(raw))throw new HttpError('경기 계산이 서버 처리 한도를 초과했습니다. 저장 상태를 다시 불러온 뒤 진행하세요.',response.status,false);
      try{body=JSON.parse(raw);}catch{
        const status=response.ok?502:response.status;
        throw new HttpError(status===401?'저장소 연결이 끊어졌습니다. 게임을 다시 실행하세요.':'서버 응답을 확인하지 못했습니다. 다시 연결하여 저장 상태를 확인하세요.',status,[408,425,429,500,502,503,504].includes(status));
      }
      if(!response.ok)throw new HttpError(typeof body?.error==='string'?body.error:'서버 연결을 다시 확인하세요.',response.status,[408,425,429,500,502,503,504].includes(response.status));
      if(!body||typeof body!=='object')throw new HttpError('서버 응답을 다시 확인하고 있습니다.',502,true);
      return body as T;
    }catch(error){
      if(init.signal?.aborted)throw abortError();
      const failure=error instanceof HttpError?error:new HttpError('연결이 잠시 끊겼습니다. 처리된 진행은 보관됩니다.',0,true);
      if(!failure.retryable||attempt>=retries)throw failure;
      await retryDelay(Math.min(3000,400*2**attempt),init.signal);
    }finally{clearTimeout(timer);init.signal?.removeEventListener('abort',abort);}
  }
}
