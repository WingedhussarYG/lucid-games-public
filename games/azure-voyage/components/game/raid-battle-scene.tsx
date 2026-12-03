'use client';
import {useUiLocale} from '@/components/i18n/locale-provider';
import type {Game} from '@/lib/game';
import {raidAttackLabel,type RaidRun} from '@/lib/raid-timeline';
import {raidBoss} from '@/lib/raid-data';
import {drawRaidFrame,raidSceneAssets} from './raid-scene-renderer';
import {useSceneCanvas} from './scene-canvas';
export function RaidBattleScene({s,run,serverOffset,reduced}:{s:Game;run:RaidRun;serverOffset:number;reduced:boolean}){
 const {t:uiText,n:uiName,f:uiFormat,locale:uiLocale}=useUiLocale();
 const canvas=useSceneCanvas((ctx,w,h,images,quiet)=>drawRaidFrame(ctx,w,h,s,run,Date.now()+serverOffset,images,quiet,uiText),raidSceneAssets(s,run),reduced);
 return <canvas ref={canvas} className="raid-engagement-canvas" role="img" aria-label={uiFormat("{0} 쿼터뷰 강적전 · {1}. 아군의 함포 탄도, 포연, 피격 물보라와 침몰을 표시합니다.",[raidBoss(run.bossId)?.name,raidAttackLabel(run.bossId)])}/>;
}
