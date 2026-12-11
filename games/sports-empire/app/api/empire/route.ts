import {withAccount,json,body,readProfile,writeProfile,resetProfile,assertRevision} from '@/lib/empire-store';
import {accountScope} from '@/lib/empire-access';
import {operate,type Action} from '@/lib/empire-game';
export const dynamic='force-dynamic';
export async function GET(r:Request){return withAccount(r,async u=>{const scope=await accountScope(u,new URL(r.url).searchParams.get('mode'));return json({...await readProfile(scope.key,scope.mode==='sandbox'),account:{name:u.displayName,isDeveloper:scope.isDeveloper}});});}
export async function POST(r:Request){return withAccount(r,async u=>{const b=await body(r),scope=await accountScope(u,b.mode),profile=await readProfile(scope.key,scope.mode==='sandbox');assertRevision(profile.revision,b.revision);const state=operate(profile.state,b.action as Action),save=b.action.type==='reset'||b.action.type==='ceoOffer'?resetProfile:writeProfile;return json({...await save(scope.key,profile.revision,state),account:{name:u.displayName,isDeveloper:scope.isDeveloper}});});}
