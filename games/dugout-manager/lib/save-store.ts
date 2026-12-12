import {normalizeStoredProtection} from './forty-man';
import {storageRetry} from './storage-retry';
import {CAREER_OBJECT_META,careerObjectKey,packCareerObject,readCareerObject} from './career-object';
import type { Game } from './game';
import { careerOf, nationName } from './career';
import type { CloudSlot, SaveSummary } from './cloud-types';

export class SaveError extends Error {
  status: number;
  constructor(status: number, message: string) { super(message); this.status = status; }
}
type Row = { owner_id: string; slot: number; revision: string; object_key: string; summary: string; created_at: string; updated_at: string; match_json?: string | null };
function metadata(row: Row): CloudSlot {
  return { ...JSON.parse(row.summary), slot: row.slot, revision: row.revision, createdAt: row.created_at, savedAt: row.updated_at };
}
function summarize(g: Game): SaveSummary {
  const team = g.teams.find(t => t.id === g.teamId)!;
  const c=careerOf(g);const description=c.clubJob?team.name:c.nationalJob?nationName(c.nationalJob)+' 국가대표':'미취임';
  return { title: g.title, manager: g.manager, teamId: g.teamId, teamName: description, mode: c.mode, sandbox: c.sandbox, nationalName: c.nationalJob?nationName(c.nationalJob):null, clubJob:c.clubJob,
    leagueName: g.leagues.find(l => l.id === team.league)!.name, year: g.year,
    day: g.day, round: g.round, matchMinute: g.match?.inning ?? null };
}

// The caller supplies the authenticated server identity, never an owner from JSON.
// Slot allocation and revision comparisons each happen in one atomic SQL statement.
export class SaveStore {
  db: D1Database; bucket: R2Bucket;
  constructor(db: D1Database, bucket: R2Bucket) { this.db = db; this.bucket = bucket; }
  async list(owner: string): Promise<CloudSlot[]> {
    const rows = await storageRetry('list',()=>this.db.prepare('SELECT * FROM career_saves WHERE owner_id = ? ORDER BY slot').bind(owner).all<Row>());
    return rows.results.map(metadata);
  }
  private async row(owner: string, slot: number) {
    const row = await storageRetry('read-revision',()=>this.db.prepare('SELECT * FROM career_saves WHERE owner_id = ? AND slot = ?').bind(owner, slot).first<Row>());
    if (!row) throw new SaveError(404, '저장된 슬롯이 없습니다.');
    return row;
  }
  async load(owner: string, slot: number): Promise<{ slot: CloudSlot; game: Game }> {
    // Retry once if an update replaces an object between the row and object reads.
    for (let attempt = 0; attempt < 2; attempt++) {
      const row = await this.row(owner, slot);
      const game = await storageRetry('read-career',async()=>{const object=await this.bucket.get(row.object_key);return object?await readCareerObject<Game>(object):null;});
      if (game) { if(row.match_json)game.match=JSON.parse(row.match_json); return { slot: metadata(row), game:normalizeStoredProtection(game) }; }
    }
    throw new SaveError(503, '저장 데이터를 불러오지 못했습니다. 잠시 후 다시 시도하세요.');
  }
  private async upload(game: Game, operation?:string) {
    const revision = operation||crypto.randomUUID();
    // Retried/concurrent operations share a revision, never a mutable object key.
    const key = careerObjectKey();
    const data=await packCareerObject(JSON.stringify(game));await storageRetry('write-career',()=>this.bucket.put(key,data,CAREER_OBJECT_META));
    return { revision, key, summary: JSON.stringify(summarize(game)), now: new Date().toISOString() };
  }
  private async cleanup(key: string) {
    // Cleanup failure must not turn a committed save into a reported failure.
    try { await this.bucket.delete(key); } catch { console.warn('Obsolete career object cleanup failed.'); }
  }
  async create(owner: string, game: Game, preferredSlot?: number): Promise<CloudSlot> {
    if (preferredSlot !== undefined && (!Number.isInteger(preferredSlot) || preferredSlot < 1 || preferredSlot > 5)) throw new SaveError(400, '슬롯 번호는 1~5입니다.');
    const uploaded = await this.upload(game);
    // No count-then-insert race: allocation is atomic, and the schema also caps slots.
    const row = await this.db.prepare(`INSERT INTO career_saves
      (owner_id, slot, revision, object_key, summary, created_at, updated_at)
      SELECT ?, candidate, ?, ?, ?, ?, ? FROM
        (SELECT 1 AS candidate UNION ALL SELECT 2 UNION ALL SELECT 3 UNION ALL SELECT 4 UNION ALL SELECT 5)
      WHERE NOT EXISTS (SELECT 1 FROM career_saves WHERE owner_id = ? AND slot = candidate)
      AND (? IS NULL OR candidate = ?)
      ORDER BY candidate LIMIT 1 RETURNING *`)
      .bind(owner, uploaded.revision, uploaded.key, uploaded.summary, uploaded.now, uploaded.now, owner, preferredSlot ?? null, preferredSlot ?? null).first<Row>();
    if (!row) { await this.cleanup(uploaded.key); throw new SaveError(409, preferredSlot ? '선택한 슬롯이 이미 사용 중입니다. 목록을 새로고침하세요.' : '최대 5개 슬롯을 사용할 수 있습니다. 슬롯을 비운 후 다시 시도하세요.'); }
    // On uncertain database errors, retain the object: the database may have committed.
    return metadata(row);
  }
  async update(owner: string, slot: number, revision: string, game: Game, operation?:string): Promise<CloudSlot> {
    return (await this.updateResult(owner,slot,revision,game,operation)).slot;
  }
  async updateResult(owner: string, slot: number, revision: string, game: Game, operation?:string): Promise<{slot:CloudSlot;replayed:boolean}> {
    const old = await this.row(owner, slot);
    if(operation&&old.revision===operation)return {slot:metadata(old),replayed:true};
    if (old.revision !== revision) throw new SaveError(409, '다른 창이나 기기에서 이 슬롯이 변경되었습니다.');
    const uploaded = await this.upload(game,operation);
    const row = await storageRetry('commit-career',()=>this.db.prepare(`UPDATE career_saves SET revision = ?, object_key = ?, summary = ?, updated_at = ?, match_json = NULL
      WHERE owner_id = ? AND slot = ? AND revision = ? RETURNING *`)
      .bind(uploaded.revision, uploaded.key, uploaded.summary, uploaded.now, owner, slot, revision).first<Row>());
    if (!row) { const current=await this.row(owner,slot);if(current.object_key!==uploaded.key)await this.cleanup(uploaded.key);if(operation&&current.revision===operation)return {slot:metadata(current),replayed:true}; throw new SaveError(409, '다른 창이나 기기에서 이 슬롯이 변경되었습니다.'); }
    await this.cleanup(old.object_key);
    return {slot:metadata(row),replayed:false};
  }

