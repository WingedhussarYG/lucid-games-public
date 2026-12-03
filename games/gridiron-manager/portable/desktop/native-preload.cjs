'use strict';
const {contextBridge,ipcRenderer}=require('electron');
let drain=async()=>{};
contextBridge.exposeInMainWorld('lucidDesktop',{onBeforeClose(callback){if(typeof callback==='function')drain=callback;}});
ipcRenderer.on('lucid:prepare-close',async(_event,nonce)=>{
 try{await drain();ipcRenderer.send('lucid:close-ready',{nonce,ok:true});}
 catch(error){ipcRenderer.send('lucid:close-ready',{nonce,ok:false,error:String(error?.message||error)});}
});
