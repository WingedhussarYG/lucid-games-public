"""Verify a public LGM and run the gameplay test WASM and seven loading profiles in Chromium."""
import argparse
import functools
import gzip
import hashlib
import http.server
import json
from pathlib import Path
import struct
import tempfile
import threading

from playwright.sync_api import sync_playwright

TEST_PAGE = '''<!doctype html><meta charset="utf-8"><script src="game/wasm_exec.js"></script>
<script type="module">
import {createRuntime} from "./game/runtime.mjs";
const files = new Map();
window.realmsStorage = {
 read: name => files.get(name) ?? null,
 write: (name, data) => { files.set(name, new Uint8Array(data)); return ""; },
 remove: name => { files.delete(name); return ""; },
 list: () => Array.from(files.keys()).filter(name => name.endsWith(".rsav"))
};
window.onload = async () => {
 const runtime = createRuntime(Go, code => { window.testCode = code; });
 runtime.go.argv = ["public-tests", "-test.run=TestPublic|TestRagnarDataAndStarts59|TestCampaignLegacyDiplomacy",
                    "-test.v", "-test.timeout=15m"];
 const bytes = await (await fetch("tests.wasm")).arrayBuffer();
 const module = await WebAssembly.instantiate(bytes, runtime.go.importObject);
 await runtime.go.run(module.instance);
};
</script>'''


class LocalFileServer(http.server.SimpleHTTPRequestHandler):
    def log_message(self, fmt, *args):
        pass


def verify(module, tests, chromium, flags, output):
    with tempfile.TemporaryDirectory() as tmp:
        dest = Path(tmp)
        paths = set()
        wasm_hash = None
        with gzip.open(module) as stream:
            while size := struct.unpack('>I', stream.read(4))[0]:
                if size > 32768:
                    raise ValueError('Invalid launcher record header')
                record = json.loads(stream.read(size))
                name = record['path']
                path = Path(name)
                if path.is_absolute() or '..' in path.parts or name in paths:
                    raise ValueError(name)
                paths.add(name)
                data = stream.read(record['size'])
                if len(data) != record['size']:
                    raise ValueError('Truncated ' + name)
                if path.name.endswith('.wasm.gz'):
                    wasm_hash = hashlib.sha256(gzip.decompress(data)).hexdigest()
                if not name.startswith('licenses/'):
                    f = dest / path
                    f.parent.mkdir(parents=True, exist_ok=True)
                    f.write_bytes(data)
            if stream.read(1) or not wasm_hash or 'licenses/FONT-LICENSE-OFL.txt' not in paths:
                raise ValueError('Invalid module contents')
        (dest / 'tests.wasm').symlink_to(tests.resolve())
        (dest / 'test.html').write_text(TEST_PAGE)
        handler = functools.partial(LocalFileServer, directory=tmp)
        server = http.server.ThreadingHTTPServer(('127.0.0.1', 0), handler)
        thread = threading.Thread(target=server.serve_forever, daemon=True)
        thread.start()
        origin = f'http://127.0.0.1:{server.server_port}'
        try:
            with sync_playwright() as browsers:
                browser = browsers.chromium.launch(executable_path=chromium, args=flags, headless=True)
                page = browser.new_page()
                messages = []
                page.on('console', lambda event: messages.append(event.text))
                page.goto(origin + '/test.html')
                page.wait_for_function('window.testCode !== undefined', timeout=600000)
                result = page.evaluate('window.testCode')
                if result:
                    raise ValueError('Public engine tests failed\n' + '\n'.join(messages))
                profiles = []
                for lang in ('ko', 'en', 'es', 'ja', 'zh', 'fr', 'de'):
                    page.goto(origin + '/?lang=' + lang)
                    page.wait_for_function("['ready','error'].includes(document.documentElement.dataset.engine)", timeout=90000)
                    main = next(frame for frame in page.frames if '/game/index' in frame.url)
                    profile = main.evaluate("({lang:document.documentElement.lang,title:document.title,canvas:!!document.querySelector('canvas')})")
                    profile.update(requested=lang, state=page.evaluate('document.documentElement.dataset.engine'),
                                   error=page.locator('output').inner_text())
                    if profile['state'] != 'ready' or not profile['canvas'] or profile['error']:
                        raise ValueError(str(profile))
                    profiles.append(profile)
                browser.close()
        finally:
            server.shutdown()
            server.server_close()
            thread.join()
        with module.open('rb') as archive:
            digest = hashlib.file_digest(archive, 'sha256').hexdigest()
        evidence = {'members': len(paths), 'wasm_sha256': wasm_hash,
                    'module_fields': {'id': 'world-of-realms', 'version': '6.0.2-public.12',
                                      'bytes': module.stat().st_size, 'sha256': digest},
                    'profiles': profiles, 'test_exit': result,
                    'tests': [line for line in messages if line.startswith(('=== RUN', '--- PASS'))
                              or 'additional campaigns and' in line or line == 'PASS']}
        output.write_text(json.dumps(evidence, ensure_ascii=False, indent=2) + '\n')
        print(f"Verified {len(paths)} launcher members and {len(profiles)} language profiles")


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('module', type=Path)
    parser.add_argument('test_wasm', type=Path)
    parser.add_argument('report', type=Path)
    parser.add_argument('--chromium', help='Optional compatible Chromium executable')
    parser.add_argument('--browser-args', type=Path, help='Optional JSON array of Chromium switches')
    args = parser.parse_args()
    options = json.loads(args.browser_args.read_text()) if args.browser_args else []
    verify(args.module, args.test_wasm, args.chromium, options, args.report)
