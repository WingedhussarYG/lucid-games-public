import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';
import 'package:crypto/crypto.dart';
import 'package:flutter/services.dart';
import 'package:sqlite3/sqlite3.dart';
import 'common.dart';
import 'language.dart';
import 'support.dart';

Database openGameDB(Directory data,Directory module){
 data.createSync(recursive:true);final db=sqlite3.open('${data.path}/saves.sqlite');
 try{
  db.execute('PRAGMA journal_mode=WAL;PRAGMA synchronous=FULL;PRAGMA busy_timeout=10000;PRAGMA foreign_keys=ON;CREATE TABLE IF NOT EXISTS _portable_migrations (name TEXT PRIMARY KEY,sha TEXT NOT NULL);');
  final files=Directory('${module.path}/migrations').listSync().whereType<File>().where((f)=>f.path.endsWith('.sql')).toList()..sort((a,b)=>a.path.compareTo(b.path));
  for(final f in files){
   final name=f.uri.pathSegments.last,text=f.readAsStringSync(),digest=sha256.convert(utf8.encode(text)).toString();
   final q=db.select('SELECT sha FROM _portable_migrations WHERE name=?',[name]);
   if(q.isNotEmpty){if(q.first['sha']!=digest)throw StateError('Migration changed: $name');continue;}
   db.execute('BEGIN IMMEDIATE');
   try{db.execute(text);db.execute('INSERT INTO _portable_migrations VALUES (?,?)',[name,digest]);db.execute('COMMIT');}catch(_){db.execute('ROLLBACK');rethrow;}
  }
  return db;
 }catch(_){db.dispose();rethrow;}
}
const mimes={'html':'text/html; charset=utf-8','css':'text/css','js':'text/javascript','mjs':'text/javascript','json':'application/json','svg':'image/svg+xml','jpg':'image/jpeg','jpeg':'image/jpeg','png':'image/png','webp':'image/webp','gif':'image/gif','ico':'image/x-icon','woff2':'font/woff2','woff':'font/woff','wasm':'application/wasm','mp3':'audio/mpeg','mp4':'video/mp4','ogg':'audio/ogg','avif':'image/avif'};
const careerGames={'touchline-manager','dugout-manager','court-manager','gridiron-manager','pit-manager','e-champion-manager'};
class GameHost{
 final Directory module,data;
 final String slug,mode,key=nonce(),session=nonce();
 final HttpServer server;final Database db;
 Map<String,dynamic>? transferJob; final transferResult=Completer<Map<String,dynamic>>();
 // User mods (lib/mods.dart): the checked manifest the game reads and the only image files it may load.
 Map<String,dynamic>? mods; Map<String,File> modAssets={};
 late final String origin='http://127.0.0.1:${server.port}';
 GameHost._(this.module,this.data,this.slug,this.mode,this.server,this.db);
 static Future<GameHost> start(Directory module,Directory data,String slug,String mode)async{
  final db=openGameDB(data,module);
  try{final server=await HttpServer.bind(InternetAddress.loopbackIPv4,0);final h=GameHost._(module,data,slug,mode,server,db);server.listen(h.handle);return h;}
  catch(_){db.dispose();rethrow;}
 }
 Future<void> close()async{await server.close(force:true);db.dispose();}
 Future<Uint8List> bytes(HttpRequest req,{int limit=64*1024*1024})async{
  final b=BytesBuilder(copy:false);await for(final chunk in req){if(b.length+chunk.length>limit)throw FormatException('Request too large');b.add(chunk);}return b.takeBytes();
 }
 Future<void> handle(HttpRequest req)async{
  final res=req.response;
  try{
   res.headers.set('X-Content-Type-Options','nosniff');res.headers.set('Referrer-Policy','no-referrer');res.headers.set('Cache-Control','no-store');
   res.headers.set('Cross-Origin-Resource-Policy','same-origin');
   res.headers.set('Content-Security-Policy',"default-src 'self'; img-src 'self' data: blob:; media-src 'self' blob:; font-src 'self' data:; style-src 'self' 'unsafe-inline'; script-src 'self' 'unsafe-inline' 'wasm-unsafe-eval'; connect-src 'self'; worker-src 'self' blob:; object-src 'none'; base-uri 'none'; frame-ancestors 'none'");
   final requester=req.headers.value('origin');
   if(req.headers.value('host')!='127.0.0.1:${server.port}'||requester!=null&&requester!=origin){res.statusCode=403;return;}
   final p=req.uri.path;
   if(p=='/start'&&req.uri.queryParameters['token']==session&&req.method=='GET'){
    res.cookies.add(Cookie('lucid',session)..httpOnly=true..sameSite=SameSite.strict..path='/');
    res.statusCode=303;res.headers.set('location','/play');return;
   }
   if(!req.cookies.any((c)=>c.name=='lucid'&&c.value==session)){res.statusCode=403;return;}
   if(p=='/play'&&req.method=='GET'){
    final prefs=childFile(data,'preferences.json');
    final saved=prefs.existsSync()?readJson(prefs):<String,dynamic>{};
    final inherited=language;
    final langKey=slug=='chronica-divina'?'chronica-divina:language':slug=='azure-voyage'?'azure-voyage:ui-locale:v1':slug=='bluewater-command'?'bluewater-language':'sports-suite-language-v1';
    final previous=saved['lgp.lang'];
    if(previous!=inherited || saved[langKey]==null){
     final tag=gameLanguage(slug,inherited);
     saved[langKey]=tag;saved['lgp.lang']=inherited;writeJson(prefs,saved);
    }
    final boot={'mode':mode,'slug':slug,'title':mobileGames[slug],'prefs':saved,'saveDirectory':data.path,'key':key,'transfer':transferJob!=null,if(mods!=null&&transferJob==null)'mods':mods};
    var text=await childFile(module,'www/index.html').readAsString();
    if(slug=='bluewater-command'){text=text.replaceFirst('<html lang="ko">','<html lang="${gameLanguage(slug,inherited)}">');}
    text=text.replaceFirst('/*PORTABLE_BOOT*/','window.__PORTABLE__=${jsonEncode(boot).replaceAll('<',r'\u003c')};')
     .replaceFirst(RegExp(r'<div id="portable-bar">.*?</div>',dotAll:true),'')
     .replaceFirst(RegExp(r"<script>document\.getElementById\('portable-mode-label'\).*?</script>",dotAll:true),'')
     .replaceFirst('src="/_portable/game.js"','src="/__mobile/bridge.mjs"');
    res.headers.set('Content-Type',mimes['html']!);res.write(text);return;
   }
   // mod images: only the files listed in the enabled mods' manifest, as images that cannot run anything
   if(p.startsWith('/__lucid_mods/')){
    final f=transferJob==null?modAssets[p]:null;
    if(!['GET','HEAD'].contains(req.method)||f==null||!f.existsSync()||FileSystemEntity.isLinkSync(f.path)||f.lengthSync()>4*1024*1024){res.statusCode=404;return;}
    final ext=p.split('.').last.toLowerCase();
    res.headers.set('Content-Type',ext=='png'?'image/png':ext=='webp'?'image/webp':'image/jpeg');
    res.headers.set('Content-Security-Policy',"default-src 'none'; sandbox");res.contentLength=f.lengthSync();
    if(req.method=='GET')await res.addStream(f.openRead());return;
   }
   if(p=='/__mobile/bridge.mjs'){res.headers.set('Content-Type',mimes['mjs']!);res.write(await rootBundle.loadString('assets/runtime/bridge.mjs'));return;}
   if(p=='/__mobile/saves.mjs'){res.headers.set('Content-Type',mimes['mjs']!);res.write(await rootBundle.loadString('assets/runtime/saves.mjs'));return;}
   if(p=='/__mobile/routes.mjs'){res.headers.set('Content-Type',mimes['mjs']!);await res.addStream(childFile(module,'routes.mjs').openRead());return;}
   // the module's converter for previous-edition saves and its data files (module root: migrate-private.mjs, migrate/*)
   if(p=='/__mobile/migrate-private.mjs'||p.startsWith('/__mobile/migrate/')){
    final name=p.substring('/__mobile/'.length);final f=childFile(module,name);
    if(!safeEntry(name)||!f.existsSync()){res.statusCode=404;return;}
    res.headers.set('Content-Type',name.endsWith('.json')?'application/json':mimes['mjs']!);await res.addStream(f.openRead());return;}
   if(p=='/__portable/preferences'&&req.method=='POST'){
    final v=jsonDecode(utf8.decode(await bytes(req,limit:2*1024*1024)));if(v is! Map<String,dynamic>)throw FormatException('Preferences');
    writeJson(childFile(data,'preferences.json'),v);res.write('{"ok":true}');return;
   }
   if(p.startsWith('/__mobile/')){
    if(req.headers.value('X-Lucid-Key')!=key){res.statusCode=403;return;}
    if(p=='/__mobile/transfer'&&transferJob!=null){res.headers.contentType=ContentType.json;res.write(jsonEncode(transferJob));return;}
    if(p=='/__mobile/result'&&transferJob!=null&&req.method=='POST'){final result=jsonDecode(utf8.decode(await bytes(req,limit:256*1024*1024))) as Map<String,dynamic>;if(!transferResult.isCompleted)transferResult.complete(result);res.write('ok');return;}
    // Parent-company support coupons (env.PARENT_SUPPORT in the bridge): a manager game gets, read-only, only the pending
    // coupons Sports Empire issued to this game and this mode (lib/support.dart). Game and mode are this host's own, so a
    // game can only ask about itself. No Sports Empire save for the mode: null, and the game hides the feature.
    if(p=='/__mobile/support'&&req.method=='GET'&&careerGames.contains(slug)&&transferJob==null){
     final file=childFile(Directory('${data.parent.parent.path}/sports-empire/$mode'),'saves.sqlite');
     Map<String,dynamic>? feed;
     if(file.existsSync()){
      final peer=sqlite3.open(file.path,mode:OpenMode.readOnly);
      try{feed=supportFromProfiles(peer.select('SELECT owner,state FROM empire_profiles').map((r)=><String,Object?>{'owner':r['owner'],'state':r['state']}),slug,mode);}
      finally{peer.dispose();}
     }
     res.headers.contentType=ContentType.json;res.write(jsonEncode(feed));return;
    }
    // Sports Empire reads the other manager games' saves on this device, read-only (SELECT on a read-only connection).
    if(slug=='sports-empire'&&(p=='/__mobile/peer'||p=='/__mobile/peer-sql'||p=='/__mobile/peer-object')){
     final game=req.uri.queryParameters['game'],peerMode=req.uri.queryParameters['mode'];
     if(!careerGames.contains(game)||!['player','sandbox'].contains(peerMode)){res.statusCode=400;return;}
     final dir=Directory('${data.parent.parent.path}/$game/$peerMode'),file=childFile(dir,'saves.sqlite');
     if(p=='/__mobile/peer'){res.headers.contentType=ContentType.json;res.write(jsonEncode({'exists':file.existsSync()}));return;}
     if(p=='/__mobile/peer-object'){
      final object=req.uri.queryParameters['key'];if(object==null||object.length>1500)throw FormatException('Object key');
      final f=childFile(dir,'objects/${objectName(object)}');if(!f.existsSync()){res.statusCode=404;return;}
      res.contentLength=f.lengthSync();await res.addStream(f.openRead());return;
     }
     if(req.method!='POST'||!file.existsSync()){res.statusCode=404;return;}
     final body=jsonDecode(utf8.decode(await bytes(req,limit:1024*1024)));final sql=body['sql'];
     if(sql is! String||!RegExp(r'^\s*select\b',caseSensitive:false).hasMatch(sql))throw FormatException('Read-only');
     final peer=sqlite3.open(file.path,mode:OpenMode.readOnly);
     try{
      final rows=peer.select(sql,(body['args'] as List).map((v)=>v is bool?(v?1:0):v).toList());
      res.headers.contentType=ContentType.json;res.write(jsonEncode({'success':true,'columns':rows.columnNames,'results':rows.map((r)=>Map.of(r)).toList(),'meta':{'changes':0}}));
     }finally{peer.dispose();}
     return;
    }
    if(p=='/__mobile/sql'&&req.method=='POST'){
     final body=jsonDecode(utf8.decode(await bytes(req)));final ops=body['ops'];
     if(ops is! List||ops.length>10000)throw FormatException('SQL batch');
     final tx=body['tx']==true;if(tx)db.execute('BEGIN IMMEDIATE');final output=[];
     try{
      for(final op in ops){
       final arg=(op['args'] as List).map((v)=>v is Map&&v.containsKey('lucidBytes')?Uint8List.fromList((v['lucidBytes'] as List).cast<int>()):v is bool?(v?1:0):v).toList();
       final rows=db.select(op['sql'],arg);
       final meta=db.select('SELECT changes() AS changes,last_insert_rowid() AS id').first;
       output.add({'success':true,'columns':rows.columnNames,'results':rows.map((r)=>Map.of(r)).toList(),'meta':{'changes':meta['changes'],'last_row_id':meta['id'],'duration':0,'rows_read':rows.length,'rows_written':meta['changes']}});
      }
      if(tx)db.execute('COMMIT');
     }catch(_){if(tx)db.execute('ROLLBACK');rethrow;}
     res.headers.contentType=ContentType.json;res.write(jsonEncode(output));return;
    }
    if(p=='/__mobile/exec'&&req.method=='POST'){db.execute(utf8.decode(await bytes(req)));res.write('ok');return;}
    if(p=='/__mobile/object'){
     final object=req.uri.queryParameters['key'];if(object==null||object.length>1500)throw FormatException('Object key');
     final f=childFile(data,'objects/${objectName(object)}');
     switch(req.method){
      case 'PUT':writeAtomic(f,await bytes(req));return;
      case 'DELETE':if(f.existsSync())f.deleteSync();return;
      case 'HEAD':case 'GET':
       if(!f.existsSync()){res.statusCode=404;return;}res.contentLength=f.lengthSync();
       res.headers.set('etag','"${await sha256.bind(f.openRead()).first}"');
       if(req.method=='GET')await res.addStream(f.openRead());return;
     }
    }
    res.statusCode=404;return;
   }
   if(!['GET','HEAD'].contains(req.method)){res.statusCode=405;return;}
   final name=req.uri.pathSegments.join('/');if(!safeEntry(name)){res.statusCode=404;return;}
   final f=childFile(module,'www/$name'),compressed=File('${f.path}.br');final file=f.existsSync()?f:compressed;
   if(!file.existsSync()){res.statusCode=404;return;}
   if(file==compressed)res.headers.set('Content-Encoding','br');res.headers.set('Content-Type',mimes[name.split('.').last]??'application/octet-stream');res.contentLength=file.lengthSync();
   if(req.method=='GET')await res.addStream(file.openRead());
  }catch(e){try{res.statusCode=400;res.headers.contentType=ContentType.text;res.write(e.toString());}catch(_){}}
  finally{await res.close();}
 }
}
