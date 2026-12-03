'use strict';
const {contextBridge,ipcRenderer}=require('electron');
const actions=['language','state','refresh','download','play','export','import','wiki','website'];
const api=Object.fromEntries(actions.map(name=>[name,(...args)=>ipcRenderer.invoke('launcher:'+name,...args)]));
api.onChanged=fn=>ipcRenderer.on('launcher:changed',()=>fn());
api.onProgress=fn=>ipcRenderer.on('launcher:progress',(_e,status)=>fn(status));
contextBridge.exposeInMainWorld('launcher',api);
