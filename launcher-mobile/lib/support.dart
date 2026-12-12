import 'dart:convert';
import 'dart:io' show gzip;

// Parent-company support coupons (the platform channel env.PARENT_SUPPORT, as on the website and the desktop launcher).
// A manager game is handed, read-only, the pending coupons Sports Empire issued to that game and mode, with the issuer
// summary. Nothing else leaves Sports Empire's save. Plain Dart (no Flutter import), so it can be checked with `dart`.
const supportEdition='public',supportPrefix='sc-pub-';
const _gzipPrefix='empire-gzip-v1:';

// Sports Empire keeps its state as JSON text, gzip+base64 behind a prefix when large (lib/empire-state-codec.ts).
Object? decodeEmpireState(String text)=>jsonDecode(text.startsWith(_gzipPrefix)?utf8.decode(gzip.decode(base64Decode(text.substring(_gzipPrefix.length)))):text);

String _text(Object? v,String fallback,int max){
 final s=v==null||v==false||v==''||v==0?fallback:v.toString();
 return s.length>max?s.substring(0,max):s;
}
int _week(Object? v)=>v is int&&v.abs()<=9007199254740991?v:v is double&&v.isFinite&&v==v.truncateToDouble()&&v.abs()<=9007199254740991?v.toInt():0;

Map<String,dynamic> supportFeed(Object? state,String game,String mode){
 final s=state is Map?state:const {};
 final coupons=s['coupons'],list=coupons is Map&&coupons['list'] is List?coupons['list'] as List:const [];
 final picked=list.where((c)=>c is Map&&c['status']=='pending'&&c['edition']==supportEdition&&c['game']==game&&c['mode']==mode&&c['id'] is String&&(c['id'] as String).startsWith(supportPrefix)&&(c['id'] as String).length<=120)
  .take(200).map((c)=>Map<String,dynamic>.from(c as Map)..remove('se')).toList();
 return {'format':'lucid-support-coupons','version':1,'edition':supportEdition,
  'issuer':{'runId':_text(s['runId'],'legacy',80),'company':_text(s['name'],'',120),'week':_week(s['week'])},'coupons':picked};
}

// rows: Sports Empire's empire_profiles (owner, state) of the same mode. The app's local player is 'portable-<mode>';
// Sports Empire puts 'sandbox:' before sandbox owners. null: no profile there (the game then hides the feature).
Map<String,dynamic>? supportFromProfiles(Iterable<Map<String,Object?>> rows,String game,String mode){
 final sandbox=mode=='sandbox',own=sandbox?'sandbox:portable-sandbox':'portable-player',all=rows.toList();
 Map<String,Object?>? row;
 for(final r in all){if(r['owner']==own){row=r;break;}}
 if(row==null)for(final r in all){if('${r['owner']}'.startsWith('sandbox:')==sandbox){row=r;break;}}
 final state=row?['state'];
 return state is String?supportFeed(decodeEmpireState(state),game,mode):null;
}
