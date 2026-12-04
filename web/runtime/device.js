// Lucid Games Public: is this a phone or a tablet? Games marked "requires": "keyboard-mouse" in catalog.json are not
// started on such devices (home page, /play/<game>/ and the game's own pages; see build.py).
// A device counts as handheld when one of these holds:
//   1. the browser says so: User-Agent Client Hints "mobile", or a phone/tablet name in the user agent
//      (Android, iPhone, iPad, iPod, "Mobile", ...);
//   2. iPadOS, which presents itself as desktop Safari on a Mac: platform "Mac..." with a multi-touch screen
//      (no Mac has a touch screen);
//   3. touch only: the device has a touch screen and no fine pointer (mouse, trackpad) at all. This catches tablets
//      that ask for the desktop site (Android tablets in "desktop site" mode, Windows tablets without a keyboard cover).
// Not handheld, on purpose: any desktop browser however narrow its window (the window size is never looked at), and
// laptops with a touch screen (they have a trackpad or a mouse, so "any-pointer: fine" matches).
(() => {
  const NAMES = /Android|iPhone|iPad|iPod|Mobile|Windows Phone|IEMobile|Opera Mini|BlackBerry|BB10|webOS|Silk\/|Kindle/i;
  function handheld() {
    const n = navigator, touch = n.maxTouchPoints || 0;
    if (n.userAgentData && n.userAgentData.mobile === true) return true;
    if (NAMES.test(n.userAgent || '')) return true;
    if (/^Mac/.test(n.platform || '') && touch > 1) return true;
    try { if (touch > 0 && !matchMedia('(any-pointer: fine)').matches) return true; } catch (e) {}
    return false;
  }
  // The device the game needs is missing: the game is listed, with the reason, and is not started.
  const blocks = game => !!game && game.requires === 'keyboard-mouse' && handheld();
  window.lgpDevice = { handheld, blocks };
})();
