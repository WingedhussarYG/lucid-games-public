import 'dart:io';
import 'package:flutter/widgets.dart';
import 'common.dart';
const languages = {'ko':'한국어','en':'English','es':'Español','ja':'日本語','zh':'简体中文','de':'Deutsch','fr':'Français'};
String preference='auto';
String downloadedLanguage='';
String get language {
 if(languages.containsKey(preference))return preference;
 if(languages.containsKey(downloadedLanguage))return downloadedLanguage;
 for(final locale in WidgetsBinding.instance.platformDispatcher.locales){if(languages.containsKey(locale.languageCode))return locale.languageCode;}
 return 'en';
}
void readLanguage(Directory root){
 final f=childFile(root,'language.json');if(f.existsSync()){final d=readJson(f);preference=d['choice']??'auto';}
}
void saveLanguage(Directory root){writeJson(childFile(root,'language.json'),{'choice':preference});}
String tr(String ko){return strings[ko]?[languages.keys.toList().indexOf(language)]??ko;}
String gameName(String id)=>tr(mobileGames[id]??desktopGames[id]??id);
const strings=<String,List<String>>{
"언어":["언어","Language","Idioma","言語","语言","Sprache","Langue"],
"자동":["자동","Auto","Automático","自動","自动","Automatisch","Automatique"],
"스포츠 엠파이어 계열":["스포츠 엠파이어 계열","Sports Empire games","Juegos de Sports Empire","スポーツエンパイアシリーズ","体育帝国系列","Sports-Empire-Reihe","Jeux Sports Empire"],
"항해 및 우주개척 계열":["항해 및 우주개척 계열","Sea and space exploration","Exploración marítima y espacial","航海・宇宙開拓シリーズ","航海与太空探索","See- und Weltraumerkundung","Exploration maritime et spatiale"],
"전략 시뮬레이션 계열":["전략 시뮬레이션 계열","Strategy simulations","Simulación estratégica","戦略シミュレーションシリーズ","策略模拟","Strategiesimulationen","Simulations de stratégie"],
"다운로드":["다운로드","Download","Descargar","ダウンロード","下载","Herunterladen","Télécharger"],
"통합 세이브 불러오기":["통합 세이브 불러오기","Import unified save","Importar la copia unificada","統合セーブを読み込む","导入统一存档","Gemeinsamen Spielstand importieren","Importer la sauvegarde unifiée"],
"취소":["취소","Cancel","Cancelar","キャンセル","取消","Abbrechen","Annuler"],
"일반 모드":["일반 모드","Regular mode","Modo normal","通常モード","普通模式","Normaler Modus","Mode normal"],
"샌드박스 모드":["샌드박스 모드","Sandbox mode","Modo libre","サンドボックスモード","沙盒模式","Sandbox-Modus","Mode bac à sable"],
"플레이 모드":["플레이 모드","Game mode","Modo de juego","プレイモード","游戏模式","Spielmodus","Mode de jeu"],
"복원할 진행 선택":["복원할 진행 선택","Choose progress to restore","Elige la partida que quieres recuperar","復元する進行状況を選択","选择要恢复的进度","Spielstand zur Wiederherstellung auswählen","Choisir la progression à restaurer"],
"런처로 돌아가기":["런처로 돌아가기","Return to launcher","Volver al lanzador","ランチャーに戻る","返回启动器","Zurück zum Launcher","Revenir au lanceur"],
"현재 연결된 모든 게임":["현재 연결된 모든 게임","All currently linked games","Todos los juegos vinculados","現在連携中の全ゲーム","当前关联的全部游戏","Alle derzeit verknüpften Spiele","Tous les jeux actuellement associés"],
"계속":["계속","Continue","Continuar","続ける","继续","Weiter","Continuer"],
"목록 업데이트":["목록 업데이트","Refresh catalog","Actualizar catálogo","一覧を更新","刷新目录","Katalog aktualisieren","Actualiser le catalogue"],
"플레이":["플레이","Play","Jugar","プレイ","开始游戏","Spielen","Jouer"],
"다운로드 연결 필요":["다운로드 연결 필요","Connect to download","Conéctate para descargar","ダウンロードには接続が必要です","联网下载","Zum Download verbinden","Connexion requise pour télécharger"],
"업데이트 다운로드":["업데이트 다운로드","Download update","Descargar actualización","アップデートをダウンロード","下载更新","Update herunterladen","Télécharger la mise à jour"],
"통합 세이브 내보내기":["통합 세이브 내보내기","Export unified save","Exportar partida unificada","統合セーブを書き出す","导出统一存档","Spielstand exportieren","Exporter la sauvegarde unifiée"],
"세이브 내보내기":["세이브 내보내기","Export saves","Exportar partidas","セーブを書き出す","导出存档","Spielstände exportieren","Exporter les sauvegardes"],
"세이브 불러오기":["세이브 불러오기","Import saves","Importar partidas","セーブを読み込む","导入存档","Spielstände importieren","Importer les sauvegardes"],
"카탈로그에 연결할 수 없습니다. 이미 받은 게임은 오프라인으로 실행할 수 있습니다.":["카탈로그에 연결할 수 없습니다. 이미 받은 게임은 오프라인으로 실행할 수 있습니다.","Catalog offline. Downloaded games are available.","Catálogo sin conexión. Puedes jugar a los juegos descargados.","一覧に接続できません。ダウンロード済みのゲームはオフラインで遊べます。","目录离线。仍可游玩已下载的游戏。","Katalog offline. Heruntergeladene Spiele sind verfügbar.","Catalogue hors ligne. Les jeux téléchargés restent disponibles."],
"먼저 게임을 다운로드하세요.":["먼저 게임을 다운로드하세요.","Download the game first.","Descarga el juego primero.","先にゲームをダウンロードしてください。","请先下载游戏。","Zuerst das Spiel herunterladen.","Téléchargez d’abord le jeu."],
"저장 파일 처리 중단":["저장 파일 처리 중단","Save transfer interrupted","Transferencia interrumpida","セーブ転送が中断されました","存档传输中断","Übertragung unterbrochen","Transfert interrompu"],
"선택한 파일을 열 수 없습니다.":["선택한 파일을 열 수 없습니다.","Cannot open this file.","No se puede abrir el archivo.","選択したファイルを開けません。","无法打开所选文件。","Datei kann nicht geöffnet werden.","Impossible d’ouvrir ce fichier."],
"512 MB 제한":["512 MB 제한","512 MB limit","Límite de 512 MB","上限512 MB","上限 512 MB","Limit: 512 MB","Limite de 512 Mo"],
"파일에 포함된 슬롯을 복원합니다. 기존 슬롯과 겹치면 불러온 진행 기록을 사용합니다.":["파일에 포함된 슬롯을 복원합니다. 기존 슬롯과 겹치면 불러온 진행 기록을 사용합니다.","Restore the slots in this file? Matching slots will be replaced.","¿Restaurar las ranuras del archivo? Las coincidentes se reemplazarán.","ファイルのスロットを復元しますか？同じスロットは上書きされます。","恢复文件中的存档槽？同名存档将被替换。","Speicherplätze aus der Datei wiederherstellen? Gleiche Plätze werden ersetzt.","Restaurer les emplacements de ce fichier ? Les emplacements correspondants seront remplacés."],
"이전 버전 세이브를 공개판으로 변환했습니다: 게임 {n}개, 버린 항목 {m}개.":["이전 버전 세이브를 공개판으로 변환했습니다: 게임 {n}개, 버린 항목 {m}개.","Saves from the previous version were converted for the public edition: {n} game(s), {m} item(s) dropped.","Las partidas de la versión anterior se han convertido para la edición pública: {n} juego(s), {m} elemento(s) descartado(s).","以前のバージョンのセーブを公開版に変換しました：ゲーム{n}本、破棄した項目{m}件。","已将旧版本存档转换为公开版：{n} 款游戏，舍弃 {m} 项。","Spielstände der vorherigen Version wurden für die öffentliche Ausgabe umgewandelt: {n} Spiel(e), {m} Eintrag/Einträge verworfen.","Les sauvegardes de la version précédente ont été converties pour l’édition publique : {n} jeu(x), {m} élément(s) abandonné(s)."],
"이 게임의 현재 판은 이전 버전 세이브 변환을 아직 지원하지 않습니다":["이 게임의 현재 판은 이전 버전 세이브 변환을 아직 지원하지 않습니다","this version of the game cannot convert saves from the previous version yet","esta versión del juego aún no puede convertir partidas de la versión anterior","このゲームの現在の版は以前のバージョンのセーブ変換にまだ対応していません","该游戏的当前版本尚不支持转换旧版本存档","diese Version des Spiels kann Spielstände der vorherigen Version noch nicht umwandeln","cette version du jeu ne sait pas encore convertir les sauvegardes de la version précédente"],
"PC 또는 웹사이트에서 변환하세요":["PC 또는 웹사이트에서 변환하세요","convert it on a PC or on the website","conviértela en un PC o en el sitio web","PCまたはウェブサイトで変換してください","请在电脑或网站上转换","auf einem PC oder auf der Website umwandeln","convertissez-la sur un PC ou sur le site web"],
"변환하지 못함":["변환하지 못함","Not converted","No convertido","変換できませんでした","未能转换","Nicht umgewandelt","Non converti"],
"불러왔습니다.":["불러왔습니다.","Imported.","Importado.","読み込みました。","已导入。","Importiert.","Importation terminée."],
"기기 저장됨":["기기 저장됨","Downloaded","Descargado","ダウンロード済み","已下载","Heruntergeladen","Téléchargé"],
"다운로드 완료":["다운로드 완료","Download complete","Descarga completada","ダウンロード完了","下载完成","Download abgeschlossen","Téléchargement terminé"],
"이전 기록":["이전 기록","Earlier save","Partida anterior","以前のセーブ","先前存档","Früherer Spielstand","Sauvegarde antérieure"],
"이전 기록 목록이 잘못되었습니다.":["이전 기록 목록이 잘못되었습니다.","Check the unified save file format.","Comprueba el formato de la copia unificada.","統合セーブファイルの形式を確認してください。","请检查统一存档的格式。","Überprüfe das Format der gemeinsamen Speicherdatei.","Vérifiez le format du fichier de sauvegarde unifié."],
"이전 기록 형식이 잘못되었습니다.":["이전 기록 형식이 잘못되었습니다.","Check the unified save file format.","Comprueba el formato de la copia unificada.","統合セーブファイルの形式を確認してください。","请检查统一存档的格式。","Überprüfe das Format der gemeinsamen Speicherdatei.","Vérifiez le format du fichier de sauvegarde unifié."],
"이전 세이브 형식이 잘못되었습니다.":["이전 세이브 형식이 잘못되었습니다.","Check the unified save file format.","Comprueba el formato de la copia unificada.","統合セーブファイルの形式を確認してください。","请检查统一存档的格式。","Überprüfe das Format der gemeinsamen Speicherdatei.","Vérifiez le format du fichier de sauvegarde unifié."],
"지원하지 않는 통합 세이브입니다.":["지원하지 않는 통합 세이브입니다.","Check the unified save file format.","Comprueba el formato de la copia unificada.","統合セーブファイルの形式を確認してください。","请检查统一存档的格式。","Überprüfe das Format der gemeinsamen Speicherdatei.","Vérifiez le format du fichier de sauvegarde unifié."],
"이 기기에서는 플레이 불가":["이 기기에서는 플레이 불가","Not playable on this device","No disponible en este dispositivo","この端末ではプレイ不可","此设备无法游玩","Auf diesem Gerät nicht spielbar","Non jouable sur cet appareil"],
"휴대폰·태블릿에서는 플레이할 수 없습니다. 키보드와 마우스가 있는 데스크톱 컴퓨터에서 플레이하세요.":["휴대폰·태블릿에서는 플레이할 수 없습니다. 키보드와 마우스가 있는 데스크톱 컴퓨터에서 플레이하세요.","Not playable on phones and tablets. Play it on a desktop computer with a keyboard and mouse.","No se puede jugar en móviles ni tabletas. Juégalo en un ordenador con teclado y ratón.","スマートフォン・タブレットではプレイできません。キーボードとマウスのあるパソコンでプレイしてください。","手机和平板电脑无法游玩。请在配有键盘和鼠标的电脑上游玩。","Auf Smartphones und Tablets nicht spielbar. Bitte an einem Computer mit Tastatur und Maus spielen.","Non jouable sur téléphone ni sur tablette. Jouez-y sur un ordinateur avec clavier et souris."],
};
String gameLanguage(String id,String code){
 const regional={'ko':'ko-KR','en':'en-GB','es':'es-ES','ja':'ja-JP','zh':'zh-CN','de':'de-DE','fr':'fr-FR'};
 if(id=='chronica-divina'&&['ko','ja','de','fr'].contains(code))return code;
 if(id=='gridiron-manager'&&code=='en')return 'en-US';
 return regional[code]??'en-GB';
}
