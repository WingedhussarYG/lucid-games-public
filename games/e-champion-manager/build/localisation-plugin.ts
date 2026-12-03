import ts from 'typescript';
import type {Plugin} from 'vite';
export function gameLocalisation():Plugin{return {name:'game-localisation',enforce:'pre',transform(code,id){
 if(code.includes('LocalisedElement as __LocalisedElement'))return null;
 const file=id.split('?')[0].replace(/\\/g,'/');
 const clientPage=/\/app\/.*\.tsx$/.test(file)&&/^\s*["']use client["']/.test(code);
 if((!/\/components\/.*\.tsx$/.test(file)&&!clientPage)||/\/language-provider\.tsx$/.test(file)||/\/node_modules\//.test(file))return null;
 const ast=ts.createSourceFile(file,code,ts.ScriptTarget.Latest,true,ts.ScriptKind.TSX),edits:Array<{start:number;end:number;text:string}>=[];
 let changed=false,protect=false,dialogs=false;
 const add=(start:number,end:number,text:string)=>edits.push({start,end,text});
 const presentation=new Set(['Button','Input','Textarea','SelectValue','SelectItem','SelectTrigger','DialogTitle','DialogDescription','SheetTitle','SheetDescription','TabsTrigger','TableHead','TableCell','SidebarGroupLabel','Label','Badge','Empty','EmptyState','Panel','Stat','Summary','Pick','Choice','CareerPick','TooltipContent','DropdownMenuItem','AccordionTrigger','AccordionContent','AlertTitle','AlertDescription','CardTitle','CardDescription','Comp']);
 const host=(tag:string)=>(/^[a-z]/.test(tag)&&!tag.includes('.'))||presentation.has(tag);
 const identityFields=new Set(['name','teamName','companyName','managerName','ownerName','stadiumName','displayName','short','initials','stadium','owner','manager','handle']);
 const uiCollections=/\b(?:STYLES|OWNER_STYLES|FACILITIES|FACILITY_TYPES|PROJECTS|TECHNOLOGIES|SPONSORS|SPONSOR_KINDS|ALLIANCE_TYPES|CAMPAIGN_TYPES|ACQUISITION_FORMS|COMMODITIES|STAFF_JOBS|NATIONS|COUNTRIES|REGIONS|CORPORATE_PERSONALITIES|CORPORATE_REGIONS|CORPORATE_NATIONS|CORPORATE_SECTORS|ROLE_INFO|ROLES|STAGES|FORMATS|SOURCES)\b/;
 function isUiLabel(value:ts.Expression):boolean{
  if(uiCollections.test(value.getText(ast)))return true;
  if(!ts.isPropertyAccessExpression(value)||!ts.isIdentifier(value.expression))return false;
  const variable=value.expression.text;
  for(let n:ts.Node|undefined=value.parent;n;n=n.parent)if(ts.isArrowFunction(n)&&n.parameters.some(p=>new RegExp('\\b'+variable+'\\b').test(p.name.getText(ast)))){
   const call=n.parent;return ts.isCallExpression(call)&&ts.isPropertyAccessExpression(call.expression)&&call.expression.name.text==='map'&&uiCollections.test(call.expression.expression.getText(ast));
  }
  return false;
 }
 function isIdentity(value:ts.Expression):boolean{
  if(isUiLabel(value))return false;
  if(ts.isIdentifier(value))return ['teamName','companyName','managerName','ownerName','stadiumName','displayName','clubName','playerName','driverName'].includes(value.text);
  if(ts.isPropertyAccessExpression(value))return identityFields.has(value.name.text);
  if(ts.isElementAccessExpression(value)&&ts.isStringLiteral(value.argumentExpression))return identityFields.has(value.argumentExpression.text);
  if(ts.isParenthesizedExpression(value))return isIdentity(value.expression);
  if(ts.isBinaryExpression(value)&&[ts.SyntaxKind.BarBarToken,ts.SyntaxKind.QuestionQuestionToken].includes(value.operatorToken.kind))return isIdentity(value.left);
  if(ts.isCallExpression(value)&&ts.isIdentifier(value.expression))return ['teamName','playerName','driverName','personName','clubName'].includes(value.expression.text);
  return false;
 }
 function isHandle(value:ts.Expression):boolean{
  if(ts.isPropertyAccessExpression(value))return value.name.text==='handle';
  if(ts.isElementAccessExpression(value)&&ts.isStringLiteral(value.argumentExpression))return value.argumentExpression.text==='handle';
  if(ts.isParenthesizedExpression(value))return isHandle(value.expression);
  if(ts.isBinaryExpression(value)&&[ts.SyntaxKind.BarBarToken,ts.SyntaxKind.QuestionQuestionToken].includes(value.operatorToken.kind))return isHandle(value.left);
  return false;
 }
 function visit(node:ts.Node){
  if(ts.isFunctionDeclaration(node)&&node.name&&/^[A-Z]/.test(node.name.text)&&node.body&&/localiseText|currentLocale|toLowerCase/.test(node.body.getText(ast))){add(node.body.getStart(ast)+1,node.body.getStart(ast)+1,'__useLanguage();');changed=true;}
  if(ts.isJsxOpeningFragment(node)){add(node.getStart(ast),node.end,'<__LocalisedFragment>');changed=true;}
  else if(ts.isJsxClosingFragment(node)){add(node.getStart(ast),node.end,'</__LocalisedFragment>');changed=true;}
  if(ts.isJsxAttribute(node)&&['title','placeholder','aria-label','aria-description','alt','label','description','emptyText','loadingText'].includes(node.name.getText(ast))&&node.initializer){
   const owner=node.parent.parent;
   if((ts.isJsxOpeningElement(owner)||ts.isJsxSelfClosingElement(owner))&&!host(owner.tagName.getText(ast))){
    const value=node.initializer;
    if(ts.isStringLiteral(value)){add(value.getStart(ast),value.end,`{__localiseText(${JSON.stringify(value.text)})}`);dialogs=true;}
    else if(ts.isJsxExpression(value)&&value.expression){add(value.getStart(ast),value.end,`{__localiseText(${value.expression.getText(ast)})}`);dialogs=true;}
   }
  }
  if(ts.isJsxOpeningElement(node)||ts.isJsxSelfClosingElement(node)){
   const tag=node.tagName.getText(ast);if(host(tag)){add(node.tagName.getStart(ast),node.tagName.end,`__LocalisedElement as=${presentation.has(tag)?'{'+tag+'}':JSON.stringify(tag)}`);changed=true;}
  }else if(ts.isJsxClosingElement(node)){
   const tag=node.tagName.getText(ast);if(host(tag))add(node.tagName.getStart(ast),node.tagName.end,'__LocalisedElement');
  }
  // Identity fields are literal user/domain data, even when they match a UI label.
  if(ts.isJsxExpression(node)&&node.expression&&!(ts.isJsxAttribute(node.parent))){
   const value=node.expression;if(isIdentity(value)){
    const literalFallback=ts.isBinaryExpression(value)&&(ts.isStringLiteral(value.right)||ts.isNoSubstitutionTemplateLiteral(value.right));
    const expression=literalFallback?`${value.left.getText(ast)} ${value.operatorToken.getText(ast)} __localiseText(${value.right.getText(ast)})`:value.getText(ast);
    add(node.getStart(ast),node.end,`<__ProtectedText value={${expression}}${isHandle(value)?' handle':''}/>`);protect=true;return;
   }
  }
  if(ts.isCallExpression(node)&&ts.isPropertyAccessExpression(node.expression)&&node.expression.name.text==='toLowerCase'&&/\.(?:name|handle|managerName|ownerName)\b/.test(node.expression.expression.getText(ast))){
   const value=node.expression.expression;add(value.getStart(ast),value.getStart(ast),'__searchableText(');add(value.end,value.end,')');changed=true;
  }
  if(ts.isCallExpression(node)&&node.arguments.length){const call=node.expression.getText(ast);if(/^(?:(?:window\.)?(?:alert|confirm|prompt)|toast(?:\.(?:success|error|warning|info|message))?)$/.test(call)){const arg=node.arguments[0];add(arg.getStart(ast),arg.getStart(ast),'__localiseText(');add(arg.end,arg.end,')');dialogs=true;}}
  ts.forEachChild(node,visit);
 }visit(ast);
 if(!changed&&!protect&&!dialogs)return null;
 edits.sort((a,b)=>b.start-a.start||b.end-a.end);for(const edit of edits)code=code.slice(0,edit.start)+edit.text+code.slice(edit.end);
 const imp=`\nimport {LocalisedElement as __LocalisedElement,ProtectedText as __ProtectedText,localiseText as __localiseText,LocalisedFragment as __LocalisedFragment,useLanguage as __useLanguage,searchableText as __searchableText} from '@/components/language-provider';\n`;
 const directive=code.match(/^\s*["']use client["'];?/);const at=directive?directive[0].length:0;code=code.slice(0,at)+imp+code.slice(at);
 return {code,map:null};
}};}
