export type Point=[number,number];
export type ArenaMap={id:'jungle'|'snow'|'desert'|'city';name:string;description:string;art:string;alt:string;minor:string;major:string;minorEvent:string;majorEvent:string;anchors:{top:Point;mid:Point;bot:Point;split:Point;minorPit:Point;majorPit:Point};
 /** Walkable roads traced on the art, in % of the map (x from the left, y from the top). The three lanes run from the red base
  * (upper left) to the blue base (lower right); each trail starts and ends on a point of a lane or of an earlier trail. */
 roads:{top:Point[];mid:Point[];bot:Point[];trails:Point[][]}};
/** Bases are fixed for every arena: blue (home, side 0) at the lower right, red (away, side 1) at the upper left. */
export const BASES:[Point,Point]=[[90,86],[10,12]];
export const RESPAWN:[Point,Point]=[[90,86],[10,12]];
export const ARENA_MAPS:ArenaMap[]=[
 {id:'jungle',name:'녹음의 분지',description:'오른쪽 위에서 왼쪽 아래로 흐르는 강을 석교가 가로지르고, 양쪽 숲길은 물레방아와 고목으로 이어집니다.',art:'/art/map-jungle.webp',alt:'왼쪽 위 붉은 수차 기지와 오른쪽 아래 푸른 수차 기지를 잇는 세 갈래 숲길과 중앙 석교',minor:'덩굴 수호자',major:'고목 거상',minorEvent:'덩굴 수호자 확보 · 팀 성장 보너스',majorEvent:'고목 거상 처치 · 공성 강화',
  anchors:{top:[64,14],mid:[50,50],bot:[24,77],split:[40,10],minorPit:[30,64],majorPit:[70,35]},
  roads:{top:[[10,12],[18,11],[25,10],[35,10],[45,11],[52,12],[58,13],[64,14],[70,14],[76,13],[81,14],[85,17],[88,22],[91,28],[92,35],[92.5,45],[92,55],[90.5,63],[89,70],[88,76],[90,86]],
   mid:[[10,12],[17,17],[21,21],[26,25],[31,30],[36,35],[41,40],[46,45],[50,50],[55,53],[61,57],[67,61],[73,66],[79,72],[84,78],[90,86]],
   bot:[[10,12],[10,22],[9,30],[9,40],[10,50],[11,58],[13,65],[17,70],[24,77],[31,79],[40,81],[50,82],[60,84],[70,85],[78,86],[90,86]],
   trails:[[[17,70],[22,66],[27,64],[30,64]],[[61,57],[64,51],[66,46],[66,40],[70,35]],[[70,35],[76,38],[82,41],[92.5,45]]]}},
 {id:'snow',name:'서리 고원',description:'중앙로는 얼음 호수의 남서쪽 기슭을 돌아가고, 두 바깥길은 설원의 가장자리를 따릅니다.',art:'/art/map-snow.webp',alt:'오른쪽 아래 푸른 진영과 왼쪽 위 붉은 진영 사이에 얼어붙은 호수와 설원 길이 펼쳐진 서리 고원',minor:'빙정 수호자',major:'서리 거인',minorEvent:'빙정 수호자 확보 · 팀 성장 보너스',majorEvent:'서리 거인 처치 · 공성 강화',
  anchors:{top:[70,12],mid:[44,55],bot:[26,82],split:[44,8],minorPit:[64,58],majorPit:[24,50]},
  roads:{top:[[10,12],[18,8],[26,7],[35,7],[44,8],[52,8],[58,9],[64,11],[70,12],[76,13],[82,16],[87,20],[91,26],[93,32],[95,40],[95,48],[94,56],[93,64],[92,72],[91,78],[90,86]],
   mid:[[10,12],[17,14],[22,18],[27,22],[31,27],[34,32],[37,38],[39,44],[41,49],[44,55],[49,57],[54,58],[59,61],[64,64],[69,67],[74,71],[79,75],[84,80],[90,86]],
   bot:[[10,12],[8,18],[7,24],[6,31],[6,38],[7,45],[9,52],[11,58],[13,63],[17,69],[21,75],[24,79],[26,82],[33,83],[40,84],[48,84],[56,84],[64,84],[71,84],[78,85],[90,86]],
   trails:[[[9,52],[14,52],[19,51],[24,50]],[[24,50],[29,51],[34,50],[39,44]],[[59,61],[62,59],[64,58]]]}},
 {id:'desert',name:'모래폭풍 평원',description:'지그재그 협곡길과 중앙 암석 대지, 두 오아시스를 둘러싼 모래 평원입니다.',art:'/art/map-desert.webp',alt:'오른쪽 아래 푸른 진영과 왼쪽 위 붉은 진영을 잇는 지그재그 협곡길과 오아시스가 있는 모래폭풍 평원',minor:'모래 수호자',major:'사구 거상',minorEvent:'모래 수호자 확보 · 팀 성장 보너스',majorEvent:'사구 거상 처치 · 공성 강화',
  anchors:{top:[58,11],mid:[54,46],bot:[18,67],split:[34,13],minorPit:[40,27],majorPit:[64,76]},
  roads:{top:[[10,12],[16,10],[22,11],[28,12],[34,13],[40,11],[46,8],[52,9],[58,11],[64,14],[70,17],[76,20],[82,23],[86,27],[88,32],[86,37],[84,42],[82.5,48],[82.5,54],[83.5,59],[86,65],[88,72],[90,86]],
   mid:[[10,12],[18,14],[22,18],[26,22],[30,25],[35,28],[40,31],[45,34],[50,39],[54,46],[60,51],[65,55],[70,59],[75,64],[80,70],[85,77],[90,86]],
   bot:[[10,12],[11,19],[12,26],[12,35],[12,45],[13,55],[15,61],[18,67],[22,70],[27,73],[32,76],[38,78],[44,80],[50,80],[56,79],[64,79],[72,79],[78,80],[84,83],[90,86]],
   trails:[[[35,28],[40,27]],[[56,79],[60,77],[64,76]]]}},
 {id:'city',name:'운하 공업지구',description:'순환도로와 중앙 전차교가 두 기지를 잇고, 운하 양쪽에 정비창과 양수장이 자리합니다.',art:'/art/map-city.webp',alt:'왼쪽 위 붉은 기지와 오른쪽 아래 푸른 기지 사이로 전차교와 운하가 교차하는 산업 도시 전장',minor:'전차 정비창',major:'중앙 양수장',minorEvent:'전차 정비창 확보 · 팀 성장 보너스',majorEvent:'중앙 양수장 가동 · 공성 강화',
  anchors:{top:[69,11],mid:[50,46],bot:[23,85],split:[42,11],minorPit:[28,63],majorPit:[76,41]},
  roads:{top:[[10,12],[17,11],[24,11],[32,11],[42,11],[50,11],[60,11],[69,11],[78,12],[86,11],[91,13],[94,18],[95,25],[95,35],[95,45],[95,55],[95,65],[94,73],[92,79],[90,86]],
   mid:[[10,12],[16,17],[21,21],[26,26],[31,30],[36,34],[41,38],[46,43],[50,46],[55,51],[61,56],[67,61.5],[73,67],[78,73],[83,78],[90,86]],
   bot:[[10,12],[9,20],[7,27],[7,35],[7,45],[7,55],[7,63],[7,71],[9,78],[13,83],[18,85],[23,85],[32,85],[42,85],[52,85],[62,86],[72,86],[80,86],[90,86]],
   trails:[[[7,55],[13,58],[20,61],[28,63]],[[55,51],[58,44],[62,40],[68,39],[76,41]]]}},
];
/** Saved battles keep their map id; an id this version does not know (or a battle from before maps) uses the first map. */
export function arenaMap(id?:string):ArenaMap{return ARENA_MAPS.find(m=>m.id===id)||ARENA_MAPS[0];}
/** Deterministic arena choice for one game of a series. */
export function pickArena(seed:number,game:number):ArenaMap['id']{let h=(Math.floor(seed)^Math.imul(game+1,0x9e3779b1))>>>0;h=Math.imul(h^(h>>>16),0x45d9f3b)>>>0;h=(h^(h>>>16))>>>0;return ARENA_MAPS[h%ARENA_MAPS.length].id;}

