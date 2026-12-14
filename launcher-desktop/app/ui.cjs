'use strict';
(()=>{
 const root=document.documentElement,key='lucid.launcher.theme.v1';
 const labels={ko:['어두운 화면','밝은 화면'],en:['Dark','Light'],ja:['ダーク','ライト'],zh:['深色','浅色'],es:['Oscuro','Claro'],fr:['Sombre','Clair'],de:['Dunkel','Hell']};
 const set=v=>{root.dataset.theme=v==='light'?'light':'dark'};
 try{set(localStorage.getItem(key))}catch{set('dark')}
 function init(){
  const b=document.getElementById('launcher-theme');if(!b)return;
  const draw=()=>{const dark=root.dataset.theme==='dark',l=labels[root.lang.slice(0,2)]||labels.en;
   b.textContent=(dark?'☀ ':'☾ ')+l[dark?1:0];b.title=b.textContent};
  draw();new MutationObserver(draw).observe(root,{attributes:true,attributeFilter:['lang']});
  b.onclick=()=>{set(root.dataset.theme==='dark'?'light':'dark');draw();try{localStorage.setItem(key,root.dataset.theme)}catch{}};
  window.addEventListener('storage',e=>{if(e.key===key){set(e.newValue);draw()}});
 }
 if(document.readyState==='loading')document.addEventListener('DOMContentLoaded',init);else init();
})();

