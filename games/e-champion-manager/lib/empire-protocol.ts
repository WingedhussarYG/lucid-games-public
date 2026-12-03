import registry from './public-bridge.json';
const publicOrigins:Record<string,string>=registry.origins;
import {PUBLIC_KEYS} from './empire-keys';
export const EMPIRE_ORIGIN=publicOrigins['sports-empire']??'';
export const GAMES=[{id:'touchline-manager',name:'터치라인 매니저',sport:'축구',code:'FB',color:'#c4e384',currency:'EUR'},{id:'dugout-manager',name:'더그아웃 매니저',sport:'야구',code:'BB',color:'#82badd',currency:'USD'},{id:'gridiron-manager',name:'그리드아이언 매니저',sport:'미식축구',code:'AF',color:'#c19ada',currency:'USD'},{id:'pit-manager',name:'피트 매니저',sport:'레이싱',code:'GP',color:'#e99987',currency:'USD'},{id:'e-champion-manager',name:'e-챔피언 매니저',sport:'이스포츠',code:'ES',color:'#b9de74',currency:'USD'}] as const;
export const originFor=(game:string)=>{if(!GAMES.some(g=>g.id===game))throw Error('지원하지 않는 게임입니다.');return publicOrigins[game]??'';};
export type ClubSnapshot={founded?:boolean;distributable?:number;affiliates?:{teamId:string;name:string;league:string;ownership:'holding'|'subsidiary'|'consortium';share:number}[];sourceOwner:string;slot:number;revision:string;name:string;teamId:string;day:string;league:string;budget:number;currency:string;facilities:Record<string,number>;sandbox:boolean;mode:'owner';savedAt:string};
export type BridgeRequest={iss:'sports-empire';aud:string;id:string;owner:string;account:string;runId?:string;kind:'link'|'refresh'|'invest'|'dividend';slot?:number;sourceOwner?:string;revision?:string;teamId?:string;amount?:number;exp:number};
export type BridgeReceipt={iss:string;aud:'sports-empire';id:string;owner:string;account:string;kind:BridgeRequest['kind'];outcome:'applied'|'rejected';snapshot?:ClubSnapshot;error?:string;amount?:number;at:string};
const enc=new TextEncoder();
function b64(bytes:Uint8Array){let s='';for(const b of bytes)s+=String.fromCharCode(b);return btoa(s).replace(/\+/g,'-').replace(/\//g,'_').replace(/=+$/,'');}
function unb64(s:string){return Uint8Array.from(atob(s.replace(/-/g,'+').replace(/_/g,'/')),c=>c.charCodeAt(0));}
export async function accountFingerprint(email:string|null|undefined){if(!email)throw Error('저장 프로필을 확인할 수 없습니다. 게임을 다시 실행하세요.');return b64(new Uint8Array(await crypto.subtle.digest('SHA-256',enc.encode('sports-empire-v1:'+email.trim().toLowerCase()))));}
export async function signPacket(payload:BridgeRequest|BridgeReceipt,keyJson:string){if(!keyJson)throw Error('게임 연결을 준비 중입니다.');const key=await crypto.subtle.importKey('jwk',JSON.parse(keyJson),{name:'ECDSA',namedCurve:'P-256'},false,['sign']);const body=b64(enc.encode(JSON.stringify(payload)));const sig=await crypto.subtle.sign({name:'ECDSA',hash:'SHA-256'},key,enc.encode(body));return body+'.'+b64(new Uint8Array(sig));}
export async function verifyPacket<T extends {iss:string;aud:string}>(packet:unknown,issuer:string,audience:string):Promise<T>{
 if(typeof packet!=='string'||packet.length>20000)throw Error('연결 서명이 올바르지 않습니다.');const parts=packet.split('.');if(parts.length!==2||!PUBLIC_KEYS[issuer])throw Error('연결 서명을 확인할 수 없습니다.');
 const key=await crypto.subtle.importKey('jwk',PUBLIC_KEYS[issuer],{name:'ECDSA',namedCurve:'P-256'},false,['verify']);if(!await crypto.subtle.verify({name:'ECDSA',hash:'SHA-256'},key,unb64(parts[1]),enc.encode(parts[0])))throw Error('연결 서명이 일치하지 않습니다.');
 const p=JSON.parse(new TextDecoder().decode(unb64(parts[0]))) as T;if(p.iss!==issuer||p.aud!==audience)throw Error('연결 대상이 일치하지 않습니다.');return p;
}
