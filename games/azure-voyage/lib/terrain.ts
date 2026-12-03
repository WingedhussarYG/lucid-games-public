// Approximate geographic belts and mountain axes. Heights are illustrative relief,
// not a DEM. Coastlines and navigation remain controlled by the existing world map.
export type Biome='snow'|'desert'|'mountain'|'plain'|'forest'|'rainforest';
export const biomeStyles:Record<Biome,{name:string;color:string;texture:number}>={snow:{name:'설원',color:'#f0f5f8',texture:-1},desert:{name:'사막',color:'#d3b474',texture:1},mountain:{name:'산지',color:'#80644b',texture:3},plain:{name:'평지',color:'#a1b477',texture:0},forest:{name:'숲',color:'#65815a',texture:0},rainforest:{name:'열대우림',color:'#315e3c',texture:2}};
const boxes={snow:{name:'설원',color:'#f0f5f8',texture:-1},desert:[[-17,15,36,32],[35,13,60,31],[11,-30,27,-16],[116,-33,143,-18],[-77,-30,-67,-17],[90,38,112,47],[-120,25,-105,38]],rainforest:[[-76,-14,-46,5],[9,-7,31,7],[94,-11,152,18],[-94,6,-76,19]]};
const ranges:[number,number][][]=[
 [[-133,59],[-121,48],[-111,39],[-105,30]],[[ -76,9],[-78,-5],[-73,-20],[-71,-40],[-69,-53]],
 [[5,45],[10,47],[16,46]], [[-8,31],[0,34],[9,35]], [[5,59],[10,65],[20,69]],
 [[70,35],[82,29],[92,28],[101,27]], [[130,32],[136,35],[142,40]], [[127,34],[129,38],[127,42]],
 [[167,-46],[171,-42],[175,-39]], [[146,-38],[151,-30],[147,-20]], [[35,-10],[37,0],[39,10]],
 [[98,2],[104,-5],[112,-8],[122,-8]], [[138,-4],[146,-6]], [[-2,43],[2,43]], [[10,44],[14,41],[16,38]],
];
const inside=(lon:number,lat:number,b:number[])=>lon>=b[0]&&lat>=b[1]&&lon<=b[2]&&lat<=b[3];
function segmentDistance(x:number,y:number,a:number[],b:number[]){const dx=b[0]-a[0],dy=b[1]-a[1],t=Math.max(0,Math.min(1,((x-a[0])*dx+(y-a[1])*dy)/(dx*dx+dy*dy)));return Math.hypot(x-a[0]-t*dx,y-a[1]-t*dy);}
export function terrainAt(lon:number,lat:number){let ridge=0;for(const line of ranges)for(let i=1;i<line.length;i++)ridge=Math.max(ridge,Math.exp(-(segmentDistance(lon,lat,line[i-1],line[i])**2)/1.1));const dry=boxes.desert.some(b=>inside(lon,lat,b)),wet=boxes.rainforest.some(b=>inside(lon,lat,b));const biome:Biome=lat<=-60||lat>=65?'snow':ridge>.48?'mountain':dry?'desert':wet?'rainforest':Math.abs(lat)>43||Math.abs(lat)<26?'forest':'plain';const noise=(Math.sin(lon*5.3+lat*3.7)+Math.sin(lon*11.1-lat*7.3)+2)/4;const relief=2+ridge*(25+noise*32)+(biome==='rainforest'?9:biome==='forest'?5:biome==='desert'?3:1)*noise;return {biome,relief,ridge,...biomeStyles[biome]};}

export const TERRAIN_ATLAS='/images/v51/world-terrain.webp';
const smooth=(a:number,b:number,x:number)=>{const t=Math.max(0,Math.min(1,(x-a)/(b-a)));return t*t*(3-2*t);};
type RGB=[number,number,number];
const mix=(a:RGB,b:RGB,t:number):RGB=>a.map((v,i)=>v+(b[i]-v)*t) as RGB;
// Continuous illustrative climate weights. Noise bends transition contours;
// coastlines remain a separate exact mask, and navigation data is unchanged.
export function terrainColorAt(lon:number,lat:number):RGB{
 lon=((lon+180)%360+360)%360-180;
 const rad=lon*Math.PI/180,n=Math.sin(rad*7+lat*.21)*.65+Math.sin(rad*17-lat*.11)*.35;
 const x=lon+Math.sin(lat*.23+rad*6)*1.2,y=lat+n*1.6;
 const region=(list:number[][])=>Math.max(...list.map(b=>{const u=(x-(b[0]+b[2])/2)/((b[2]-b[0])*.58),v=(y-(b[1]+b[3])/2)/((b[3]-b[1])*.7);return Math.exp(-1.3*(u*u+v*v)**2);}));
 const dry=region(boxes.desert),wet=region(boxes.rainforest);
 let ridge=0;for(const r of ranges)for(let i=1;i<r.length;i++)ridge=Math.max(ridge,Math.exp(-(segmentDistance(x,y,r[i-1],r[i])**2)/2.8));
 let c:RGB=[159,179,118];
 c=mix(c,[93,125,79],smooth(35,54,Math.abs(y))*.6);
 c=mix(c,[45,94,60],Math.max(wet*.93,(1-smooth(13,29,Math.abs(y)))*.50)*(1-dry));
 c=mix(c,[213,180,111],dry*.94);
 c=mix(c,mix([139,112,77],[78,65,54],ridge),ridge*.88);
 const snowLine=lat<0?62:64+Math.sin(rad*3)*2.5+Math.sin(rad*7)*1.8;
 let snow=smooth(snowLine-5,snowLine+4,Math.abs(y));
 // Greenland's ice sheet extends farther south than the arctic latitude belt.
 snow=Math.max(snow,Math.exp(-(((lon+42)/15)**4))*smooth(58,66,lat));
 snow=Math.max(snow,ridge*smooth(25,34,lat)*(1-smooth(36,42,lat))*smooth(65,78,lon)*(1-smooth(96,104,lon))*.55);
 c=mix(c,[237,243,237],snow);
 const grain=(Math.sin(rad*113+lat*1.4)+Math.sin(rad*229-lat*2.2))*1.1;
 return c.map(v=>Math.round(Math.max(0,Math.min(255,v+grain)))) as RGB;
}
