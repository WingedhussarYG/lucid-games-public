import {getPlayerUser} from '@/app/player-identity';
// Downloads use the signed-in account, independently of developer/gameplay permissions.
export const portableAccount=getPlayerUser;
export function crossSiteDownload(request:Request){const origin=request.headers.get('origin');return request.headers.get('sec-fetch-site')==='cross-site'||!!origin&&origin!==new URL(request.url).origin;}
