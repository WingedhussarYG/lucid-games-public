// Desktop-only launch selection. Hosted pages have no __PORTABLE__ value.
export function portableGameMode(): 'player'|'sandbox'|null {if(typeof window==='undefined')return null;const value=(window as unknown as {__PORTABLE__?:{mode?:string}}).__PORTABLE__?.mode;return value==='player'||value==='sandbox'?value:null;}
export function isPortable(){return portableGameMode()!==null;}
export function portableSandbox(webValue=false){const mode=portableGameMode();return mode===null?webValue:mode==='sandbox';}
