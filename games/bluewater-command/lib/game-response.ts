/** Infrastructure errors may be HTML or empty. Never expose a browser's JSON
 * SyntaxError (notably WebKit's "expected pattern") as the save result. */
export async function readGameResponse(response:Response){
 const text=await response.text();let data:any;
 try{data=JSON.parse(text);}catch{throw new Error('서버 응답을 받지 못했습니다. 저장된 전투는 유지됩니다. 잠시 후 다시 시도하십시오.');}
 if(!response.ok)throw new Error(typeof data?.error==='string'?data.error:'요청을 처리하지 못했습니다. 다시 시도하십시오.');
 if(!data||typeof data!=='object')throw new Error('계정 정보를 불러오지 못했습니다. 다시 시도하십시오.');
 return data;
}
