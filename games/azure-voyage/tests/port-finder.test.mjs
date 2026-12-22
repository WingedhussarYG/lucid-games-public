import test,{after} from 'node:test';
import assert from 'node:assert/strict';
import {fileURLToPath} from 'node:url';
import {createServer} from 'vite';
import {ports} from '../lib/world.ts';
import {strategyLabels} from '../components/game/strategy-labels.ts';

const root=fileURLToPath(new URL('../',import.meta.url));
const vite=await createServer({appType:'custom',cacheDir:root+'node_modules/.vite-port-finder',configFile:false,root,resolve:{alias:{'@':root}},server:{middlewareMode:true,hmr:false}});
after(()=>vite.close());
const {matchesUiSearch}=await vite.ssrLoadModule('/lib/ui-i18n/translate.ts');
const find=(text,locale)=>ports.filter(p=>!p.retired&&matchesUiSearch(text,[p.name,p.modernName,p.historicalName,p.alias],locale)).map(p=>p.name);
test('a port is found by typed name in each language, also while a syllable is unfinished',()=>{
 for(const text of ['마닐라','마닐','마니'])assert.ok(find(text,'ko-KR').includes('마닐라'),text);
 for(const locale of ['en-GB','es-ES','de-DE','fr-FR'])assert.ok(find('manil',locale).includes('마닐라'),locale);
 assert.ok(find('マニラ','ja-JP').includes('마닐라'));assert.ok(find('马尼拉','zh-CN').includes('마닐라'));
 assert.deepEqual(find('없는항구','ko-KR'),[]);
});
test('search notes exist in every game language',()=>{
 for(const locale of ['ko-KR','en-GB','es-ES','ja-JP','zh-CN','de-DE','fr-FR'])for(const key of ['findOwn','findVisit','findNone'])assert.ok(strategyLabels(locale)(key));
});
