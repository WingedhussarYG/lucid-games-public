import {env} from 'cloudflare:workers';
export async function GET(){return Response.json({googleClientId:(env as unknown as Record<string,string>).GOOGLE_CLIENT_ID||''});}
