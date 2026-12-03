"""Build a deterministic, platform-independent Lucid Game Module (LGM v1)."""
import argparse
import gzip
import hashlib
import json
import os
from pathlib import Path
import shutil
import struct
import tempfile

def module(args):
    root = args.root.resolve(strict=True)
    required = ["config.json", "routes.mjs", "server.mjs", "save-import.mjs", "storage.mjs", "www/index.html"]
    if args.kind == "static":
        required = [args.entry]
    for name in required:
        if not (root / name).is_file():
            raise ValueError(f"Missing {name} in {root}")
    args.output.parent.mkdir(parents=True, exist_ok=True)
    temporary = tempfile.NamedTemporaryFile(dir=args.output.parent, delete=False)
    try:
        with temporary, gzip.GzipFile(filename="", fileobj=temporary, mode="wb", compresslevel=3, mtime=0) as stream:
            for file in sorted(root.rglob("*")):
                relative = file.relative_to(root)
                name = relative.as_posix()
                if file.is_symlink():
                    raise ValueError(f"Unexpected symlink {name}")
                if not file.is_file() or any(p.startswith(".") or p in {"node_modules", "__pycache__"} for p in relative.parts):
                    continue
                if args.kind == "portable" and relative.parts[0] not in {"www", "hidden-data", "migrations", "config.json", "routes.mjs", "server.mjs", "storage.mjs", "save-import.mjs", "package.json"}:
                    continue
                size = file.stat().st_size
                header = json.dumps({"path": name, "size": size}, ensure_ascii=False, separators=(",", ":")).encode()
                stream.write(struct.pack(">I", len(header)))
                stream.write(header)
                with file.open("rb") as source:
                    shutil.copyfileobj(source, stream, 1024 * 1024)
            stream.write(b"\0" * 4)
        os.replace(temporary.name, args.output)
    finally:
        Path(temporary.name).unlink(missing_ok=True)
    with args.output.open("rb") as file:
        sha = hashlib.file_digest(file, "sha256").hexdigest()
    print(json.dumps(dict(edition="public",id=args.id, title=args.title, version=args.version, kind=args.kind, entry=args.entry,
                          url=args.url or f"/api/launcher/modules/{args.id}/{args.version}", sha256=sha,
                          bytes=args.output.stat().st_size), ensure_ascii=False))
if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    for field in ("id", "title", "version"):
        parser.add_argument("--" + field, required=True)
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--kind", choices=["portable", "static"], required=True)
    parser.add_argument("--entry", default="index.html")
    parser.add_argument("--url")
    module(parser.parse_args())
