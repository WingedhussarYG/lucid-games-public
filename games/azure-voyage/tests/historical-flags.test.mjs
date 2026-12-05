// Historical national flags: every flag file exists, carries its credit (author, licence, source page) and a translated label.
import test from 'node:test';
import assert from 'node:assert/strict';
import {existsSync,readFileSync} from 'node:fs';
import {fileURLToPath} from 'node:url';
import flags from '../lib/historical-flags.json' with {type:'json'};
import catalog from '../lib/ui-i18n/catalog.json' with {type:'json'};

const publicFile=path=>fileURLToPath(new URL('../public'+path,import.meta.url));

test('the eleven historical flags are present with their credits',()=>{
 assert.deepEqual(Object.keys(flags),['베네치아','프랑스','스페인','포르투갈','잉글랜드','네덜란드','오스만','중국','조선','일본','해적']);
 for(const [nation,f] of Object.entries(flags)){
  assert.ok(existsSync(publicFile(f.file)),f.file);
  for(const field of ['labelKo','author','license','licenseUrl','sourcePage'])assert.ok(f[field]?.trim(),`${nation}.${field}`);
  assert.match(f.sourcePage,/^https:\/\/commons\.wikimedia\.org\//,nation);
  assert.match(f.licenseUrl,/^https:\/\/creativecommons\.org\//,nation);
  if(/^CC BY-SA/.test(f.license))assert.match(f.licenseUrl,/\/licenses\/by-sa\//,nation);
  for(let i=0;i<6;i++){const t=catalog[f.labelKo]?.[i];assert.ok(t&&!/[가-힣]/.test(t),`${f.labelKo} [${i}]`);}
  assert.ok(catalog[nation],nation);
 }
 assert.equal(existsSync(publicFile('/images/public-pennants')),false);
});

test('the diplomacy screen shows each flag with its author, licence and source link',()=>{
 const src=readFileSync(fileURLToPath(new URL('../components/game/nation-flag.tsx',import.meta.url)),'utf8');
 for(const part of ['f.sourcePage','f.author','f.licenseUrl','f.license','f.labelKo'])assert.ok(src.includes(part),part);
 for(const text of ['역사 깃발·상징기 자료',' · 원본 그대로 사용'])assert.ok(catalog[text],text);
});
