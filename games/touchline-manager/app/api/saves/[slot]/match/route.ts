import {runSavedCommand} from '@/lib/saved-command';
import {json,gameJson,revisionOf,slotNumber,withSaveAccount} from '@/lib/save-api';
import {SaveError} from '@/lib/save-store';
import {requireCareerAccess} from '@/lib/account-access';
import {activeMatch,commandMatch,type MatchCommand} from '@/lib/match-clock';
import {validateGame} from '@/lib/saves';
export const dynamic='force-dynamic';
export async function POST(request:Request,context:{params:Promise<{slot:string}>}){return withSaveAccount(request,async(store,user)=>{const slot=slotNumber((await context.params).slot),revision=revisionOf(request);const reader=request.body?.getReader();if(!reader)throw new SaveError(400,'경기 명령이 없습니다.');let text='';const decoder=new TextDecoder();for(;;){const {done,value}=await reader.read();if(done)break;text+=decoder.decode(value,{stream:true});if(text.length>1024){await reader.cancel();throw new SaveError(413,'경기 명령이 너무 큽니다.');}}let cmd:MatchCommand&{stepCalendar?:boolean};try{cmd=JSON.parse(text);}catch{throw new SaveError(400,'경기 명령을 확인하세요.');}const result=await runSavedCommand(store,user.userId,slot,revision,cmd,g=>requireCareerAccess(g,user.isDeveloper),
 (game,command)=>validateGame(commandMatch(game,command,Date.now(),command.stepCalendar===true)));
 if(cmd.stepCalendar===true&&!activeMatch(result.game,cmd.scope))return json({preparing:true,slot:result.slot},202);
 return gameJson(request,result);
});}
