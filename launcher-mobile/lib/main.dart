import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';
import 'package:file_picker/file_picker.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:webview_flutter/webview_flutter.dart';
import 'common.dart';
import 'modules.dart';
import 'host.dart';
import 'language.dart';
import 'mods.dart';

final launcherMode=ValueNotifier<ThemeMode>(ThemeMode.dark);
void main(){
 WidgetsFlutterBinding.ensureInitialized();
 ThemeData palette(Brightness b)=>ThemeData(useMaterial3:true,colorScheme:ColorScheme.fromSeed(seedColor:const Color(0xff0b6b6b),brightness:b),fontFamily:'Lucid Noto Sans',fontFamilyFallback:const ['Lucid Noto Sans SC']);
 runApp(ValueListenableBuilder<ThemeMode>(valueListenable:launcherMode,builder:(context,mode,child)=>MaterialApp(title:'Lucid Games Public',theme:palette(Brightness.light),darkTheme:palette(Brightness.dark),themeMode:mode,home:const Home())));
}
class Home extends StatefulWidget{const Home({super.key});@override State<Home> createState()=>HomeState();}
class HomeState extends State<Home>{
 Directory? root;Map<String,Map<String,dynamic>> online={};String? error,busy;double? progress;
 Map<String,int> modCounts={};
 ModStore get modStore=>ModStore(root!);
 void countMods(){if(root==null)return;final counts=<String,int>{};for(final id in modGames){try{final n=modStore.list(id,installed(root!,id)).where((r)=>r.enabled&&r.valid&&r.compatible).length;if(n>0)counts[id]=n;}catch(_){}}if(mounted)setState(()=>modCounts=counts);}
 @override void initState(){super.initState();load();}
 static const hints=MethodChannel('games.lucidpublic.launcher/language');
 Future<void> load() async {
  final r=await appRoot();
  if(!mounted)return;
  readLanguage(r);
  try{if(readJson(childFile(r,'appearance.json'))['light']==true)launcherMode.value=ThemeMode.light;}catch(_){}
  void receive(String? value){if(value!=null && languages.containsKey(value)&&mounted){setState(()=>preference=value);saveLanguage(r);}}
  hints.setMethodCallHandler((call) async {if(call.method=='language')receive(call.arguments as String?);});
  try{
   downloadedLanguage=await hints.invokeMethod<String>('downloadLanguage')??'';
   receive(await hints.invokeMethod<String>('initial'));
  }on MissingPluginException {}
  if(!mounted)return;
  setState(()=>root=r);
  countMods();
  await refresh();
 }
 Future<void> refresh() async {
  try {
   final list=await catalog().timeout(const Duration(seconds:25));
   if(!mounted)return;
   setState((){online={for(final game in list) game['id'] as String:game};error=null;});
  }catch(_){
   if(mounted)setState((){online={};error=tr('카탈로그에 연결할 수 없습니다. 이미 받은 게임은 오프라인으로 실행할 수 있습니다.');});
  }
 }
 Directory get profileRoot=>root!;
 Directory current(){
  final f=childFile(profileRoot,'selected.json'),s=f.existsSync()?readJson(f)['generation']:'initial';
  if(s is! String||!safeVersion(s))throw FormatException('Invalid profile');
  return Directory('${profileRoot.path}/profiles/$s')..createSync(recursive:true);
 }
 Map<String,dynamic> pending(Directory d){final f=childFile(d,'pending.json');return f.existsSync()?readJson(f):{};}
 void info(String msg){if(mounted)ScaffoldMessenger.of(context).showSnackBar(SnackBar(content:Text(msg)));}
 Future<bool> ask(String title,String msg)async=>await showDialog<bool>(context:context,builder:(c)=>AlertDialog(title:Text(title),content:Text(msg),actions:[TextButton(onPressed:()=>Navigator.pop(c,false),child:Text(tr('취소'))),FilledButton(onPressed:()=>Navigator.pop(c,true),child:Text(tr('계속')))]))??false;
 Future<void> action(String label,Future<void> Function() fn)async{
  if(busy!=null||root==null)return;setState(()=>busy=label);
  try{await fn();}catch(e){info(e.toString());}finally{if(mounted)setState((){busy=null;progress=null;});}
 }
 Future<Map<String,dynamic>> runHost(String id,String mode,Directory base,{Map<String,dynamic>? job})async{
  final module=installed(root!,id);if(module==null)throw StateError(tr('먼저 게임을 다운로드하세요.'));
  final h=await GameHost.start(module,Directory('${base.path}/$id/$mode'),id,mode);h.transferJob=job;
  // enabled mods are checked again now; transfer jobs (import/export) never get them
  if(job==null){try{final prepared=modStore.prepare(id,module);h.mods=prepared?.manifest;h.modAssets=prepared?.assets??{};}catch(e){info(e.toString());}}
  try{
   if(!mounted)throw StateError('Launcher closed');
   final result=await Navigator.of(context).push<Map<String,dynamic>>(MaterialPageRoute(builder:(_)=>GameScreen(h)));
   if(job!=null&&(result==null||result.containsKey('error')))throw StateError(result?['error']??tr('저장 파일 처리 중단'));
   return result??{};
  }finally{await h.close();}
 }
 Future<void> applyGame(Directory dir,String id,Map<String,dynamic> entry)async{
  final records=entry['saves'];if(records is! List||records.length>10)throw FormatException('Invalid game archive');
  for(final mode in ['player','sandbox']){
   final part=records.where((x)=>x['payload']?['mode']==mode).toList();
   if(part.isNotEmpty)await runHost(id,mode,dir,job:{'action':'import','saves':part});
   if(records.any((x)=>!['player','sandbox'].contains(x['payload']?['mode'])))throw FormatException('Invalid save mode');
  }
 }
 Future<void> copyTree(Directory src,Directory dest)async{
  await dest.create(recursive:true);await for(final f in src.list(followLinks:false)){
   final name=f.uri.pathSegments.where((x)=>x.isNotEmpty).last,child='${dest.path}/$name';
   if(f is Directory){await copyTree(f,Directory(child));}else if(f is File){await f.copy(child);}else{throw StateError('Unsupported save file');}
  }
 }
 Future<void> merge(Map<String,dynamic> entries,{List<Map<String,dynamic>> alternatives=const []})async{
  final old=current(),gen=nonce(),staging=Directory('${profileRoot.path}/profiles/$gen');
  try{
   await copyTree(old,staging);final queued=pending(staging);
   for(final e in entries.entries){
    if(!mobileGames.containsKey(e.key)&&!desktopGames.containsKey(e.key))throw FormatException('Unknown game');
    final record=e.value as Map<String,dynamic>;
    if(mobileGames.containsKey(e.key)){
     final previous=(queued[e.key]?['saves']??[]) as List, incoming=record['saves'];
     if(incoming is! List||incoming.length>10)throw FormatException('Invalid game archive');
     final ids=<String>{};
     for(final value in incoming){
      final payload=value['payload'];
      if(payload is! Map || payload['game']!=e.key || !['player','sandbox'].contains(payload['mode']))throw FormatException('Invalid save metadata');
      if(!ids.add("${payload['mode']}/${payload['slot']??''}"))throw FormatException('Duplicate slot');
     }
     final keyed={for(final value in [...previous,...incoming])"${value['payload']['mode']}/${value['payload']['slot']??''}":value};
     final merged={'saves':keyed.values.toList()};
     if(installed(root!,e.key)!=null){
      await applyGame(staging,e.key,merged);queued.remove(e.key);
     }else{
      queued[e.key]=merged;
     }
    }else{queued[e.key]={'files':{...?queued[e.key]?['files'],...(record['files'] as Map)}};}
   }
   if(alternatives.isNotEmpty){
    final existing=recoveryEntries(staging);
    for(final item in alternatives){
     if(!existing.any((v)=>v['game']==item['game']&&v['profile']==item['profile']&&jsonEncode(v['data'])==jsonEncode(item['data'])))existing.add(item);
    }
    writeJson(childFile(staging,'recovered.json'),{'entries':existing});
   }
   writeJson(childFile(staging,'pending.json'),queued);writeJson(childFile(profileRoot,'selected.json'),{'generation':gen});
   final dirs=staging.parent.listSync().whereType<Directory>().where((d)=>d.path!=old.path&&d.path!=staging.path);
   for(final d in dirs){try{await d.delete(recursive:true);}catch(_){}}
  }catch(_){if(staging.existsSync())await staging.delete(recursive:true);rethrow;}
 }
 List<Map<String,dynamic>> recoveryEntries(Directory dir){
  final file=childFile(dir,'recovered.json');
  if(!file.existsSync())return [];
  return (readJson(file)['entries'] as List).cast<Map<String,dynamic>>().toList();
 }
 List<Map<String,dynamic>> parseAlternatives(dynamic value){
  if(value==null)return [];
  if(value is! List)throw FormatException(tr('이전 기록 목록이 잘못되었습니다.'));
  final entries=value.cast<Map<String,dynamic>>();
  for(final item in entries){
   final id=item['game'],data=item['data'];
   if((!mobileGames.containsKey(id)&&!desktopGames.containsKey(id))||data is! Map<String,dynamic>||item['profile'] is! String)throw FormatException(tr('이전 기록 형식이 잘못되었습니다.'));
   if(mobileGames.containsKey(id)?data['saves'] is! List:data['files'] is! Map)throw FormatException(tr('이전 세이브 형식이 잘못되었습니다.'));
  }
  return entries.toList(growable:true);
 }
 Future<void> restore()async{
  final picked=await FilePicker.platform.pickFiles(type:FileType.any);if(picked==null)return;
  final path=picked.files.single.path;if(path==null)throw StateError(tr('선택한 파일을 열 수 없습니다.'));
  final f=File(path);if(f.lengthSync()>512*1024*1024)throw FormatException(tr('512 MB 제한'));
  var env=readJson(f);Map<String,dynamic>? previous;
  if(env['edition']!='public'&&migrationKey('format',env['format'])==previousFormat&&env['version']==1&&env['games'] is Map){
   previous=await convertPrevious((env['games'] as Map).cast<String,dynamic>());
   if((previous['games'] as Map).isEmpty)throw FormatException('${tr('변환하지 못함')}: ${(previous['failed'] as List).join(' / ')}');
   env={'format':'lucid-public-save','edition':'public','version':1,'games':previous['games']};
  }
  if(env['edition']!='public'||env['format']!='lucid-public-save'||env['version']!=1||env['games'] is! Map)throw FormatException(tr('지원하지 않는 통합 세이브입니다.'));
  final alternatives=parseAlternatives(env['recovered']);
  var games=(env['games'] as Map).cast<String,dynamic>();
  if(alternatives.isNotEmpty){
   if(!mounted)return;
   final choice=await showDialog<int>(context:context,builder:(c)=>SimpleDialog(title:Text(tr('복원할 진행 선택')),children:[
    SimpleDialogOption(onPressed:()=>Navigator.pop(c,-1),child:Text(tr('현재 연결된 모든 게임'))),
    for(var i=0;i<alternatives.length;i++)SimpleDialogOption(onPressed:()=>Navigator.pop(c,i),child:Text(gameName(alternatives[i]['game'])+' · '+tr('이전 기록')+' ${i+1}')),
   ]));
   if(choice==null)return;
   if(choice>=0){
    final item=alternatives[choice];
    for(final entry in games.entries){
     alternatives.add({'game':entry.key,'profile':'imported-active','data':entry.value});
    }
    games={item['game'] as String:item['data']};
   }
  }
  if(!await ask(tr('통합 세이브 불러오기'),tr('파일에 포함된 슬롯을 복원합니다. 기존 슬롯과 겹치면 불러온 진행 기록을 사용합니다.')))return;
  await merge(games,alternatives:alternatives);
  if(previous==null){info(tr('불러왔습니다.'));return;}
  final failed=previous['failed'] as List;
  info(tr('이전 버전 세이브를 공개판으로 변환했습니다: 게임 {n}개, 버린 항목 {m}개.').replaceAll('{n}','${games.length}').replaceAll('{m}','${previous['dropped']}')+(failed.isEmpty?'':' · ${tr('변환하지 못함')}: ${failed.join(' / ')}'));
 }
 // A unified file from the previous (private) edition: each installed game converts its own slots in its transfer
 // frame (job action 'convert', see assets/runtime/saves.mjs); the result is an ordinary public file.
 Future<Map<String,dynamic>> convertPrevious(Map<String,dynamic> games)async{
  final out=<String,dynamic>{},failed=<String>[];var dropped=0;
  for(final e in games.entries){
   final id=previousGames[migrationKey('game',e.key)]??e.key,entry=e.value;
   if(!mobileGames.containsKey(id)&&!desktopGames.containsKey(id))continue;
   if(desktopGames.containsKey(id)){failed.add('${gameName(id)}: ${tr('PC 또는 웹사이트에서 변환하세요')}');continue;}
   try{
    final records=entry is Map?entry['saves']:null;if(records is! List||records.isEmpty||records.length>10)throw FormatException('Invalid game archive');
    final saves=[];
    for(final mode in ['player','sandbox']){
     final part=records.where((x)=>x is Map&&x['payload'] is Map&&x['payload']['mode']==mode).toList();
     if(part.isEmpty)continue;
     final r=await runHost(id,mode,current(),job:{'action':'convert','origin':'private-v1','saves':part});
     saves.addAll(r['saves'] as List);final d=r['dropped'];if(d is int&&d>0)dropped+=d;
    }
    out[id]={'saves':saves};
   }catch(err){
    final text=err is StateError?err.message:err.toString();
    failed.add('${gameName(id)}: ${text.endsWith('NO_MIGRATION')?tr('이 게임의 현재 판은 이전 버전 세이브 변환을 아직 지원하지 않습니다'):text}');
   }
  }
  return {'games':out,'failed':failed,'dropped':dropped};
 }
 Future<void> backup()async{
  final dir=current(),entries=pending(dir);
  for(final id in mobileGames.keys){
   if(installed(root!,id)==null)continue;final saved=<dynamic>[];
   for(final mode in ['player','sandbox']){
    if(!childFile(dir,'$id/$mode/saves.sqlite').existsSync())continue;
    final row=await runHost(id,mode,dir,job:{'action':'export'});saved.addAll(row['saves'] as List);
   }
   final queued=(entries[id]?['saves']??[]) as List;
   final combined={for(final e in [...saved,...queued])"${e['payload']['mode']}/${e['payload']['slot']??''}":e};
   if(combined.isNotEmpty)entries[id]={'saves':combined.values.toList()};
  }
  final data=utf8.encode(jsonEncode({'format':'lucid-public-save','edition':'public','version':1,'exportedAt':DateTime.now().toUtc().toIso8601String(),'games':entries,if(recoveryEntries(dir).isNotEmpty)'recovered':recoveryEntries(dir),if(modStore.enabledAll().isNotEmpty)'mods':modStore.enabledAll()}));
  if(data.length>512*1024*1024)throw FormatException(tr('512 MB 제한'));
  await FilePicker.platform.saveFile(dialogTitle:tr('통합 세이브 내보내기'),fileName:'Lucid-Public-Saves-${DateTime.now().toUtc().toIso8601String().substring(0,10)}.lpsave.json',bytes:Uint8List.fromList(data));
 }
 Future<void> play(String id,String mode)async{
  final q=pending(current());if(q.containsKey(id))await merge({id:q[id]});
  await runHost(id,mode,current());
 }
 Future<void> choosePlay(String id)async{
  final mode=await showDialog<String>(context:context,builder:(c)=>SimpleDialog(title:Text(gameName(id)+' · '+tr('플레이 모드')),children:[
   SimpleDialogOption(onPressed:()=>Navigator.pop(c,'player'),child:Text(tr('일반 모드'))),
   SimpleDialogOption(onPressed:()=>Navigator.pop(c,'sandbox'),child:Text(tr('샌드박스 모드'))),
  ]));
  if(mode!=null)await play(id,mode);
 }
 Future<void> download(Map<String,dynamic> game)async{
  setState(()=>progress=0);
  await downloadGame(root!,game,progress:(received,total){if(mounted)setState(()=>progress=received/total);});
  info(gameName(game['id'])+' · '+tr('다운로드 완료'));
  countMods();
 }
 Widget gameTile(String id){
  final desktopOnly=!mobileGames.containsKey(id);
  final title=gameName(id);
  final mod=root==null?null:installed(root!,id),game=online[id];
  final saved=mod==null?null:readJson(childFile(mod.parent,'current.json'));
  final ready=mod!=null,canDownload=game!=null&&busy==null&&root!=null;
  return Card(margin:EdgeInsets.zero,child:Padding(padding:const EdgeInsets.all(12),child:Column(crossAxisAlignment:CrossAxisAlignment.start,children:[
   Image.asset('assets/icons/$id.webp',width:58,height:58,errorBuilder:(_,__,___)=>const Icon(Icons.sports_esports,size:48)),
   const SizedBox(height:8),Text(title,style:Theme.of(context).textTheme.titleMedium),
   if(desktopOnly)Text(tr('휴대폰·태블릿에서는 플레이할 수 없습니다. 키보드와 마우스가 있는 데스크톱 컴퓨터에서 플레이하세요.'),style:Theme.of(context).textTheme.bodySmall),
   if(!desktopOnly)Text(ready?tr('기기 저장됨')+' · ${saved?['version']}':game==null?tr('다운로드 연결 필요'):'${((game['bytes'] as int)/1048576).ceil()} MB',style:Theme.of(context).textTheme.bodySmall),
   if(ready&&(modCounts[id]??0)>0)Text('${tr('모드 적용')} · ${modCounts[id]}',style:Theme.of(context).textTheme.bodySmall?.copyWith(color:Theme.of(context).colorScheme.primary,fontWeight:FontWeight.bold)),
   const SizedBox(height:8),
   if(desktopOnly)OutlinedButton(onPressed:null,child:Text(tr('이 기기에서는 플레이 불가')))
   else Wrap(spacing:4,runSpacing:4,children:[
    FilledButton(onPressed:ready?(busy==null?()=>action(title,()=>choosePlay(id)):null):canDownload?()=>action(title,()=>download(game!)):null,child:Text(ready?tr('플레이'):tr('다운로드'))),
    if(ready&&modGames.contains(id))OutlinedButton(onPressed:busy==null?()async{await Navigator.of(context).push(MaterialPageRoute(builder:(_)=>ModsScreen(modStore,id,mod)));countMods();}:null,child:Text(tr('모드'))),
    if(ready&&game!=null&&game['sha256']!=saved?['sha256'])
     IconButton(tooltip:tr('업데이트 다운로드'),icon:const Icon(Icons.system_update_alt),onPressed:canDownload?()=>action(title,()=>download(game)):null),
   ]),
  ])));
 }
 Widget category(String title,List<String> ids){
  return Padding(padding:const EdgeInsets.only(bottom:20),child:Column(crossAxisAlignment:CrossAxisAlignment.start,children:[
   Padding(padding:const EdgeInsets.only(top:12,bottom:10),child:Text(title,style:Theme.of(context).textTheme.titleLarge)),
   LayoutBuilder(builder:(c,constraints){
    final columns=(constraints.maxWidth/168).floor().clamp(1,5).toInt();
    final width=(constraints.maxWidth-10*(columns-1))/columns;
    return Wrap(spacing:10,runSpacing:10,children:[for(final id in ids)SizedBox(width:width,child:gameTile(id))]);
   }),
  ]));
 }
 @override Widget build(BuildContext context){
  return Scaffold(appBar:AppBar(title:const Text('Lucid Games Public'),actions:[IconButton(tooltip:launcherMode.value==ThemeMode.dark?'☀ Light':'☾ Dark',icon:Icon(launcherMode.value==ThemeMode.dark?Icons.light_mode:Icons.dark_mode),onPressed:root==null?null:(){
   final light=launcherMode.value!=ThemeMode.light;
   launcherMode.value=light?ThemeMode.light:ThemeMode.dark;
   try{writeJson(childFile(root!,'appearance.json'),{'light':light});}catch(_){}
  }),PopupMenuButton<String>(tooltip:tr('언어'),icon:const Icon(Icons.language),initialValue:preference,
   itemBuilder:(_)=>[for(final item in {'auto':tr('자동'),...languages}.entries)PopupMenuItem(value:item.key,child:Text(item.value))],
   onSelected:(choice){setState(()=>preference=choice);if(root!=null)saveLanguage(root!);}),IconButton(tooltip:tr('목록 업데이트'),icon:const Icon(Icons.refresh),onPressed:refresh)]),
   body:SafeArea(child:ListView(padding:const EdgeInsets.all(16),children:[
    if(error!=null)Text(error!),if(busy!=null)LinearProgressIndicator(value:progress,semanticsLabel:busy),
    category(tr('스포츠 엠파이어 계열'),['sports-empire','touchline-manager','dugout-manager','court-manager','gridiron-manager','pit-manager','e-champion-manager']),
    category(tr('항해 및 우주개척 계열'),['azure-voyage','chronica-divina','bluewater-command']),
    category(tr('전략 시뮬레이션 계열'),['world-of-realms','colliding-worlds']),
    Wrap(spacing:12,children:[OutlinedButton(onPressed:busy==null?()=>action(tr('세이브 내보내기'),backup):null,child:Text(tr('통합 세이브 내보내기'))),OutlinedButton(onPressed:busy==null?()=>action(tr('세이브 불러오기'),restore):null,child:Text(tr('통합 세이브 불러오기')))])
   ])));
 }
}
class GameScreen extends StatefulWidget{
 final GameHost host;const GameScreen(this.host,{super.key});@override State<GameScreen> createState()=>GameScreenState();
}
class GameScreenState extends State<GameScreen> with WidgetsBindingObserver{
 late final WebViewController controller;bool pop=false,draining=false;
 final drained=Completer<void>();
 @override void initState(){super.initState();WidgetsBinding.instance.addObserver(this);open();}
 @override void dispose(){WidgetsBinding.instance.removeObserver(this);super.dispose();}
 @override void didChangeAppLifecycleState(AppLifecycleState state){if(state==AppLifecycleState.inactive&&widget.host.transferJob==null)controller.runJavaScript('void window.lucidDrain?.()').catchError((_){});}
 Future<void> open()async{
  final h=widget.host;controller=WebViewController();await controller.setJavaScriptMode(JavaScriptMode.unrestricted);
  await controller.addJavaScriptChannel('LucidClose',onMessageReceived:(m){if(!drained.isCompleted){if(m.message=='ok'){drained.complete();}else{drained.completeError(StateError(m.message));}}});
  await controller.setNavigationDelegate(NavigationDelegate(onNavigationRequest:(req){
   final uri=Uri.tryParse(req.url);if(uri==null||!uri.hasAuthority||uri.origin!=h.origin)return NavigationDecision.prevent;
   return ['/start','/play'].contains(uri.path)||!req.isMainFrame?NavigationDecision.navigate:NavigationDecision.prevent;
  }));
  await controller.loadRequest(Uri.parse('${h.origin}/start?token=${h.session}'));
  if(h.transferJob!=null){
   try{final result=await h.transferResult.future.timeout(const Duration(minutes:3));if(mounted)Navigator.pop(context,result);}
   catch(e){if(mounted)Navigator.pop(context,{'error':e.toString()});}
  }
 }
 Future<void> leave()async{
  if(draining)return;draining=true;
  if(widget.host.transferJob!=null){Navigator.pop(context,{'error':'Transfer cancelled'});return;}
  try{
   await controller.runJavaScript("Promise.resolve(window.lucidDrain?.()).then(()=>LucidClose.postMessage('ok'),e=>LucidClose.postMessage(String(e)))");
   await drained.future.timeout(const Duration(seconds:45));if(mounted)Navigator.pop(context,{});
  }catch(e){if(mounted)ScaffoldMessenger.of(context).showSnackBar(SnackBar(content:Text(e.toString())));draining=false;}
 }
 @override Widget build(BuildContext c)=>PopScope(canPop:pop,onPopInvokedWithResult:(ok,_) {if(!ok)leave();},
 child:Scaffold(appBar:AppBar(automaticallyImplyLeading:false,leading:IconButton(tooltip:tr('런처로 돌아가기'),icon:const Icon(Icons.arrow_back),onPressed:leave),title:Text(gameName(widget.host.slug)+(widget.host.mods==null||widget.host.transferJob!=null?'':' · ${tr('모드 적용')} (${(widget.host.mods!['mods'] as List).length})'))),body:Stack(children:[
 WebViewWidget(controller:controller),if(widget.host.transferJob!=null)const ColoredBox(color:Color(0xfff6f2e9),child:Center(child:CircularProgressIndicator()))])));
}

