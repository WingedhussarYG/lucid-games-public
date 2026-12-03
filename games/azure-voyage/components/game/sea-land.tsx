import {memo,useId} from 'react';
import land from '@/lib/land-paths.json';
import {TERRAIN_ATLAS} from '@/lib/terrain';
const outline=land.join('');
export const SeaLand=memo(function SeaLand(){const id=useId().replace(/:/g,'');return <g><defs><clipPath id={id}><path d={outline} fillRule="evenodd"/></clipPath></defs><path d={outline} fill="#829565" fillRule="evenodd"/><image href={TERRAIN_ATLAS} width="1000" height="500" preserveAspectRatio="none" clipPath={`url(#${id})`}/><path d={outline} fill="none" stroke="#c9c6a1" strokeWidth=".24"/></g>;});
