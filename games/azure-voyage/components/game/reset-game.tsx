'use client';
import {useUiLocale} from '@/components/i18n/locale-provider';
import {useState} from 'react';
import {RotateCcw} from 'lucide-react';
import type {PlayMode,PlayRecord} from '@/lib/access-policy';
import {strategyLabels} from './strategy-labels';
import {AlertDialog,AlertDialogTrigger,AlertDialogContent,AlertDialogHeader,AlertDialogTitle,AlertDialogDescription,AlertDialogFooter,AlertDialogCancel,AlertDialogAction} from '@/components/ui/alert-dialog';

export function GameResetButton({mode,record='main',disabled,onReset}:{mode:PlayMode;record?:PlayRecord;disabled:boolean;onReset:()=>Promise<boolean|undefined>}){
 const {t:uiText,m:uiMessage,n:uiName,f:uiFormat,locale:uiLocale}=useUiLocale();
 const [open,setOpen]=useState(false);
 const l=strategyLabels(uiLocale),label=record==='ruler'?l('ruleManage'):mode==='sandbox'?'샌드박스':'일반 플레이';
 return <AlertDialog open={open} onOpenChange={next=>{if(!disabled)setOpen(next);}}>
  <AlertDialogTrigger asChild><button className="reset-game-button" disabled={disabled}><RotateCcw size={15}/><span>{uiText("게임 리셋")}</span></button></AlertDialogTrigger>
  <AlertDialogContent className="reset-game-dialog">
   <AlertDialogHeader>
    <AlertDialogTitle>{uiMessage("{0}를 처음부터 다시 시작할까요?",[label])}</AlertDialogTitle>
    <AlertDialogDescription>{uiMessage("현재 {0}의 제독·함선·자금·투자·탐험 등 모든 진행 기록이 삭제됩니다. 정말 리셋하시겠습니까? 진행 중인 항해·해전·탐사·파견·건조도 함께 종료됩니다.",[label])}</AlertDialogDescription>
   </AlertDialogHeader>
   <p>{uiText("초기화하면 제독과 국적을 다시 선택하고 1일째부터 시작합니다. 초기화한 기록은 되돌릴 수 없습니다.")}</p>
   <p className="muted">{record==='ruler'?l('ruleKept'):uiText(mode==='sandbox'?'일반 플레이 기록은 유지됩니다.':'별도로 저장된 샌드박스 기록은 유지됩니다.')}</p>
   <AlertDialogFooter>
    <AlertDialogCancel disabled={disabled}>{uiText("취소")}</AlertDialogCancel>
    <AlertDialogAction className="reset-game-confirm" disabled={disabled} onClick={async event=>{event.preventDefault();if(await onReset())setOpen(false);}}>{uiText(disabled?'초기화 중…':'예 · 모든 진행 삭제 후 다시 시작')}</AlertDialogAction>
   </AlertDialogFooter>
  </AlertDialogContent>
 </AlertDialog>;
}
