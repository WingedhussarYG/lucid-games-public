"""Add the browser-selected locale before signing the mobile app."""
import argparse
from pathlib import Path
import shutil
import zipfile

def package(source, target, language):
    ios = source.suffix.lower() == '.ipa'
    if not ios and source.suffix.lower() != '.apk':
        raise ValueError('Expected an IPA or APK')
    entry = ('Payload/Runner.app/' if ios else 'assets/') + 'lucid-download-language.txt'
    with zipfile.ZipFile(source) as z:
        if any(n.endswith('embedded.mobileprovision') for n in z.namelist()):
            raise ValueError('Use the unsigned iOS input, then sign the localized app.')
        if entry in z.namelist():
            raise ValueError('The input already contains a language preference.')
    if target.exists():
        raise FileExistsError(target)
    shutil.copyfile(source, target)
    with zipfile.ZipFile(target, 'a') as z:
        info=zipfile.ZipInfo(entry)
        info.create_system=3
        info.external_attr=0o100644<<16
        z.writestr(info, language+'\n')
    with zipfile.ZipFile(target) as z:
        assert z.read(entry).decode().strip()==language
    # All localized Android outputs must be release-signed and checked with apksigner.
if __name__=='__main__':
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument('source',type=Path)
    p.add_argument('target',type=Path)
    p.add_argument('language',choices=['ko','en','es','ja','zh','de','fr'])
    a=p.parse_args();package(a.source,a.target,a.language)
