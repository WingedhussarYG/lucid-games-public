import fs from 'node:fs';
import path from 'node:path';
import {DatabaseSync,backup} from 'node:sqlite';
import {createHash,randomUUID} from 'node:crypto';

export function atomicWrite(file,bytes){
 fs.mkdirSync(path.dirname(file),{recursive:true});const tmp=file+'.'+randomUUID()+'.tmp';
 try{const fd=fs.openSync(tmp,'wx',0o600);try{fs.writeFileSync(fd,bytes);fs.fsyncSync(fd);}finally{fs.closeSync(fd);}fs.renameSync(tmp,file);}catch(error){try{fs.unlinkSync(tmp);}catch{}throw error;}
}
export function openStorage(directory,migrations){
 fs.mkdirSync(directory,{recursive:true});const db=new DatabaseSync(path.join(directory,'saves.sqlite'));
 db.exec('PRAGMA journal_mode=WAL; PRAGMA synchronous=FULL; PRAGMA busy_timeout=10000; PRAGMA foreign_keys=ON; CREATE TABLE IF NOT EXISTS _portable_migrations (name TEXT PRIMARY KEY, sha TEXT NOT NULL);');
 for(const name of fs.readdirSync(migrations).filter(n=>n.endsWith('.sql')).sort()){
  const sql=fs.readFileSync(path.join(migrations,name),'utf8'),sha=createHash('sha256').update(sql).digest('hex');
  const row=db.prepare('SELECT sha FROM _portable_migrations WHERE name=?').get(name);
  if(row){if(row.sha!==sha)throw Error('Migration changed: '+name);continue;}
  db.exec('BEGIN IMMEDIATE');try{db.exec(sql);db.prepare('INSERT INTO _portable_migrations VALUES (?,?)').run(name,sha);db.exec('COMMIT');}catch(error){db.exec('ROLLBACK');throw error;}
 }
 const values=args=>args.map(v=>v instanceof ArrayBuffer?new Uint8Array(v):typeof v==='boolean'?Number(v):v??null);
 class Statement{
  constructor(sql,args=[]){this.sql=sql;this.args=values(args);}
  bind(...args){return new Statement(this.sql,args);}
  execute(){const stmt=db.prepare(this.sql);let results=[],changes=0,last_row_id=0;
   if(stmt.columns().length){results=stmt.all(...this.args);changes=Number(db.prepare('SELECT changes() c').get().c);}
   else{const info=stmt.run(...this.args);changes=Number(info.changes);last_row_id=Number(info.lastInsertRowid);}
   return {results,success:true,meta:{changes,last_row_id,duration:0,rows_read:results.length,rows_written:changes}};
  }
  async first(column){const row=db.prepare(this.sql).get(...this.args)??null;return column?(row?.[column]??null):row;}
  async all(){return this.execute();}
  async run(){return this.execute();}
  async raw(options={}){const stmt=db.prepare(this.sql);stmt.setReturnArrays(true);const rows=stmt.all(...this.args);return options.columnNames?[stmt.columns().map(x=>x.name),...rows]:rows;}
 }
 const d1={prepare:sql=>new Statement(sql),async batch(statements){db.exec('BEGIN IMMEDIATE');try{const results=statements.map(s=>s.execute());db.exec('COMMIT');return results;}catch(e){db.exec('ROLLBACK');throw e;}},async exec(sql){db.exec(sql);return{count:1,duration:0};}};
 const objectPath=key=>path.join(directory,'objects',createHash('sha256').update(String(key)).digest('hex'));
 const getObject=async key=>{const file=objectPath(key);if(!fs.existsSync(file))return null;const data=fs.readFileSync(file);const etag=createHash('sha256').update(data).digest('hex');return {key,size:data.length,etag,httpEtag:'"'+etag+'"',body:new Blob([data]).stream(),async text(){return data.toString('utf8');},async json(){return JSON.parse(data.toString('utf8'));},async arrayBuffer(){return data.buffer.slice(data.byteOffset,data.byteOffset+data.byteLength);},writeHttpMetadata(h){h.set('Content-Type','application/json');}};};
 let copying=false,snapshotJob=null;const deferredDeletes=new Set();
 const removeObject=key=>{try{fs.unlinkSync(objectPath(key));}catch(e){if(e.code!=='ENOENT')throw e;}};
 const bucket={get:getObject,head:getObject,async put(key,value){const data=typeof value==='string'?Buffer.from(value):value instanceof ReadableStream?Buffer.from(await new Response(value).arrayBuffer()):Buffer.from(value);atomicWrite(objectPath(key),data);return{key,size:data.length};},async delete(keys){for(const key of Array.isArray(keys)?keys:[keys]){if(copying)deferredDeletes.add(key);else removeObject(key);}}};
 async function writeSnapshot(){
  copying=true;const parent=path.join(directory,'backups'),dir=path.join(parent,new Date().toISOString().replace(/[:.]/g,'-'));
  try{
   fs.mkdirSync(path.join(dir,'objects'),{recursive:true});await backup(db,path.join(dir,'saves.sqlite'));
   const objects=path.join(directory,'objects');if(fs.existsSync(objects))for(const name of fs.readdirSync(objects)){const source=path.join(objects,name),dest=path.join(dir,'objects',name);try{fs.linkSync(source,dest);}catch{fs.copyFileSync(source,dest);}}
   const prefs=path.join(directory,'preferences.json');if(fs.existsSync(prefs))fs.copyFileSync(prefs,path.join(dir,'preferences.json'));
   fs.writeFileSync(path.join(dir,'RESTORE.txt'),'Exit the game. Copy saves.sqlite, objects/ and preferences.json from this backup into the corresponding player/ or sandbox/ directory. Keep the entire directory together.\n');
   const old=fs.readdirSync(parent,{withFileTypes:true}).filter(d=>d.isDirectory()).map(d=>d.name).sort().slice(0,-5);for(const name of old)fs.rmSync(path.join(parent,name),{recursive:true,force:true});
  }catch(error){fs.rmSync(dir,{recursive:true,force:true});throw error;}
  finally{copying=false;for(const key of deferredDeletes)removeObject(key);deferredDeletes.clear();}
 }
 function snapshot(){if(!snapshotJob)snapshotJob=writeSnapshot().finally(()=>{snapshotJob=null;});return snapshotJob;}

 return {d1,bucket,db,directory,snapshot,close(){db.exec('PRAGMA wal_checkpoint(TRUNCATE)');db.close();}};
}
