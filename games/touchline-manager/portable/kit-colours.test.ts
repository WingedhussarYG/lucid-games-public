// Kit colours of the 3D match view (lib/kit-colours): the table, created clubs and the clash rule.
// Run like the other portable tests (bundled against the game tree).
import table from '../lib/data/kit-colours.json';
import {teamKits,matchKits,kitDistance,colourDistance,CLASH_DISTANCE,type Kit} from '../lib/kit-colours';

let failed=0;const check=(name:string,ok:boolean,detail='')=>{console.log((ok?'ok   ':'FAIL ')+name+(detail?' — '+detail:''));if(!ok)failed++;};
const HEX=/^#[0-9a-f]{6}$/;
const valid=(k:Kit)=>[k.shirt,k.sleeves,k.shorts,k.socks,k.number].every(c=>HEX.test(c));
const ids=Object.keys(table as Record<string,string>);
check('the table covers the clubs (colours only)',ids.length>400&&Object.values(table as Record<string,string>).every(v=>/^([0-9a-f]{6},){4}[0-9a-f]{6}(\|([0-9a-f]{6},){4}[0-9a-f]{6}){0,2}$/.test(v)),String(ids.length));
const all=ids.map(id=>teamKits({id,color:'#123456'}));
check('every club has a valid home and away strip',all.every(k=>valid(k.home)&&valid(k.away)&&(!k.third||valid(k.third))));
check('numbers read on their shirt',all.every(k=>colourDistance(k.home.number,k.home.shirt)>25&&colourDistance(k.away.number,k.away.shirt)>25));
// every pairing of table clubs: the visitors end up in a strip that is told apart from the hosts'
let worst=1e9,changes=0,plain=0;
for(const h of all)for(const a of all){const m=matchKits(h,a);worst=Math.min(worst,kitDistance(m.home,m.away));if(m.awayChoice!=='home')changes++;if(m.awayChoice==='plain')plain++;}
check('no pairing of table clubs clashes',worst>=CLASH_DISTANCE,`closest ${worst.toFixed(1)}, change strips ${changes}, plain ${plain} of ${all.length**2}`);
// two red clubs: the visitors change, and to their own away strip
const reds=ids.filter(id=>{const k=teamKits({id});return colourDistance(k.home.shirt,'#d0102a')<20&&kitDistance(k.home,k.away)>=CLASH_DISTANCE;});
const clash=matchKits(teamKits({id:reds[0]}),teamKits({id:reds[1]}));
check('clash: second red club wears its away strip',reds.length>=2&&clash.awayChoice==='away'&&clash.away.shirt===teamKits({id:reds[1]}).away.shirt,JSON.stringify(clash));
const blue=ids.find(id=>colourDistance(teamKits({id}).home.shirt,'#034694')<15)!;
const noClash=matchKits(teamKits({id:reds[0]}),teamKits({id:blue}));
check('no clash: red vs blue both wear first strips',noClash.awayChoice==='home',JSON.stringify(noClash));
// created club: the colours chosen at founding
const made={id:reds[0],color:'#ff0000',foundation:{design:{primary:'#7a2bd6',secondary:'#f5c518',accent:'#111111'}}};
const mk=teamKits(made);
check('created club wears its chosen colours',mk.home.shirt==='#7a2bd6'&&mk.home.shorts==='#f5c518'&&mk.away.shirt==='#f5c518'&&mk.away.shorts==='#7a2bd6',JSON.stringify(mk));
const twin={id:'x',foundation:{design:{primary:'#7a2bd6',secondary:'#7b2cd5'}}};
const tw=matchKits(mk,teamKits(twin));
check('created club against a look-alike created club: visitors change',tw.awayChoice!=='home'&&kitDistance(tw.home,tw.away)>=CLASH_DISTANCE,JSON.stringify(tw));
check('special identity kit (fixed club) is used over the table',teamKits({id:reds[0]},{primary:'#1f4e9c',secondary:'#c8202f'}).home.shirt==='#1f4e9c');
check('club outside the table: strip from its club colour',teamKits({id:'nope',color:'#2a7f3b'}).home.shirt==='#2a7f3b');
check('national side',teamKits({id:'NT:BRA',color:'#78b9e6'}).home.shirt==='#ffdc02'&&teamKits({id:'NT:KORS'}).home.shirt==='#c8102e');
const same=matchKits(teamKits({id:'nope',color:'#2a7f3b'}),teamKits({id:'nope2',color:'#2b803c'}));
check('club-colour fallback against the same colour: visitors change',same.awayChoice!=='home'&&kitDistance(same.home,same.away)>=CLASH_DISTANCE,JSON.stringify(same));
if(failed){console.error(failed+' check(s) failed');process.exit(1);}console.log('all checks passed');
