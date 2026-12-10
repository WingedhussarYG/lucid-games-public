import {geoKm,type GeoPoint} from './sea-route.ts';
import {hullArt,type Hull} from './ships.ts';
import {quarterProject,quarterUnproject} from './quarter-view.ts';

export const wrapLongitude=(n:number)=>((n+180)%360+360)%360-180;
export const SAILING_FPS=24;
export function sailingResolution(width:number,height:number,pixelRatio=1){
 const ratio=Math.min(1.25,Math.max(1,pixelRatio),Math.sqrt(900000/Math.max(1,width*height)));
 return {width:Math.max(1,Math.floor(width*ratio)),height:Math.max(1,Math.floor(height*ratio)),ratio};
}
// Prefix distances are built once per route, not once per foam particle.
export function sailingRoute(points:GeoPoint[]){
 const distances=[0];for(let i=1;i<points.length;i++)distances.push(distances[i-1]+geoKm(points[i-1],points[i]));
 const total=distances.at(-1)??0;
 const segmentAt=(fraction:number)=>{
  const target=total*Math.max(0,Math.min(1,fraction));let lo=1,hi=distances.length-1;
  while(lo<hi){const mid=(lo+hi)>>1;if(distances[mid]<target)lo=mid+1;else hi=mid;}
  return Math.min(lo,Math.max(0,points.length-1));
 };
 const at=(fraction:number):GeoPoint=>{
  if(points.length<2||fraction<=0)return points[0]??[0,0];
  if(fraction>=1)return points.at(-1)!;
  const target=total*fraction,lo=segmentAt(fraction);
  const a=points[lo-1],b=points[lo],length=distances[lo]-distances[lo-1],f=length?(target-distances[lo-1])/length:0;
  return [wrapLongitude(a[0]+wrapLongitude(b[0]-a[0])*f),a[1]+(b[1]-a[1])*f];
 };
 return {at,total,distances,segmentAt};
}
export function sailingProjection(center:GeoPoint,width:number,height:number){
 const longitudeScale=Math.max(.25,Math.cos(center[1]*Math.PI/180)),scale=width/9;
 const project=(p:GeoPoint):GeoPoint=>[width*.5+wrapLongitude(p[0]-center[0])*scale*longitudeScale,height*.63-(p[1]-center[1])*scale];
 return {center,scale,longitudeScale,project};
}
// Pixels per degree of latitude on the voyage chart. Display only: routes,
// distances and voyage times are computed in game units and never change.
// A slightly closer view than width/9 keeps neighbouring harbours apart, and
// the floor stops narrow phones from shrinking the coast to a sliver.
export const sailingScale=(width:number)=>Math.max(64,Math.min(130,width/7.5));
export function quarterSailingProjection(center:GeoPoint,width:number,height:number){
 const longitudeScale=Math.max(.25,Math.cos(center[1]*Math.PI/180)),scale=sailingScale(width);
 const project=(p:GeoPoint):GeoPoint=>{const q=quarterProject(wrapLongitude(p[0]-center[0])*scale*longitudeScale,(center[1]-p[1])*scale);return [width*.5+q[0],height*.63+q[1]];};
 const unproject=(x:number,y:number):GeoPoint=>{const q=quarterUnproject(x-width*.5,y-height*.63);return [center[0]+q[0]/scale/longitudeScale,center[1]-q[1]/scale];};
 return {center,scale,longitudeScale,project,unproject};
}
export function sailingSprite(hull:Hull){
 const art=hullArt(hull),legendary=hull.legendaryArt!==undefined,regional=hull.artIndex!==undefined;
 const index=legendary?hull.legendaryArt!:regional?hull.artIndex!:Math.max(0,art.index),cols=legendary?3:4,rows=legendary?2:regional?4:3;
 return {src:legendary?'/images/legendary-ships.webp':regional?'/images/court/regional-ships-sailing.webp':`/images/hulls-${art.category}-sailing.webp`,index,cols,rows,wide:!legendary&&!regional&&index===9};
}

// Every overhead sprite has its bow at twelve o'clock.
export function sailingOverheadSprite(hull:Hull){
 const regional:[string,number][]=[['west',15],['west',16],['west',17],['west',18],['west',19],['east',10],['special',10],['east',11],['east',12],['special',11],['special',12],['special',13],['special',14],['east',13],['east',14],['east',15]];
 const art=hullArt(hull),[category,index]=hull.legendaryArt!==undefined?['west',10+hull.legendaryArt]:hull.artIndex!==undefined?regional[hull.artIndex]:[art.category,Math.max(0,Math.min(9,art.index))];
 return {src:`/images/sailing/${category}-top.webp`,index:Number(index),cols:4,rows:5};
}
