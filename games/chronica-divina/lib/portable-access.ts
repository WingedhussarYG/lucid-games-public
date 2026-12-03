import {getPlayer} from '@/app/player-identity';
// Downloads use the local player, independently of developer/gameplay permissions.
export const portableAccount=getPlayer;
export function crossSiteDownload(request:Request){const origin=request.headers.get('origin');return request.headers.get('sec-fetch-site')==='cross-site'||!!origin&&origin!==new URL(request.url).origin;}