const names={
 ko:['게임 라이브러리','목록 새로고침','공략 위키','웹사이트','통합 세이브','진행은 기기에 자동 저장됩니다. 전체 게임의 진행을 파일 하나로 옮길 수 있습니다.','세이브 내보내기','세이브 불러오기','다운로드','플레이','샌드박스','업데이트','다운로드 전','오프라인 · 내려받은 게임을 플레이할 수 있습니다.','전체 게임의 세이브를 이 파일에서 복원할까요? 파일에 포함된 같은 슬롯의 진행을 대체합니다.','파일 처리 완료','런처로 돌아가기','보기','다운로드 목록 확인 중','이전 버전 세이브를 공개판으로 변환했습니다: 게임 {n}개, 버린 항목 {m}개.','변환하지 못함','이 게임의 현재 판은 이전 버전 세이브 변환을 아직 지원하지 않습니다','먼저 게임을 다운로드하세요','키보드와 마우스로 플레이해야 원활합니다.'],
 en:['Game library','Refresh catalog','Strategy wiki','Website','Unified saves','Progress is saved on this device. Transfer your games in a single file.','Export saves','Import saves','Download','Play','Sandbox','Update','Not downloaded','Offline · Downloaded games are available.','Restore the saves in this file? Matching slots will be replaced.','Transfer complete','Return to launcher','View','Waiting for catalog','Saves from the previous version were converted for the public edition: {n} game(s), {m} item(s) dropped.','Not converted','this version of the game cannot convert saves from the previous version yet','download the game first','A keyboard and mouse are needed to play properly.'],
 ja:['ゲームライブラリ','一覧を更新','攻略Wiki','ウェブサイト','統合セーブ','進行状況は端末に自動保存されます。全ゲームを1つのファイルで移行できます。','書き出す','読み込む','ダウンロード','プレイ','サンドボックス','更新','未ダウンロード','オフライン · ダウンロード済みのゲームをプレイできます。','ファイル内の同じスロットの進行状況を置き換えますか？','転送完了','ライブラリに戻る','表示','一覧を待機中','以前のバージョンのセーブを公開版に変換しました：ゲーム{n}本、破棄した項目{m}件。','変換できませんでした','このゲームの現在の版は以前のバージョンのセーブ変換にまだ対応していません','先にゲームをダウンロードしてください','快適に遊ぶにはキーボードとマウスが必要です。'],
 zh:['游戏库','刷新目录','攻略百科','网站','统一存档','游戏进度自动保存在本机。可使用一个文件传输所有游戏存档。','导出存档','导入存档','下载','开始游戏','沙盒','更新','未下载','离线 · 可运行已下载的游戏。','恢复此文件中的存档并替换对应槽位吗？','传输完成','返回游戏库','视图','等待游戏目录','已将旧版本存档转换为公开版：{n} 款游戏，舍弃 {m} 项。','未能转换','该游戏的当前版本尚不支持转换旧版本存档','请先下载游戏','需要键盘和鼠标才能顺畅游玩。'],
 de:['Spielbibliothek','Katalog laden','Strategie-Wiki','Website','Spielstände','Der Fortschritt wird auf diesem Gerät gespeichert. Alle Spiele lassen sich in einer Datei übertragen.','Exportieren','Importieren','Herunterladen','Spielen','Sandbox','Aktualisieren','Nicht heruntergeladen','Offline · Heruntergeladene Spiele sind verfügbar.','Spielstände wiederherstellen? Passende Speicherplätze werden ersetzt.','Übertragung abgeschlossen','Zur Bibliothek','Ansicht','Katalog ausstehend','Spielstände der vorherigen Version wurden für die öffentliche Ausgabe umgewandelt: {n} Spiel(e), {m} Eintrag/Einträge verworfen.','Nicht umgewandelt','diese Version des Spiels kann Spielstände der vorherigen Version noch nicht umwandeln','lade das Spiel zuerst herunter','Für flüssiges Spielen werden Tastatur und Maus benötigt.'],
 fr:['Bibliothèque','Actualiser','Wiki stratégique','Site web','Sauvegardes','La progression est enregistrée sur cet appareil. Transférez tous les jeux dans un seul fichier.','Exporter','Importer','Télécharger','Jouer','Bac à sable','Mettre à jour','À télécharger','Hors connexion · Vos jeux téléchargés sont disponibles.','Restaurer ces sauvegardes et remplacer les emplacements correspondants ?','Transfert terminé','Retour à la bibliothèque','Affichage','Catalogue en attente','Les sauvegardes de la version précédente ont été converties pour l’édition publique : {n} jeu(x), {m} élément(s) abandonné(s).','Non converti','cette version du jeu ne sait pas encore convertir les sauvegardes de la version précédente','téléchargez d’abord le jeu','Clavier et souris nécessaires pour jouer correctement.'],
 es:['Biblioteca','Actualizar catálogo','Wiki de estrategia','Sitio web','Partidas guardadas','El progreso se guarda en este dispositivo. Transfiere todos los juegos en un archivo.','Exportar','Importar','Descargar','Jugar','Modo libre','Actualizar','Sin descargar','Sin conexión · Los juegos descargados están disponibles.','¿Restaurar los datos del archivo y reemplazar las ranuras correspondientes?','Transferencia completada','Volver a la biblioteca','Vista','Esperando catálogo','Las partidas de la versión anterior se han convertido para la edición pública: {n} juego(s), {m} elemento(s) descartado(s).','No convertido','esta versión del juego aún no puede convertir partidas de la versión anterior','descarga primero el juego','Para jugar bien hacen falta teclado y ratón.'],
};
const titles={'azure-voyage':'Azure Voyage','chronica-divina':'Chronica Divina','bluewater-command':'Bluewater Command','touchline-manager':'Touchline Manager','dugout-manager':'Dugout Manager','court-manager':'Court Manager','gridiron-manager':'Gridiron Manager','pit-manager':'Pit Manager','e-champion-manager':'e-Champion Manager','sports-empire':'Sports Empire','world-of-realms':'World of Realms','colliding-worlds':'The Colliding Worlds'};
const collections=[
 ['sports-empire','touchline-manager','dugout-manager','court-manager','gridiron-manager','pit-manager','e-champion-manager'],
 ['azure-voyage','chronica-divina','bluewater-command'],
 ['world-of-realms','colliding-worlds']
];
const headings={
 ko:['스포츠 엠파이어 계열','항해 및 우주개척 계열','전략 시뮬레이션 계열'],
 en:['Sports Empire series','Voyages and space exploration','Strategy simulations'],
 ja:['スポーツエンパイアシリーズ','航海・宇宙開拓','戦略シミュレーション'],
 zh:['体育帝国系列','航海与太空开拓','战略模拟'],
 de:['Sports-Empire-Reihe','Seefahrt und Weltraumerschließung','Strategiesimulationen'],
 fr:['Série Sports Empire','Navigation et exploration spatiale','Simulations de stratégie'],
 es:['Serie Sports Empire','Navegación y exploración espacial','Simuladores de estrategia'],
};
const edition={ko:'일반 공개판',en:'Public edition',ja:'一般公開版',zh:'公开版',de:'Öffentliche Ausgabe',fr:'Édition publique',es:'Edición pública'};
const $=s=>document.querySelector(s),api=window.launcher,language=$('#lang');
// Mods panel (one game at a time). Mods are data and images that users make; see docs/MODDING.md.
const modWords={
 ko:{mods:'모드',title:'모드 · {0}',notice:'모드는 사용자가 만든 것입니다. Lucid Games는 모드를 검토하거나 보증하지 않습니다. 모드에는 다른 사람에게 권리가 있는 이름이나 이미지가 들어 있을 수 있으며, 무엇을 설치하고 쓸지는 사용자 책임입니다. 모드에는 데이터와 이미지만 들어갈 수 있고, 프로그램 코드가 든 파일은 거부합니다.',import:'.zip 가져오기',folder:'모드 폴더 열기',template:'모드 템플릿 내보내기',close:'닫기',none:'이 게임에 설치된 모드가 없습니다.',on:'사용',up:'위로',down:'아래로',remove:'삭제',confirmRemove:'이 모드를 삭제할까요? 이 컴퓨터에서 모드 파일이 지워집니다.',confirmImport:'계속할까요?',unsupported:'이 게임의 현재 판은 아직 모드를 지원하지 않습니다.',notInstalled:'먼저 게임을 다운로드하세요.',incompatible:'설치된 게임 판과 맞지 않음',invalid:'거부됨',order:'변경은 다음에 게임을 시작할 때 반영됩니다. 모드는 이 순서대로 적용되며, 아래쪽 모드가 우선합니다.',modded:'모드 적용',imported:'가져옴: {0} (꺼진 상태)',templateDone:'템플릿을 만들었습니다: {0}',by:'제작',perm:{names:'이름',images:'이미지',text:'문구',add:'새 항목','rts-factions':'세력','rts-units':'유닛','rts-buildings':'건물','rts-abilities':'능력'}},
 en:{mods:'Mods',title:'Mods · {0}',notice:'Mods are made by users. Lucid Games does not check or endorse them. A mod may contain names or images whose rights belong to others; you are responsible for what you install and use. Mods contain data and images only; files with program code are refused.',import:'Import .zip',folder:'Open mods folder',template:'Export mod template',close:'Close',none:'No mods are installed for this game.',on:'On',up:'Move up',down:'Move down',remove:'Remove',confirmRemove:'Remove this mod? Its files are deleted from this computer.',confirmImport:'Continue?',unsupported:'This version of the game does not support mods yet.',notInstalled:'Download the game first.',incompatible:'Not for the installed game version',invalid:'Rejected',order:'Changes apply the next time the game starts. Mods are applied in this order; a mod lower in the list wins.',modded:'Modded',imported:'Imported: {0} (switched off)',templateDone:'Template written: {0}',by:'by',perm:{names:'names',images:'images',text:'text',add:'new entries','rts-factions':'factions','rts-units':'units','rts-buildings':'buildings','rts-abilities':'abilities'}},
 ja:{mods:'MOD',title:'MOD · {0}',notice:'MODはユーザーが作成したものです。Lucid GamesはMODを確認・保証しません。MODには他者に権利がある名前や画像が含まれる場合があり、何をインストールして使うかは利用者の責任です。MODに入れられるのはデータと画像だけで、プログラムコードを含むファイルは拒否されます。',import:'.zipを読み込む',folder:'MODフォルダーを開く',template:'MODテンプレートを書き出す',close:'閉じる',none:'このゲームにインストールされたMODはありません。',on:'有効',up:'上へ',down:'下へ',remove:'削除',confirmRemove:'このMODを削除しますか？このコンピューターからファイルが削除されます。',confirmImport:'続けますか？',unsupported:'このゲームの現在の版はまだMODに対応していません。',notInstalled:'先にゲームをダウンロードしてください。',incompatible:'インストール済みのゲームの版に対応していません',invalid:'拒否',order:'変更は次にゲームを起動したときに反映されます。MODはこの順に適用され、下にあるMODが優先されます。',modded:'MOD適用',imported:'読み込みました: {0}（無効の状態）',templateDone:'テンプレートを書き出しました: {0}',by:'作成',perm:{names:'名前',images:'画像',text:'テキスト',add:'新規項目','rts-factions':'勢力','rts-units':'ユニット','rts-buildings':'建物','rts-abilities':'能力'}},
 zh:{mods:'模组',title:'模组 · {0}',notice:'模组由用户制作。Lucid Games 不审核也不认可模组。模组可能包含权利属于他人的名称或图片，安装和使用什么由你自行负责。模组只能包含数据和图片，含有程序代码的文件会被拒绝。',import:'导入 .zip',folder:'打开模组文件夹',template:'导出模组模板',close:'关闭',none:'此游戏没有安装模组。',on:'启用',up:'上移',down:'下移',remove:'删除',confirmRemove:'删除此模组吗？其文件将从这台电脑中删除。',confirmImport:'要继续吗？',unsupported:'该游戏的当前版本尚不支持模组。',notInstalled:'请先下载游戏。',incompatible:'与已安装的游戏版本不符',invalid:'已拒绝',order:'更改将在下次启动游戏时生效。模组按此顺序应用，列表中靠下的模组优先。',modded:'已启用模组',imported:'已导入：{0}（未启用）',templateDone:'已写出模板：{0}',by:'作者',perm:{names:'名称',images:'图片',text:'文字',add:'新条目','rts-factions':'阵营','rts-units':'单位','rts-buildings':'建筑','rts-abilities':'技能'}},
 de:{mods:'Mods',title:'Mods · {0}',notice:'Mods werden von Nutzern erstellt. Lucid Games prüft sie nicht und unterstützt sie nicht. Ein Mod kann Namen oder Bilder enthalten, an denen andere die Rechte haben; du bist für das verantwortlich, was du installierst und nutzt. Mods enthalten nur Daten und Bilder; Dateien mit Programmcode werden abgelehnt.',import:'.zip importieren',folder:'Mod-Ordner öffnen',template:'Mod-Vorlage exportieren',close:'Schließen',none:'Für dieses Spiel sind keine Mods installiert.',on:'An',up:'Nach oben',down:'Nach unten',remove:'Entfernen',confirmRemove:'Diesen Mod entfernen? Seine Dateien werden von diesem Computer gelöscht.',confirmImport:'Fortfahren?',unsupported:'Diese Version des Spiels unterstützt noch keine Mods.',notInstalled:'Lade das Spiel zuerst herunter.',incompatible:'Passt nicht zur installierten Spielversion',invalid:'Abgelehnt',order:'Änderungen gelten ab dem nächsten Spielstart. Mods werden in dieser Reihenfolge angewendet; ein weiter unten stehender Mod hat Vorrang.',modded:'Mit Mods',imported:'Importiert: {0} (ausgeschaltet)',templateDone:'Vorlage geschrieben: {0}',by:'von',perm:{names:'Namen',images:'Bilder',text:'Texte',add:'neue Einträge','rts-factions':'Fraktionen','rts-units':'Einheiten','rts-buildings':'Gebäude','rts-abilities':'Fähigkeiten'}},
 fr:{mods:'Mods',title:'Mods · {0}',notice:'Les mods sont créés par des utilisateurs. Lucid Games ne les vérifie pas et ne les cautionne pas. Un mod peut contenir des noms ou des images dont les droits appartiennent à d’autres ; vous êtes responsable de ce que vous installez et utilisez. Les mods ne contiennent que des données et des images ; les fichiers contenant du code sont refusés.',import:'Importer un .zip',folder:'Ouvrir le dossier des mods',template:'Exporter un modèle de mod',close:'Fermer',none:'Aucun mod n’est installé pour ce jeu.',on:'Activé',up:'Monter',down:'Descendre',remove:'Supprimer',confirmRemove:'Supprimer ce mod ? Ses fichiers seront effacés de cet ordinateur.',confirmImport:'Continuer ?',unsupported:'Cette version du jeu ne prend pas encore en charge les mods.',notInstalled:'Téléchargez d’abord le jeu.',incompatible:'Ne correspond pas à la version installée du jeu',invalid:'Refusé',order:'Les changements s’appliquent au prochain lancement du jeu. Les mods sont appliqués dans cet ordre ; un mod placé plus bas l’emporte.',modded:'Moddé',imported:'Importé : {0} (désactivé)',templateDone:'Modèle écrit : {0}',by:'par',perm:{names:'noms',images:'images',text:'textes',add:'nouvelles entrées','rts-factions':'factions','rts-units':'unités','rts-buildings':'bâtiments','rts-abilities':'capacités'}},
 es:{mods:'Mods',title:'Mods · {0}',notice:'Los mods los crean los usuarios. Lucid Games no los revisa ni los respalda. Un mod puede contener nombres o imágenes cuyos derechos pertenecen a otros; tú eres responsable de lo que instalas y usas. Los mods solo contienen datos e imágenes; se rechazan los archivos con código.',import:'Importar .zip',folder:'Abrir la carpeta de mods',template:'Exportar plantilla de mod',close:'Cerrar',none:'No hay mods instalados para este juego.',on:'Activado',up:'Subir',down:'Bajar',remove:'Eliminar',confirmRemove:'¿Eliminar este mod? Sus archivos se borrarán de este equipo.',confirmImport:'¿Continuar?',unsupported:'Esta versión del juego aún no admite mods.',notInstalled:'Descarga primero el juego.',incompatible:'No es para la versión instalada del juego',invalid:'Rechazado',order:'Los cambios se aplican la próxima vez que inicies el juego. Los mods se aplican en este orden; el que está más abajo tiene prioridad.',modded:'Con mods',imported:'Importado: {0} (desactivado)',templateDone:'Plantilla creada: {0}',by:'de',perm:{names:'nombres',images:'imágenes',text:'textos',add:'nuevas entradas','rts-factions':'facciones','rts-units':'unidades','rts-buildings':'edificios','rts-abilities':'habilidades'}},
};
const M=()=>modWords[language.value]||modWords.en,fill=(text,v)=>text.replace('{0}',v);
let openMods=null;
async function modsPanel(id,t){
 const w=M(),info=await api.mods(id),panel=document.createElement('section'),head=document.createElement('div'),h=document.createElement('h2'),notice=document.createElement('p'),tools=document.createElement('div'),list=document.createElement('ol');
 panel.id='mods';panel.className='mods';panel.setAttribute('aria-labelledby','mods-title');h.id='mods-title';h.textContent=fill(w.title,language.value==='ko'?byIdTitle(id):titles[id]);
 notice.className='mods-notice';notice.textContent=w.notice;head.className='mods-head';tools.className='actions';
 const disabled=running;
 const close=document.createElement('button');close.textContent=w.close;close.onclick=()=>{openMods=null;render();};
 const icon=document.createElement('img');icon.src='icons/'+id+'.svg';icon.alt='';icon.width=48;icon.height=48;head.append(icon,h,close);panel.append(head,notice);
 if(!info.installed||!info.supported){const p=document.createElement('p');p.textContent=info.installed?w.unsupported:w.notInstalled;panel.append(p);return panel;}
 tools.append(button(w.import,async()=>{if(!confirm(w.notice+'\n\n'+w.confirmImport))return;const r=await api.modImport(id);if(r)info2(fill(w.imported,r.name+' '+r.version));},disabled,true),
  button(w.folder,()=>api.modFolder(id),disabled),button(w.template,async()=>{const r=await api.modTemplate(id);if(r)info2(fill(w.templateDone,r));},disabled));
 panel.append(tools);
 const order=document.createElement('p');order.className='mods-order';order.textContent=w.order;
 if(!info.items.length){const p=document.createElement('p');p.textContent=w.none;panel.append(p);return panel;}
 panel.append(order,list);
 info.items.forEach((m,i)=>{
  const li=document.createElement('li'),label=document.createElement('label'),box=document.createElement('input'),name=document.createElement('b'),meta=document.createElement('small'),state=document.createElement('small'),row=document.createElement('div');
  li.className='mod'+(m.enabled?' on':'')+(m.valid?'':' invalid');li.dataset.mod=m.id;
  box.type='checkbox';box.checked=!!m.enabled;box.disabled=disabled||!m.valid;box.onchange=()=>perform(()=>api.modEnable(id,m.id,box.checked));
  name.textContent=m.valid?m.name+' '+m.version:m.id;
  meta.textContent=m.valid?[w.by+' '+m.author,(m.permissions||[]).map(p=>w.perm[p]||p).join(', '),m.description].filter(Boolean).join(' · '):'';
  state.className='mod-state';state.textContent=!m.valid?w.invalid+': '+m.error+(m.detail?' ('+m.detail+')':''):!m.compatible?w.incompatible:'';
  label.append(box,' ',w.on);row.className='mod-actions';
  row.append(button(w.up,()=>api.modMove(id,m.id,-1),disabled||i===0),button(w.down,()=>api.modMove(id,m.id,1),disabled||i===info.items.length-1),button(w.remove,async()=>{if(confirm(w.confirmRemove))await api.modRemove(id,m.id);},disabled));
  row.querySelectorAll('button').forEach((b,k)=>b.setAttribute('aria-label',[w.up,w.down,w.remove][k]+' · '+(m.name||m.id)));
  li.append(label,name,meta,state,row);list.append(li);
 });
 return panel;
}
const byIdTitle=id=>({'azure-voyage':'청해의 항로','chronica-divina':'신성 연대기','bluewater-command':'대양 함대','touchline-manager':'터치라인 매니저','dugout-manager':'더그아웃 매니저','court-manager':'코트 매니저','gridiron-manager':'그리드아이언 매니저','pit-manager':'피트 매니저','e-champion-manager':'e-챔피언 매니저','sports-empire':'스포츠 엠파이어','world-of-realms':'왕국의 세계','colliding-worlds':'충돌하는 세계'})[id]||id;
let pendingInfo='';const info2=v=>{pendingInfo=v;};

