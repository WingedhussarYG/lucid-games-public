// Lucid Games Public: checks (and converts) one save slot off the transfer frame's thread, so the slots of a
// unified file are checked at the same time. Message in: a slotJob spec plus the game's routes.mjs address.
import { slotJob } from './saves.mjs';
// the game modules read their request context from here; a check needs no request
globalThis.__portableContext = { getStore: () => ({ headers: new Headers(), mode: 'player', env: {} }), run: (_s, fn) => fn() };
onmessage = async e => {
  let api;
  try { api = await import(e.data.routes); } catch (err) { postMessage({ init: true, error: String(err?.message || err) }); return; }
  try { postMessage({ result: await slotJob({ ...e.data, api }) }); } catch (err) { postMessage({ error: String(err?.message || err) }); }
};
