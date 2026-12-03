'use client';
import Localised from '@/components/i18n/Localised';


import {FlaskConical,Users} from 'lucide-react';
import {ToggleGroup,ToggleGroupItem} from '@/components/ui/toggle-group';

export default function PlayModeControl({sandbox,disabled,activeBattle,onChange}:{sandbox:boolean;disabled:boolean;activeBattle:boolean;onChange:(sandbox:boolean)=>void}){
 return <Localised><section className="play-mode-bar" aria-label="플레이 모드 전환">
  <div className="play-mode-heading">
   <strong>플레이 모드</strong>
   <p id="play-mode-note">{activeBattle?'진행 중인 작전을 마친 뒤 전환할 수 있습니다.':'진행 상황은 모드별로 따로 저장됩니다.'}</p>
  </div>
  <ToggleGroup type="single" value={sandbox?'sandbox':'player'} disabled={disabled||activeBattle} onValueChange={value=>{if(value&&value!==(sandbox?'sandbox':'player'))onChange(value==='sandbox');}} className="play-mode-options" aria-label="플레이 모드" aria-describedby="play-mode-note">
   <ToggleGroupItem value="player" aria-label="일반 플레이어 모드"><Users size={16} aria-hidden="true"/><span>일반 플레이어</span></ToggleGroupItem>
   <ToggleGroupItem value="sandbox" aria-label="개발자 샌드박스 모드"><FlaskConical size={16} aria-hidden="true"/><span>개발자 샌드박스</span></ToggleGroupItem>
  </ToggleGroup>
 </section></Localised>;
}
