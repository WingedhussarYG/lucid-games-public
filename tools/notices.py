"""Regenerate THIRD-PARTY-NOTICES.txt and THIRD-PARTY.spdx.json from the source tree.

  python3 tools/notices.py            # rewrite both files
  python3 tools/notices.py --check    # fail when the files on disk are out of date

Every licence text kept in the tree (LICENSE*, COPYING*, NOTICE*, OFL*, files under a licenses/ folder) is indexed
with the licence it carries. The components written for Lucid Games are declared as the project's own work: program
code under ../LICENSE (MIT) and game content under ../CONTENT-LICENSE (LicenseRef-Lucid-Games-Content, all rights
reserved); they are not marked as unknown.
"""
from pathlib import Path
import argparse, hashlib, json, re, subprocess, sys

ROOT = Path(__file__).resolve().parents[1]
CONTENT = 'LicenseRef-Lucid-Games-Content'
OWN = 'MIT AND ' + CONTENT
SKIP = {'.git', 'node_modules', '.dart_tool', '__pycache__', 'portable-build', '.next', '.wrangler', 'Pods'}
SKIP_PATHS = ('web/dist/', 'launcher-mobile/build/', 'launcher-mobile/android/.gradle/')
NAME = re.compile(r'(licen[sc]e|copying|notice|^ofl|unlicense)', re.I)
RULES = [  # first match wins
    ('OFL-1.1', r'SIL OPEN FONT LICENSE Version 1\.1'),
    ('Apache-2.0', r'Apache License\s+Version 2\.0|Licensed under the Apache License, Version 2\.0'),
    ('MPL-2.0', r'Mozilla Public License,? [Vv]ersion 2\.0'),
    ('LGPL-3.0-or-later', r'GNU LESSER GENERAL PUBLIC LICENSE\s+Version 3'),
    ('GPL-3.0-or-later', r'GNU GENERAL PUBLIC LICENSE\s+Version 3'),
    ('BSD-3-Clause', r'Redistribution and use in source and binary forms[\s\S]*Neither the name'),
    ('BSD-2-Clause', r'Redistribution and use in source and binary forms'),
    ('ISC', r'Permission to use, copy, modify, and/or distribute this software'),
    ('MIT', r'Permission is hereby granted, free of charge, to any person obtaining a copy'),
    ('Zlib', r'This software is provided \'as-is\', without any express or implied\s+warranty'),
    ('CC0-1.0', r'CC0 1\.0 Universal'),
    ('CC-BY-4.0', r'Attribution 4\.0 International'),
    ('Unlicense', r'This is free and unencumbered software released into the public domain'),
]

def files():
    try:
        out = subprocess.run(['git', 'ls-files', '-z', '--cached', '--others', '--exclude-standard'], cwd=ROOT, capture_output=True, check=True).stdout
        names = [n for n in out.decode().split('\0') if n]
    except (OSError, subprocess.CalledProcessError):
        names = [p.relative_to(ROOT).as_posix() for p in ROOT.rglob('*')]
    return sorted(n for n in set(names) if (ROOT / n).is_file() and not (ROOT / n).is_symlink() and not set(Path(n).parts) & SKIP and not n.startswith(SKIP_PATHS))

def licence(text):
    m = re.search(r'^SPDX-License-Identifier:\s*(.+)$', text, re.M)
    if m: return m.group(1).strip()
    for spdx, pattern in RULES:
        if re.search(pattern, text, re.I if spdx == 'OFL-1.1' else 0): return spdx
    return 'NOASSERTION'

def scan():
    notices = []
    for n in files():
        p = Path(n)
        if n in ('LICENSE', 'CONTENT-LICENSE', 'THIRD-PARTY-NOTICES.txt', 'THIRD-PARTY.spdx.json'): continue
        if not (NAME.search(p.name) or 'licenses' in p.parts[:-1]) or p.suffix.lower() in {'.py', '.mjs', '.js', '.ts', '.tsx', '.json', '.go', '.dart', '.cjs', '.png', '.svg', '.webp'}: continue
        body = (ROOT / n).read_bytes()
        notices.append((n, licence(body[:200000].decode('utf-8', 'replace')), body))
    return notices

def component(name):
    parts = Path(name).parts
    return '/'.join(parts[:2]) if parts[0] == 'games' and len(parts) > 2 else parts[0] if len(parts) > 1 else '.'

