#!/usr/bin/env python3
from pathlib import Path
import os,platform,subprocess,sys
from electron_runtime import unpack
root=Path(__file__).resolve().parent.parent
system=platform.system();machine=platform.machine().lower()
arch=('win32-x64' if system=='Windows' else 'linux-x64' if system=='Linux' else 'darwin-arm64' if machine in ['arm64','aarch64'] else 'darwin-x64')
if system not in ['Windows','Linux','Darwin'] or (system!='Darwin' and machine not in ['amd64','x86_64']):raise SystemExit('This desktop release supports Windows/Linux x64 and macOS Intel/Apple Silicon.')
if not (root/'portable-build/package.json').exists():raise SystemExit('Build first: node portable/build.mjs')
folder=unpack(Path(__file__).resolve().parent/'.electron-cache',arch)
binary=folder/('electron.exe' if system=='Windows' else 'Electron.app/Contents/MacOS/Electron' if system=='Darwin' else 'electron')
env=os.environ.copy();env.pop('ELECTRON_RUN_AS_NODE',None);env.pop('NODE_OPTIONS',None);env.pop('NODE_PATH',None)
raise SystemExit(subprocess.run([str(binary),str(root/'portable-build')],env=env).returncode)
