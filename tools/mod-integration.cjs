const fs=require('node:fs'),{ModStore}=require('../launcher-desktop/app/mods.cjs');
const {zipOf,sampleMod}=require('../launcher-desktop/tests/mod-fixtures.cjs');
const game='touchline-manager',club=require('../games/touchline-manager/public/data/football.json').leagues[0].teams[1].id;
const path='/tmp/testclub.zip';
fs.writeFileSync(path,zipOf(sampleMod({club}).files))
const folder=fs.mkdtempSync('/tmp/desktop-');
const store=new ModStore(folder)
store.importZip(game,path);store.setEnabled(game,'sample-mod-fc',true)
const config=require('../games/touchline-manager/portable/config.json');
const ready=new ModStore(folder).prepare(game,{version:config.releaseTag,config});
fs.copyFileSync(ready.file,'/tmp/desktop.json')
