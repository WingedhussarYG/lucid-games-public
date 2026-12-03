'use client';
import {useUiLocale} from '@/components/i18n/locale-provider';
import {useMemo} from 'react';
import {fogPath,unexploredPath} from '@/lib/fog';
export function MapFog({cells,overlay=false}:{cells:number[];overlay?:boolean}){
 const {t:uiText,n:uiName,f:uiFormat,locale:uiLocale}=useUiLocale();
 const path=useMemo(()=>overlay?fogPath(cells):unexploredPath(cells),[cells,overlay]);
 if(overlay)return <path d={path} fill="#57ebc1" fillOpacity=".24" stroke="#8efbda" strokeWidth=".3" pointerEvents="none" aria-label={uiText("일반 플레이 선단이 탐험한 지역")}/>;
 return <path d={path} fill="#172632" pointerEvents="none" aria-label={uiText("미탐험 지역 안개")} data-map-fog="unexplored"/>;
}
