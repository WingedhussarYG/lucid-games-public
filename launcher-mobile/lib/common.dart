import 'dart:convert';
import 'dart:io';
import 'dart:math';
import 'package:crypto/crypto.dart';
import 'package:path_provider/path_provider.dart';

// Public website address and the GitHub repository whose release holds the game modules.
// Set at build time: --dart-define=LUCID_PUBLIC_ORIGIN=https://... --dart-define=LUCID_PUBLIC_REPOSITORY=owner/name
const origin = String.fromEnvironment('LUCID_PUBLIC_ORIGIN', defaultValue: 'https://lucid-games-public.patriot1225.workers.dev');
const repository = String.fromEnvironment('LUCID_PUBLIC_REPOSITORY', defaultValue: 'WingedhussarYG/lucid-games-public');
// Games that need a keyboard and a mouse ("requires": "keyboard-mouse" in the website's catalog.json): listed with the
// reason, never downloaded or started in this app. A catalog row carrying that mark is refused as well (modules.dart).
const desktopGames = <String,String>{'world-of-realms':'왕국의 세계','colliding-worlds':'충돌하는 세계'};
const mobileGames = <String,String>{
 'azure-voyage':'청해의 항로','chronica-divina':'신성 연대기','bluewater-command':'대양 함대',
 'touchline-manager':'터치라인 매니저','dugout-manager':'더그아웃 매니저','court-manager':'코트 매니저','gridiron-manager':'그리드아이언 매니저',
 'pit-manager':'피트 매니저','e-champion-manager':'e-챔피언 매니저','sports-empire':'스포츠 엠파이어'
};
String nonce()=>List<int>.generate(20,(_)=>Random.secure().nextInt(256)).map((x)=>x.toRadixString(16).padLeft(2,'0')).join();
Future<Directory> appRoot() async=>Directory('${(await getApplicationSupportDirectory()).path}/lucid-public')..createSync(recursive:true);
File childFile(Directory root,String name)=>File('${root.path}/$name');
// Unified files from the previous (private) edition are recognised by hash only (see assets/runtime/saves.mjs).
const previousFormat='c53e308807e50981eb80';
const previousGames=<String,String>{'0bca84716bffb1253078':'colliding-worlds'};
String migrationKey(String kind,dynamic value)=>value is String?sha256.convert(utf8.encode('lucid-migrate/v1/platform/$kind/$value')).toString().substring(0,20):'';
String objectName(String key)=>sha256.convert(utf8.encode(key)).toString();
void writeAtomic(File target,List<int> bytes){
 target.parent.createSync(recursive:true);
 final part=File('${target.path}.${nonce()}.tmp');
 try{part.writeAsBytesSync(bytes,flush:true);part.renameSync(target.path);}finally{if(part.existsSync())part.deleteSync();}
}
void writeJson(File file,Object data)=>writeAtomic(file,utf8.encode(jsonEncode(data)));
Map<String,dynamic> readJson(File f)=>jsonDecode(f.readAsStringSync()) as Map<String,dynamic>;
bool safeVersion(String s)=>RegExp(r'^[A-Za-z0-9][A-Za-z0-9._-]{0,100}$').hasMatch(s);
bool safeEntry(String s)=>s.length<800 && s.isNotEmpty && !s.contains('\\') && !s.contains(':') && !s.contains('\u0000') && s.split('/').every((x)=>x.isNotEmpty&&x!='.'&&x!='..');
