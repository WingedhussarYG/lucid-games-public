// Desktop-only launch selection. Hosted pages have no __PORTABLE__ value.
export function portableGameMode(): 'player'|'sandbox'|null {if(typeof window==='undefined')return null;const value=(window as unknown as {__PORTABLE__?:{mode?:string}}).__PORTABLE__?.mode;return value==='player'||value==='sandbox'?value:null;}
export function isPortable(){return portableGameMode()!==null;}
export function portableSandbox(webValue=false){const mode=launchMode();return mode===null?webValue:mode==='sandbox';}

// The launcher fixes gameplay mode for this page. Hosting and role checks remain separate.
export function launchMode(): 'player'|'sandbox'|null {
 const local=portableGameMode();
 if(local || typeof window==='undefined')return local;
 const query=new URLSearchParams(window.location.search).get('mode');
 return query==='player'||query==='sandbox'?query:null;
}
export function acceptsSlotMode(slot:{sandbox?:boolean}) {
 const mode=launchMode();
 return !mode || Boolean(slot.sandbox)===(mode==='sandbox');
}
export function assureSlotMode(slot:{sandbox?:boolean}) {
 if(!acceptsSlotMode(slot))throw Error('이 커리어는 다른 플레이 모드에 저장되어 있습니다. 런처에서 해당 모드로 여세요.');
}
