import {products} from './commodities.ts';

export function commodityArt(index:number){
 const product=products[index];
 if(product?.atlas){const [file,cell,cols,rows]=product.atlas;return {src:file.startsWith('/')?file:`/images/${file.startsWith('v28-')?'v28':'v27'}/${file}.webp`,cell,cols,rows};}
 const icon=product?.icon??index;
 return icon>=6?{src:`/images/goods-${icon<18?1:2}.webp`,cell:(icon-6)%12,cols:4,rows:3}:{src:'/goods.webp',cell:icon,cols:3,rows:2};
}
