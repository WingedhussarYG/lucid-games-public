// Lucid Games Public: a sideways swipe stays in the page. It must not send the browser back or forward to another page.
// Loaded by every site page and inside every game frame, because a swipe that starts in a frame is handled by the frame's own document.
(() => {
  // Chrome and Edge (touch screens, trackpads) and Firefox: no history navigation from a horizontal overscroll.
  const style = document.createElement('style');
  style.textContent = 'html,body{overscroll-behavior-x:none}';
  (document.head || document.documentElement).append(style);
  // Safari on iPhone and iPad goes back when a touch starts at the left edge of the screen. Starting that touch in the
  // page's own handler stops it. Taps on controls there still work, and so does vertical scrolling anywhere but the edge strip.
  const EDGE = 20;
  addEventListener('touchstart', e => {
    if (e.touches.length !== 1) return;
    if (e.touches[0].clientX > EDGE) return;   // game frames span the full width, so their left edge is the screen's
    if (e.target instanceof Element && e.target.closest('a,button,input,select,textarea,label,summary,[role=button],[contenteditable=true]')) return;
    e.preventDefault();
  }, { passive: false, capture: true });
})();