  // A live command changes only the match. Commit its small snapshot atomically
  // beside the revision instead of rewriting the multi-megabyte career in R2.
  async updateMatch(owner:string,slot:number,revision:string,game:Game,operation:string):Promise<{slot:CloudSlot;match:Game['match']}>{
    const row=await storageRetry('commit-match',()=>this.db.prepare(`UPDATE career_saves SET revision=?, match_json=?, summary=?, updated_at=?
      WHERE owner_id=? AND slot=? AND revision=? RETURNING *`)
      .bind(operation,JSON.stringify(game.match),JSON.stringify(summarize(game)),new Date().toISOString(),owner,slot,revision).first<Row>());
    if(row)return {slot:metadata(row),match:JSON.parse(row.match_json!)};
    const current=await this.row(owner,slot);if(current.revision===operation)return {slot:metadata(current),match:JSON.parse(current.match_json!)};
    throw new SaveError(409,'다른 창이나 기기에서 이 슬롯이 변경되었습니다.');
  }

  async empireResult(owner: string, id: string): Promise<string | null> {
    const row = await this.db.prepare('SELECT packet FROM empire_receipts WHERE id=? AND owner=?').bind(id, owner).first<{packet:string}>();
    return row?.packet ?? null;
  }
  async rememberEmpire(owner: string, id: string, packet: string): Promise<string> {
    await this.db.prepare('INSERT OR IGNORE INTO empire_receipts(id,owner,packet) VALUES(?,?,?)').bind(id,owner,packet).run();
    const result=await this.empireResult(owner,id);if(!result)throw new SaveError(409,'이미 처리된 다른 저장 프로필의 요청입니다.');return result;
  }
  async updateEmpire(owner:string,slot:number,revision:string,game:Game,id:string,sign:(meta:CloudSlot)=>Promise<string>):Promise<string>{
    const prior=await this.empireResult(owner,id);if(prior)return prior;
    const old=await this.row(owner,slot);if(old.revision!==revision)throw new SaveError(409,'원본 저장이 변경되었습니다. 스포츠 엠파이어에서 저장 갱신 후 다시 지원하세요.');
    const uploaded=await this.upload(game);
    const meta=metadata({...old,revision:uploaded.revision,object_key:uploaded.key,summary:uploaded.summary,updated_at:uploaded.now});
    const packet=await sign(meta);
    const results=await this.db.batch([
      this.db.prepare('UPDATE career_saves SET revision=?,object_key=?,summary=?,updated_at=?,match_json=NULL WHERE owner_id=? AND slot=? AND revision=? AND NOT EXISTS(SELECT 1 FROM empire_receipts WHERE id=?) RETURNING *').bind(uploaded.revision,uploaded.key,uploaded.summary,uploaded.now,owner,slot,revision,id),
      this.db.prepare('INSERT INTO empire_receipts(id,owner,packet) SELECT ?,?,? WHERE EXISTS(SELECT 1 FROM career_saves WHERE owner_id=? AND slot=? AND revision=?)').bind(id,owner,packet,owner,slot,uploaded.revision)
    ]);
    if(!results[0].results.length){await this.cleanup(uploaded.key);const result=await this.empireResult(owner,id);if(result)return result;throw new SaveError(409,'원본 저장이 변경되었습니다. 저장 갱신 후 다시 지원하세요.');}
    await this.cleanup(old.object_key);return packet;
  }
  async remove(owner: string, slot: number, revision: string) {
    const row = await this.db.prepare('DELETE FROM career_saves WHERE owner_id = ? AND slot = ? AND revision = ? RETURNING *')
      .bind(owner, slot, revision).first<Row>();
    if (!row) throw new SaveError(409, '슬롯이 변경되었거나 이미 삭제되었습니다. 목록을 새로고침하세요.');
    await this.cleanup(row.object_key);
  }
}
