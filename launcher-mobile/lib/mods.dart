import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';
import 'common.dart';

// User mods: data and images only, never code. Format: docs/MODDING.md (mod.json, "lucid-mod" schema 1).
// This mirrors the desktop launcher's checks (launcher-desktop/app/mods.cjs). A mod is checked when it is imported,
// when the list is shown and again before each launch. The enabled mods reach the game through the host
// (window.__PORTABLE__.mods, /api/mods in bridge.mjs) with their images under /__lucid_mods/<id>/assets/.
const modLimits=(archive:50*1024*1024,entries:2000,file:8*1024*1024,image:4*1024*1024,text:256*1024,total:128*1024*1024,ratio:200,pixels:4096,json:8*1024*1024,mods:64);
final modIdPattern=RegExp(r'^[a-z0-9][a-z0-9-]{1,46}[a-z0-9]$');
final _version=RegExp(r'^\d{1,6}\.\d{1,6}\.\d{1,6}(?:[-+][0-9A-Za-z.-]{1,20})?$');
final _release=RegExp(r'^[0-9A-Za-z][0-9A-Za-z._-]{0,40}$');
final _segment=RegExp(r'^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$');
final _reserved=RegExp(r'^(?:con|prn|aux|nul|com[1-9]|lpt[1-9])(?:\.|$)',caseSensitive:false);
final _code=RegExp(r'\.(?:m?js|cjs|jsx|tsx?|wasm|html?|xhtml|svgz?|xml|xsl|css|exe|dll|so|dylib|node|sh|bash|bat|cmd|com|ps1|vbs|jar|class|py|pyc|rb|pl|php|lua|apk|ipa|app|msi|lgm|zip|gz|tgz|7z|rar|asar)$',caseSensitive:false);
final _control=RegExp(r'[\u0000-\u001f\u007f<>]');
const _locales={'ko-KR','en-GB','en-US','es-ES','ja-JP','zh-CN','de-DE','fr-FR','ko','en','es','ja','zh','de','fr'};
const modPermissions=['names','images','text','add','rts-factions','rts-units','rts-buildings','rts-abilities'];
const _images={'png','webp','jpg','jpeg'};
const _docs={'readme.txt','readme.md','license.txt','license.md','credits.txt'};
// Games with mod hooks in this app (the RTS games are desktop only; the format still covers them).
const modGames={'touchline-manager','dugout-manager','court-manager','gridiron-manager','pit-manager','e-champion-manager','sports-empire'};
class ModError implements Exception{
 final String code,detail;ModError(this.code,[this.detail='']);
 @override String toString()=>detail.isEmpty?code:'$code: $detail';
}
Never _fail(String code,[String detail=''])=>throw ModError(code,detail);
bool _str(dynamic v,int max)=>v is String&&v.isNotEmpty&&v.length<=max&&v.trim()==v&&!_control.hasMatch(v);
bool _safeKey(String k)=>k.isNotEmpty&&k.length<=160&&!const {'__proto__','constructor','prototype'}.contains(k)&&!RegExp(r'[\u0000-\u001f]').hasMatch(k);
bool _plain(dynamic v)=>v is Map<String,dynamic>;
Int32List? _crcTable;
int crc32(List<int> data){
 final t=_crcTable??=Int32List.fromList(List.generate(256,(n){var c=n;for(var k=0;k<8;k++){c=(c&1)!=0?0xedb88320^(c>>1):c>>1;}return c;}));
 var c=0xffffffff;for(final b in data){c=(t[(c^b)&0xff]&0xffffffff)^(c>>8);}return (c^0xffffffff)&0xffffffff;
}
String checkModPath(String name){
 if(name.isEmpty||name.length>200)_fail('BAD_PATH',name);
 final parts=name.split('/');
 if(parts.length>8||!parts.every((p)=>_segment.hasMatch(p)&&!_reserved.hasMatch(p)&&!p.endsWith('.')&&!p.endsWith(' ')))_fail('BAD_PATH',name);
 return name;
}
/// Read a .zip (stored or deflated members only) into {path: bytes}. Encrypted, zip64, split or linked members are refused.
Map<String,Uint8List> readModZip(Uint8List buf){
 if(buf.length<22)_fail('NOT_ZIP');
 if(buf.length>modLimits.archive)_fail('TOO_LARGE','archive');
 final d=ByteData.sublistView(buf);int u16(int o)=>d.getUint16(o,Endian.little);int u32(int o)=>d.getUint32(o,Endian.little);
 var eocd=-1;
 for(var i=buf.length-22;i>=0&&i>=buf.length-22-65535;i--){if(u32(i)==0x06054b50){eocd=i;break;}}
 if(eocd<0)_fail('NOT_ZIP');
 if(eocd>=20&&u32(eocd-20)==0x07064b50)_fail('UNSUPPORTED_ZIP','zip64');
 final disk=u16(eocd+4),cdDisk=u16(eocd+6),onDisk=u16(eocd+8),count=u16(eocd+10),cdSize=u32(eocd+12),cdOffset=u32(eocd+16),comment=u16(eocd+20);
 if(disk!=0||cdDisk!=0||onDisk!=count)_fail('UNSUPPORTED_ZIP','split');
 if(count==0xffff||cdSize==0xffffffff||cdOffset==0xffffffff)_fail('UNSUPPORTED_ZIP','zip64');
 if(eocd+22+comment!=buf.length)_fail('NOT_ZIP','trailing data');
 if(count>modLimits.entries)_fail('TOO_MANY_FILES','$count');
 if(cdOffset+cdSize!=eocd)_fail('NOT_ZIP','directory');
 final files=<String,Uint8List>{},lower=<String>{},ranges=<List<int>>[];var at=cdOffset,total=0;
 for(var n=0;n<count;n++){
  if(at+46>eocd||u32(at)!=0x02014b50)_fail('NOT_ZIP','entry');
  final made=u16(at+4)>>8,flags=u16(at+8),method=u16(at+10),crc=u32(at+16),csize=u32(at+20),usize=u32(at+24);
  final nlen=u16(at+28),elen=u16(at+30),clen=u16(at+32),startDisk=u16(at+34),attrs=u32(at+38),offset=u32(at+42);
  if(at+46+nlen+elen+clen>eocd)_fail('NOT_ZIP','entry');
  final raw=buf.sublist(at+46,at+46+nlen);at+=46+nlen+elen+clen;
  if(flags&0x41!=0)_fail('UNSUPPORTED_ZIP','encrypted');
  if(startDisk!=0)_fail('UNSUPPORTED_ZIP','split');
  if(csize==0xffffffff||usize==0xffffffff||offset==0xffffffff)_fail('UNSUPPORTED_ZIP','zip64');
  String name;try{name=utf8.decode(raw);}catch(_){_fail('BAD_PATH','encoding');}
  if(name.contains('\\')||name.startsWith('/')||RegExp(r'^[A-Za-z]:').hasMatch(name)||name.split('/').any((p)=>p=='..'||p=='.'))_fail('BAD_PATH',name);
  final mode=made==3?attrs>>16:0;
  if(mode&0xf000==0xa000)_fail('LINK_NOT_ALLOWED',name);
  if(name.endsWith('/')){if(usize!=0||csize!=0)_fail('BAD_PATH',name);checkModPath(name.substring(0,name.length-1));continue;}
  if(mode!=0&&mode&0xf000!=0x8000)_fail('BAD_PATH',name);
  if(RegExp(r'(^|/)(__MACOSX|\.DS_Store|Thumbs\.db|desktop\.ini)(/|$)',caseSensitive:false).hasMatch(name))continue;
  checkModPath(name);
  if(!lower.add(name.toLowerCase()))_fail('DUPLICATE_FILE',name);
  if(method!=0&&method!=8)_fail('UNSUPPORTED_ZIP','method $method');
  if(usize>modLimits.file)_fail('TOO_LARGE',name);
  if((total+=usize)>modLimits.total)_fail('TOO_LARGE','total');
  if(usize>1024*1024&&usize/(csize<1?1:csize)>modLimits.ratio)_fail('TOO_LARGE','compression ratio: $name');
  if(method==0&&csize!=usize)_fail('NOT_ZIP',name);
  if(offset+30>cdOffset||u32(offset)!=0x04034b50)_fail('NOT_ZIP','local header');
  final lnlen=u16(offset+26),lelen=u16(offset+28),lflags=u16(offset+6);
  if(lflags&0x41!=0)_fail('UNSUPPORTED_ZIP','encrypted');
  final localName=buf.sublist(offset+30,offset+30+lnlen);
  if(localName.length!=raw.length||Iterable.generate(raw.length).any((i)=>localName[i]!=raw[i]))_fail('NOT_ZIP','name mismatch');
  final start=offset+30+lnlen+lelen,end=start+csize;
  if(end>cdOffset)_fail('NOT_ZIP','bounds');
  for(final r in ranges){if(offset<r[1]&&end>r[0])_fail('NOT_ZIP','overlap');}
  ranges.add([offset,end]);
  Uint8List data=buf.sublist(start,end);
  if(method==8){
   // Inflate in chunks and stop as soon as the output passes the declared size (zip bombs).
   final out=BytesBuilder(copy:false);var failed=false;
   final sink=ZLibDecoder(raw:true).startChunkedConversion(ChunkedConversionSink<List<int>>.withCallback((parts){for(final p in parts){out.add(p);}}));
   try{for(var i=0;i<data.length&&!failed;i+=65536){sink.add(data.sublist(i,i+65536>data.length?data.length:i+65536));if(out.length>usize)failed=true;}if(!failed)sink.close();}catch(_){failed=true;}
   if(failed||out.length!=usize)_fail('TOO_LARGE','inflate: $name');
   data=out.takeBytes();
  }
  if(data.length!=usize||crc32(data)!=crc)_fail('NOT_ZIP','checksum: $name');
  files[name]=data;
 }
 return files;
}
// A zip of the mod folder itself ("my-mod/mod.json") is accepted as well as one of its contents.
Map<String,Uint8List> _unwrap(Map<String,Uint8List> files){
 if(files.containsKey('mod.json'))return files;
 final tops=files.keys.map((n)=>n.split('/').first).toSet();
 if(tops.length!=1)_fail('NO_MANIFEST');
 final top='${tops.first}/',out=<String,Uint8List>{};
 for(final e in files.entries){if(!e.key.startsWith(top))_fail('NO_MANIFEST');out[e.key.substring(top.length)]=e.value;}
 if(!out.containsKey('mod.json'))_fail('NO_MANIFEST');
 return out;
}
List<int>? imageSize(Uint8List b,String type){
 final d=ByteData.sublistView(b);String latin(int s,int e)=>String.fromCharCodes(b.sublist(s,e));
 if(type=='png'){
  const sig=[0x89,0x50,0x4e,0x47,0x0d,0x0a,0x1a,0x0a];
  if(b.length<33||Iterable.generate(8).any((i)=>b[i]!=sig[i])||d.getUint32(8)!=13||latin(12,16)!='IHDR')return null;
  return [d.getUint32(16),d.getUint32(20)];
 }
 if(type=='jpg'||type=='jpeg'){
  if(b.length<4||b[0]!=0xff||b[1]!=0xd8||b[2]!=0xff)return null;
  var i=2;
  while(i+9<b.length){
   if(b[i]!=0xff)return null;
   final marker=b[i+1];if(marker==0xff){i++;continue;}
   if(marker==0xd8||marker==0x01||(marker>=0xd0&&marker<=0xd7)){i+=2;continue;}
   final len=d.getUint16(i+2);if(len<2)return null;
   if(marker>=0xc0&&marker<=0xcf&&!const [0xc4,0xc8,0xcc].contains(marker))return [d.getUint16(i+7),d.getUint16(i+5)];
   if(marker==0xd9||marker==0xda)return null;
   i+=2+len;
  }
  return null;
 }
 if(type=='webp'){
  if(b.length<30||latin(0,4)!='RIFF'||latin(8,12)!='WEBP'||d.getUint32(4,Endian.little)+8>b.length)return null;
  final chunk=latin(12,16);
  if(chunk=='VP8 '){if(b[23]!=0x9d||b[24]!=0x01||b[25]!=0x2a)return null;return [d.getUint16(26,Endian.little)&0x3fff,d.getUint16(28,Endian.little)&0x3fff];}
  if(chunk=='VP8L'){if(b[20]!=0x2f)return null;final v=d.getUint32(21,Endian.little);return [(v&0x3fff)+1,((v>>14)&0x3fff)+1];}
  if(chunk=='VP8X')return [(b[24]|b[25]<<8|b[26]<<16)+1,(b[27]|b[28]<<8|b[29]<<16)+1];
  return null;
 }
 return null;
}
String _checkFile(String name,Uint8List b){
 if(name=='mod.json'){if(b.length>modLimits.json)_fail('TOO_LARGE',name);return 'manifest';}
 if(_code.hasMatch(name))_fail('CODE_NOT_ALLOWED',name);
 if(!name.contains('/')&&_docs.contains(name.toLowerCase())){
  if(b.length>modLimits.text||b.contains(0))_fail('BAD_FILE',name);
  try{utf8.decode(b);}catch(_){_fail('BAD_FILE',name);}
  return 'doc';
 }
 final ext=RegExp(r'\.([a-z0-9]+)$',caseSensitive:false).firstMatch(name)?.group(1)?.toLowerCase();
 if(!name.startsWith('assets/')||ext==null||!_images.contains(ext))_fail('FILE_NOT_ALLOWED',name);
 if(b.length>modLimits.image)_fail('TOO_LARGE',name);
 final size=imageSize(b,ext);
 if(size==null||size[0]<1||size[1]<1)_fail('BAD_IMAGE',name);
 if(size[0]>modLimits.pixels||size[1]>modLimits.pixels)_fail('TOO_LARGE','image size: $name');
 return 'image';
}
const _limitEntries={'clubs':5000,'people':60000,'staff':20000,'leagues':1000,'stadiums':5000};
const _entryFields={'clubs':{'name':100,'short':100,'abbr':8,'crest':0,'stadium':100,'color':0},'people':{'name':100,'short':100},'staff':{'name':100},'leagues':{'name':100,'short':100,'logo':0},'stadiums':{'name':100}};
const _rts={'factions':200,'units':2000,'buildings':2000,'abilities':2000};
const _rtsGames={'world-of-realms','colliding-worlds'};
final _ref=RegExp(r'^[a-z0-9][a-z0-9_:-]{0,63}$'),_rid=RegExp(r'^[a-z0-9][a-z0-9_-]{0,47}$');
String _asset(dynamic v,Map<String,Uint8List> files,Set<String> used,String where){
 if(v is! String||!RegExp(r'^assets/.+\.(?:png|webp|jpe?g)$',caseSensitive:false).hasMatch(v))_fail('BAD_ASSET',where);
 checkModPath(v);if(!files.containsKey(v))_fail('MISSING_ASSET',v);used.add(v);return v;
}
Map<String,dynamic> _names(dynamic v,String where){
 if(!_plain(v)||(v as Map).length>16)_fail('BAD_FIELD',where);
 for(final e in (v as Map<String,dynamic>).entries){if(!_locales.contains(e.key)||!_str(e.value,100))_fail('BAD_FIELD','$where.${e.key}');}
 return Map.of(v);
}
String _color(dynamic v,String where){if(v is! String||!RegExp(r'^#[0-9a-fA-F]{6}$').hasMatch(v))_fail('BAD_FIELD',where);return v.toLowerCase();}
num _num(dynamic v,num min,num max,String where){if(v is! num||!v.isFinite||v<min||v>max)_fail('BAD_FIELD',where);return v;}
Map<String,dynamic> _rtsRecord(String kind,dynamic r,Map<String,Uint8List> files,Set<String> used,String where){
 if(!_plain(r))_fail('BAD_FIELD',where);r as Map<String,dynamic>;
 const allowed={'factions':['id','name','names','basedOn','color','emblem','units','buildings','description'],'units':['id','name','names','faction','basedOn','stats','abilities','sprite','portrait','description'],
  'buildings':['id','name','names','faction','basedOn','stats','produces','sprite','description'],'abilities':['id','name','names','basedOn','params','icon','description']};
 for(final k in r.keys){if(!allowed[kind]!.contains(k))_fail('UNKNOWN_FIELD','$where.$k');}
 final out=<String,dynamic>{};
 if(r['id'] is! String||!_rid.hasMatch(r['id']))_fail('BAD_FIELD','$where.id');out['id']=r['id'];
 if(!_str(r['name'],80))_fail('BAD_FIELD','$where.name');out['name']=r['name'];
 if(r.containsKey('names'))out['names']=_names(r['names'],'$where.names');
 if(r.containsKey('description')){if(!_str(r['description'],500))_fail('BAD_FIELD','$where.description');out['description']=r['description'];}
 for(final k in ['basedOn','faction']){if(r.containsKey(k)){if(r[k] is! String||!_ref.hasMatch(r[k]))_fail('BAD_FIELD','$where.$k');out[k]=r[k];}}
 if(r.containsKey('color'))out['color']=_color(r['color'],'$where.color');
 for(final k in ['emblem','portrait','icon']){if(r.containsKey(k))out[k]=_asset(r[k],files,used,'$where.$k');}
 for(final k in ['units','buildings','produces','abilities']){if(r.containsKey(k)){final v=r[k];if(v is! List||v.length>200||!v.every((x)=>x is String&&_ref.hasMatch(x)))_fail('BAD_FIELD','$where.$k');out[k]=List<String>.from(v);}}
 if(r.containsKey('sprite')){
  final s=r['sprite'];if(!_plain(s))_fail('BAD_FIELD','$where.sprite');s as Map<String,dynamic>;
  for(final k in s.keys){if(!const ['image','frameWidth','frameHeight','frames','fps','anchorX','anchorY'].contains(k))_fail('UNKNOWN_FIELD','$where.sprite.$k');}
  out['sprite']={'image':_asset(s['image'],files,used,'$where.sprite.image'),'frameWidth':_num(s['frameWidth'],1,1024,'$where.sprite.frameWidth'),'frameHeight':_num(s['frameHeight'],1,1024,'$where.sprite.frameHeight'),
   'frames':s.containsKey('frames')?_num(s['frames'],1,256,'$where.sprite.frames'):1,'fps':s.containsKey('fps')?_num(s['fps'],1,60,'$where.sprite.fps'):8,
   'anchorX':s.containsKey('anchorX')?_num(s['anchorX'],0,1,'$where.sprite.anchorX'):0.5,'anchorY':s.containsKey('anchorY')?_num(s['anchorY'],0,1,'$where.sprite.anchorY'):1};
 }
 void block(String key,Map<String,List<num>> spec){
  if(!r.containsKey(key))return;final v=r[key];if(!_plain(v))_fail('BAD_FIELD','$where.$key');final o=<String,dynamic>{};
  for(final e in (v as Map<String,dynamic>).entries){
   if(e.key=='cost'){final x=e.value;if(!_plain(x)||(x as Map).length>8)_fail('BAD_FIELD','$where.$key.cost');final c=<String,dynamic>{};
    for(final rc in (x as Map<String,dynamic>).entries){if(!RegExp(r'^[a-z][a-z0-9_-]{0,23}$').hasMatch(rc.key))_fail('BAD_FIELD','$where.$key.cost');c[rc.key]=_num(rc.value,0,1e6,'$where.$key.cost.${rc.key}');}
    o['cost']=c;continue;}
   final range=spec[e.key];if(range==null)_fail('UNKNOWN_FIELD','$where.$key.${e.key}');o[e.key]=_num(e.value,range[0],range[1],'$where.$key.${e.key}');
  }
  out[key]=o;
 }
 if(kind=='units')block('stats',{'hp':[1,1e6],'attack':[0,1e5],'armor':[0,1e4],'pierceArmor':[0,1e4],'speed':[0,100],'range':[0,100],'sight':[0,100],'buildTime':[0,3600],'population':[0,100],'attackSpeed':[0.05,60]});
 if(kind=='buildings')block('stats',{'hp':[1,1e7],'armor':[0,1e4],'pierceArmor':[0,1e4],'buildTime':[0,7200],'sight':[0,100],'population':[0,500]});
 if(kind=='abilities')block('params',{'cooldown':[0,3600],'range':[0,100],'damage':[-1e5,1e5],'radius':[0,100],'duration':[0,3600],'cost':[0,1e5]});
 return out;
}
Map<String,dynamic> _gameContent(String id,dynamic raw,Map<String,Uint8List> files,Set<String> used,Set<String> perms){
 final where='games.$id';if(!_plain(raw))_fail('BAD_FIELD',where);raw as Map<String,dynamic>;
 const known=['minVersion','maxVersion','clubs','people','staff','leagues','stadiums','add','text','factions','units','buildings','abilities'];
 for(final k in raw.keys){if(!known.contains(k))_fail('UNKNOWN_FIELD','$where.$k');}
 // the strategy games take only the RTS sections and text (no clubs, people, …)
 if(_rtsGames.contains(id)){for(final k in raw.keys){if(_limitEntries.containsKey(k)||k=='add')_fail('UNKNOWN_FIELD','$where.$k');}}
 final out=<String,dynamic>{};
 for(final k in ['minVersion','maxVersion']){final v=raw[k];if(v!=null){if(v is! String||!_release.hasMatch(v))_fail('BAD_FIELD','$where.$k');out[k]=v;}}
 void need(String p){if(!perms.contains(p))_fail('PERMISSION_MISSING','$p ($where)');}
 for(final section in _limitEntries.keys){
  if(!raw.containsKey(section))continue;
  final entries=raw[section];if(!_plain(entries)||(entries as Map).length>_limitEntries[section]!)_fail('BAD_FIELD','$where.$section');
  final o=<String,dynamic>{};
  for(final e in (entries as Map<String,dynamic>).entries){
   final w='$where.$section.${e.key}';if(!_safeKey(e.key)||!_plain(e.value))_fail('BAD_FIELD',w);
   final r=<String,dynamic>{};
   for(final f in (e.value as Map<String,dynamic>).entries){
    if(f.key=='names'){need('names');r['names']=_names(f.value,'$w.names');continue;}
    final spec=_entryFields[section]!;if(!spec.containsKey(f.key))_fail('UNKNOWN_FIELD','$w.${f.key}');
    if(f.key=='crest'||f.key=='logo'){need('images');r[f.key]=_asset(f.value,files,used,'$w.${f.key}');}
    else if(f.key=='color'){need('names');r['color']=_color(f.value,'$w.color');}
    else{need('names');if(!_str(f.value,spec[f.key]!))_fail('BAD_FIELD','$w.${f.key}');r[f.key]=f.value;}
   }
   if(r.isNotEmpty)o[e.key]=r;
  }
  out[section]=o;
 }
 if(raw.containsKey('add')){
  need('add');final a=raw['add'];if(!_plain(a))_fail('BAD_FIELD','$where.add');final add=<String,dynamic>{};
  for(final e in (a as Map<String,dynamic>).entries){
   final list=e.value;if(!const ['clubs','people'].contains(e.key)||list is! List||list.length>500)_fail('BAD_FIELD','$where.add.${e.key}');
   add[e.key]=[for(var i=0;i<list.length;i++)(){
    final w='$where.add.${e.key}[$i]',r=list[i];if(!_plain(r))_fail('BAD_FIELD',w);final o=<String,dynamic>{};
    for(final f in (r as Map<String,dynamic>).entries){
     final v=f.value;
     switch(f.key){
      case 'id':if(v is! String||!_rid.hasMatch(v))_fail('BAD_FIELD','$w.id');o['id']=v;
      case 'name':case 'short':case 'nation':case 'position':case 'league':case 'club':if(!_str(v,f.key=='name'?100:40))_fail('BAD_FIELD','$w.${f.key}');o[f.key]=v;
      case 'abbr':if(!_str(v,8))_fail('BAD_FIELD','$w.abbr');o['abbr']=v;
      case 'color':o['color']=_color(v,'$w.color');
      case 'crest':need('images');o['crest']=_asset(v,files,used,'$w.crest');
      case 'names':o['names']=_names(v,'$w.names');
      case 'rating':case 'potential':case 'age':o[f.key]=_num(v,0,f.key=='age'?60:100,'$w.${f.key}');
      default:_fail('UNKNOWN_FIELD','$w.${f.key}');
     }
    }
    if(o['id']==null||o['name']==null)_fail('BAD_FIELD',w);return o;}()];
  }
  out['add']=add;
 }
 if(raw.containsKey('text')){
  need('text');final t=raw['text'];if(!_plain(t))_fail('BAD_FIELD','$where.text');final text=<String,dynamic>{};
  for(final e in (t as Map<String,dynamic>).entries){
   if(!_locales.contains(e.key)||!_plain(e.value)||(e.value as Map).length>10000)_fail('BAD_FIELD','$where.text.${e.key}');
   final o=<String,dynamic>{};for(final x in (e.value as Map<String,dynamic>).entries){if(!_safeKey(x.key)||x.key.length>500||!_str(x.value,500))_fail('BAD_FIELD','$where.text.${e.key}');o[x.key]=x.value;}
   text[e.key]=o;
  }
  out['text']=text;
 }
 for(final e in _rts.entries){
  if(!raw.containsKey(e.key))continue;
  need('rts-${e.key}');final list=raw[e.key];
  if(list is! List||list.length>e.value)_fail('BAD_FIELD','$where.${e.key}');
  final ids=<String>{};
  out[e.key]=[for(var i=0;i<list.length;i++)(){final v=_rtsRecord(e.key,list[i],files,used,'$where.${e.key}[$i]');if(!ids.add(v['id']))_fail('BAD_FIELD','$where.${e.key} duplicate ${v['id']}');return v;}()];
 }
 return out;
}
/// Check mod.json against the files of the mod. Returns the normalised manifest.
Map<String,dynamic> validateModManifest(Uint8List json,Map<String,Uint8List> files){
 dynamic m;
 try{var text=utf8.decode(json);if(text.startsWith('\uFEFF'))text=text.substring(1);m=jsonDecode(text);}catch(_){_fail('BAD_MANIFEST','JSON');}
 if(!_plain(m))_fail('BAD_MANIFEST');m as Map<String,dynamic>;
 const keys=['format','schema','id','name','version','author','description','license','priority','permissions','games'];
 for(final k in m.keys){if(!keys.contains(k))_fail('UNKNOWN_FIELD',k);}
 if(m['format']!='lucid-mod')_fail('BAD_MANIFEST','format');
 if(m['schema']!=1)_fail('UNSUPPORTED_SCHEMA','${m['schema']}');
 if(m['id'] is! String||!modIdPattern.hasMatch(m['id']))_fail('BAD_FIELD','id');
 if(!_str(m['name'],80))_fail('BAD_FIELD','name');
 if(m['version'] is! String||!_version.hasMatch(m['version']))_fail('BAD_FIELD','version');
 if(!_str(m['author'],80))_fail('BAD_FIELD','author');
 if(m.containsKey('description')&&!_str(m['description'],500))_fail('BAD_FIELD','description');
 if(m.containsKey('license')&&!_str(m['license'],80))_fail('BAD_FIELD','license');
 final priority=m['priority']??0;
 if(priority is! int||priority< -100||priority>100)_fail('BAD_FIELD','priority');
 final p=m['permissions'];
 if(p is! List||p.isEmpty||!p.every((x)=>modPermissions.contains(x))||p.toSet().length!=p.length)_fail('BAD_FIELD','permissions');
 final g=m['games'];
 if(!_plain(g)||(g as Map).isEmpty||g.length>11)_fail('BAD_FIELD','games');
 final perms=Set<String>.from(p),used=<String>{},out=<String,dynamic>{};
 for(final e in (g as Map<String,dynamic>).entries){
  if(!mobileGames.containsKey(e.key)&&!desktopGames.containsKey(e.key))_fail('UNKNOWN_GAME',e.key);
  out[e.key]=_gameContent(e.key,e.value,files,used,perms);
 }
 return {'format':'lucid-mod','schema':1,'id':m['id'],'name':m['name'],'version':m['version'],'author':m['author'],'description':m['description']??'','license':m['license']??'','priority':priority,'permissions':List<String>.from(p),'games':out,'assets':used.toList()..sort()};
}
({Map<String,dynamic> manifest,Map<String,Uint8List> files}) validateModFiles(Map<String,Uint8List> input){
 final files=_unwrap(input);
 if(files.length>modLimits.entries)_fail('TOO_MANY_FILES');
 var total=0;
 for(final e in files.entries){checkModPath(e.key);_checkFile(e.key,e.value);if((total+=e.value.length)>modLimits.total)_fail('TOO_LARGE','total');}
 return (manifest:validateModManifest(files['mod.json']!,files),files:files);
}
Map<String,Uint8List> _readFolder(Directory dir){
 final files=<String,Uint8List>{};var total=0;
 void walk(String rel){
  for(final e in Directory(rel.isEmpty?dir.path:'${dir.path}/$rel').listSync(followLinks:false)){
   final base=e.uri.pathSegments.where((s)=>s.isNotEmpty).last,name=rel.isEmpty?base:'$rel/$base';
   if(e is Link)_fail('LINK_NOT_ALLOWED',name);
   if(e is Directory){checkModPath(name);walk(name);continue;}
   if(e is! File)_fail('BAD_PATH',name);
   if(RegExp(r'^(\.DS_Store|Thumbs\.db|desktop\.ini)$',caseSensitive:false).hasMatch(base))continue;
   checkModPath(name);
   final size=e.lengthSync();if(size>modLimits.file)_fail('TOO_LARGE',name);if((total+=size)>modLimits.total)_fail('TOO_LARGE','total');
   if(files.length>=modLimits.entries)_fail('TOO_MANY_FILES');
   files[name]=e.readAsBytesSync();
  }
 }
 walk('');
 return files;
}
// Version order for minVersion/maxVersion: digit runs compare as numbers ("v55-public.19" < "v55-public.100").
int compareRelease(String a,String b){
 final ra=RegExp(r'\d+|\D+').allMatches(a).map((m)=>m.group(0)!).toList(),rb=RegExp(r'\d+|\D+').allMatches(b).map((m)=>m.group(0)!).toList();
 for(var i=0;i<ra.length&&i<rb.length;i++){
  final x=int.tryParse(ra[i]),y=int.tryParse(rb[i]);
  final c=x!=null&&y!=null?x.compareTo(y):ra[i].toLowerCase().compareTo(rb[i].toLowerCase());
  if(c!=0)return c;
 }
 return ra.length.compareTo(rb.length);
}
class ModRow{
 final String id;final bool valid,compatible,supported;final bool enabled;final String? error;final Map<String,dynamic>? manifest;
 ModRow(this.id,{this.valid=false,this.compatible=false,this.supported=false,this.enabled=false,this.error,this.manifest});
 String get name=>manifest?['name']??id;String get version=>manifest?['version']??'';String get author=>manifest?['author']??'';
 List<String> get permissions=>List<String>.from(manifest?['permissions']??const []);int get priority=>manifest?['priority']??0;
}
/// The mods of this app: <root>/mods/<game>/<modId>/ with state.json {order, enabled} per game.
class ModStore{
 final Directory root;ModStore(Directory base):root=Directory('${base.path}/mods');
 Directory dir(String game){if(!modGames.contains(game))_fail('UNKNOWN_GAME',game);return Directory('${root.path}/$game');}
 ({List<String> order,List<String> enabled}) _state(String game){
  final f=childFile(dir(game),'state.json');Map<String,dynamic> s={};try{if(f.existsSync())s=readJson(f);}catch(_){}
  List<String> ids(dynamic v)=>v is List?v.whereType<String>().where(modIdPattern.hasMatch).toList():<String>[];
  return (order:ids(s['order']),enabled:ids(s['enabled']));
 }
 void _save(String game,List<String> order,List<String> enabled)=>writeJson(childFile(dir(game),'state.json'),{'order':order,'enabled':enabled});
 /// module: the installed game folder (config.json holds releaseTag and modApi), or null.
 List<ModRow> list(String game,Directory? module){
  final d=dir(game),s=_state(game),found=<ModRow>[];
  Map<String,dynamic>? config;try{if(module!=null)config=readJson(childFile(module,'config.json'));}catch(_){}
  final supported=config?['modApi']==1,version=config?['releaseTag'] as String?;
  if(d.existsSync()){
   for(final e in d.listSync(followLinks:false).whereType<Directory>()){
    final id=e.uri.pathSegments.where((x)=>x.isNotEmpty).last;
    if(id.startsWith('.')||!modIdPattern.hasMatch(id))continue;
    try{
     final m=validateModFiles(_readFolder(e)).manifest;
     if(m['id']!=id)_fail('ID_MISMATCH',m['id']);
     final content=(m['games'] as Map)[game];if(content==null)_fail('NOT_FOR_GAME',game);
     var ok=supported&&version!=null;
     if(ok&&content['minVersion']!=null&&compareRelease(version!,content['minVersion'])<0)ok=false;
     if(ok&&content['maxVersion']!=null&&compareRelease(version!,content['maxVersion'])>0)ok=false;
     found.add(ModRow(id,valid:true,supported:supported,compatible:ok,enabled:s.enabled.contains(id),manifest:m));
    }catch(err){found.add(ModRow(id,error:err is ModError?err.toString():'BAD_MOD'));}
   }
  }
  int rank(String id){final i=s.order.indexOf(id);return i<0?1<<30:i;}
  found.sort((a,b){final r=rank(a.id).compareTo(rank(b.id));if(r!=0)return r;final p=a.priority.compareTo(b.priority);return p!=0?p:a.id.compareTo(b.id);});
  return found;
 }
 /// Import a .zip for this game. The mod is installed switched off.
 ModRow importZip(String game,File file){
  if(file.lengthSync()>modLimits.archive)_fail('TOO_LARGE','archive');
  final checked=validateModFiles(readModZip(file.readAsBytesSync()));final m=checked.manifest,id=m['id'] as String;
  if((m['games'] as Map)[game]==null)_fail('NOT_FOR_GAME',game);
  final d=dir(game)..createSync(recursive:true);
  if(d.listSync().whereType<Directory>().where((x){final n=x.uri.pathSegments.where((s)=>s.isNotEmpty).last;return modIdPattern.hasMatch(n)&&n!=id;}).length>=modLimits.mods)_fail('TOO_MANY_MODS');
  final stage=Directory('${d.path}/.stage-${nonce()}'),target=Directory('${d.path}/$id'),old=Directory('${d.path}/.old-${nonce()}');
  try{
   for(final e in checked.files.entries){
    final f=File('${stage.path}/${checkModPath(e.key)}');f.parent.createSync(recursive:true);f.writeAsBytesSync(e.value,flush:true);
   }
   if(target.existsSync())target.renameSync(old.path);
   stage.renameSync(target.path);
  }finally{if(stage.existsSync())stage.deleteSync(recursive:true);if(old.existsSync())old.deleteSync(recursive:true);}
  final s=_state(game);if(!s.order.contains(id))s.order.add(id);_save(game,s.order,s.enabled);
  return ModRow(id,valid:true,manifest:m);
 }
 void setEnabled(String game,String id,bool on){
  final s=_state(game);s.enabled.remove(id);
  if(on){if(!list(game,null).any((r)=>r.id==id&&r.valid))_fail('BAD_MOD',id);s.enabled.add(id);}
  _save(game,s.order,s.enabled);
 }
 void move(String game,String id,int delta){
  final ids=list(game,null).map((r)=>r.id).toList(),i=ids.indexOf(id),j=i+(delta<0?-1:1);
  if(i<0||j<0||j>=ids.length)return;
  final t=ids[i];ids[i]=ids[j];ids[j]=t;_save(game,ids,_state(game).enabled);
 }
 void remove(String game,String id){
  if(!modIdPattern.hasMatch(id))_fail('BAD_FIELD','id');
  final target=Directory('${dir(game).path}/$id');if(target.existsSync())target.deleteSync(recursive:true);
  final s=_state(game);s.order.remove(id);s.enabled.remove(id);_save(game,s.order,s.enabled);
 }
 /// Before a launch: the enabled, valid and compatible mods as the manifest the game reads, plus the image files
 /// the host may serve (URL path → file). null when none.
 ({Map<String,dynamic> manifest,Map<String,File> assets})? prepare(String game,Directory module){
  if(!modGames.contains(game))return null;
  final rows=list(game,module).where((r)=>r.enabled&&r.valid&&r.compatible).toList();
  if(rows.isEmpty)return null;
  final assets=<String,File>{},mods=<Map<String,dynamic>>[];
  String url(String id,String a)=>'/__lucid_mods/$id/$a';
  for(final r in rows){
   final m=r.manifest!,content=jsonDecode(jsonEncode((m['games'] as Map)[game])) as Map<String,dynamic>;
   content.remove('minVersion');content.remove('maxVersion');
   for(final section in ['clubs','leagues']){
    for(final rec in ((content[section] as Map<String,dynamic>?)?.values??const [])){
     for(final k in ['crest','logo']){if(rec[k] is String)rec[k]=url(r.id,rec[k]);}
    }
   }
   for(final rec in ((content['add'] as Map?)?['clubs'] as List?)??const []){if(rec['crest'] is String)rec['crest']=url(r.id,rec['crest']);}
   for(final kind in _rts.keys){
    for(final rec in (content[kind] as List?)??const []){
     for(final k in ['emblem','portrait','icon']){if(rec[k] is String)rec[k]=url(r.id,rec[k]);}
     if(rec['sprite'] is Map)rec['sprite']['image']=url(r.id,rec['sprite']['image']);
    }
   }
   final list=<String>[];
   for(final a in List<String>.from(m['assets'])){final u=url(r.id,a);list.add(u);assets[u]=File('${dir(game).path}/${r.id}/$a');}
   mods.add({'id':r.id,'version':r.version,'name':r.name,'author':r.author,'permissions':r.permissions,'content':content,'assets':list});
  }
  Map<String,dynamic> config={};try{config=readJson(childFile(module,'config.json'));}catch(_){}
  return (manifest:{'schema':1,'game':game,'gameVersion':config['releaseTag']??'','mods':mods},assets:assets);
 }
 /// For the unified save file: the enabled mods of every game (id, version, name).
 Map<String,dynamic> enabledAll(){
  final out=<String,dynamic>{};
  for(final game in modGames){
   final rows=list(game,null).where((r)=>r.enabled&&r.valid).map((r)=>{'id':r.id,'version':r.version,'name':r.name}).toList();
   if(rows.isNotEmpty)out[game]=rows;
  }
  return out;
 }
}
