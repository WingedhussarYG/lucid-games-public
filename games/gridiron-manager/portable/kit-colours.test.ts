// Uniform colours of the 3D match view (lib/kit-colours): the table, created clubs and the clash rule.
// Run like the other portable tests (bundled against the game tree).
import table from '../lib/data/kit-colours.json';
import {teamUniforms,matchUniforms,colourDistance,luminance,CLASH_DISTANCE,type Uniform} from '../lib/kit-colours';

let failed=0;const check=(name:string,ok:boolean,detail='')=>{console.log((ok?'ok   ':'FAIL ')+name+(detail?' — '+detail:''));if(!ok)failed++;};
const HEX=/^#[0-9a-f]{6}$/;
const valid=(u:Uniform)=>[u.helmet,u.jersey,u.pants,u.socks,u.number,u.team].every(c=>HEX.test(c));
const ids=Object.keys(table as Record<string,string>);
check('the table covers the pro clubs and most colleges (colours only)',ids.length>=160,String(ids.length));
const all=ids.map(id=>teamUniforms({id,color:'#123456'}));
check('every club: valid home and road uniforms',all.every(u=>valid(u.home)&&valid(u.away)));
check('road uniform is white for every club',all.every(u=>luminance(u.away.jersey)>.6||luminance(u.home.jersey)>.6));
check('numbers readable',all.every(u=>colourDistance(u.home.number,u.home.jersey)>25&&colourDistance(u.away.number,u.away.jersey)>25));
let worst=1e9,dark=0;
for(const h of all)for(const a of all){const m=matchUniforms(h,a);worst=Math.min(worst,colourDistance(m.home.jersey,m.away.jersey));if(m.awayChoice!=='away')dark++;}
check('no pairing of table clubs clashes',worst>=CLASH_DISTANCE,`closest ${worst.toFixed(1)}, visitors in colour ${dark}`);
// a club that wears white at home sends the visitors into their colour jersey
const whiteHome=ids.find(id=>luminance(teamUniforms({id}).home.jersey)>.8)!,colour=ids.find(id=>luminance(teamUniforms({id}).home.jersey)<.2)!;
const m=matchUniforms(teamUniforms({id:whiteHome}),teamUniforms({id:colour}));
check('white-at-home hosts: visitors wear their dark jersey',m.awayChoice==='home'&&m.away.jersey===teamUniforms({id:colour}).home.jersey,JSON.stringify(m));
const usual=ids.filter(id=>{const u=teamUniforms({id});return luminance(u.home.jersey)<.2&&luminance(u.away.jersey)>.8;});
const normal=matchUniforms(teamUniforms({id:usual[0]}),teamUniforms({id:usual[1]}));
check('normal game: hosts dark, visitors white',luminance(normal.home.jersey)<.3&&luminance(normal.away.jersey)>.8&&normal.awayChoice==='away');
const made=teamUniforms({id:'c',foundation:{design:{primary:'#5b2a86',secondary:'#c9a227',accent:'#ffffff'}}});
check('created club: helmet, jersey and pants in the chosen colours',made.home.helmet==='#5b2a86'&&made.home.jersey==='#5b2a86'&&made.home.pants==='#c9a227'&&made.home.number==='#ffffff'&&made.away.helmet==='#5b2a86',JSON.stringify(made));
check('club outside the table: dressed from its colour',teamUniforms({id:'nope',color:'#2a7f3b'}).home.jersey==='#2a7f3b');
if(failed){console.error(failed+' check(s) failed');process.exit(1);}console.log('all checks passed');
