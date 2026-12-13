import assert from 'node:assert/strict';
import {translate} from '../lib/i18n/translate';
import {locales} from '../lib/i18n/locales';
import {localiseNationName} from '../lib/i18n/nation-names';
const cases={'뱅상 디토마소':'Vancsang Detomatho','엘다 연합':'Eltha Union','엘다 유산 연합':'Eltha Heritage Union','이세벨':'Jezebel','세위카를':'Seo’yi’kaar','란 에브':'Lahn Ev','데카르':'Dekar','카리우스 섭정':'Regent Carius','카빌라 군체':'Kavila Hive','집행 전단':'Legion of Enforcement','카파시아 왕국':'Kingdom of Capasia','자유의 아들들':'Sons of Freedom','벨로키아 왕국':'Kingdom of Bellokia'};
for(const [key,name] of Object.entries(cases)){
 for(const locale of locales){
 assert.equal(translate(key,locale),locale==='ko'?key:name);
 assert.equal(translate(key,locale,0,new Set([key])),key);
 }
}
for(const locale of locales.slice(1))assert.equal(localiseNationName('집행 전단',locale),'Legion of Enforcement');
console.log('PASS: canonical names in seven locales and literal custom names');
