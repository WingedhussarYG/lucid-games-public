import {hullArt,hullDesignId,type Hull} from './ships.ts';

// Fixed artwork positions must not change when catalog sort order changes.
export const renownedArtCells=[
 'renowned-golden-hind','harbor-needlequay','renowned-mary-rose','harbor-fallowbell',
 'harbor-tin-lantern','harbor-salt-inlet','renowned-constitution','renowned-indefatigable',
 'renowned-vasa','harbor-reed-cabinet','harbor-inlaid-kite','harbor-glass-tally',
 'renowned-royal-sovereign','harbor-moss-bank','renowned-victory','renowned-soleil-royal',
 'renowned-santisima-trinidad','renowned-sovereign-of-the-seas','harbor-wrenclock','harbor-twelfth-dock',
] as const;

function atlas(src:string,cell:number,cols:number,rows:number,aspect:number){
 return {src,cell,cols,rows,aspect,backgroundSize:`${cols*100}% ${rows*100}%`,backgroundPosition:`${cell%cols/Math.max(1,cols-1)*100}% ${Math.floor(cell/cols)/Math.max(1,rows-1)*100}%`};
}

/** All catalog art is a transparent cutout, presented in one 3:2 frame. */
export function shipCatalogArt(hull:Hull){
 const index=renownedArtCells.findIndex(id=>id===hullDesignId(hull.id));
 if(index>=0)return atlas(`/images/v53/renowned-${Math.floor(index/4)+1}.webp`,index%4,2,2,3/2);
 if(hull.legendaryArt!==undefined)return atlas('/images/legendary-ships.webp',hull.legendaryArt,3,2,1);
 if(hull.artIndex!==undefined)return atlas('/images/v53/regional-ships.webp',hull.artIndex,4,4,1);
 const base=hullArt(hull),cell=Math.max(0,base.index),art=atlas(`/hulls-${base.category}.webp`,cell,4,3,384/(1024/3));
 // The tenth painting in the original atlases is wider than their other cells.
 return cell===9?{...art,aspect:416/(1024/3),backgroundSize:'369.23077% 300%',backgroundPosition:'34.28571% 100%'}:art;
}
