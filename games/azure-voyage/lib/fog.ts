import {z} from 'zod';
import {ports} from './world.ts';
import {geoKm,positionOnRoute} from './sea-route.ts';
import type {Game} from './game.ts';
export const FOG_COLS=180,FOG_ROWS=90;
export const fogFields={fogVersion:z.literal(1).default(1),exploredCells:z.array(z.number().int().min(0).max(FOG_COLS*FOG_ROWS-1)).max(FOG_COLS*FOG_ROWS).default([])};
export function fogCell(lon:number,lat:number){return Math.min(FOG_ROWS-1,Math.max(0,Math.floor((90-lat)/2)))*FOG_COLS+((Math.floor((lon+180)/2)%FOG_COLS)+FOG_COLS)%FOG_COLS;}
function reveal(set:Set<number>,point:number[]){const cell=fogCell(point[0],point[1]),x=cell%FOG_COLS,y=Math.floor(cell/FOG_COLS);for(let dy=-2;dy<=2;dy++)for(let dx=-2;dx<=2;dx++){const row=y+dy;if(row>=0&&row<FOG_ROWS&&dx*dx+dy*dy<=5)set.add(row*FOG_COLS+(x+dx+FOG_COLS)%FOG_COLS);}}
export function revealPort(s:Pick<Game,'exploredCells'>,port:number){const p=ports[port];if(!p)return;const cells=new Set(s.exploredCells);reveal(cells,[p.lon,p.lat]);s.exploredCells=[...cells].sort((a,b)=>a-b);}
export function revealRoute(s:Pick<Game,'exploredCells'>,points:[number,number][],from:number,to:number){
 if(to<=from||points.length<2)return;
 const length=points.slice(1).reduce((n,p,i)=>n+geoKm(points[i],p),0),steps=Math.max(1,Math.ceil(length*(to-from)/100)),cells=new Set(s.exploredCells);
 for(let i=0;i<=steps;i++){const point=positionOnRoute(points,Math.min(1,from+(to-from)*i/steps));reveal(cells,point);}
 s.exploredCells=[...cells].sort((a,b)=>a-b);
}
export function migrateFog(v:Record<string,any>){
 if(v.fogVersion!==1){v.exploredCells=[];for(const id of v.visited??[v.port??0])revealPort(v as Game,id);const q=v.voyage;if(q?.points?.length>1)revealRoute(v as Game,q.points,0,q.travelled===undefined?q.processed/Math.max(1,q.days):q.travelled/Math.max(1,q.km));v.fogVersion=1;}
 revealPort(v as Game,v.port??0);return v;
}
export function fogPath(cells:number[]){
 const w=1000/FOG_COLS,h=500/FOG_ROWS,sorted=[...new Set(cells)].sort((a,b)=>a-b),paths:string[]=[];
 for(let i=0;i<sorted.length;){const start=sorted[i],row=Math.floor(start/FOG_COLS);let end=start;while(i+1<sorted.length&&sorted[i+1]===end+1&&Math.floor(sorted[i+1]/FOG_COLS)===row)end=sorted[++i];const width=(end-start+1)*w+.02;paths.push(`M${start%FOG_COLS*w},${row*h}h${width}v${h+.02}h-${width}z`);i++;}
 return paths.join('');
}

// Draw hidden cells directly, avoiding renderer-specific SVG mask behaviour.
export function unexploredPath(cells:number[]){
 const known=new Set(cells),hidden:number[]=[];
 for(let i=0;i<FOG_COLS*FOG_ROWS;i++)if(!known.has(i))hidden.push(i);
 return fogPath(hidden);
}
