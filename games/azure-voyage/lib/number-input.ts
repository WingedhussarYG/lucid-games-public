export function groupedInteger(raw:string){
 const digits=raw.normalize('NFKC').replace(/\D/g,'').replace(/^0+(?=\d)/,'').slice(0,15);
 return digits.replace(/\B(?=(\d{3})+(?!\d))/g,',');
}
export function integerCaret(text:string,digitsBefore:number){
 if(digitsBefore<=0)return 0;
 let seen=0;
 for(let i=0;i<text.length;i++)if(/\d/.test(text[i])&&++seen>=digitsBefore)return i+1;
 return text.length;
}
