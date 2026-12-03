'use client';
import type {Game,Match} from '@/lib/football-types';
import {PLAY_MS} from '@/lib/match-clock';
import {usePlayFrame} from './use-play-frame';
import {FootballField} from './football-field';
import {BroadcastStrip} from './broadcast-strip';
export function MatchScene({g,m}:{g:Game;m:Match|null}){
 const stamp=`${m?.fixture}:${m?.restart}:${m?.sequence}`,frame=usePlayFrame(stamp,Math.max(60,PLAY_MS/(m?.clock.speed||4)*.94));
 const announced=!m||!m.sequence||frame>=.87;
 return <><FootballField g={g} m={m} progress={frame}/><BroadcastStrip sport="football-us" kind={announced?m?.play.kind:'ready'} text={announced?m?.play.label:frame<.3?'스냅! 공격이 시작됩니다.':'공을 따라 전진합니다. 수비가 간격을 좁힙니다.'} stamp={stamp+':'+announced}/></>;
}
