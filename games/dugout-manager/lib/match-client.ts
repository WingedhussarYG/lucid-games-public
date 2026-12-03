import type {Game} from './baseball-types';
import type {CloudSlot} from './cloud-types';
import {isLiveMatchCommand,type MatchCommand} from './match-clock';
import {nextFixture,pendingMatchup} from './game';
import {pendingDraft} from './draft';
import {pendingRedistribution} from './redistribution';
import {requestJson} from './http-json';
export type MatchRequest={game:Game;slot:CloudSlot;command:MatchCommand;operation:string;intent?:MatchCommand};
type Snapshot={game:Game;slot:CloudSlot};
type WireReply={slot:CloudSlot;calendarComplete?:boolean;game?:Game;match?:Game['match'];continueWith?:MatchCommand};
async function send(pending:MatchRequest,calendar:boolean){
 const {game,slot,command,operation}=pending;
 const live=isLiveMatchCommand(game,command);
 return requestJson<WireReply>(`/api/saves/${slot.slot}/match`,{
  method:'POST',headers:{'Content-Type':'application/json','X-Dugout-Save':'1','If-Match':slot.revision,
   'X-Dugout-Operation':operation,...(live?{'X-Dugout-Match':'live'}:calendar?{'X-Dugout-Match':'calendar-cursor'}:{})},
  body:JSON.stringify(command)
 },3);
}
function snapshot(reply:WireReply,base:Game):Snapshot{
 if(reply.game)return {game:reply.game,slot:reply.slot};
 if('match' in reply)return {game:{...base,match:reply.match??null},slot:reply.slot};
 throw Error('경기 응답에서 저장 상태를 찾지 못했습니다.');
}
export async function matchRequest(pending:MatchRequest){return snapshot(await send(pending,false),pending.game);}
export function continuation(before:Game,after:Game,command:MatchCommand):MatchCommand|undefined{
 if(after.match||!['start','instant','advance','confirm'].includes(command.type))return;
 if(pendingDraft(after)||pendingRedistribution(after))return;
 const next=nextFixture(after),waiting=pendingMatchup(after,next);
 if(command.type==='confirm')return waiting?{type:'advance'}:undefined;
 if(after.day<=before.day||next&&next.date<=after.day)return;
 if(!next&&!waiting&&(!after.career.clubJob&&!after.career.nationalJob||after.year!==before.year))return;
 const previous=nextFixture(before);
 if(command.type==='advance'&&pendingMatchup(before,previous)&&!waiting&&previous?.id===next?.id)return;
 // A selected game later in the year can be overtaken by a new knockout fixture.
 if(command.fixture&&!after.fixtures.some(f=>!f.done&&f.id===command.fixture&&f.date===next?.date))return {type:command.type};
 return command;
}

export async function completeMatchRequest(initial:MatchRequest,checkpoint:(next:MatchRequest)=>void){
 let pending=initial;
 for(;;){
  const reply=await send(pending,true);
  let game=pending.game,command=reply.continueWith;
  if(!command){
   const result=snapshot(reply,game);
   if(reply.calendarComplete)return result;
   command=continuation(game,result.game,pending.command);
   if(!command)return result;
   game=result.game;
  }
  pending={game,slot:reply.slot,command,intent:initial.intent||initial.command,operation:crypto.randomUUID()};
  checkpoint(pending);
 }
}
