import {useUiLocale} from '@/components/i18n/locale-provider';
import {sailorPortraitSources} from '@/lib/portrait-map';
export function Portrait({index,name,className=''}:{index:number;name:string;className?:string}){
 const {t:uiText,n:uiName,f:uiFormat,locale:uiLocale}=useUiLocale();
 const source=sailorPortraitSources[index];
 if(source)return <div role="img" aria-label={uiFormat("{0} 일러스트",[name])} className={`portrait unified-portrait ${className}`} style={{aspectRatio:'1 / 1',backgroundImage:`url(${source})`,backgroundSize:'cover',backgroundPosition:'center'}}/>;
 if(index>=200||index>=100&&index<144){const adm=index>=200,n=adm?index-200:index-100,group=adm?'admirals':n<16?'sailors-a':n<32?'sailors-b':'sailors-c',cell=adm?n:n<32?n%16:n-32,rows=adm||n>=32?3:4;return <div role="img" aria-label={uiFormat("{0} 일러스트",[name])} className={`portrait unified-portrait ${className}`} style={{aspectRatio:'1 / 1',backgroundImage:`url(/images/court/${group}.webp)`,backgroundSize:`400% ${rows*100}%`,backgroundPosition:`${cell%4/3*100}% ${Math.floor(cell/4)/(rows-1)*100}%`}}/>;}
 if(index>=40)return <div role="img" aria-label={uiFormat("{0} 일러스트",[name])} className={`portrait ${className}`} style={{aspectRatio:'2 / 3',backgroundImage:'url(/images/admirals-asia-russia.webp)',backgroundSize:'300% 100%',backgroundPosition:`${(index-40)*50}% 0`}}/>;
 const extended=index>=36,sheet=extended?'/admirals-new.webp':index<12?'/portraits.webp':index<24?'/sailors-1.webp':'/sailors-2.webp',cell=extended?index-36:index%12;
 return <div role="img" aria-label={uiFormat("{0} 일러스트",[name])} className={`portrait ${className}`} style={{aspectRatio:extended?'1 / 1':undefined,backgroundImage:`url(${sheet})`,backgroundSize:extended?'200% 200%':'400% 300%',backgroundPosition:extended?`${cell%2*100}% ${Math.floor(cell/2)*100}%`:`${cell%4/3*100}% ${Math.floor(cell/4)/2*100}%`}}/>;
}