def build():
    holder = json.loads((ROOT / 'site.config.json').read_text()).get('copyrightHolder', 'Lucid Games')
    notices = scan()
    lines = ['Lucid Games Public: third-party notices', '',
             f'The games, launchers, website and tools in this tree are original work of {holder}.',
             'Their program code is licensed under the MIT License (LICENSE). Their content (art, music, worlds, stories,',
             'characters, names and other creative text) is all rights reserved (CONTENT-LICENSE).',
             'The files listed below are licence texts and notices of third-party software, fonts and images that the tree uses or bundles.',
             'Each line gives the path of the retained licence text and its SPDX identifier. Regenerate with: python3 tools/notices.py', '']
    lines += [f'{n}  {spdx}' for n, spdx, _ in notices]
    lines += ['', '-' * 79, 'Voices in Colliding Worlds',
              'See games/colliding-worlds/assets/VOICE-CREDITS.txt: CSTR VCTK Corpus (University of Edinburgh, CC BY 4.0) and',
              'Sharvard Corpus (V. Aubanel, M. L. Garcia Lecumberri, M. Cooke, CC BY 3.0), both used through Piper voices.']
    text = '\n'.join(lines) + '\n'
    comps = sorted({component(n) for n in files()} - {'.'})
    packages = [{'name': 'lucid-games-public', 'SPDXID': 'SPDXRef-Package-root', 'downloadLocation': 'NOASSERTION', 'filesAnalyzed': False,
                 'licenseConcluded': OWN, 'licenseDeclared': OWN, 'copyrightText': f'Copyright (c) 2026 {holder}',
                 'comment': 'Program code: MIT (LICENSE). Game content: all rights reserved (CONTENT-LICENSE).'}]
    rel = []
    for c in comps:
        sid = 'SPDXRef-Package-' + re.sub(r'[^A-Za-z0-9.-]', '-', c)
        packages.append({'name': c, 'SPDXID': sid, 'downloadLocation': 'NOASSERTION', 'filesAnalyzed': False, 'licenseConcluded': OWN, 'licenseDeclared': OWN,
                         'copyrightText': f'Copyright (c) 2026 {holder}',
                         'comment': 'Original work: program code under MIT, game content all rights reserved. Third-party parts inside this component are listed as files with their own licence.'})
        rel.append({'spdxElementId': 'SPDXRef-Package-root', 'relationshipType': 'CONTAINS', 'relatedSpdxElement': sid})
    entries = []
    for i, (n, spdx, body) in enumerate(notices, 1):
        entries.append({'fileName': './' + n, 'SPDXID': f'SPDXRef-File-{i}', 'checksums': [{'algorithm': 'SHA1', 'checksumValue': hashlib.sha1(body).hexdigest()}, {'algorithm': 'SHA256', 'checksumValue': hashlib.sha256(body).hexdigest()}],
                        'licenseConcluded': spdx, 'licenseInfoInFiles': [spdx], 'copyrightText': 'NOASSERTION', 'fileTypes': ['TEXT']})
        c = component(n); sid = 'SPDXRef-Package-' + re.sub(r'[^A-Za-z0-9.-]', '-', c) if c != '.' else 'SPDXRef-Package-root'
        rel.append({'spdxElementId': sid, 'relationshipType': 'CONTAINS', 'relatedSpdxElement': f'SPDXRef-File-{i}'})
    digest = hashlib.sha256(text.encode()).hexdigest()[:32]
    doc = {'spdxVersion': 'SPDX-2.3', 'dataLicense': 'CC0-1.0', 'SPDXID': 'SPDXRef-DOCUMENT', 'name': 'lucid-games-public-source',
           'documentNamespace': 'urn:lucid-games-public:spdx:' + digest,
           'creationInfo': {'created': '2026-01-01T00:00:00Z', 'creators': ['Tool: tools/notices.py'], 'comment': 'The creation time is fixed so that the document is reproducible; the namespace changes with the content.'},
           'hasExtractedLicensingInfos': [{'licenseId': CONTENT, 'name': 'Lucid Games Public content notice (all rights reserved)', 'extractedText': (ROOT / 'CONTENT-LICENSE').read_text() if (ROOT / 'CONTENT-LICENSE').is_file() else 'See CONTENT-LICENSE.'}],
           'documentDescribes': ['SPDXRef-Package-root'], 'packages': packages, 'files': entries, 'relationships': rel}
    return text, json.dumps(doc, ensure_ascii=False, indent=1) + '\n', notices

if __name__ == '__main__':
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter); p.add_argument('--check', action='store_true'); a = p.parse_args()
    text, spdx, notices = build()
    targets = ((ROOT / 'THIRD-PARTY-NOTICES.txt', text), (ROOT / 'THIRD-PARTY.spdx.json', spdx))
    if a.check:
        stale = [t.name for t, body in targets if not t.is_file() or t.read_text() != body]
        if stale: sys.exit('Out of date: ' + ', '.join(stale) + '. Run python3 tools/notices.py')
    else:
        for t, body in targets: t.write_text(body)
    unknown = [n for n, s, _ in notices if s == 'NOASSERTION']
    print(f'{len(notices)} licence texts indexed; {len(unknown)} not recognised'); [print('  ?', n) for n in unknown]
