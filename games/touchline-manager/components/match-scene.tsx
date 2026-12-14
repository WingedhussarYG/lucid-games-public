'use client';
import type {Game} from '@/lib/game';
import {Pitch} from './pitch';
import {BroadcastStrip} from './broadcast-strip';
import {usePlayFrame} from './use-play-frame';
import {FootballMatch3D,MatchViewHelp,MatchViewSwitch,useMatchView} from './match3d/football-view';
export function MatchScene({g}:{g:Game}){
 const m=g.match,stamp=`${m?.home}:${m?.away}:${g.matchCheckpoint?.attempts}:${m?.minute}`;
 const view=useMatchView();
 const frame=usePlayFrame(stamp,Math.max(45,1000/(m?.clock?.speed||4)*.9),view?.mode==='3d');
 const current=m?.events.filter(e=>e.minute===m.minute)||[],event=current.find(e=>e.kind==='goal')||current.find(e=>e.kind==='shot')||current[0];
 const announced=frame>=.65||!['goal','shot'].includes(event?.kind||'');
 const text=announced?(event?.text||'공을 돌리며 공격 기회를 찾습니다.'):'공격수가 슈팅을 시도합니다!';
 return <><MatchViewSwitch view={view}/><div className="live43">{view.mode==='3d'&&m?<FootballMatch3D g={g} view={view}/>:<Pitch g={g} live cueProgress={frame}/>}<BroadcastStrip sport="football" kind={announced?event?.kind:'ready'} text={(m?m.minute+"′  "+m.hg+'–'+m.ag+' · ':'')+text} stamp={stamp+':'+announced}/></div><MatchViewHelp view={view}/></>;
}
