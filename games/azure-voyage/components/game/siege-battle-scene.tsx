'use client';
import {useUiLocale} from '@/components/i18n/locale-provider';
import type {Game} from '@/lib/game';
import {useSceneCanvas} from './scene-canvas';
import {drawQuarterSiege,siegeAssets} from './quarter-combat';
export function SiegeBattleScene({s,serverOffset}:{s:Game;serverOffset:number}){
 const {t:uiText,n:uiName,f:uiFormat,locale:uiLocale}=useUiLocale();
 const canvas=useSceneCanvas((ctx,w,h,images,reduced)=>drawQuarterSiege(ctx,w,h,s,Date.now()+serverOffset,images,reduced,uiText),siegeAssets(s.siege?.port??s.port));
 return <canvas ref={canvas} className="maritime-canvas" role="img" aria-label={uiText("쿼터뷰 해안 공격. 함대가 연안 항구 도시에 일제 포격하고 해안 포대가 응사합니다.")}/>;
}
