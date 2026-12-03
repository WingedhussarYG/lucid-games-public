#!/usr/bin/env python3
"""Generate original Thai command samples; espeak-ng is a build-time tool only."""
import os
from pathlib import Path
import subprocess
import tempfile
import wave

phrases = [("select1", "ครับ"), ("select2", "พร้อมครับ"),
           ("move1", "ได้ครับ"), ("move2", "กำลังไป"),
           ("attack1", "โจมตี"), ("attack2", "บุก")]
out = Path(__file__).resolve().parents[1] / "assets/voices/th"
out.mkdir(parents=True, exist_ok=True)
with tempfile.TemporaryDirectory() as tmp:
    for key, text in phrases:
        wav = Path(tmp) / (key + ".wav")
        cmd = [os.environ.get("ESPEAK_NG", "espeak-ng")]
        if os.environ.get("ESPEAK_DATA_PATH"):
            cmd.append("--path=" + os.environ["ESPEAK_DATA_PATH"])
        subprocess.run(cmd + ["-v", "th", "-s", "150", "-p", "40", "-w", str(wav), text], check=True)
        with wave.open(str(wav), "rb") as w:
            assert (w.getnchannels(), w.getsampwidth(), w.getframerate()) == (1, 2, 22050)
            (out / (key + ".pcm")).write_bytes(w.readframes(w.getnframes()))
