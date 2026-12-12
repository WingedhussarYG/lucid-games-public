import 'dart:io';
import 'dart:convert';
import 'package:flutter_test/flutter_test.dart';
import '../lib/mods.dart';
void main(){
 test('Import and reopen the same club mod as the desktop edition',(){
  final folder=Directory.systemTemp.createTempSync('mobile-mod-test');
  const game='touchline-manager';
  final module=Directory('../games/touchline-manager/portable');
  final store=ModStore(folder);
  try{
   final row=store.importZip(game,File('/tmp/testclub.zip'));
   expect(row.id,'sample-mod-fc');
   expect(store.prepare(game,module),isNull);
   store.setEnabled(game,row.id,true);
   final loaded=ModStore(folder).prepare(game,module)!;
   expect(loaded.assets.length,1);
   expect(loaded.assets.values.single.lengthSync(),greaterThan(50));
   File('/tmp/mobile.json').writeAsStringSync(jsonEncode(loaded.manifest));
   store.remove(game,row.id);
   expect(store.prepare(game,module),isNull);
  }finally{folder.deleteSync(recursive:true);}
 });
}
