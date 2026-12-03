'use strict';
// The public launcher has no accounts: one local profile per device.
const {Archive}=require('./saves.cjs');
class Profiles {
  constructor(base,legacy,moduleRoot){this.base=base;this.legacy=legacy;this.moduleRoot=moduleRoot;}
  archive(){return new Archive(this.base,this.legacy,this.moduleRoot);}
}
module.exports={Profiles};
