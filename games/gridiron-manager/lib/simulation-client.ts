import {HttpError,requestJson} from './http-json';
import type {Simulation} from './simulation-types';
type Command={action:string;id?:string;revision?:string;period?:string;attempt?:number};
export async function simulationRequest(url:string,header:string,command?:Command):Promise<Simulation|null>{
  const call=(body?:Command)=>requestJson<{simulation:Simulation|null}>(url,{method:body?'POST':'GET',headers:{'Content-Type':'application/json',[header]:'1'},body:body?JSON.stringify(body):undefined},body?0:3);
  for(let retry=0;;retry++){
    try{return (await call(command)).simulation;}catch(error){
      if(!(error instanceof HttpError)||(!error.retryable&&error.status!==409)||retry>=4)throw error;
      if(!command)throw error;
      // Read the committed checkpoint before retrying a POST whose response was lost.
      const current=(await call()).simulation;
      if(command.action==='start'&&current)return current;
      if(command.action==='cancel'&&!current)return null;
      if(current&&current.id===command.id&&current.revision!==command.revision){
        if(command.action==='step')return current;
        if(command.action==='restart'&&command.attempt!==undefined&&current.attempt>command.attempt)return current;
      }
      if(error.status===409)throw error;
      await new Promise(resolve=>setTimeout(resolve,Math.min(3000,400*2**retry)));
    }
  }
}
