import {z} from 'zod';
import type {Game} from './game.ts';

export const backupProofSchema=z.object({id:z.string().min(8).max(80),createdAt:z.number().nonnegative()}).nullable().default(null);
export const backupRecordSchema=z.object({id:z.string().min(8).max(80),hash:z.string().length(64),createdAt:z.number().nonnegative()});
const sandboxProtected=['sandboxResourcesGranted','seed','raidWeek','raidAttempts','raidEntries','raidDamage','lastRaid','raidSettlements','occupations','occupationCooldowns','invasionHostilities','occupationRewards','lastSiege','antarcticCharter','antarcticQuestDone','reparationFunds','lastDividendCycle','dividendEligibleAt','pendingDividends','pendingDividendBatches','pendingDividendMigrationAt','royalRewards','royalInvestmentCredits','automaticInvestments','invested','nationalInvestments','investmentClocks','investmentTurnover','weeklyResetVersion','markets','innVisitors','constructions','shipNames','knownPorts','researchedPorts','openedOverseas','overseasContracts','exploredCells','mapReportedCells','mapReportCount','mapReportHistory','nationality','reputations','repLog','protectionEnabled','protectionUsed','protectionResetAt','workRepDay'] as const;
export function restorePayload(current:Game,raw:Record<string,unknown>){const value={...raw,sandbox:current.sandbox};if(current.sandbox)for(const key of sandboxProtected)(value as any)[key]=structuredClone(current[key]);return value;}
export const BACKUP_LIMIT=50;
function ordered(value:unknown):unknown{
 if(Array.isArray(value))return value.map(ordered);
 if(value&&typeof value==='object')return Object.fromEntries(Object.entries(value).filter(([,v])=>v!==undefined).sort(([a],[b])=>a<b?-1:a>b?1:0).map(([k,v])=>[k,ordered(v)]));
 return value;
}
export async function backupHash(raw:Record<string,unknown>){
 const {saveControl:_control,backupProof:_proof,cargoNavigation:_navigation,...snapshot}=raw;
 const bytes=new TextEncoder().encode(JSON.stringify(ordered(snapshot)));
 const hash=await crypto.subtle.digest('SHA-256',bytes);
 return Array.from(new Uint8Array(hash),x=>x.toString(16).padStart(2,'0')).join('');
}
export async function certifyBackup(s:Game,now:number){
 const proof={id:crypto.randomUUID(),createdAt:now},hash=await backupHash(s);
 s.backupProof=proof;
 s.saveControl.backups=[...s.saveControl.backups,{...proof,hash}].slice(-BACKUP_LIMIT);
}
export async function verifyBackup(current:Game,raw:unknown){
 if(!raw||typeof raw!=='object')throw Error('올바른 백업 파일을 선택하세요.');
 const value=raw as Record<string,any>,id=value.backupProof?.id;
 const record=current.saveControl.backups.find(x=>x.id===id);
 if(!record||record.hash!==await backupHash(value))throw Error('이 기기에서 확인한 백업이 아니거나 내용이 변경되었습니다. 새 백업은 저장 관리에서 생성하세요. 이전 형식의 파일은 샌드박스에서 확인할 수 있습니다.');
}
/** Keep only monotonic limits. Never merge money, vessels, orders or investments. */
export function preserveRestoreLimits(restored:Game,current:Game){
 restored.saveControl=current.saveControl;
 restored.pendingDividendMigrationAt=current.pendingDividendMigrationAt??restored.pendingDividendMigrationAt;
 restored.requisition=current.requisition;
 restored.occupationRewardWeeks={...restored.occupationRewardWeeks};
 for(const [port,week] of Object.entries(current.occupationRewardWeeks))restored.occupationRewardWeeks[port]=Math.max(restored.occupationRewardWeeks[port]??-1,week);
 restored.conquestEconomyVersion=current.conquestEconomyVersion;
 restored.nationalityChangedAt=Math.max(restored.nationalityChangedAt??0,current.nationalityChangedAt??0);
 restored.lastWorkAt=Math.max(restored.lastWorkAt??0,current.lastWorkAt??0);
 restored.lastGuildAt=Math.max(restored.lastGuildAt,current.lastGuildAt);
 restored.lastEdictAt=Math.max(restored.lastEdictAt,current.lastEdictAt);
 // A paid effect belongs to the snapshot. Only its reuse clock survives a rollback.
 for(const [kind,until] of Object.entries(current.royalRewards.cooldowns))restored.royalRewards.cooldowns[kind]=Math.max(restored.royalRewards.cooldowns[kind]||0,until);
 for(const [nation,until] of Object.entries(current.royalRewards.guaranteeTargets))restored.royalRewards.guaranteeTargets[nation]=Math.max(restored.royalRewards.guaranteeTargets[nation]||0,until);
 restored.royalRewards.guaranteeAt=Math.max(restored.royalRewards.guaranteeAt,current.royalRewards.guaranteeAt);
 restored.royalRewards.protectionUntil=Math.max(restored.royalRewards.protectionUntil,current.royalRewards.protectionUntil);
 if(restored.raidWeek===current.raidWeek){restored.raidAttempts=Math.max(restored.raidAttempts,current.raidAttempts);restored.raidEntries=current.raidEntries;}
 if(restored.royalRewards.week===current.royalRewards.week){
  for(const [kind,count] of Object.entries(current.royalRewards.issued))restored.royalRewards.issued[kind]=Math.max(restored.royalRewards.issued[kind]||0,count);
 }
 restored.royalRewards.voucherWeek=Math.max(restored.royalRewards.voucherWeek,current.royalRewards.voucherWeek);
 for(const key of ['remote','tariff','permit'] as const){const old=restored.royalRewards[key],live=current.royalRewards[key];if(old){if(!live||old.until!==live.until)restored.royalRewards[key]=null;else old.remaining=Math.min(old.remaining,live.remaining);}}
 if(current.sandbox){
  // The experimental namespace keeps its established non-rewindable activity ledgers.
  for(const key of sandboxProtected)(restored as any)[key]=structuredClone(current[key]);
 }
 restored.ownerRepair=current.ownerRepair;restored.ownerSupport27=current.ownerSupport27;
 return restored;
}
