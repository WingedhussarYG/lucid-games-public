type RequestHeaders = {get:(name:string)=>string|null};
export type CampaignIdentity = {primary:string;emailKey:string|null};

// These headers are supplied by Sites dispatch after its access/sign-in checks.
// Production workspace requests currently include authenticated email without
// the documented user ID. Never accept an identity from a body, URL or cookie.
export async function campaignIdentity(headers:RequestHeaders):Promise<CampaignIdentity|null>{
 const userId=headers.get('x-lucid-player-id')?.trim();
 const email=headers.get('x-lucid-player-email')?.trim().toLowerCase();
 let emailKey:string|null=null;
 if(email&&email.length<=254&&/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email)){
  const digest=await crypto.subtle.digest('SHA-256',new TextEncoder().encode(email));
  emailKey='workspace-email:v1:'+Array.from(new Uint8Array(digest),x=>x.toString(16).padStart(2,'0')).join('');
 }
 if(userId&&userId.length<=256)return {primary:userId,emailKey};
 return emailKey?{primary:emailKey,emailKey}:null;
}

// Keep the existing save if dispatch begins providing IDs after an email-only
// session. Both aliases come from the same authenticated server request.
export async function existingCampaignKey(identity:CampaignIdentity,exists:(key:string)=>Promise<boolean>){
 if(await exists(identity.primary))return identity.primary;
 if(identity.emailKey&&identity.emailKey!==identity.primary&&await exists(identity.emailKey))return identity.emailKey;
 return identity.primary;
}
