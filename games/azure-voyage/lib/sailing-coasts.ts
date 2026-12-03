import land from './land-paths.json' with {type:'json'};
type Point=[number,number];
export type ChartBounds={left:number;top:number;right:number;bottom:number};
type Ring={points:Point[];bounds:ChartBounds};
let rings:Ring[]|undefined;
function worldRings(){
 if(!rings)rings=land.flatMap(path=>path.split('M').filter(Boolean).map(part=>{
  const values=part.match(/-?\d+(?:\.\d+)?/g)!.map(Number),points:Point[]=[];
  let left=Infinity,top=Infinity,right=-Infinity,bottom=-Infinity;
  for(let i=0;i<values.length;i+=2){const x=values[i],y=values[i+1];points.push([x,y]);left=Math.min(left,x);right=Math.max(right,x);top=Math.min(top,y);bottom=Math.max(bottom,y);}
  return {points,bounds:{left,top,right,bottom}};
 }));return rings;
}
// Clip on cache rebuild so Canvas never tessellates the entire world at the
// magnified local scale. Separate rings preserve the map's even-odd holes.
export function clipChartRing(points:Point[],bounds:ChartBounds):Point[]{
 let result=points;
 for(const [axis,limit,minimum]of [[0,bounds.left,true],[0,bounds.right,false],[1,bounds.top,true],[1,bounds.bottom,false]] as const){
  const input=result;result=[];if(!input.length)break;
  let a=input.at(-1)!,aInside=minimum?a[axis]>=limit:a[axis]<=limit;
  for(const b of input){const bInside=minimum?b[axis]>=limit:b[axis]<=limit;
   if(aInside!==bInside){const f=(limit-a[axis])/(b[axis]-a[axis]);result.push([a[0]+(b[0]-a[0])*f,a[1]+(b[1]-a[1])*f]);}
   if(bInside)result.push(b);a=b;aInside=bInside;
  }
 }return result;
}
export function coastlineInView(bounds:ChartBounds){
 const result:Point[][]=[];
 for(const wrap of [-1000,0,1000])for(const ring of worldRings()){
  const b=ring.bounds;if(b.right+wrap<bounds.left||b.left+wrap>bounds.right||b.bottom<bounds.top||b.top>bounds.bottom)continue;
  const clipped=clipChartRing(ring.points,{...bounds,left:bounds.left-wrap,right:bounds.right-wrap});
  if(clipped.length>=3)result.push(clipped.map(([x,y])=>[x+wrap,y]));
 }return result;
}
