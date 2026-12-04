// Lucid Games Public: shared language support for the home page, the game top bar and the wiki.
// Seven languages. The browser language is used until the visitor picks one.
(() => {
  const codes = ['ko', 'en', 'fr', 'de', 'es', 'ja', 'zh'];
  const names = { ko: '한국어', en: 'English (UK)', fr: 'Français', de: 'Deutsch', es: 'Español', ja: '日本語', zh: '简体中文' };
  const KEY = 'lgp.lang';
  const T = {
    home: { ko: '← 홈으로', en: '← Home', fr: '← Accueil', de: '← Startseite', es: '← Inicio', ja: '← ホームへ', zh: '← 返回首页' },
    language: { ko: '언어', en: 'Language', fr: 'Langue', de: 'Sprache', es: 'Idioma', ja: '言語', zh: '语言' },
    sandboxBadge: { ko: '샌드박스', en: 'Sandbox', fr: 'Bac à sable', de: 'Sandbox', es: 'Modo libre', ja: 'サンドボックス', zh: '沙盒' },
    stSaving: { ko: '저장 중…', en: 'Saving…', fr: 'Enregistrement…', de: 'Speichern…', es: 'Guardando…', ja: '保存中…', zh: '正在保存…' },
    stSaved: { ko: '이 브라우저에 저장됨', en: 'Saved in this browser', fr: 'Enregistré dans ce navigateur', de: 'In diesem Browser gespeichert', es: 'Guardado en este navegador', ja: 'このブラウザーに保存済み', zh: '已保存在此浏览器' },
    stFailed: { ko: '저장 실패 · 브라우저 저장 공간을 확인하세요', en: 'Save failed · check this browser’s storage', fr: 'Échec de l’enregistrement · vérifiez le stockage du navigateur', de: 'Speichern fehlgeschlagen · Browserspeicher prüfen', es: 'Error al guardar · revisa el almacenamiento del navegador', ja: '保存に失敗 · ブラウザーの保存領域を確認してください', zh: '保存失败 · 请检查浏览器存储空间' },
    openElsewhere: { ko: '이 게임이 다른 탭에서 열려 있습니다. 그 탭을 닫은 뒤 다시 시도하세요.', en: 'This game is open in another tab. Close that tab and try again.', fr: 'Ce jeu est ouvert dans un autre onglet. Fermez-le puis réessayez.', de: 'Dieses Spiel ist in einem anderen Tab geöffnet. Schließen Sie ihn und versuchen Sie es erneut.', es: 'Este juego está abierto en otra pestaña. Ciérrala e inténtalo de nuevo.', ja: 'このゲームは別のタブで開かれています。そのタブを閉じてからやり直してください。', zh: '此游戏已在另一个标签页中打开。请关闭该标签页后重试。' },
    startFailed: { ko: '게임을 시작하지 못했습니다.', en: 'The game could not be started.', fr: 'Impossible de démarrer le jeu.', de: 'Das Spiel konnte nicht gestartet werden.', es: 'No se pudo iniciar el juego.', ja: 'ゲームを開始できませんでした。', zh: '无法启动游戏。' },
    webSaveNotice: { ko: "세이브는 이 브라우저에만 저장됩니다(클라우드 저장 미지원). 데스크톱 런처·Android 시험판 사용이나 파일 백업을 권장합니다.", en: "Saves are kept only in this browser (no cloud saving). We recommend the desktop launcher or Android test build, or a file backup.", fr: "Les sauvegardes restent dans ce navigateur (pas de cloud). Nous recommandons le lanceur pour ordinateur, la version de test Android ou une copie en fichier.", de: "Spielstände liegen nur in diesem Browser (keine Cloud). Empfohlen: Desktop-Launcher, Android-Testversion oder eine Sicherung als Datei.", es: "Las partidas se guardan solo en este navegador (sin nube). Recomendamos el lanzador de escritorio, la versión de prueba para Android o una copia en archivo.", ja: "セーブはこのブラウザーにのみ保存されます(クラウド保存は未対応)。デスクトップ版ランチャー・Androidテスト版の利用、またはファイルでのバックアップをおすすめします。", zh: "存档只保存在此浏览器中(不支持云端存档)。建议使用桌面启动器、Android测试版,或将存档备份为文件。" },
    webSaveMore: { ko: "자세히", en: "Details", fr: "Détails", de: "Details", es: "Detalles", ja: "詳しく", zh: "详情" },
    webSaveClose: { ko: "닫기", en: "Close", fr: "Fermer", de: "Schließen", es: "Cerrar", ja: "閉じる", zh: "关闭" },
    folderBarOn: { ko: "폴더 저장 켜짐", en: "Folder saving on", fr: "Dossier actif", de: "Ordner aktiv", es: "Carpeta activa", ja: "フォルダー保存オン", zh: "文件夹保存已开启" },
    folderBarAsk: { ko: "세이브 폴더 연결", en: "Connect save folder", fr: "Connecter le dossier", de: "Ordner verbinden", es: "Conectar carpeta", ja: "セーブフォルダーを接続", zh: "连接存档文件夹" },
    folderBarFail: { ko: "폴더 저장 실패", en: "Folder save failed", fr: "Échec du dossier", de: "Ordner fehlgeschlagen", es: "Error de carpeta", ja: "フォルダー保存失敗", zh: "文件夹保存失败" },
    edition: { ko: '일반 공개판', en: 'Public edition', fr: 'Édition publique', de: 'Öffentliche Ausgabe', es: 'Edición pública', ja: '一般公開版', zh: '公开版' },
    wiki: { ko: '공략 위키', en: 'Strategy wiki', fr: 'Wiki de stratégie', de: 'Strategie-Wiki', es: 'Wiki de estrategia', ja: '攻略ウィキ', zh: '攻略维基' },
    wikiSoon: { ko: '왕국의 세계와 충돌하는 세계의 진영 공략 문서를 준비하고 있습니다.', en: 'Faction guides for World of Realms and The Colliding Worlds are being prepared.', fr: 'Les guides des factions de World of Realms et The Colliding Worlds sont en préparation.', de: 'Fraktionsleitfäden für World of Realms und The Colliding Worlds sind in Vorbereitung.', es: 'Las guías de facciones de World of Realms y The Colliding Worlds están en preparación.', ja: '「王国の世界」と「The Colliding Worlds」の陣営攻略を準備中です。', zh: '《王国的世界》与《The Colliding Worlds》的阵营攻略正在准备中。' },
  };
  const titles = {};
  function lang() {
    try {
      const q = new URL(location.href).searchParams.get('lang'); if (codes.includes(q)) { localStorage.setItem(KEY, q); return q; }
      const s = localStorage.getItem(KEY); if (codes.includes(s)) return s;
    } catch {}
    return (navigator.languages || [navigator.language || 'en']).map(s => String(s).toLowerCase().split('-')[0]).find(l => codes.includes(l)) || 'en';
  }
  const t = (key, l = lang()) => T[key]?.[l] ?? T[key]?.en ?? key;
  const title = (id, l = lang()) => titles[id]?.[l] ?? titles[id]?.en ?? id;
  function apply(root = document) {
    const l = lang(); document.documentElement.lang = l === 'zh' ? 'zh-Hans' : l;
    for (const el of root.querySelectorAll('[data-t]')) el.textContent = t(el.dataset.t, l);
    for (const el of root.querySelectorAll('[data-game-title]')) if (titles[el.dataset.gameTitle]) el.textContent = title(el.dataset.gameTitle, l);
    for (const sel of root.querySelectorAll('select[data-lgp-lang]')) {
      if (!sel.options.length) for (const c of codes) sel.add(new Option(c === 'en' && sel.dataset.english ? sel.dataset.english : names[c], c));
      sel.value = l; sel.setAttribute('aria-label', t('language', l));
      sel.onchange = () => { try { localStorage.setItem(KEY, sel.value); } catch {} apply(); document.dispatchEvent(new CustomEvent('lgp:language', { detail: sel.value })); };
    }
  }
  window.lgpI18n = { codes, names, lang, t, title, apply, extend: more => Object.assign(T, more), setTitles: more => Object.assign(titles, more) };
  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', () => apply()); else apply();
})();
