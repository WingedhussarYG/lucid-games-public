import {clone,createBattle,finishBattle,lineupErrors,prepareManual} from './engine';
import type {Battle,GameState} from './types';
import {applyMediaAction,type MediaAction} from './world-media';

export type CareerSlot={slot:number;name:string;revision:number;updated_at:string};
export type MatchCheckpoint={before:GameState;applied?:GameState};

export function recentSlots(slots:CareerSlot[]){
 return [...slots].sort((a,b)=>(Date.parse(b.updated_at)||0)-(Date.parse(a.updated_at)||0)||a.slot-b.slot);
}
export function resumeSlot(slots:CareerSlot[],requested:string|null){
 const explicit=Number(requested);
 return requested&&Number.isInteger(explicit)&&explicit>=1&&explicit<=5?explicit:recentSlots(slots)[0]?.slot;
}
export function signInLink(locale:string,requested:string|null=null){
 const query=new URLSearchParams({lang:locale});
 if(requested&&/^[1-5]$/.test(requested))query.set('empireSlot',requested);
 return '/signin?return_to='+encodeURIComponent('/?'+query);
}
export function beginManualMatch(game:GameState){
 const before=clone(game),prepared=prepareManual(game);
 if(!prepared.fixture)return {...prepared,battle:null,checkpoint:null};
 const team=[prepared.fixture.home,prepared.fixture.away].find(t=>t===game.club||t==='national:'+game.national)!;
 const errors=lineupErrors(prepared.state,team);
 if(errors.length)throw Error(errors[0]);
 const battle=createBattle(prepared.state,prepared.fixture);
 return {...prepared,battle,checkpoint:{before} as MatchCheckpoint};
}
export function applyMatchResult(game:GameState,battle:Battle,checkpoint?:MatchCheckpoint|null){
 const state=finishBattle(clone(game),battle);
 if(checkpoint&&!game.fixtures.find(f=>f.id===battle.fixtureId)?.result){const before=clone(checkpoint.before);delete before.matchUndo;state.matchUndo={fixtureId:battle.fixtureId,before};}
 return state;
}
export function restoreBeforeMatch(checkpoint:MatchCheckpoint){return clone(checkpoint.before);}

/** Reading or saving an article does not change the match or invalidate its checkpoint. */
export function updateCareerMedia(game:GameState,action:MediaAction){
 const state=clone(game);applyMediaAction(state,action);
 const before=state.matchUndo?.before,media=before?.managerFeatures?.media;
 if(before&&media&&(action.type==='readAll'||[...media.articles,...media.scraps].some(a=>a.id===action.id)))applyMediaAction(before,action);
 return state;
}
