"""Validate the public download before retiring the superseded standalone modules."""
import hashlib
import json
import sys
import zipfile
from pathlib import Path

root = Path(__file__).resolve().parents[1]
archive = Path(sys.argv[1])
assets = {r["name"]: r for r in json.loads((archive/"assets.json").read_text())["assets"]}
for name in ("catalog.json", "Lucid-Games-Public-Collection.zip", "Lucid-Games-Public-Source.zip"):
    with (archive/name).open("rb") as f:
        assert "sha256:" + hashlib.file_digest(f, "sha256").hexdigest() == assets[name]["digest"]
data = (archive/"catalog.json").read_bytes()
modules = json.loads(data)["modules"]
assert len(modules) == len({r["id"] for r in modules}) == 12
expected = {r["file"]:r["sha256"] for r in modules}
request = json.loads((root/"desktop-release/colliding-worlds.request").read_text())
assert request["version"] == "2.5.2-public.38"
assert expected["colliding-worlds-2.5.2-public.38.lgm"] == request["sha256"]
prefix = "Lucid Public Content/"
with zipfile.ZipFile(archive/"Lucid-Games-Public-Collection.zip") as z:
    assert len(z.namelist()) == len(set(z.namelist()))
    assert z.read(prefix+"catalog.json") == data
    assert {n for n in z.namelist() if n.endswith(".lgm")} == {prefix+n for n in expected}
    for name, sha in expected.items():
        assert assets[name]["digest"] == "sha256:" + sha
        with z.open(prefix+name) as f:
            assert hashlib.file_digest(f, "sha256").hexdigest() == sha
    print("12 public release modules match the downloaded collection and catalog")
with zipfile.ZipFile(archive/"Lucid-Games-Public-Source.zip") as z:
    assert z.testzip() is None
    for n in ("games/colliding-worlds/_skirmish/targeting.patch",
              "games/colliding-worlds/_skirmish/m793_targeting_test.go",
              "games/colliding-worlds/packaging/skirmish.py",
              "games/colliding-worlds/packaging/web_module.py",
              "web/release-manifest.json","desktop-release/colliding-worlds.request"):
        assert z.read("lucid-games-public/"+n) == (root/n).read_bytes()
    print("Public source ZIP passed CRC and includes matching targeting patch, tests and build inputs")
retire = [["colliding-worlds-2.5.2-public.35.lgm",908886788,"sha256:2d7b2f61e1e05ebcf5381c46af495a346c85bfe4cf48c3965b219894f00c513d"],["colliding-worlds-2.5.2-public.36.lgm",915220192,"sha256:b12b33dc476c576f29d7168d602acd24337af6f96b19fad3b912cf25a744de99"],["colliding-worlds-2.5.2-public.37.lgm",915351384,"sha256:db7030dd42df81e75f6215b9796250f02c4da7656e7ad463d145408824b62f22"]]
with (archive/"obsolete.txt").open("w") as out:
    for name, asset_id, digest in retire:
        if name not in assets:
            continue
        assert name not in expected and assets[name]["digest"] == digest
        assert assets[name]["id"] == asset_id
        print(name, file=out)
