import {createHash,randomUUID} from 'node:crypto';
const CAREERS=new Set(['touchline-manager','dugout-manager','gridiron-manager','pit-manager']);
const hash=text=>createHash('sha256').update(text).digest('hex');
// A save exported from another browser carries that browser's action counter (saveControl.lastActionRevision).
// The game refuses actions while the stored revision is below it, so the stored revision never starts lower.
const actionRevision=state=>{const n=state?.saveControl?.lastActionRevision;return Number.isSafeInteger(n)&&n>0?n:0;};
// Rows imported before this guard: raise a stored revision that is below its state's action counter. Idempotent.
export function repairRevisions(store,slug){
 if(slug!=='azure-voyage'||!store.db.prepare("SELECT 1 FROM sqlite_master WHERE type='table' AND name='saves'").get())return 0;
 let repaired=0;
 for(const row of store.db.prepare('SELECT user_id,revision,state FROM saves').all()){
  let state;try{state=JSON.parse(row.state);}catch{continue;}
  const floor=actionRevision(state);if(floor>Number(row.revision))repaired+=Number(store.db.prepare('UPDATE saves SET revision=? WHERE user_id=? AND revision<?').run(floor,row.user_id,floor).changes);
 }
 return repaired;
}
export async function inspectSave(bytes,config,validateState){
 if(bytes.length>32*1024*1024)throw Error('세이브파일은 최대 32MB입니다.');
 let file;try{file=JSON.parse(bytes.toString('utf8'));}catch{throw Error('세이브파일의 JSON이 손상되었습니다.');}
 if(file?.format!=='lucid-public-slot'||file.version!==1||!file.payload||typeof file.payload!=='object')throw Error('지원하지 않는 세이브 형식입니다. 공개판 웹·런처에서 다시 내려받으세요.');
 if(file.payload.game!==config.slug)throw Error('다른 게임의 세이브파일입니다.');
 if(!/^[a-f0-9]{64}$/.test(file.checksum)||hash(JSON.stringify(file.payload))!==file.checksum)throw Error('세이브파일의 무결성 검사에 실패했습니다.');
 const p=file.payload;
 if(!['player','sandbox'].includes(p.mode)||!p.state||typeof p.state!=='object'||Array.isArray(p.state))throw Error('저장 모드 또는 진행 데이터가 잘못됐습니다.');
 const slotted=CAREERS.has(config.slug)||config.slug==='e-champion-manager';
 if(slotted&&(!Number.isInteger(p.slot)||p.slot<1||p.slot>5))throw Error('저장 슬롯은 1~5여야 합니다.');
 const state=p.state.format==='touchline-columns-1'?p.state.game:p.state;
 if((state?.career?.sandbox??state?.sandbox??false)!==(p.mode==='sandbox'))throw Error('세이브의 모드와 진행 데이터가 일치하지 않습니다.');
 if(CAREERS.has(config.slug)&&(!p.summary||typeof p.summary!=='object'||Array.isArray(p.summary)||!!p.summary.sandbox!==(p.mode==='sandbox')))throw Error('커리어 요약 정보가 잘못됐습니다.');
 if(config.slug==='e-champion-manager'&&state.slot!==p.slot)throw Error('커리어 슬롯 정보가 일치하지 않습니다.');
 if(typeof p.title!=='string'||p.title.length>500||!Number.isFinite(Date.parse(p.savedAt))||!Number.isFinite(Date.parse(p.exportedAt)))throw Error('저장 정보가 손상되었습니다.');
 try{await validateState(p.state);}catch{throw Error('현재 게임에서 읽을 수 없는 진행 데이터입니다. 최신 패키지를 사용하세요.');}
 return p;
}
export function describeSave(p){return {title:p.title,mode:p.mode,slot:p.slot,savedAt:p.savedAt,exportedAt:p.exportedAt};}
export async function importSave(p,store){
 // Validate before this call. Backup must succeed before any existing row is changed.
 await store.snapshot();
 const mode=p.mode,user='portable-'+mode,now=new Date().toISOString(),revision=randomUUID();let objectKey;
 if(CAREERS.has(p.game)){
  objectKey='careers/'+randomUUID()+'.json';await store.bucket.put(objectKey,JSON.stringify(p.state));
 }
 try{
  store.db.exec('BEGIN IMMEDIATE');
  if(CAREERS.has(p.game)){
   store.db.prepare(`INSERT INTO career_saves(owner_id,slot,revision,object_key,summary,created_at,updated_at) VALUES(?,?,?,?,?,?,?) ON CONFLICT(owner_id,slot) DO UPDATE SET revision=excluded.revision,object_key=excluded.object_key,summary=excluded.summary,updated_at=excluded.updated_at`).run(user,p.slot,revision,objectKey,JSON.stringify(p.summary),now,now);
   if(p.game==='dugout-manager')store.db.prepare('UPDATE career_saves SET match_json=NULL WHERE owner_id=? AND slot=?').run(user,p.slot);
  }else if(p.game==='e-champion-manager'){
   store.db.prepare(`INSERT INTO careers(user_id,slot,name,state,revision,updated_at,mutation) VALUES(?,?,?,?,1,?,?) ON CONFLICT(user_id,slot) DO UPDATE SET name=excluded.name,state=excluded.state,revision=careers.revision+1,updated_at=excluded.updated_at,mutation=excluded.mutation`).run(user,p.slot,p.title,JSON.stringify(p.state),now,revision);
  }else{
   const spec={
    'azure-voyage':['saves','user_id',mode==='sandbox'?'azure:sandbox:v1:'+user:user,now],
    'chronica-divina':['campaigns','user_id',mode==='sandbox'?'chronica:sandbox:v1:'+user:user,Date.now()],
    'bluewater-command':['players','id',user,Date.now()],
    'sports-empire':['empire_profiles','owner',mode==='sandbox'?'sandbox:'+user:user,now]
   }[p.game];
   if(!spec)throw Error('지원하지 않는 게임입니다.');const [table,column,key,time]=spec;
   const floor=actionRevision(p.state);
   store.db.prepare(`INSERT INTO ${table}(${column},state,revision,updated_at) VALUES(?,?,max(1,?),?) ON CONFLICT(${column}) DO UPDATE SET state=excluded.state,revision=max(${table}.revision+1,?),updated_at=excluded.updated_at`).run(key,JSON.stringify(p.state),floor,time,floor);
  }
  store.db.exec('COMMIT');
 }catch(e){try{store.db.exec('ROLLBACK');}catch{}if(objectKey)await store.bucket.delete(objectKey);throw e;}
 return {ok:true,...describeSave(p)};
}
export const importSection=`<section><h2>통합 세이브 불러오기</h2><p>공개판 웹·런처에서 내려받은 .lpsave.json 통합 세이브 파일을 선택하세요. 원래 일반·샌드박스 모드와 슬롯으로 복원됩니다. 같은 슬롯의 기존 진행은 백업 후 대체됩니다. 다른 게임 창은 먼저 닫으세요.</p><input id="save-file" type="file" accept=".json,application/json"><button id="save-check" onclick="checkSave()">파일 확인</button><p id="save-info" role="status"></p><label id="save-confirm-label" hidden><input id="save-confirm" type="checkbox"> 위 파일로 해당 모드의 저장을 대체합니다. 샌드박스인 경우 아래 차이 안내도 확인했습니다.</label><button id="save-import" hidden onclick="doImport()">확인한 세이브 불러오기</button><p>웹사이트 진행과 자동 동기화되지 않습니다. 온라인 연결·PvP는 오프라인에서 사용할 수 없습니다.</p></section><script>
let checkedSave=null;
const input=document.getElementById('save-file'),info=document.getElementById('save-info'),apply=document.getElementById('save-import'),check=document.getElementById('save-check'),confirmBox=document.getElementById('save-confirm');
function resetSave(){checkedSave=null;apply.hidden=true;document.getElementById('save-confirm-label').hidden=true;confirmBox.checked=false;info.textContent='';}
input.onchange=resetSave;
async function uploadSave(path){const f=input.files[0];if(!f)throw Error('세이브파일을 선택하세요.');if(f.size>32*1024*1024)throw Error('세이브파일은 최대 32MB입니다.');const r=await fetch(path,{method:'POST',headers:{'Content-Type':'application/json'},body:f});const result=await r.json();if(!r.ok)throw Error(result.error||'불러오기에 실패했습니다.');return result;}
async function checkSave(){resetSave();check.disabled=true;input.disabled=true;try{const p=await uploadSave('/__portable/save/inspect');checkedSave=p;info.textContent=p.title+' · '+(p.mode==='sandbox'?'샌드박스':'일반')+(p.slot?' · 슬롯 '+p.slot:'')+' · 저장 '+new Date(p.savedAt).toLocaleString();document.getElementById('save-confirm-label').hidden=false;apply.hidden=false;if(p.mode==='sandbox')document.getElementById('notice').hidden=false;}catch(e){info.textContent=e.message;}finally{check.disabled=false;input.disabled=false;}}
async function doImport(){if(!checkedSave||!confirmBox.checked){info.textContent='덮어쓰기 확인에 체크하세요.';return;}apply.disabled=true;input.disabled=true;check.disabled=true;try{const p=await uploadSave('/__portable/save/import');info.textContent='불러오기를 완료했습니다. '+(p.mode==='sandbox'?'개발자 샌드박스':'일반 플레이')+' 시작 / 이어하기를 누르세요.';apply.hidden=true;document.getElementById('save-confirm-label').hidden=true;checkedSave=null;}catch(e){info.textContent=e.message;}finally{apply.disabled=false;input.disabled=false;check.disabled=false;}}
</script>`;
