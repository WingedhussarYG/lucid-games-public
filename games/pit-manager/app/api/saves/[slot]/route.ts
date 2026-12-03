import {advanceRealtime} from '@/lib/game';
import {requireCareerAccess} from '@/lib/account-access';
import {json,revisionOf,slotNumber,withSaveAccount} from '@/lib/save-api';
export const dynamic='force-dynamic';
type Context={params:Promise<{slot:string}>};
export async function GET(request:Request,context:Context){return withSaveAccount(request,async(store,user)=>{const loaded=await store.load(user.userId,slotNumber((await context.params).slot));requireCareerAccess(loaded.game,user.isDeveloper);return json({...loaded,game:advanceRealtime(loaded.game)});});}
export async function DELETE(request:Request,context:Context){return withSaveAccount(request,async(store,user)=>{await store.remove(user.userId,slotNumber((await context.params).slot),revisionOf(request));return json({deleted:true});});}
