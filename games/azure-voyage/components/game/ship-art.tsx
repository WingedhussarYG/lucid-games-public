import {useUiLocale} from '@/components/i18n/locale-provider';
import {commodityArt} from '@/lib/commodity-art';
import type {Hull} from '@/lib/ships';
import {shipCatalogArt} from '@/lib/ship-catalog-art';
export function ShipArt({hull,className=''}:{hull:Hull;className?:string;sailing?:boolean}){
 const {t:uiText,n:uiName,f:uiFormat,locale:uiLocale}=useUiLocale();
 const art=shipCatalogArt(hull);
 return <div className={`ship-illustration ship-catalog-art ${className}`} role="img" aria-label={uiFormat("{0} · {1}등급 고유 선박 일러스트",[hull.name,hull.tier])} style={{aspectRatio:'3 / 2'}}><span aria-hidden="true" style={{width:`${Math.min(1,art.aspect/1.5)*100}%`,height:`${Math.min(1,1.5/art.aspect)*100}%`,backgroundImage:`url(${art.src})`,backgroundSize:art.backgroundSize,backgroundPosition:art.backgroundPosition}}/></div>;
}
export function GoodsArt({index,name}:{index:number;name:string}){
 const {t:uiText,n:uiName,f:uiFormat,locale:uiLocale}=useUiLocale();const {src,cell,cols,rows}=commodityArt(index);return <div className="goods-illustration" role="img" aria-label={uiFormat("{0} 일러스트",[name])} style={{backgroundImage:`url(${src})`,backgroundSize:`${cols*100}% ${rows*100}%`,backgroundPosition:`${cell%cols/Math.max(1,cols-1)*100}% ${Math.floor(cell/cols)/Math.max(1,rows-1)*100}%`}}/>;}