// ---- movement on the roads. Distances are measured on screen (the art is 3:2, so a step in x counts 1.5 times a step in y).
type Graph={nodes:Point[];dist:number[][];next:number[][];edges:[number,number][]};
const graphs=new Map<string,Graph>();
/** Passing through the enemy base costs this much extra, so a team walks around it unless the base is where it is going. */
const ENEMY_BASE_TOLL=1000;
const len=(a:Point,b:Point)=>Math.hypot((a[0]-b[0])*1.5,a[1]-b[1]);
function graphOf(m:ArenaMap,side?:number):Graph{
 const key=m.id+':'+(side??'-'),hit=graphs.get(key);if(hit)return hit;
 const nodes:Point[]=[],index=new Map<string,number>(),edges:[number,number][]=[];
 const node=(p:Point)=>{const key=p[0]+','+p[1];let i=index.get(key);if(i===undefined){i=nodes.length;nodes.push(p);index.set(key,i);}return i;};
 for(const line of [m.roads.top,m.roads.mid,m.roads.bot,...m.roads.trails])for(let i=1;i<line.length;i++)edges.push([node(line[i-1]),node(line[i])]);
 const n=nodes.length,dist=nodes.map(()=>nodes.map(()=>Infinity)),next=nodes.map(()=>nodes.map(()=>-1));
 for(let i=0;i<n;i++){dist[i][i]=0;next[i][i]=i;}
 const enemy=side===undefined?-1:index.get(BASES[1-side][0]+','+BASES[1-side][1])??-1;
 for(const [a,b] of edges){const d=len(nodes[a],nodes[b])+(a===enemy||b===enemy?ENEMY_BASE_TOLL:0);if(d<dist[a][b]){dist[a][b]=dist[b][a]=d;next[a][b]=b;next[b][a]=a;}}
 for(let k=0;k<n;k++)for(let i=0;i<n;i++)for(let j=0;j<n;j++){const d=dist[i][k]+dist[k][j];if(d<dist[i][j]){dist[i][j]=d;next[i][j]=next[i][k];}}
 const g={nodes,dist,next,edges};graphs.set(key,g);return g;
}
type Spot={p:Point;a:number;b:number};
/** Nearest point on the roads to (x,y), with the road segment it lies on. */
function locate(g:Graph,x:number,y:number):Spot{
 let best:Spot={p:g.nodes[0],a:0,b:0},bestD=Infinity;
 for(const [a,b] of g.edges){const A=g.nodes[a],B=g.nodes[b],dx=(B[0]-A[0])*1.5,dy=B[1]-A[1],l=dx*dx+dy*dy;const t=l?Math.max(0,Math.min(1,(((x-A[0])*1.5)*dx+(y-A[1])*dy)/l)):0;const p:Point=[A[0]+(B[0]-A[0])*t,A[1]+(B[1]-A[1])*t];const d=len(p,[x,y]);if(d<bestD){bestD=d;best={p,a,b};}}
 return best;
}
/** The way along the roads from one spot to another, as a list of points. */
function route(g:Graph,from:Spot,to:Spot):Point[]{
 if((from.a===to.a&&from.b===to.b)||(from.a===to.b&&from.b===to.a))return [from.p,to.p];
 let bestD=Infinity,pair:[number,number]=[from.a,to.a];
 for(const i of [from.a,from.b])for(const j of [to.a,to.b]){const d=len(from.p,g.nodes[i])+g.dist[i][j]+len(g.nodes[j],to.p);if(d<bestD){bestD=d;pair=[i,j];}}
 if(!Number.isFinite(bestD))return [from.p,to.p];
 const out:Point[]=[from.p];let i=pair[0];out.push(g.nodes[i]);while(i!==pair[1]){i=g.next[i][pair[1]];out.push(g.nodes[i]);}out.push(to.p);return out;
}
/** Point `distance` along a polyline (clamped to its ends). */
function along(path:Point[],distance:number):Point{
 let left=Math.max(0,distance);for(let i=1;i<path.length;i++){const d=len(path[i-1],path[i]);if(d>=left&&d>0){const t=left/d;return [path[i-1][0]+(path[i][0]-path[i-1][0])*t,path[i-1][1]+(path[i][1]-path[i-1][1])*t];}left-=d;}
 return path[path.length-1];
}
const total=(path:Point[])=>path.reduce((n,p,i)=>i?n+len(path[i-1],p):0,0);
/** Nearest road point. */
export function onRoad(m:ArenaMap,x:number,y:number):Point{return locate(graphOf(m),x,y).p;}
/** The point a fraction of the way along the roads from `from` to `to`. */
export function roadPoint(m:ArenaMap,from:Point,to:Point,fraction:number):Point{const g=graphOf(m),path=route(g,locate(g,from[0],from[1]),locate(g,to[0],to[1]));return along(path,total(path)*Math.max(0,Math.min(1,fraction)));}
/** A point on a side trail (the jungle between the lanes) on a team's own half; the trails there take turns (`turn`),
 * `at` (0..1) is how far along the trail. */
