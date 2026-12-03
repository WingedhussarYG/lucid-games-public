export type ImportMode = 'player' | 'sandbox';
export type ImportRequest = { id: string; mode: ImportMode; state: unknown; expectedRevision: string | null };
export class ImportError extends Error {
  constructor(public status: number, public code: string) { super(code); }
}
export function requireUser<T>(who: T | undefined | null): T {
  if (!who) throw new ImportError(401, 'LOGIN_REQUIRED');
  return who;
}
export function slotNumber(id: string) {
  if (!/^[1-5]$/.test(id)) throw new ImportError(400, 'INVALID_SLOT');
  return Number(id);
}
export function modeId(id: string): ImportMode {
  if (id !== 'sandbox' && id !== 'player') throw new ImportError(400, 'INVALID_MODE');
  return id;
}
export function checkMode(mode: ImportMode, sandbox: boolean, developer: boolean) {
  if (mode !== (sandbox ? 'sandbox' : 'player')) throw new ImportError(400, 'MODE_MISMATCH');
  // The account owner can restore either personal mode. Stored IDs are derived server-side.
}
export function checkState(raw: unknown): Record<string, any> {
  if (!raw || typeof raw !== 'object' || Array.isArray(raw)) throw new ImportError(400, 'INVALID_SAVE');
  return raw as Record<string, any>;
}
export function checkRevision(actual: string | null, expected: string | null) {
  if (actual !== expected) throw new ImportError(409, 'SAVE_CHANGED');
}
export function valid<T>(fn: () => T): T {
  try { return fn(); } catch { throw new ImportError(422, 'INVALID_SAVE'); }
}
export async function commit(stmt: D1PreparedStatement) {
  const result = await stmt.run();
  if (result.meta.changes !== 1) throw new ImportError(409, 'SAVE_CHANGED');
}
