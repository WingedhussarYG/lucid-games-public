import {runSavedCommand} from '@/lib/saved-command';
import {json,revisionOf,slotNumber,withSaveAccount} from '@/lib/save-api';
import {SaveError} from '@/lib/save-store';
import {requireCareerAccess} from '@/lib/account-access';
import {commandMatch,type MatchCommand} from '@/lib/match-clock';
import {validateMatchUpdate} from '@/lib/saves';
import {createGameDelta} from '@/lib/game-delta';
import type {Game} from '@/lib/football-types';
export const dynamic='force-dynamic';
export async function POST(request:Request,context:{params:Promise<{slot:string}>}){return withSaveAccount(request,async(store,user)=>{
 const slot=slotNumber((await context.params).slot),revision=revisionOf(request);
 const reader=request.body?.getReader();if(!reader)throw new SaveError(400,'경기 명령이 없습니다.');let text='';const decoder=new TextDecoder();
 for(;;){const {done,value}=await reader.read();if(done)break;text+=decoder.decode(value,{stream:true});if(text.length>1024){await reader.cancel();throw new SaveError(413,'경기 명령이 너무 큽니다.');}}
 let cmd:MatchCommand;try{cmd=JSON.parse(text);}catch{throw new SaveError(400,'경기 명령을 확인하세요.');}
 let before:Game|undefined,computed:Game|undefined;
 const result=await runSavedCommand(store,user.userId,slot,revision,cmd,g=>requireCareerAccess(g,user.isDeveloper),(g,c)=>{
  before=g;computed=validateMatchUpdate(g,commandMatch(g,c));return computed;
 });
 // Replays return the winning full snapshot. Never build a delta from a losing
 // concurrent execution or against a revision the client no longer holds.
 if(request.headers.get('X-Gridiron-Delta')==='1'&&before&&computed===result.game)return json({slot:result.slot,delta:createGameDelta(before,result.game,revision)});
 return json(result);
});}
