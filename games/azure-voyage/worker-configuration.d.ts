/* Minimal Worker binding types used by this game. */
interface D1Meta { changes?: number; last_row_id?: number; duration?: number; [key: string]: unknown }
interface D1Result<T = unknown> { results: T[]; success: boolean; meta: D1Meta; error?: string }
interface D1ExecResult { count: number; duration: number }
interface D1PreparedStatement {
  bind(...values: unknown[]): D1PreparedStatement;
  first<T = unknown>(column?: string): Promise<T | null>;
  run<T = unknown>(): Promise<D1Result<T>>;
  all<T = unknown>(): Promise<D1Result<T>>;
  raw<T = unknown[]>(): Promise<T[]>;
}
interface D1Database {
  prepare(query: string): D1PreparedStatement;
  batch<T = unknown>(statements: D1PreparedStatement[]): Promise<D1Result<T>[]>;
  exec(query: string): Promise<D1ExecResult>;
}
interface Fetcher { fetch(input: RequestInfo | URL, init?: RequestInit): Promise<Response> }
interface Env { DB: D1Database; ASSETS?: Fetcher; [key: string]: unknown }
declare namespace Cloudflare { interface Env { DB: D1Database; ASSETS?: Fetcher; [key: string]: unknown } }
declare module 'cloudflare:workers' { export const env: Cloudflare.Env; }
