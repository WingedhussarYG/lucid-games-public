// Save-mode checks with no server bindings, so the simulation store and tests can use them without the Workers runtime.
import {seedBusiness} from './club-business';
import type { Game } from './game';
import { SaveError } from './save-store';
export function requireCareerAccess(g:Game,isDeveloper:boolean){
 if(g.career?.sandbox !== undefined && typeof g.career.sandbox !== 'boolean')throw new SaveError(400,'올바르지 않은 커리어 모드입니다.');
}
export function requireSameCareerMode(old:Game,next:Game){
 if((old.career?.mode||'manager')!=='owner'&&JSON.stringify(seedBusiness(old).business?.links||[])!==JSON.stringify(next.business?.links||[]))throw new SaveError(403,'제휴 계약 변경은 구단주 권한이 필요합니다.');
 if(!!old.career?.sandbox!==!!next.career?.sandbox||(old.career?.mode||'manager')!==(next.career?.mode||'manager'))throw new SaveError(400,'커리어 모드는 생성 후 변경할 수 없습니다. 새 슬롯에서 시작하세요.');
}