// Mods of one game: the rights notice, import (.zip), switch on/off, load order and remove. Changes apply at the next start.
class ModsScreen extends StatefulWidget{
 final ModStore store;final String game;final Directory? module;
 const ModsScreen(this.store,this.game,this.module,{super.key});
 @override State<ModsScreen> createState()=>ModsScreenState();
}
class ModsScreenState extends State<ModsScreen>{
 List<ModRow> rows=[];bool busy=false;
 @override void initState(){super.initState();reload();}
 void reload(){try{rows=widget.store.list(widget.game,widget.module);}catch(e){rows=[];show(e.toString());}if(mounted)setState((){});}
 void show(String msg){if(mounted)ScaffoldMessenger.of(context).showSnackBar(SnackBar(content:Text(msg)));}
 Future<void> run(Future<void> Function() fn)async{if(busy)return;setState(()=>busy=true);try{await fn();}catch(e){show(e.toString());}finally{if(mounted)setState(()=>busy=false);reload();}}
 Future<void> importZip()async{
  final picked=await FilePicker.platform.pickFiles(type:FileType.custom,allowedExtensions:['zip']);if(picked==null)return;
  final path=picked.files.single.path;if(path==null)throw StateError(tr('선택한 파일을 열 수 없습니다.'));
  final row=widget.store.importZip(widget.game,File(path));
  show(tr('가져옴: {0} (꺼진 상태)').replaceAll('{0}','${row.name} ${row.version}'));
 }
 Future<void> remove(ModRow r)async{
  final ok=await showDialog<bool>(context:context,builder:(c)=>AlertDialog(content:Text(tr('이 모드를 삭제할까요? 이 기기에서 모드 파일이 지워집니다.')),actions:[TextButton(onPressed:()=>Navigator.pop(c,false),child:Text(tr('취소'))),FilledButton(onPressed:()=>Navigator.pop(c,true),child:Text(tr('삭제')))]))??false;
  if(ok)widget.store.remove(widget.game,r.id);
 }
 @override Widget build(BuildContext context){
  final supported=widget.module!=null&&rows.every((r)=>!r.valid||r.supported);
  return Scaffold(appBar:AppBar(title:Text('${tr('모드')} · ${gameName(widget.game)}')),body:SafeArea(child:ListView(padding:const EdgeInsets.all(16),children:[
   Container(padding:const EdgeInsets.all(12),decoration:BoxDecoration(color:const Color(0xfff3ecfa),border:const Border(left:BorderSide(color:Color(0xff7b4fa8),width:4))),
    child:Text(tr('모드는 사용자가 만든 것입니다. Lucid Games는 모드를 검토하거나 보증하지 않습니다. 모드에는 다른 사람에게 권리가 있는 이름이나 이미지가 들어 있을 수 있으며, 무엇을 설치하고 쓸지는 사용자 책임입니다. 모드에는 데이터와 이미지만 들어갈 수 있고, 프로그램 코드가 든 파일은 거부합니다.'))),
   const SizedBox(height:12),
   if(widget.module==null)Text(tr('먼저 게임을 다운로드하세요.'))else if(!supported)Text(tr('이 게임의 현재 판은 아직 모드를 지원하지 않습니다.')),
   Wrap(spacing:8,children:[FilledButton(onPressed:busy?null:()=>run(importZip),child:Text(tr('.zip 가져오기')))]),
   const SizedBox(height:8),
   Text(tr('변경은 다음에 게임을 시작할 때 반영됩니다. 모드는 이 순서대로 적용되며, 아래쪽 모드가 우선합니다.'),style:Theme.of(context).textTheme.bodySmall),
   const SizedBox(height:8),
   if(rows.isEmpty)Text(tr('이 게임에 설치된 모드가 없습니다.')),
   for(var i=0;i<rows.length;i++)Card(child:Padding(padding:const EdgeInsets.all(8),child:Column(crossAxisAlignment:CrossAxisAlignment.start,children:[
    Row(children:[
     Switch(value:rows[i].enabled&&rows[i].valid,onChanged:!rows[i].valid||busy?null:(on)=>run(()async=>widget.store.setEnabled(widget.game,rows[i].id,on))),
     Expanded(child:Text(rows[i].valid?'${rows[i].name} ${rows[i].version}':rows[i].id,style:Theme.of(context).textTheme.titleSmall)),
    ]),
    if(rows[i].valid)Text('${tr('제작')} ${rows[i].author}',style:Theme.of(context).textTheme.bodySmall),
    if(!rows[i].valid)Text('${tr('거부됨')}: ${rows[i].error}',style:const TextStyle(color:Color(0xffb3261e))),
    if(rows[i].valid&&!rows[i].compatible)Text(tr('설치된 게임 판과 맞지 않음'),style:const TextStyle(color:Color(0xffb3261e))),
    Wrap(spacing:4,children:[
     IconButton(tooltip:tr('위로'),icon:const Icon(Icons.arrow_upward),onPressed:busy||i==0?null:()=>run(()async=>widget.store.move(widget.game,rows[i].id,-1))),
     IconButton(tooltip:tr('아래로'),icon:const Icon(Icons.arrow_downward),onPressed:busy||i==rows.length-1?null:()=>run(()async=>widget.store.move(widget.game,rows[i].id,1))),
     IconButton(tooltip:tr('삭제'),icon:const Icon(Icons.delete_outline),onPressed:busy?null:()=>run(()=>remove(rows[i]))),
    ]),
   ]))),
  ])));
 }
}
