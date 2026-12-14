"""Ensure mobile launcher packages contain runtime and icons, without bundled games."""
from pathlib import Path
from zipfile import ZipFile
import plistlib
import re
import sys

GAMES = (
    'sports-empire', 'touchline-manager', 'dugout-manager', 'court-manager','gridiron-manager',
    'pit-manager', 'e-champion-manager', 'azure-voyage', 'chronica-divina',
    'bluewater-command', 'world-of-realms', 'colliding-worlds',
)
REQUIRED = {'assets/runtime/bridge.mjs', 'assets/runtime/saves.mjs',
            *(f'assets/icons/{game}.webp' for game in GAMES)}


def verify_package(path):
    with ZipFile(path) as bundle:
        names = bundle.namelist()
        if path.suffix.lower() == '.ipa':
            apps = [n for n in names if re.fullmatch(r'Payload/[^/]+\.app/Info\.plist', n)]
            if len(apps) != 1:
                raise ValueError('Expected one iOS application')
            info = plistlib.loads(bundle.read(apps[0]))
            for field in ('CFBundleName', 'CFBundleDisplayName'):
                if not re.fullmatch(r'[A-Za-z0-9]+(?: [A-Za-z0-9]+)*', info.get(field, '')):
                    raise ValueError(f'{field} is not suitable for the launcher App ID display name')
        owners = [p[:-len('assets/runtime/bridge.mjs')] for p in names
                  if p.endswith('/flutter_assets/assets/runtime/bridge.mjs')]
        if len(owners) != 1:
            raise ValueError('Missing mobile runtime')
        prefix = owners[0]
        assets = {n[len(prefix):] for n in names if n.startswith(prefix)}
        if REQUIRED - assets:
            raise ValueError(f'Missing launcher files: {REQUIRED - assets}')
        if any('/assets/seed/' in n or '/assets/ios-code/' in n or n.endswith('.lgm') for n in names):
            raise ValueError('A game was bundled into the launcher')


if __name__ == '__main__':
    if len(sys.argv) == 2:
        verify_package(Path(sys.argv[1]))
    else:
        config = Path('pubspec.yaml').read_text()
        if 'assets/seed/' in config or 'assets/ios-code/' in config:
            raise ValueError('Launcher source still bundles games')
        if any(not Path(asset).is_file() for asset in REQUIRED):
            raise ValueError('Incomplete launcher assets')
    print('Verified download-only launcher runtime and all 12 game icons')
