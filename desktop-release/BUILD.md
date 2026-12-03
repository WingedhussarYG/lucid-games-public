# Desktop launchers

The Windows x64, Linux x64, macOS Apple Silicon and macOS Intel packages use Electron 45.2.2. Download the four release archives listed in `launcher-desktop/runtime-lock.json`; the packer checks each byte count and SHA-256 before it uses a runtime. Python 3.11+ and Node.js are required.

```
python3 launcher-desktop/package.py --runtimes /path/to/electron-archives --output /path/to/releases --jobs 1
python3 launcher-desktop/verify-release.py --packages /path/to/releases
```

The packer writes `app/site.json` into every package from `site.config.json` (or `LUCID_PUBLIC_ORIGIN` / `LUCID_PUBLIC_REPOSITORY`). The launcher reads its game list from `<site>/launcher/catalog.json` and downloads modules from the site or from the configured GitHub release; every module is checked against the SHA-256 in the catalog. The language follows the operating system and can be changed in the launcher (Korean, English, French, German, Spanish, Japanese, Simplified Chinese).

Identity: application id `games.lucidpublic.launcher`, product name `Lucid Games Public`. The macOS packages have no Developer ID signature or notarisation and the Windows executables have no Authenticode signature; both systems show a warning on first start.
