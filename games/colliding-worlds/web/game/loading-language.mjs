const locales={
 ko:['충돌하는 세계','게임 파일을 불러오는 중…','게임 엔진을 준비하는 중…','진영과 지형을 준비하는 중…','메인 화면에서 게임을 시작하세요.','게임 파일을 다운로드하지 못했습니다.','최신 Chrome, Edge, Firefox 또는 Safari에서 실행하세요.','게임 엔진이 종료되었습니다 (코드 {code}).','엔진이 오류 상세를 남기지 않았습니다.'],
 en:['The Colliding Worlds','Loading game files…','Preparing the game engine…','Preparing factions and terrain…','Start the game from the main page.','Could not download the game files.','Use an up-to-date Chrome, Edge, Firefox or Safari.','The game engine stopped (code {code}).','The engine did not provide error details.'],
 es:['The Colliding Worlds','Cargando los archivos del juego…','Preparando el motor del juego…','Preparando las facciones y el terreno…','Inicia el juego desde la página principal.','No se han podido descargar los archivos del juego.','Utiliza una versión actualizada de Chrome, Edge, Firefox o Safari.','El motor del juego se ha detenido (código {code}).','El motor no ha proporcionado detalles del error.'],
 ja:['衝突する世界','ゲームファイルを読み込んでいます…','ゲームエンジンを準備しています…','陣営と地形を準備しています…','メイン画面からゲームを開始してください。','ゲームファイルをダウンロードできませんでした。','最新のChrome、Edge、Firefox、Safariをご利用ください。','ゲームエンジンが終了しました（コード {code}）。','エンジンからエラーの詳細は報告されませんでした。'],
 zh:['碰撞的世界','正在加载游戏文件…','正在准备游戏引擎…','正在准备阵营和地形…','请从首页启动游戏。','无法下载游戏文件。','请使用最新版Chrome、Edge、Firefox或Safari。','游戏引擎已停止（代码 {code}）。','引擎未提供错误详情。'],
 fr:['The Colliding Worlds','Chargement des fichiers du jeu…','Préparation du moteur du jeu…','Préparation des factions et du terrain…','Lancez le jeu depuis la page principale.','Impossible de télécharger les fichiers du jeu.','Utilisez une version à jour de Chrome, Edge, Firefox ou Safari.','Le moteur du jeu s’est arrêté (code {code}).','Le moteur n’a fourni aucun détail sur l’erreur.'],
 de:['The Colliding Worlds','Spieldateien werden geladen…','Spiel-Engine wird vorbereitet…','Fraktionen und Gelände werden vorbereitet…','Starte das Spiel auf der Hauptseite.','Die Spieldateien konnten nicht heruntergeladen werden.','Verwende eine aktuelle Version von Chrome, Edge, Firefox oder Safari.','Die Spiel-Engine wurde beendet (Code {code}).','Die Engine hat keine Fehlerdetails gemeldet.'],
};
export function loadingLanguage(code){
 const language=Object.hasOwn(locales,code)?code:'ko';
 const [title,download,engine,world,home,downloadFailed,browser,exit,noDetails]=locales[language];
 return {language,title,download,engine,world,home,downloadFailed,browser,exit,noDetails};
}
