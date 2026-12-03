import {mkdirSync,readFileSync,writeFileSync} from 'node:fs';
import {join} from 'node:path';
import ts from 'typescript';
// Legacy engine tests compile a fixed list of top-level modules. Include the
// small server-side name catalogue without loading the full UI translator.
export function compileLocales(directory){
 mkdirSync(join(directory,'i18n'),{recursive:true});
 for(const name of ['galaxy-data','map-view','surface','surface-rules','surface-globe','surface-rebellion','ai-invasions','public-renames']){
  const source=readFileSync(new URL(`../lib/${name}.ts`,import.meta.url),'utf8');
  writeFileSync(join(directory,name+'.mjs'),ts.transpileModule(source,{compilerOptions:{target:ts.ScriptTarget.ES2022,module:ts.ModuleKind.ES2022}}).outputText.replace(/from ['"]\.\/([\w/-]+)['"]/g,"from './$1.mjs'"));
 }
 for(const name of ['locales','nation-names']){
  const source=readFileSync(new URL(`../lib/i18n/${name}.ts`,import.meta.url),'utf8');
  const code=ts.transpileModule(source,{compilerOptions:{target:ts.ScriptTarget.ES2022,module:ts.ModuleKind.ES2022}}).outputText.replace(/from ['"]\.\/([\w-]+)['"]/g,"from './$1.mjs'");
  writeFileSync(join(directory,'i18n',name+'.mjs'),code);
 }
}
