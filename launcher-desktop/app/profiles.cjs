'use strict';
// The public launcher has no accounts: one local profile per device.
const {Archive}=require('./saves.cjs');
class Profiles {
  constructor(base,legacy,moduleRoot,mods=null){this.base=base;this.legacy=legacy;this.moduleRoot=moduleRoot;this.mods=mods;}
  archive(){return new Archive(this.base,this.legacy,this.moduleRoot,this.mods);}
}
module.exports={Profiles};
