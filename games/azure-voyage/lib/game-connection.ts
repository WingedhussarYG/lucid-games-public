import type {Action,Game} from './game.ts';

export type GameSnapshot={rulerRecord?:{nation:string;month:number;day:number}|null;state:Game;revision:number;serverNow:number;playerExploration?:number[];operation?:{id:string;type:string;message:string;replayed:boolean}};
export class GameRequestError extends Error{
 status:number;retryable:boolean;code?:string;
 constructor(message:string,status=0,retryable=true,code?:string){super(message);this.name='GameRequestError';this.status=status;this.retryable=retryable;this.code=code;}
}
type Options={request?:typeof fetch;timeoutMs?:number;writeTimeoutMs?:number;retryDelayMs?:number;newId?:()=>string};
function requestId(){return Array.from(crypto.getRandomValues(new Uint8Array(16)),n=>n.toString(16).padStart(2,'0')).join('');}

// One connection owns the latest acknowledged revision. React render timing
// cannot send an older revision, and an already-running poll finishes first.
export class GameConnection{
 private path:string;private options:Options;
 private reading:Promise<GameSnapshot>|null=null;
 private writing:Promise<GameSnapshot>|null=null;
 private pending:{body:string}|null=null;
 snapshot:GameSnapshot|null=null;
 constructor(path:string,options:Options={}){this.path=path;this.options=options;}
 get hasPendingAction(){return this.pending!==null;}
 private adopt(next:GameSnapshot){
  if(!this.snapshot||next.revision>=this.snapshot.revision)this.snapshot=next;
  return this.snapshot;
 }
 private async request(body?:string):Promise<GameSnapshot>{
  for(let attempt=0;attempt<2;attempt++){
   // Give a bounded server action time to finish before retrying its receipt.
   // Aborting a browser fetch does not cancel the corresponding server write.
   const timeout=body?(this.options.writeTimeoutMs??this.options.timeoutMs??40000):(this.options.timeoutMs??15000);
   const controller=new AbortController(),timer=setTimeout(()=>controller.abort(),timeout);
   try{
    const response=await (this.options.request??fetch)(this.path,{method:body?'POST':'GET',cache:'no-store',credentials:'same-origin',signal:controller.signal,...(body?{headers:{'Content-Type':'application/json'},body}:{})});
    let value:any;
    try{value=await response.json();}catch{throw new GameRequestError('서버 응답을 확인하지 못했습니다. 다시 연결합니다.',response.status,response.status!==401&&response.status!==403);}
    if(!response.ok)throw new GameRequestError(typeof value.error==='string'?value.error:'서버에 연결하지 못했습니다.',response.status,response.status>=500||response.status===408||response.status===429,typeof value.code==='string'?value.code:undefined);
    if(!value.state||!Number.isSafeInteger(value.revision)||!Number.isFinite(value.serverNow))throw new GameRequestError('저장 응답이 완전하지 않습니다. 다시 확인합니다.');
    return this.adopt(value);
   }catch(error){
    const failure=error instanceof GameRequestError?error:new GameRequestError('연결이 끊겼습니다. 저장 결과를 다시 확인합니다.');
    if(!failure.retryable||attempt===1)throw failure;
   }finally{clearTimeout(timer);}
   await new Promise(resolve=>setTimeout(resolve,this.options.retryDelayMs??1000));
  }
  throw new GameRequestError('서버에 연결하지 못했습니다.');
 }
 private resume():Promise<GameSnapshot>{
  if(this.writing)return this.writing;
  const pending=this.pending;
  if(!pending)return this.refresh();
  this.writing=this.request(pending.body).then(result=>{this.pending=null;return result;}).catch(error=>{
   // A timeout says nothing about whether the server committed. Keep the exact
   // request until a retry acknowledges it; don't allow a second purchase.
   if(error instanceof GameRequestError&&!error.retryable)this.pending=null;
   throw error;
  }).finally(()=>{this.writing=null;});
  return this.writing;
 }
 refresh():Promise<GameSnapshot>{
  if(this.writing)return this.writing;
  if(this.pending)return this.resume();
  if(this.reading)return this.reading;
  this.reading=this.request().finally(()=>{this.reading=null;});
  return this.reading;
 }
 async act(action:Action,state?:Game):Promise<GameSnapshot>{
  if(this.pending||this.writing)throw new GameRequestError('이전 행동의 저장 결과를 먼저 확인하고 있습니다.');
  if(this.reading)try{await this.reading;}catch{if(!this.snapshot)throw new GameRequestError('저장 기록을 먼저 불러오세요.');}
  if(!this.snapshot)throw new GameRequestError('저장 기록을 먼저 불러오세요.');
  // Recheck after the await in case another caller submitted an action.
  if(this.pending||this.writing)throw new GameRequestError('이전 행동의 저장 결과를 먼저 확인하고 있습니다.');
  const id=(this.options.newId??requestId)();
  this.pending={body:JSON.stringify({requestId:id,action,revision:this.snapshot.revision,state})};
  return this.resume();
 }
}
