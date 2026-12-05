import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';
import 'package:crypto/crypto.dart';
import 'common.dart';

const maxDownload=600*1024*1024, maxUnpacked=1300*1024*1024;
bool releaseUrl(Uri url)=>repository.isNotEmpty&&url.toString().startsWith('https://github.com/$repository/releases/download/');
Future<HttpClientResponse> onlineGet(HttpClient client,Uri url)async{
 if((url.origin!=origin&&!releaseUrl(url))||url.userInfo!='')throw FormatException('Unknown module origin');
 // GitHub release files are served through a redirect; every download is checked against the catalog's SHA-256.
 final req=await client.getUrl(url);req.followRedirects=releaseUrl(url);
 final res=await req.close();
 if(res.statusCode!=200)throw HttpException('HTTP ${res.statusCode}',uri:url);
 return res;
}
Future<List<Map<String,dynamic>>> catalog() async{
 final c=HttpClient()..connectionTimeout=const Duration(seconds:15);
 try{final r=await onlineGet(c,Uri.parse('$origin/launcher/catalog.json'));final b=BytesBuilder();
 await for(final v in r){b.add(v);if(b.length>250000)throw FormatException('Catalog too large');}
 final data=jsonDecode(utf8.decode(b.takeBytes()));
 if(data['edition']!='public'||(data['schema']!=1&&data['format']!=1))throw FormatException('Unsupported catalog');
 return ((data['games']??data['modules']) as List).cast<Map<String,dynamic>>().where((g)=>g['edition']=='public'&&mobileGames.containsKey(g['id'])&&g['kind']=='portable'&&g['requires']==null).toList();
 }finally{c.close(force:true);}
}
Directory? installed(Directory root,String id){
 if(!mobileGames.containsKey(id))return null;
 final f=childFile(root,'modules/$id/current.json');
 if(!f.existsSync())return null;
 final version=readJson(f)['directory'];
 if(version is! String || !safeVersion(version))return null;
 final d=Directory('${f.parent.path}/$version');
 return childFile(d,'routes.mjs').existsSync()?d:null;
}
Future<void> unpackLgm(File packed,Directory dest,{required int maxBytes,int maxFiles=50000})async{
 final iter=StreamIterator<List<int>>(packed.openRead().transform(gzip.decoder));
 var block=<int>[],pos=0,expanded=0;
 Future<List<int>> take(int count) async{
   final out=BytesBuilder(copy:false);
   while(out.length<count){
    if(pos==block.length){if(!await iter.moveNext())throw FormatException('Incomplete module');block=iter.current;pos=0;continue;}
    final n=(count-out.length).clamp(0,block.length-pos).toInt();out.add(block.sublist(pos,pos+n));pos+=n;
   }
   return out.takeBytes();
 }
 final seen=<String>{};
 try{while(true){
  final len=ByteData.sublistView(Uint8List.fromList(await take(4))).getUint32(0);
  if(len==0)break;
  if(len>65536||seen.length>=maxFiles)throw FormatException('Invalid module header');
  final h=jsonDecode(utf8.decode(await take(len)));final name=h['path'],size=h['size'];
  if(name is! String||!safeEntry(name)||!seen.add(name)||size is! int||size<0||(expanded+=size)>maxBytes)throw FormatException('Invalid module entry');
  final file=childFile(dest,name);file.parent.createSync(recursive:true);
  final out=await file.open(mode:FileMode.write);
  try{for(var left=size;left>0;){final n=left>131072?131072:left;await out.writeFrom(await take(n));left-=n;}}finally{await out.close();}
 }
 if(pos!=block.length||await iter.moveNext())throw FormatException('Invalid module trailer');
 }finally{await iter.cancel();}
}
Future<void> downloadGame(Directory root,Map<String,dynamic> game,{void Function(int received,int total)? progress})async{
 final String id=game['id'],version=game['version'],hash=game['sha256'];
 final int bytes=game['bytes'];
 if(game['edition']!='public'||!mobileGames.containsKey(id)||game['kind']!='portable'||game['requires']!=null||!safeVersion(version)||!RegExp(r'^[0-9a-f]{64}$').hasMatch(hash)||bytes<1||bytes>maxDownload)throw FormatException('Invalid module');
 final url=Uri.parse(origin).resolve(game['url']);
 if(!(url.origin==origin||releaseUrl(url))||!url.path.endsWith('/$id-$version.lgm'))throw FormatException('Invalid module source');
 final parent=Directory('${root.path}/modules/$id')..createSync(recursive:true);
 final dest=await parent.createTemp('.install-'),tmp=File('${dest.path}.lgm');
 final c=HttpClient()..connectionTimeout=const Duration(seconds:20);
 try{
  final response=await onlineGet(c,url);
  if(response.contentLength>=0&&response.contentLength!=bytes)throw FormatException('Module length');
  final res=response.timeout(const Duration(minutes:2));
  var lastProgress=0;
  final out=await tmp.open(mode:FileMode.write);var count=0;
  try{await for(final chunk in res){count+=chunk.length;if(count>bytes)throw FormatException('Module length');await out.writeFrom(chunk);
    if(count==bytes||count-lastProgress>=1024*1024){progress?.call(count,bytes);lastProgress=count;}
  }}finally{await out.close();}
  if(count!=bytes||(await sha256.bind(tmp.openRead()).first).toString()!=hash)throw FormatException('Module integrity mismatch');
  await unpackLgm(tmp,dest,maxBytes:maxUnpacked);
  final cfg=readJson(childFile(dest,'config.json'));
  if(cfg['slug']!=id||!childFile(dest,'routes.mjs').existsSync()||!childFile(dest,'www/index.html').existsSync())throw FormatException('Unknown game entry');
  final name='$version-${hash.substring(0,12)}',finalDir=Directory('${parent.path}/$name');
  if(!finalDir.existsSync())dest.renameSync(finalDir.path);
  writeJson(childFile(parent,'current.json'),{'version':version,'directory':name,'sha256':hash});
 }finally{c.close(force:true);if(tmp.existsSync())tmp.deleteSync();if(dest.existsSync())dest.deleteSync(recursive:true);}
}
