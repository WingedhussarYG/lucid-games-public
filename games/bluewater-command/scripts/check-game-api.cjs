// Exercise the actual game route against isolated SQLite; no hosted state.
const assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path'),Module=require('node:module'),ts=require('typescript'),{DatabaseSync}=require('node:sqlite');
const root=path.resolve(__dirname,'..');require.extensions['.ts']=(m,f)=>m._compile(ts.transpileModule(fs.readFileSync(f,'utf8'),{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2022,esModuleInterop:true}}).outputText,f);
const sql=new DatabaseSync(':memory:');for(const f of fs.readdirSync(path.join(root,'drizzle')).filter(f=>f.endsWith('.sql')).sort())sql.exec(fs.readFileSync(path.join(root,'drizzle',f),'utf8'));
class Statement{constructor(query,args=[]){this.query=query;this.args=args;}bind(...args){return new Statement(this.query,args);}async first(){return sql.prepare(this.query).get(...this.args)||null;}async run(){const r=sql.prepare(this.query).run(...this.args);return {success:true,meta:{changes:Number(r.changes)}};}}
const db={prepare:q=>new Statement(q)},user={userId:'isolated-player',fullName:'Test player',email:'test@example.invalid'};
const load=Module._load;Module._load=function(id,parent,main){if(id==='cloudflare:workers')return {env:{DB:db}};if(id==='@/app/player-identity')return {getPlayer:async()=>user};if(id.startsWith('@/'))id=path.join(root,id.slice(2));return load.call(this,id,parent,main);};
const {CATALOG}=require('../lib/catalog.server.ts'),{freshState,newBattle}=require('../lib/state.ts'),{neutralInput,replay,MAX_TICKS}=require('../lib/engine.ts'),{GET,POST}=require('../app/api/game/route.ts');
const post=body=>POST(new Request('https://example.invalid/api/game',{method:'POST',headers:{origin:'https://example.invalid','Content-Type':'application/json'},body:JSON.stringify({catalogVersion:2,...body})}));
const state=freshState(CATALOG),c=newBattle(state,CATALOG,'channel',3,27,'route-battle');c.allyCount=2;c.ships=[c.ships[0],c.ships[1],c.ships[10],c.ships[11]];c.startedAt=Date.now()-400000;state.active=c;
const events=[{...neutralInput(),autopilot:true,autoMask:31}],expected=replay(c,events,MAX_TICKS),action={action:'finish',battleId:c.id,ticks:expected.tick,events};
sql.prepare('INSERT INTO players(id,state,revision,updated_at) VALUES(?,?,0,?)').run(user.userId,JSON.stringify(state),Date.now());
(async()=>{
 const [a,b]=await Promise.all([post(action),post({action:'checkpoint',battleId:c.id,ticks:expected.tick,events})]);assert.equal(a.status,200);assert.equal(b.status,200);
 const first=await a.json();assert.ok(first.boot.pending.length||first.report);assert.equal(first.boot.catalogVersion,2);
 let boot;for(let n=0;n<80;n++){const response=await GET();assert.equal(response.status,200);boot=await response.json();if(boot.history.some(r=>r.id===c.id))break;}
 assert.equal(boot.active,null);assert.equal(boot.pending.length,0);assert.equal(boot.history.filter(r=>r.id===c.id).length,1);assert.equal(boot.history[0].result,expected.result);
 const dollars=boot.profile.dollars;
 const retry=await (await post(action)).json();assert.equal(retry.report.id,c.id);assert.equal(retry.boot.profile.dollars,dollars);
 const reload=await (await GET()).json();assert.equal(reload.profile.dollars,dollars);assert.equal(reload.history[0].id,c.id);
 const raw=JSON.parse(sql.prepare('SELECT state FROM players WHERE id=?').get(user.userId).state);assert.equal(raw.battleJobs.length,0);assert.equal(raw.active,null);
 assert.equal((await post({action:'start',catalogVersion:1,mapId:'channel',difficulty:1})).status,409);
 console.log(JSON.stringify({passed:true,checks:['actual API accepts and persists battle before long settlement','concurrent checkpoint/finish revision retry','repeated GET resumes verified chunks','one reward across duplicate POST and browser reload','stale catalogue actions rejected']},null,2));
})().catch(e=>{console.error(e);process.exitCode=1;});
