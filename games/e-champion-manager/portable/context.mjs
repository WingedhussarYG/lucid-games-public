// Only included in the desktop build. Production never imports this adapter.
export const env = new Proxy({}, {get: (_,key) => globalThis.__portableContext.getStore()?.env[key]});
export async function headers(){return globalThis.__portableContext.getStore().headers;}
export async function cookies(){const h=await headers();const values=new Map((h.get('cookie')||'').split(';').map(x=>x.trim().split('=')));return {get:key=>values.has(key)?{name:key,value:decodeURIComponent(values.get(key))}:undefined};}
export function redirect(url){throw Object.assign(new Error('Redirect'),{portableRedirect:url});}
export function notFound(){throw Object.assign(new Error('Not found'),{status:404});}
export function after(fn){Promise.resolve().then(fn).catch(console.error);}
