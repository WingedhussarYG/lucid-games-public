import ts from 'typescript';
import {readdirSync,readFileSync,writeFileSync} from 'node:fs';
import path from 'node:path';
import {fileURLToPath} from 'node:url';
const root=fileURLToPath(new URL('..',import.meta.url));
export function uiMessageSources(){
 const keys=new Map();
 const add=(text,file,explicit=false)=>{if((!/[가-힣]/.test(text)&&!explicit)||text.length>1800)return;const locations=keys.get(text)||[];if(!locations.includes(file))locations.push(file);keys.set(text,locations);};
 function walk(dir){for(const item of readdirSync(path.join(root,dir),{withFileTypes:true})){
  const file=path.join(dir,item.name);if(file==='lib/ui-i18n'||file==='components/ui')continue;if(item.isDirectory()){walk(file);continue;}if(!/\.tsx?$/.test(file))continue;
  const source=ts.createSourceFile(file,readFileSync(path.join(root,file),'utf8'),ts.ScriptTarget.Latest,true,file.endsWith('tsx')?ts.ScriptKind.TSX:ts.ScriptKind.TS);
  function visit(n){
   if(ts.isStringLiteral(n)||ts.isNoSubstitutionTemplateLiteral(n)){
    // Delimited name registries are data, not sentences.
    const split=ts.isPropertyAccessExpression(n.parent)&&n.parent.name.text==='split'?n.parent.parent:undefined;
    if(split&&ts.isCallExpression(split)&&split.arguments[0]&&ts.isStringLiteral(split.arguments[0]))for(const part of n.text.split(split.arguments[0].text))add(part,file);else add(n.text,file,ts.isCallExpression(n.parent)&&['uiText','uiMessage','uiFormat','t','m','f'].includes(n.parent.expression.getText(source))&&/[A-Za-z]/.test(n.text));
   }else if(ts.isTemplateExpression(n)){let value=n.head.text;n.templateSpans.forEach((span,i)=>value+=`{${i}}`+span.literal.text);add(value,file);
   }else if(ts.isBinaryExpression(n)&&n.operatorToken.kind===ts.SyntaxKind.PlusToken&&!(ts.isBinaryExpression(n.parent)&&n.parent.operatorToken.kind===ts.SyntaxKind.PlusToken)){let count=0;const flatten=x=>ts.isStringLiteral(x)||ts.isNoSubstitutionTemplateLiteral(x)?x.text:ts.isBinaryExpression(x)&&x.operatorToken.kind===ts.SyntaxKind.PlusToken?flatten(x.left)+flatten(x.right):`{${count++}}`;add(flatten(n),file);
   }else if(ts.isJsxText(n)){add(n.text.replace(/\s+/g,' ').trim(),file);}
   ts.forEachChild(n,visit);
  }visit(source);
 }}
 for(const dir of ['app','components','lib'])walk(dir);
 // User-visible flag labels live in JSON, outside the TypeScript AST inventory.
 const flagFile='lib/historical-flags.json';
 for(const flag of Object.values(JSON.parse(readFileSync(path.join(root,flagFile),'utf8'))))add(flag.labelKo,flagFile);
 return Object.fromEntries([...keys].sort(([a],[b])=>a.localeCompare(b,'ko')));
}
if(process.argv[1]===fileURLToPath(import.meta.url)){const data=uiMessageSources();writeFileSync(path.join(root,'lib/ui-i18n/source-messages.json'),JSON.stringify(data,null,2)+'\n');console.log(`${Object.keys(data).length} Korean source messages`);}
