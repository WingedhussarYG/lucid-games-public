'use strict';
const {contextBridge,ipcRenderer}=require('electron');
function call(action,name,bytes){return ipcRenderer.sendSync('lucid:rts-storage',action,name,bytes);}
contextBridge.exposeInMainWorld('lucidRTSStorage',{
 read:name=>call('read',name),write:(name,bytes)=>call('write',name,new Uint8Array(bytes)),
 list:()=>call('list'),listAll:()=>call('listAll'),remove:name=>call('remove',name),
});
