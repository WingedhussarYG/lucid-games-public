// Uniform colours of the 3D game view (lib/kit-colours): the table, created clubs and the clash rule.
// Run like the other portable tests (bundled against the game tree).
import table from '../lib/data/kit-colours.json';
import {teamUniforms,matchUniforms,colourDistance,luminance,CLASH_DISTANCE,ROAD_GREY,type Uniform} from '../lib/kit-colours';

let failed=0;const check=(name:string,ok:boolean,detail='')=>{console.log((ok?'ok   ':'FAIL ')+name+(detail?' — '+detail:''));if(!ok)failed++;};
const HEX=/^#[0-9a-f]{6}$/;
const valid=(u:Uniform)=>[u.cap,u.helmet,u.jersey,u.pants,u.sleeves,u.socks,u.number].every(c=>HEX.test(c));
const ids=Object.keys(table as Record<string,string>);
check('the table covers every league club (colours only)',ids.length===58,String(ids.length));
const all=ids.map(id=>teamUniforms({id,color:'#123456'}));
check('every club: valid home, road and alternate uniforms',all.every(u=>valid(u.home)&&valid(u.road)&&(!u.alt||valid(u.alt))));
check('home whites at home, road greys or a coloured road top',all.every(u=>luminance(u.home.jersey)>.75)&&all.filter(u=>u.road.jersey===ROAD_GREY).length>=30);
check('caps and lettering in the club colour, readable',all.every(u=>colourDistance(u.home.number,u.home.jersey)>25&&colourDistance(u.road.number,u.road.jersey)>25));
let worst=1e9,alts=0;
for(const h of all)for(const a of all){const m=matchUniforms(h,a);worst=Math.min(worst,colourDistance(m.home.jersey,m.away.jersey));if(m.awayChoice!=='road')alts++;}
check('no pairing of table clubs clashes',worst>=CLASH_DISTANCE,`closest ${worst.toFixed(1)}, alternates ${alts}`);
// created club: chosen colours; a club whose road top is white-ish switches to its alternate
const made=teamUniforms({id:'c',foundation:{design:{primary:'#0b6e4f',secondary:'#ffffff',accent:'#f2b705'}}});
check('created club: cap and road top in the chosen colour',made.home.cap==='#0b6e4f'&&made.road.jersey==='#0b6e4f'&&made.home.jersey==='#ffffff'&&made.home.number==='#f2b705',JSON.stringify(made));
const pale=teamUniforms({id:'p',foundation:{design:{primary:'#f6f6f4',secondary:'#1d3f8a'}}});
const m=matchUniforms(all[0],pale);
check('clash: pale road top against home whites → alternate',m.awayChoice!=='road'&&colourDistance(m.home.jersey,m.away.jersey)>=CLASH_DISTANCE,JSON.stringify(m));
check('club outside the table: dressed from its colour',teamUniforms({id:'nope',color:'#aa2233'}).home.cap==='#aa2233');
check('national side',teamUniforms({id:'NAT_KOR',color:'#ca6655'}).home.cap==='#0d2b6b'&&teamUniforms({id:'NAT_U23_JPN'}).road.jersey==='#0a1a3d');
if(failed){console.error(failed+' check(s) failed');process.exit(1);}console.log('all checks passed');
