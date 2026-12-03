import {headers} from 'next/headers';
import {env} from 'cloudflare:workers';
import {identifyAccount} from './access-policy.ts';
// These identity headers are supplied by the Sites authentication dispatcher.
// Never accept account or role information from a request body or query string.
export async function currentIdentity(){
 const h=await headers();
 return identifyAccount(h.get('x-lucid-player-id'),h.get('x-lucid-player-email'),(env as unknown as Record<string,string>).AZURE_DEVELOPER_EMAIL);
}
