'use strict';
const names={
 ko:['게임 라이브러리','목록 새로고침','공략 위키','웹사이트','통합 세이브','진행은 기기에 자동 저장됩니다. 전체 게임의 진행을 파일 하나로 옮길 수 있습니다.','세이브 내보내기','세이브 불러오기','다운로드','플레이','샌드박스','업데이트','다운로드 전','오프라인 · 내려받은 게임을 플레이할 수 있습니다.','전체 게임의 세이브를 이 파일에서 복원할까요? 파일에 포함된 같은 슬롯의 진행을 대체합니다.','파일 처리 완료','런처로 돌아가기','보기','다운로드 목록 확인 중','이전 버전 세이브를 공개판으로 변환했습니다: 게임 {n}개, 버린 항목 {m}개.','변환하지 못함','이 게임의 현재 판은 이전 버전 세이브 변환을 아직 지원하지 않습니다','먼저 게임을 다운로드하세요','키보드와 마우스로 플레이해야 원활합니다.'],
 en:['Game library','Refresh catalog','Strategy wiki','Website','Unified saves','Progress is saved on this device. Transfer your games in a single file.','Export saves','Import saves','Download','Play','Sandbox','Update','Not downloaded','Offline · Downloaded games are available.','Restore the saves in this file? Matching slots will be replaced.','Transfer complete','Return to launcher','View','Waiting for catalog','Saves from the previous version were converted for the public edition: {n} game(s), {m} item(s) dropped.','Not converted','this version of the game cannot convert saves from the previous version yet','download the game first','A keyboard and mouse are needed to play properly.'],
 ja:['ゲームライブラリ','一覧を更新','攻略Wiki','ウェブサイト','統合セーブ','進行状況は端末に自動保存されます。全ゲームを1つのファイルで移行できます。','書き出す','読み込む','ダウンロード','プレイ','サンドボックス','更新','未ダウンロード','オフライン · ダウンロード済みのゲームをプレイできます。','ファイル内の同じスロットの進行状況を置き換えますか？','転送完了','ライブラリに戻る','表示','一覧を待機中','以前のバージョンのセーブを公開版に変換しました：ゲーム{n}本、破棄した項目{m}件。','変換できませんでした','このゲームの現在の版は以前のバージョンのセーブ変換にまだ対応していません','先にゲームをダウンロードしてください','快適に遊ぶにはキーボードとマウスが必要です。'],
 zh:['游戏库','刷新目录','攻略百科','网站','统一存档','游戏进度自动保存在本机。可使用一个文件传输所有游戏存档。','导出存档','导入存档','下载','开始游戏','沙盒','更新','未下载','离线 · 可运行已下载的游戏。','恢复此文件中的存档并替换对应槽位吗？','传输完成','返回游戏库','视图','等待游戏目录','已将旧版本存档转换为公开版：{n} 款游戏，舍弃 {m} 项。','未能转换','该游戏的当前版本尚不支持转换旧版本存档','请先下载游戏','需要键盘和鼠标才能顺畅游玩。'],
 de:['Spielbibliothek','Katalog laden','Strategie-Wiki','Website','Spielstände','Der Fortschritt wird auf diesem Gerät gespeichert. Alle Spiele lassen sich in einer Datei übertragen.','Exportieren','Importieren','Herunterladen','Spielen','Sandbox','Aktualisieren','Nicht heruntergeladen','Offline · Heruntergeladene Spiele sind verfügbar.','Spielstände wiederherstellen? Passende Speicherplätze werden ersetzt.','Übertragung abgeschlossen','Zur Bibliothek','Ansicht','Katalog ausstehend','Spielstände der vorherigen Version wurden für die öffentliche Ausgabe umgewandelt: {n} Spiel(e), {m} Eintrag/Einträge verworfen.','Nicht umgewandelt','diese Version des Spiels kann Spielstände der vorherigen Version noch nicht umwandeln','lade das Spiel zuerst herunter','Für flüssiges Spielen werden Tastatur und Maus benötigt.'],
 fr:['Bibliothèque','Actualiser','Wiki stratégique','Site web','Sauvegardes','La progression est enregistrée sur cet appareil. Transférez tous les jeux dans un seul fichier.','Exporter','Importer','Télécharger','Jouer','Bac à sable','Mettre à jour','À télécharger','Hors connexion · Vos jeux téléchargés sont disponibles.','Restaurer ces sauvegardes et remplacer les emplacements correspondants ?','Transfert terminé','Retour à la bibliothèque','Affichage','Catalogue en attente','Les sauvegardes de la version précédente ont été converties pour l’édition publique : {n} jeu(x), {m} élément(s) abandonné(s).','Non converti','cette version du jeu ne sait pas encore convertir les sauvegardes de la version précédente','téléchargez d’abord le jeu','Clavier et souris nécessaires pour jouer correctement.'],
 es:['Biblioteca','Actualizar catálogo','Wiki de estrategia','Sitio web','Partidas guardadas','El progreso se guarda en este dispositivo. Transfiere todos los juegos en un archivo.','Exportar','Importar','Descargar','Jugar','Modo libre','Actualizar','Sin descargar','Sin conexión · Los juegos descargados están disponibles.','¿Restaurar los datos del archivo y reemplazar las ranuras correspondientes?','Transferencia completada','Volver a la biblioteca','Vista','Esperando catálogo','Las partidas de la versión anterior se han convertido para la edición pública: {n} juego(s), {m} elemento(s) descartado(s).','No convertido','esta versión del juego aún no puede convertir partidas de la versión anterior','descarga primero el juego','Para jugar bien hacen falta teclado y ratón.'],
};
const titles={'azure-voyage':'Azure Voyage','chronica-divina':'Chronica Divina','bluewater-command':'Bluewater Command','touchline-manager':'Touchline Manager','dugout-manager':'Dugout Manager','gridiron-manager':'Gridiron Manager','pit-manager':'Pit Manager','e-champion-manager':'e-Champion Manager','sports-empire':'Sports Empire','world-of-realms':'World of Realms','colliding-worlds':'The Colliding Worlds'};
const collections=[
 ['sports-empire','touchline-manager','dugout-manager','gridiron-manager','pit-manager','e-champion-manager'],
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
 try{await render();await fn();}catch(error){info=error.message.replace(/^Error invoking remote method '[^']+': (Error: )?/, '');}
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
 const host=$('#games');host.replaceChildren();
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
     const labels={lang:language.value,library:t[0],back:t[16],wiki:t[2],view:t[17]};
     controls.append(button(t[9],()=>api.play(a.id,'player',labels),disabled,true));
     if(a.kind!=='static')controls.append(button(t[10],()=>api.play(a.id,'sandbox',labels),disabled));
   }
   if(!a.installed||a.update)controls.append(button((a.update?t[11]:t[8])+(a.bytes?' · '+Math.ceil(a.bytes/1048576)+' MB':''),()=>api.download(a.id),disabled||!a.latest||(state.offline&&!state.hasBundle),!a.installed));
   card.append(img,h,ver);
   // catalog mark "requires": "keyboard-mouse" (the website's catalog.json): say what the game needs
   if(a.requires==='keyboard-mouse'){const need=document.createElement('small');need.className='need';need.textContent=t[23];card.append(need);}
   card.append(controls);grid.append(card);
  }
 });
}
api.onChanged(render);api.onProgress(({id,received,total})=>{progress=(titles[id]||id)+' · '+Math.floor(received/total*100)+'%';$('#status').textContent=progress;});
language.onchange=()=>{localStorage.setItem('lgp.lang',language.value);render();};
render();
