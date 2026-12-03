import {z} from 'zod';
import {backupRecordSchema} from './verified-backup.ts';

// Written only by the authenticated API. Clock ticks may advance the storage
// revision without invalidating an action; another player's-tab action may not.
export const saveControlSchema=z.object({
 backups:z.array(backupRecordSchema).max(50).default([]),
 lastActionRevision:z.number().int().nonnegative(),
 resetRevision:z.number().int().nonnegative(),
 receipts:z.array(z.object({id:z.string().max(80),fingerprint:z.string().max(64),type:z.string().max(60),message:z.string().max(200)})).max(24),
}).default({lastActionRevision:0,resetRevision:0,receipts:[],backups:[]});
export type SaveControl=z.infer<typeof saveControlSchema>;
export type ActionReceipt=SaveControl['receipts'][number];

export async function actionFingerprint(action:unknown,state?:unknown){
 const bytes=new TextEncoder().encode(JSON.stringify({action,state}));
 const hash=await crypto.subtle.digest('SHA-256',bytes);
 return Array.from(new Uint8Array(hash),n=>n.toString(16).padStart(2,'0')).join('');
}
