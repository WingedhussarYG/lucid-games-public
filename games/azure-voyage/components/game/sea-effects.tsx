import type {CSSProperties} from 'react';
export function SeaEffect({cell,className='',style}:{cell:number;className?:string;style?:CSSProperties}){return <span aria-hidden="true" className={`sea-effect fx-${cell} ${className}`} style={{backgroundImage:'url(/images/sea-effects.webp)',backgroundSize:'400% 200%',backgroundPosition:`${cell%4*100/3}% ${Math.floor(cell/4)*100}%`,...style}}/>;}
