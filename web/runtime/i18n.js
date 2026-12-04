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
    webSaveNotice: { ko: "세이브는 이 브라우저에만 저장됩니다. 서버(클라우드) 저장은 현재 지원하지 않습니다. 사이트 데이터를 지우면 함께 사라지므로, 데스크톱 런처나 Android 시험판으로 플레이하거나 홈에서 세이브를 파일로 보관하세요.", en: "Saves are kept only in this browser; server (cloud) saving is not supported at present. Clearing site data removes them, so play with the desktop launcher or the Android test build, or keep a file copy from the home page.", fr: "Les sauvegardes restent uniquement dans ce navigateur ; l’enregistrement sur serveur (cloud) n’est pas pris en charge pour le moment. Effacer les données du site les supprime : jouez avec le lanceur pour ordinateur ou la version de test Android, ou gardez une copie depuis l’accueil.", de: "Spielstände liegen nur in diesem Browser; das Speichern auf einem Server (Cloud) wird derzeit nicht unterstützt. Beim Löschen der Websitedaten gehen sie verloren – spielen Sie mit dem Desktop-Launcher oder der Android-Testversion oder sichern Sie auf der Startseite eine Datei.", es: "Las partidas se guardan solo en este navegador; el guardado en servidor (nube) no está disponible por ahora. Si borras los datos del sitio, se pierden: juega con el lanzador de escritorio o la versión de prueba para Android, o guarda una copia desde el inicio.", ja: "セーブはこのブラウザーにのみ保存されます。サーバー(クラウド)保存は現在対応していません。サイトデータを削除すると消えるため、デスクトップ版ランチャーまたはAndroidテスト版で遊ぶか、ホームでセーブをファイルに保管してください。", zh: "存档只保存在此浏览器中,目前不支持服务器(云端)存档。清除网站数据会一并删除存档,建议使用桌面启动器或Android测试版游玩,或在首页将存档保存为文件。" },
    webSaveMore: { ko: "자세히", en: "Details", fr: "Détails", de: "Details", es: "Detalles", ja: "詳しく", zh: "详情" },
    webSaveClose: { ko: "닫기", en: "Close", fr: "Fermer", de: "Schließen", es: "Cerrar", ja: "閉じる", zh: "关闭" },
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
