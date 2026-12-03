import type {GeoPoint} from './sea-route.ts';
import {clearSeaSegment} from './sea-visibility.ts';
import {sailingRoute,wrapLongitude} from './sailing-view.ts';

type Curve={start:number;end:number;a:GeoPoint;b:GeoPoint;c:GeoPoint};
const mix=(a:GeoPoint,b:GeoPoint,t:number):GeoPoint=>[wrapLongitude(a[0]+wrapLongitude(b[0]-a[0])*t),a[1]+(b[1]-a[1])*t];
function curvePoint(curve:Curve,t:number){return mix(mix(curve.a,curve.b,t),mix(curve.b,curve.c,t),t);}
// A tiny, sea-checked arc rounds a chart waypoint. Position and bow use the
// SAME curve derivative, so easing cannot make the ship slide sideways.
// Server routes, distance, ETA and rations are never rewritten by this view.
export function sailingTrack(points:GeoPoint[],clear=clearSeaSegment){
 const route=sailingRoute(points),curves=new Map<number,Curve>();
 for(let i=1;i<points.length-1;i++){
  const before=route.distances[i]-route.distances[i-1],after=route.distances[i+1]-route.distances[i],radius=Math.min(12,before*.18,after*.18);
  if(radius<.05)continue;
  const a=mix(points[i-1],points[i],1-radius/before),b=points[i],c=mix(points[i],points[i+1],radius/after);
  const dx1=wrapLongitude(b[0]-a[0]),dy1=b[1]-a[1],dx2=wrapLongitude(c[0]-b[0]),dy2=c[1]-b[1],cos=(dx1*dx2+dy1*dy2)/(Math.hypot(dx1,dy1)*Math.hypot(dx2,dy2));
  if(cos>.999||cos<-.8)continue;
  const curve={start:route.distances[i]-radius,end:route.distances[i]+radius,a,b,c};
  let prior=a,safe=true;for(let j=1;j<=12;j++){const next=curvePoint(curve,j/12);if(!clear(prior,next)){safe=false;break;}prior=next;}
  if(safe)curves.set(i,curve);
 }
 const pose=(fraction:number,longitudeScale:number)=>{
  const f=Math.max(0,Math.min(1,fraction)),d=f*route.total,segment=route.segmentAt(f);
  const curve=[curves.get(segment-1),curves.get(segment)].find(c=>c&&d>=c.start&&d<=c.end);
  let position:GeoPoint,dx:number,dy:number;
  if(curve){const t=(d-curve.start)/(curve.end-curve.start);position=curvePoint(curve,t);dx=wrapLongitude(curve.b[0]-curve.a[0])*(1-t)+wrapLongitude(curve.c[0]-curve.b[0])*t;dy=(curve.b[1]-curve.a[1])*(1-t)+(curve.c[1]-curve.b[1])*t;}
  else{position=route.at(f);const a=points[Math.max(0,segment-1)]??position,b=points[segment]??position;dx=wrapLongitude(b[0]-a[0]);dy=b[1]-a[1];}
  const heading=Math.atan2(-dy,dx*longitudeScale);
  return {position,heading,rotation:heading+Math.PI/2};
 };
 return {...route,pose};
}

// Project an actual camera displacement, including the date-line seam. This is
// the ONLY translation applied to the ocean texture; there is no timed drift.
export function sailingSurfacePan(from:GeoPoint,to:GeoPoint,scale:number,longitudeScale:number):GeoPoint{
 return [-wrapLongitude(to[0]-from[0])*scale*longitudeScale,(to[1]-from[1])*scale];
}

export type WakeMark={point:GeoPoint;heading:number;born:number;strength:number};
export const WAKE_LIFE_MS=6000;
export const WAKE_LIMIT=64;
export function sternPosition(point:GeoPoint,heading:number,pixels:number,scale:number,longitudeScale:number):GeoPoint{
 return [wrapLongitude(point[0]-Math.cos(heading)*pixels/scale/longitudeScale),point[1]+Math.sin(heading)*pixels/scale];
}
