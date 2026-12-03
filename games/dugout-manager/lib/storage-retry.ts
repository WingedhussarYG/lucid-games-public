// Reads and revision-guarded writes only. A timeout does not imply rollback;
// callers must reconcile the stable operation/revision after uncertain writes.
export async function storageRetry<T>(stage:string,action:()=>Promise<T>,timeout=8000):Promise<T>{
 for(let attempt=0;;attempt++){
  let timer:ReturnType<typeof setTimeout>|undefined;
  try{return await Promise.race([action(),new Promise<never>((_,reject)=>{timer=setTimeout(()=>reject(Error('Storage timeout: '+stage)),timeout);})]);}
  catch(error){if(attempt>=2){console.error('Career storage operation failed',{stage,name:error instanceof Error?error.name:'UnknownError'});throw error;}await new Promise(resolve=>setTimeout(resolve,150*2**attempt));}
  finally{if(timer)clearTimeout(timer);}
 }
}
