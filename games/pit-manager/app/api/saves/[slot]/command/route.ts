import {runSavedCommand} from '@/lib/saved-command';
import {applyCommand,type Command} from '@/lib/game';
import {requireCareerAccess} from '@/lib/account-access';
import {json,readJson,revisionOf,slotNumber,withSaveAccount} from '@/lib/save-api';
import {SaveError} from '@/lib/save-store';
export const dynamic='force-dynamic';
type Context={params:Promise<{slot:string}>};
export async function POST(request:Request,context:Context){return withSaveAccount(request,async(store,user)=>{const slot=slotNumber((await context.params).slot),revision=revisionOf(request);const raw=await readJson(request,150000);let cmd:Command;try{cmd=raw as Command;if(!cmd||typeof cmd.type!=='string'||cmd.type.length>30)throw Error();}catch{throw new SaveError(400,'요청 형식이 올바르지 않습니다.');}const result=await runSavedCommand(store,user.userId,slot,revision,cmd,g=>requireCareerAccess(g,user.isDeveloper),(g,c)=>applyCommand(g,c,user.isDeveloper));return json(result);});}
