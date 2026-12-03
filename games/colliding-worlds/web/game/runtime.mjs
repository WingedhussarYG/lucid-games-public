// Keep Go's matching, unmodified wasm_exec.js. These guards own one disposable
// game session; an old DOM/audio callback must never re-enter an exited VM.
export function createRuntime(Go, onExit = () => {}) {
  const go = new Go();
  let stopped = false, exitCode = null;
  function clearTimers() {
    for (const timer of go._scheduledTimeouts.values()) clearTimeout(timer);
    go._scheduledTimeouts.clear();
  }
  function dispose() { stopped = true; clearTimers(); }
  const resume = go._resume.bind(go);
  go._resume = () => {
    if (stopped || go.exited) { clearTimers(); return; }
    return resume(); // Real errors from a live runtime must still propagate.
  };
  const makeWrapper = go._makeFuncWrapper.bind(go);
  go._makeFuncWrapper = id => {
    const callback = makeWrapper(id);
    return function (...args) {
      if (stopped || go.exited) return;
      return callback.apply(this, args);
    };
  };
  go.exit = code => { exitCode = code; dispose(); onExit(code); };
  return {go, dispose, get stopped() {return stopped;}, get exitCode() {return exitCode;}};
}

export function trackAudioContexts(scope) {
  const contexts = new Set();
  for (const key of ['AudioContext', 'webkitAudioContext']) {
    const Constructor = scope[key];
    if (typeof Constructor !== 'function') continue;
    scope[key] = new Proxy(Constructor, {construct(target, args, newTarget) {
      const context = Reflect.construct(target, args, newTarget);
      contexts.add(context);
      return context;
    }});
  }
  return () => {
    for (const context of contexts) {
      try { if (context.state !== 'closed') void context.close().catch(() => {}); } catch {}
    }
    contexts.clear();
  };
}

// Removing an iframe does not guarantee immediate GPU resource collection.
// Stop Go before releasing contexts so context-lost callbacks cannot re-enter it.
export function trackGraphicsContexts(scope) {
  const prototype = scope.HTMLCanvasElement?.prototype;
  if (!prototype) return () => {};
  const original = prototype.getContext;
  const contexts = new Map();
  function getContext(type, ...args) {
    const context = original.call(this, type, ...args);
    if (context && ['webgl', 'webgl2', 'experimental-webgl'].includes(type)) contexts.set(context, this);
    return context;
  }
  prototype.getContext = getContext;
  return () => {
    if (prototype.getContext === getContext) prototype.getContext = original;
    for (const [context, canvas] of contexts) {
      try { context.getExtension('WEBGL_lose_context')?.loseContext(); } catch {}
      canvas.width = canvas.height = 1;
    }
    contexts.clear();
  };
}

// log.Fatal exits with code 1 and does not include a "panic:" prefix.
// Keep stderr separately, including an incomplete final line, for that path.
export function captureGoOutput(scope = globalThis) {
  const fs = scope.fs;
  const original = fs.writeSync;
  const decoders = new Map([[1, new TextDecoder()], [2, new TextDecoder()]]);
  const streams = new Map([[1, ''], [2, '']]);
  let output = '', reason = '';
  function writeSync(fd, bytes) {
    if (fd === 1 || fd === 2) {
      const chunk = decoders.get(fd).decode(bytes, {stream:true});
      const combined = streams.get(fd) + chunk;
      if (!reason) {
        // Go emits a panic line across several writes. Wait for its newline.
        const match = combined.match(/(?:^|\n)((?:panic:|fatal error:)[^\n]*)\n/);
        if (match) reason = match[1].trim().slice(0, 1200);
      }
      streams.set(fd, combined.slice(-16384));
      output = (output + chunk).slice(-16384);
    }
    return original.call(this, fd, bytes);
  }
  fs.writeSync = writeSync;
  return {
    reason: () => reason || streams.get(2).trim().split('\n').filter(Boolean).at(-1)?.slice(0, 1200) || '',
    text: () => output,
    restore() { if (fs.writeSync === writeSync) fs.writeSync = original; }
  };
}
