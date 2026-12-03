import {env} from 'cloudflare:workers';
import type {CampaignIdentity} from './identity';
export type PlayMode='player'|'sandbox';
export function developerAccess(headers:{get:(key:string)=>string|null}){const owner=(env as unknown as Record<string,string>).CHRONICA_DEVELOPER_EMAIL?.trim().toLowerCase(),email=headers.get('x-lucid-player-email')?.trim().toLowerCase();return !!owner&&!!email&&owner===email;}
export function accountScope(who:CampaignIdentity,requested:string|null,developer:boolean){if(requested&&requested!=='player'&&requested!=='sandbox')throw Error('지원하지 않는 플레이 모드입니다.');const mode:PlayMode=requested==='sandbox'?'sandbox':'player';const prefix=mode==='sandbox'?'chronica:sandbox:v1:':'';return {mode,identity:{primary:prefix+who.primary,emailKey:who.emailKey?prefix+who.emailKey:null}};}