language.value=[localStorage.getItem('lgp.lang'),new URLSearchParams(location.search).get('lang'),...(navigator.languages||[navigator.language]).map(tag=>tag.toLowerCase().split('-')[0]),'en'].find(code=>Object.hasOwn(names,code));
let info='',running=false,progress=null;
const L=()=>names[language.value]||names.ko;
// result of importing a previous-edition file: converted game count, dropped items, and games that could not convert
const converted=(v,t)=>{
 const failed=(v.failed||[]).map(f=>(titles[f.game]||f.game)+': '+(f.error==='NO_MIGRATION'?t[21]:f.error==='NOT_INSTALLED'?t[22]:f.error));
 return (v.converted?t[19].replace('{n}',v.converted).replace('{m}',v.dropped||0):t[20])+(failed.length?' · '+(v.converted?t[20]+': ':'')+failed.join(' / '):'');
};
function button(title,fn,disable,primary=false){
 const b=document.createElement('button');b.textContent=title;b.disabled=disable;b.className=primary?'primary':'';b.onclick=()=>perform(fn);return b;
}
async function perform(fn){
 if(running)return;running=true;info='';
 try{await render();await fn();if(pendingInfo){info=pendingInfo;pendingInfo='';}}catch(error){pendingInfo='';info=error.message.replace(/^Error invoking remote method '[^']+': (Error: )?/, '');}
 finally{running=false;progress=null;await render();}
}
async function render(){
 await api.language(language.value);const state=await api.state(),t=L();document.documentElement.lang=language.value;
 $('#edition').textContent=edition[language.value];
 $('#heading').textContent=t[0];$('#savesTitle').textContent=t[4];$('#autosave').textContent=t[5];
 const map={refresh:1,wiki:2,website:3,export:6,import:7};
 for(const el of document.querySelectorAll('[data-key]')){
   const k=el.dataset.key;el.textContent=t[map[k]];el.disabled=running||state.busy;
   el.onclick=()=>perform(async()=>{if(k==='import'&&!confirm(t[14]))return;const v=await api[k](language.value);if(['export','import'].includes(k)&&v!==null)info=typeof v==='object'?converted(v,t):t[15]+' · '+v;});
 }
 $('#status').textContent=progress?progress:info||(state.offline?t[13]:'');
 let panel=null;if(openMods){try{panel=await modsPanel(openMods,t);}catch(e){openMods=null;info=String(e.message||e);}}
 const host=$('#games');host.replaceChildren();if(panel)host.append(panel);
 const byId=new Map(state.items.map(a=>[a.id,a]));
 collections.forEach((ids,i)=>{
  const section=document.createElement('section'),title=document.createElement('h2'),grid=document.createElement('div');
  section.className='game-group';title.id='group-'+i;title.textContent=(headings[language.value]||headings.en)[i];
  section.setAttribute('aria-labelledby',title.id);grid.className='game-grid';section.append(title,grid);host.append(section);
  for(const id of ids){
   const a=byId.get(id);if(!a)continue;
   const card=document.createElement('article'),img=document.createElement('img'),h=document.createElement('h3'),ver=document.createElement('small'),controls=document.createElement('div');
   card.className='card';img.src='icons/'+a.id+'.svg';img.alt='';h.textContent=language.value==='ko'?a.title:titles[a.id];ver.textContent=a.installed||a.latest||t[18];controls.className='actions';
   const disabled=state.busy||running;
   if(a.installed){
     const labels={lang:language.value,library:t[0],back:t[16],wiki:t[2],view:t[17],modded:M().modded};
     controls.append(button(t[9],()=>api.play(a.id,'player',labels),disabled,true));
     if(a.kind!=='static')controls.append(button(t[10],()=>api.play(a.id,'sandbox',labels),disabled));
     if(a.kind!=='static'||a.modApi){const b=button(M().mods+(a.mods?' · '+a.mods:''),async()=>{openMods=openMods===a.id?null:a.id;},disabled);b.dataset.mods=a.id;b.setAttribute('aria-expanded',String(openMods===a.id));controls.append(b);}
   }
   if(!a.installed||a.update)controls.append(button((a.update?t[11]:t[8])+(a.bytes?' · '+Math.ceil(a.bytes/1048576)+' MB':''),()=>api.download(a.id),disabled||!a.latest||(state.offline&&!state.hasBundle),!a.installed));
   card.append(img,h,ver);
   if(a.installed&&a.mods){const tag=document.createElement('small');tag.className='modded';tag.textContent=M().modded+' · '+a.mods;card.append(tag);}
   // catalog mark "requires": "keyboard-mouse" (the website's catalog.json): say what the game needs
   if(a.requires==='keyboard-mouse'){const need=document.createElement('small');need.className='need';need.textContent=t[23];card.append(need);}
   card.append(controls);grid.append(card);
  }
 });
}
api.onChanged(render);api.onProgress(({id,received,total})=>{progress=(titles[id]||id)+' · '+Math.floor(received/total*100)+'%';$('#status').textContent=progress;});
language.onchange=()=>{localStorage.setItem('lgp.lang',language.value);render();};
render();
