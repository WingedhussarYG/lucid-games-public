'use client';
import {useUiLocale} from '@/components/i18n/locale-provider';
import type {Game} from '@/lib/game';
import {useSceneCanvas} from './scene-canvas';
import {drawQuarterBattle,combatAssets} from './quarter-combat';
export function MaritimeScene({s,serverOffset,paused=false}:{s:Game;serverOffset:number;paused?:boolean;battle?:boolean}){
 const {t:uiText,n:uiName,f:uiFormat,locale:uiLocale}=useUiLocale();
 const canvas=useSceneCanvas((ctx,w,h,images,reduced)=>drawQuarterBattle(ctx,w,h,s,Date.now()+serverOffset,images,reduced),combatAssets,paused);
 return <canvas ref={canvas} className="maritime-canvas" role="img" aria-label={uiText("쿼터뷰 함대 해전. 같은 함급은 같은 크기로 표시되며 평행 항진하는 양측 함대가 포연과 포탄, 물보라 속에서 측면 포격을 교환합니다.")}/>;
}
