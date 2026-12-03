import {LoginScreen} from '@/components/i18n/login-screen';
import {AccessRecovery} from '@/components/i18n/access-recovery';
import {currentIdentity} from '@/lib/access';
import {gameScope} from '@/lib/access-policy';
import {entryPath} from './player-identity';
import GameClient from '@/components/game/game-client';
export const dynamic='force-dynamic';
export default async function Home({searchParams}:{searchParams:Promise<{mode?:string|string[]}>}){
 const params=await searchParams,requested=typeof params.mode==='string'?params.mode:params.mode===undefined?null:'invalid';
 const returnTo=requested==='sandbox'?'/?mode=sandbox':requested==='player'?'/?mode=player':'/';
 const identity=await currentIdentity();
 if(!identity)return <LoginScreen retryPath={entryPath(returnTo)}/>;
 let scope;
 try{scope=gameScope(identity,requested);}catch{
  // A stale mode bookmark must not strand the user on a
  // 404. Offer recovery without granting sandbox access or touching any save.
  return <AccessRecovery sandbox={requested==='sandbox'}/>;
 }
 return <GameClient developer={identity.developer} mode={scope.mode} email={identity.email}/>;
}
