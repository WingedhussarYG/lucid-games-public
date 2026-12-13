'use client';
import type {Game,Match} from '@/lib/game';
import {PITCH_MS} from '@/lib/match-clock';
import {usePlayFrame} from './use-play-frame';
import {Diamond} from './diamond';
import {BroadcastStrip} from './broadcast-strip';
import {BaseballMatch3D,MatchViewHelp,MatchViewSwitch,useMatchView} from './match3d/baseball-view';
export function MatchScene({g,m}:{g:Game;m:Match|null}){
 const view=useMatchView();
 const stamp=`${m?.fixture}:${m?.restart}:${m?.sequence}`,frame=usePlayFrame(stamp,Math.max(60,PITCH_MS/(m?.clock.speed||4)*.92),view?.mode==='3d');
 const a=m?.animation,threshold=a?.kind==='homer'?.6:['ground','doubleplay','caught'].includes(a?.kind||'')?.88:.62;
 const announced=!m||!m.sequence||frame>=threshold;
 const text=announced?a?.label:frame<.22?'투수가 공을 던집니다.':['single','double','triple','homer','ground','fly','doubleplay','sacrifice','error','foul'].includes(a?.kind||'')?'배트에 맞았습니다. 타구를 따라갑니다.':'포수가 공을 받습니다.';
 return <><MatchViewSwitch view={view}/>{view.mode==='3d'&&m?<BaseballMatch3D g={g} m={m} view={view}/>:<Diamond g={g} m={m} progress={frame}/>}<BroadcastStrip sport="baseball" kind={announced?a?.kind:'ready'} text={text} stamp={stamp+':'+announced}/><MatchViewHelp view={view}/></>;
}
