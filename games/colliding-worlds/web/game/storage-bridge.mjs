// The host portal and game iframe have different JavaScript realms. Go's
// syscall/js checks instanceof against the iframe's own Uint8Array constructor.
// Passing a host-created typed array directly makes CopyBytesToGo panic, even
// though its bytes are valid. Clone at this boundary; never reset user data.
export function createStorageBridge(host) {
  return {
    read(name) {
      const bytes = host.read(name);
      return bytes == null ? null : new Uint8Array(bytes);
    },
    write(name, bytes) { return host.write(name, new Uint8Array(bytes)); },
    list() { return Array.from(host.list()); },
    listAll() { return Array.from(typeof host.listAll === 'function' ? host.listAll() : host.list()); },
    remove(name) { return host.remove(name); }
  };
}
