import {z} from 'zod';
import {portId} from './world.ts';
import type {Game} from './game.ts';
export const OWNER_REPAIR_VERSION=13;
export const accountRepairFields={
 starterSelectionPending:z.boolean().default(false),
 ownerRepair:z.object({version:z.literal(13),at:z.number().nonnegative(),refunded:z.number().nonnegative(),previousAdmiral:z.number().nullable(),previousNationality:z.string()}).nullable().default(null),
};

// Called only after the API authenticates the configured developer identity.
// The marker is protected from backup restoration, so this cannot pay twice.
export function repairOwnerSelections(s:Game,now:number){
 if(s.ownerRepair?.version===OWNER_REPAIR_VERSION)return false;
 const previousAdmiral=s.admiral,previousNationality=s.nationality,starter=s.ownedAdmirals[0];
 let refunded=0;
 if(!s.sandbox){
  const amsterdam=portId('암스테르담');refunded=s.invested[amsterdam]??0;
  const cash=Math.min(refunded,1e9-s.gold),deposit=refunded-cash;
  if(deposit>1e9-s.bank)throw Error('투자 회수금을 보관할 금액 한도가 부족합니다.');
  s.gold+=cash;s.bank+=deposit;
  for(const ledger of [s.invested,s.investments,s.nationalInvestments,s.investmentClocks,s.dividendDays])delete ledger[amsterdam];
  s.investmentTurnover=Math.max(0,s.investmentTurnover-refunded);
 }
 s.admiral=null;s.ownedAdmirals=s.ownedAdmirals.filter(id=>id!==starter);
 s.nationality='독립';s.nationalityChangedAt=null;s.nationalityStartGranted=false;
 s.starterSelectionPending=true;s.edict=null;s.voyage=null;s.battle=null;s.exploration=null;
 s.ownerRepair={version:OWNER_REPAIR_VERSION,at:now,refunded,previousAdmiral,previousNationality};
 s.log=[`${s.day}일 · 요청하신 스타팅 제독·국적 선택을 초기화했습니다.${s.sandbox?'':` 암스테르담 투자 ${refunded.toLocaleString()} D 전액 회수.`} 제독과 국적을 다시 선택하세요.`,...s.log].slice(0,40);
 return true;
}
