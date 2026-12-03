import {serviceCost} from './nations.ts';
import {portNation} from './nations.ts';
import type {Game} from './game.ts';
export const toolIds=['chart','medicine','telescope'] as const;
export function toolCatalog(s:Game){const pirate=portNation(s.port,s)==='해적';return [
{id:'chart',name:pirate?'해적 정밀 해도':'정밀 해도',desc:pirate?'속도 +31.6% · 지식 +3':'선박 기준 속도 약 15.8% 증가',cost:pirate?2800:1400},
{id:'medicine',name:pirate?'해적 구급 상자':'구급 상자',desc:pirate?'내구도 최대 +100 · 사기 +10 · 선박 자재비에 따라 여러 개 사용':'내구도 최대 +50 · 선박 자재비에 따라 여러 개 사용',cost:pirate?1200:600},
{id:'telescope',name:pirate?'해적 망원경':'망원경',desc:pirate?'탐사력 +10 · 식량 소모 −4 · 지식 +5':'탐사력 +5 · 식량 소모 −2',cost:pirate?3600:1800}
].map(x=>({...x,cost:serviceCost(s,x.cost),pirate,held:x.id!=='medicine'&&(pirate?s.pirateTools:s.tools).includes(x.id as typeof toolIds[number])}));}
