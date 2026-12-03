/** Read API responses defensively: dispatch can return HTML during a reconnect. */
export class HttpError extends Error {
  status:number;retryable:boolean;
  constructor(message:string,status:number,retryable=false){super(message);this.name='HttpError';this.status=status;this.retryable=retryable;}
}
export async function requestJson<T>(url:string,init:RequestInit={},retries=0):Promise<T>{
  for(let attempt=0;;attempt++){
    const controller=new AbortController();
    const timer=setTimeout(()=>controller.abort(),60_000);
    try{
      // Authentication must continue as a top-level navigation, never as an API fetch.
      const response=await fetch(url,{...init,cache:'no-store',credentials:'same-origin',redirect:'manual',signal:controller.signal});
      if(response.type==='opaqueredirect'||response.status===401||(response.status>=300&&response.status<400))throw new HttpError('저장소 연결이 끊어졌습니다. 게임을 다시 실행하세요.',401);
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
      const failure=error instanceof HttpError?error:new HttpError('연결이 잠시 끊겼습니다. 처리된 진행은 보관됩니다.',0,true);
      if(!failure.retryable||attempt>=retries)throw failure;
      await new Promise(resolve=>setTimeout(resolve,Math.min(3000,400*2**attempt)));
    }finally{clearTimeout(timer);}
  }
}
