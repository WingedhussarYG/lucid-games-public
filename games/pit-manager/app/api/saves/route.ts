import {designSchema} from '@/lib/team-design';
import {teamCountrySchema} from '@/lib/team-nationality';
import {z} from 'zod';
import {json,readJson,slotNumber,withSaveAccount} from '@/lib/save-api';
import {createGame} from '@/lib/game';
import {SaveError} from '@/lib/save-store';
export const dynamic='force-dynamic';
const options=z.object({founding:designSchema.optional(),foundingCountry:teamCountrySchema.optional(),manager:z.string().max(30),team:z.string().max(40),mode:z.enum(['manager','owner']),sandbox:z.boolean().optional(),wealth:z.number().int().min(1).max(5).optional(),style:z.string().max(50).optional()}).strict();
export async function GET(request:Request){return withSaveAccount(request,async(store,user)=>json({slots:await store.list(user.userId),account:{displayName:user.displayName,isDeveloper:user.isDeveloper},limit:5}));}
export async function POST(request:Request){return withSaveAccount(request,async(store,user)=>{const raw=await readJson(request,150000);let o;try{o=options.parse(raw);}catch{throw new SaveError(400,'커리어 생성 정보를 확인하세요.');}const chosen=new URL(request.url).searchParams.get('slot');try{const game=createGame(o);const slot=await store.create(user.userId,game,chosen===null?undefined:slotNumber(chosen));return json({slot,game},201);}catch(e){if(e instanceof SaveError)throw e;throw new SaveError(400,(e as Error).message);}});}
