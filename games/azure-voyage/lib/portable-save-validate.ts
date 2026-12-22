import {schema} from './game';
import {splitSave,assertRule} from './ruler-record';
export function validatePortableState(state:unknown){
 const raw=state as Record<string,unknown>;
 const {main,ruler}=splitSave(raw&&typeof raw==='object'?raw:{});
 const parsed=schema.parse(main);assertRule(parsed,'main');
 if(raw?.rulerRecord===undefined||raw.rulerRecord===null)return;
 if(!parsed.sandbox||!ruler)throw Error('국가 통치 기록은 샌드박스에서만 이용할 수 있습니다.');
 assertRule(schema.parse(ruler),'ruler');
}