export function trailPoint(m:ArenaMap,side:number,turn:number,at:number):Point{
 const all=m.roads.trails.length?m.roads.trails:[m.roads.mid],middle=(line:Point[])=>along(line,total(line)/2);
 const own=all.filter(line=>len(middle(line),BASES[side])<len(middle(line),BASES[1-side]));
 const pool=own.length?own:[...all].sort((a,b)=>len(middle(a),BASES[side])-len(middle(b),BASES[side])).slice(0,1);
 const line=pool[Math.abs(Math.floor(turn))%pool.length];return along(line,total(line)*Math.max(0,Math.min(1,at)));
}
/** One movement step: from (x,y) along the roads toward `target`, at most `step` screen units, stopping `short` before it.
 * With `side`, the way goes around the enemy base where another road leads there. */
export function walk(m:ArenaMap,x:number,y:number,target:Point,step:number,short=0,side?:number):Point{
 const g=graphOf(m,side),path=route(g,locate(g,x,y),locate(g,target[0],target[1])),length=total(path);
 return along(path,Math.min(step,Math.max(0,length-short)));
}
/** The objective pit whose objective is taken within the next two minutes (the minor one every 5 minutes from minute 5, the major
 * one every 7 minutes from minute 21, as the match engine awards them), or null. Teams gather there for the fight. */
export function objectiveSoon(m:ArenaMap,seconds:number):Point|null{
 const minor=Math.max(300,Math.ceil(seconds/300)*300),major=Math.max(1260,Math.ceil(seconds/420)*420);
 if(major-seconds<=120)return m.anchors.majorPit;if(minor-seconds<=120)return m.anchors.minorPit;return null;
}
