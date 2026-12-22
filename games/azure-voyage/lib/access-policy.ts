export type Identity={id:string;email:string;developer:boolean};
export type PlayMode='player'|'sandbox';
export type PlayRecord='main'|'ruler';
export const worldModes={singlePlayer:true,multiplayer:false} as const;
export function identifyAccount(id:string|null,email:string|null,ownerEmail:string|undefined):Identity|null{
 if(!id)return null;
 const normalized=(email??'').trim().toLowerCase(),owner=(ownerEmail??'').trim().toLowerCase();
 return {id,email:email??'',developer:!!owner&&!!normalized&&normalized===owner};
}
export function gameScope(identity:Identity,requested:string|null){
 if(requested&&requested!=='player'&&requested!=='sandbox')throw Error('지원하지 않는 플레이 모드입니다.');
 const mode:PlayMode=requested==='sandbox'?'sandbox':'player';
 // Both play modes belong to this authenticated account.
 // Existing player keys stay intact. Future shared worlds must use their own
 // server-authorized namespace and ledger; no account currently shares state.
 return {mode,key:mode==='player'?identity.id:`azure:sandbox:v1:${identity.id}`};
}
// The ruler record lives beside the ordinary sandbox record in the same stored row, so every
// launcher that exports, restores or syncs the sandbox carries both without knowing about it.
export function gameRecord(mode:PlayMode,requested:string|null):PlayRecord{
 if(!requested||requested==='main')return 'main';
 if(requested!=='ruler'||mode!=='sandbox')throw Error('국가 통치 기록은 샌드박스에서만 이용할 수 있습니다.');
 return 'ruler';
}
