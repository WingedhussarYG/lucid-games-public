// Icosahedral sector centres and their spherical Voronoi cells. Shared by the
// map and combat engine: borders, picking and legal movement use one topology.
export type Vec3={x:number;y:number;z:number};
const add=(a:Vec3,b:Vec3):Vec3=>({x:a.x+b.x,y:a.y+b.y,z:a.z+b.z});
export const dot=(a:Vec3,b:Vec3)=>a.x*b.x+a.y*b.y+a.z*b.z;
const cross=(a:Vec3,b:Vec3):Vec3=>({x:a.y*b.z-a.z*b.y,y:a.z*b.x-a.x*b.z,z:a.x*b.y-a.y*b.x});
export const normalise=(v:Vec3):Vec3=>{const d=Math.hypot(v.x,v.y,v.z)||1;return{x:v.x/d,y:v.y/d,z:v.z/d};};
const ring=(y:number,offset:number)=>Array.from({length:5},(_,i)=>{const a=(i*72+offset)*Math.PI/180,r=Math.sqrt(1-y*y);return{x:Math.sin(a)*r,y,z:Math.cos(a)*r};});
export const sectorCentres:Vec3[]=[{x:0,y:1,z:0},...ring(1/Math.sqrt(5),0),...ring(-1/Math.sqrt(5),36),{x:0,y:-1,z:0}];
export const globeNeighbours=(id:number)=>sectorCentres[id]?sectorCentres.map((v,i)=>i!==id&&dot(v,sectorCentres[id])>.4?i:-1).filter(i=>i>=0):[];
const faces: number[][]=[];
for(let a=0;a<12;a++)for(const b of globeNeighbours(a))if(b>a)for(const c of globeNeighbours(b))if(c>b&&globeNeighbours(a).includes(c))faces.push([a,b,c]);
export const sectorPolygons:Vec3[][]=sectorCentres.map((centre,id)=>{
 const north=normalise(cross(centre,Math.abs(centre.y)>.9?{x:1,y:0,z:0}:{x:0,y:1,z:0})),east=cross(centre,north);
 return faces.filter(f=>f.includes(id)).map(f=>normalise(f.reduce((n,k)=>add(n,sectorCentres[k]),{x:0,y:0,z:0}))).sort((a,b)=>Math.atan2(dot(a,east),dot(a,north))-Math.atan2(dot(b,east),dot(b,north)));
});
export function rotateGlobe(v:Vec3,yaw:number,pitch:number):Vec3{const x=v.x*Math.cos(yaw)+v.z*Math.sin(yaw),z=v.z*Math.cos(yaw)-v.x*Math.sin(yaw);return{x,y:v.y*Math.cos(pitch)-z*Math.sin(pitch),z:v.y*Math.sin(pitch)+z*Math.cos(pitch)};}
export function focusSector(id:number){const p=sectorCentres[id]??sectorCentres[0];return{yaw:-Math.atan2(p.x,p.z),pitch:Math.asin(p.y)};}
export function interpolateSphere(a:Vec3,b:Vec3,t:number){return normalise({x:a.x*(1-t)+b.x*t,y:a.y*(1-t)+b.y*t,z:a.z*(1-t)+b.z*t});}
// Small spherical triangles, clipped against the visible hemisphere. Triangling
// avoids chord gaps along the limb when a cell spans the back of the planet.
export function projectedSector(id:number,yaw:number,pitch:number,cx=300,cy=280,r=218){
 const polygon=sectorPolygons[id],centre=sectorCentres[id];let path='';
 for(let i=0;i<polygon.length;i++)for(let j=0;j<12;j++){
  const a=rotateGlobe(centre,yaw,pitch),b=rotateGlobe(interpolateSphere(polygon[i],polygon[(i+1)%polygon.length],j/12),yaw,pitch),c=rotateGlobe(interpolateSphere(polygon[i],polygon[(i+1)%polygon.length],(j+1)/12),yaw,pitch);
  const input=[a,b,c],clipped:Vec3[]=[];for(let n=0;n<input.length;n++){const p=input[n],q=input[(n+1)%input.length];if(p.z>=0)clipped.push(p);if((p.z>=0)!==(q.z>=0)){const t=p.z/(p.z-q.z);clipped.push(normalise({x:p.x+(q.x-p.x)*t,y:p.y+(q.y-p.y)*t,z:0}));}}
  if(clipped.length>=3)path+=clipped.map((p,n)=>`${n?'L':'M'}${(cx+p.x*r).toFixed(2)},${(cy-p.y*r).toFixed(2)}`).join('')+'Z';
 }
 return path;
}
export function projectedBorder(id:number,yaw:number,pitch:number,cx=300,cy=280,r=218){let path='',previous=false;const poly=sectorPolygons[id];for(let i=0;i<poly.length;i++)for(let j=0;j<=16;j++){const p=rotateGlobe(interpolateSphere(poly[i],poly[(i+1)%poly.length],j/16),yaw,pitch);if(p.z>=0){path+=`${previous?'L':'M'}${(cx+p.x*r).toFixed(2)},${(cy-p.y*r).toFixed(2)}`;previous=true;}else previous=false;}return path;}
export function sectorAt(x:number,y:number,yaw:number,pitch:number){if(x*x+y*y>1)return null;const view={x,y,z:Math.sqrt(Math.max(0,1-x*x-y*y))};return sectorCentres.reduce((best,p,i)=>dot(rotateGlobe(p,yaw,pitch),view)>dot(rotateGlobe(sectorCentres[best],yaw,pitch),view)?i:best,0);}
