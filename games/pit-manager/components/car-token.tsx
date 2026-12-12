// The car on the 2D circuit map: a small top view in the same livery as the 3D car (x = direction of travel,
// +y = the car's right-hand side). A founded team's car shows the pattern from its own livery editor.
import type {CarLivery} from '@/lib/car-livery';
import {LiveryToken} from './team-design';

export function CarToken({livery}:{livery:CarLivery}){
 if(livery.design)return <LiveryToken design={livery.design}/>;
 const s=livery.scheme,edge=s.lower??s.base;
 return <g>
  <rect x="-10" y="-5" width="20" height="10" rx="3" fill={s.base}/>
  {s.left&&<path d="M-7.6 -5H7.5L10 -2.2V0H-10V-2.6Z" fill={s.left}/>}{s.right&&<path d="M-10 0H10V2.2L7.5 5H-7.6L-10 2.6Z" fill={s.right}/>}
  {s.pods&&<><rect x="-6" y="-5" width="8.5" height="2.2" fill={s.pods}/><rect x="-6" y="2.8" width="8.5" height="2.2" fill={s.pods}/></>}
  {s.cover&&<rect x="-9" y="-2" width="7.5" height="4" rx="1" fill={s.cover}/>}
  {s.nose&&<rect x={3+((s.noseTo??1.2)-1.2)*3.4} y="-2" width={7-((s.noseTo??1.2)-1.2)*3.4} height="4" rx="1.4" fill={s.nose}/>}
  {s.band&&<rect x="-1.5" y="-5" width="3" height="10" fill={s.band}/>}
  {s.spine&&<rect x="-10" y="-.55" width="20" height="1.1" fill={s.spine}/>}
  <path d="M-8.5 -5H6.5M-8.5 5H6.5" stroke={edge} strokeWidth="1.3"/>{s.pin&&<path d="M-8 -4H6M-8 4H6" stroke={s.pin} strokeWidth=".6"/>}
  <rect x="7.6" y="-5" width="2.4" height="10" rx=".8" fill={s.fwing}/><rect x="-10" y="-4.2" width="2.2" height="8.4" rx=".6" fill={s.rwing}/>
  <rect x="-10" y="-5" width="20" height="10" rx="3" fill="none" stroke={s.endplate} strokeWidth=".7"/>
 </g>;
}
