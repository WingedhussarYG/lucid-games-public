import type {Hull} from './ships.ts';
import {hullDesignId} from './ships.ts';
import {ports} from './world.ts';
import type {BuildRegion} from './regional-ships.ts';
export function portBuildRegions(id:number):BuildRegion[]{const p=ports[id],r:BuildRegion[]=[];if(p.region==='동아시아')r.push('동아시아');if(p.region==='유럽'||p.lat>=8&&p.lat<=28&&p.lon>=-90&&p.lon<=-58)r.push('유럽·카리브');if(p.region==='북중미')r.push('북미');if(p.region==='남미')r.push('남미');if(p.region==='아프리카')r.push('아프리카');if(p.region==='동남아시아')r.push('동남아시아');if(p.region==='오세아니아')r.push('오세아니아');if(p.region==='중동·인도')r.push(['인도','스리랑카','방글라데시','파키스탄','몰디브'].includes(p.nation)?'인도':'중동');return r;}
export const hullBuildRegion=(h:Hull):BuildRegion=>h.buildRegion??(h.category==='east'||hullDesignId(h.id)==='special-turtle'?'동아시아':'유럽·카리브');
export const regionalBuildRestriction=(h:Hull,id:number)=>portBuildRegions(id).includes(hullBuildRegion(h))?'':`${hullBuildRegion(h)} 조선소에서 건조`;
