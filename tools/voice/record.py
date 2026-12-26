import argparse
import io
import subprocess
import sys
from pathlib import Path

import soundfile as sf

from sound import level, trim


def encode(audio, rate, path):
    path.parent.mkdir(parents=True, exist_ok=True)
    wav = io.BytesIO()
    sf.write(wav, audio, rate, format="WAV")
    subprocess.run(
        ["ffmpeg", "-v", "error", "-y", "-i", "-", "-map_metadata", "-1", "-fflags", "+bitexact", "-flags:a", "+bitexact",
         "-c:a", "libopus", "-b:a", "24k", "-ac", "1", "-application", "voip", str(path)],
        input=wav.getvalue(), check=True)


def main():
    parser = argparse.ArgumentParser(description="Record every line of the course that has no clip yet.")
    parser.add_argument("lines", help="output of: go run ./tools/lines")
    parser.add_argument("out", help="folder that holds voice/")
    parser.add_argument("--models", required=True, help="folder with the Kokoro and VOICEVOX models")
    parser.add_argument("--only", help="record only the paths that contain this text")
    parser.add_argument("--again", action="store_true", help="record even when the clip exists")
    args = parser.parse_args()
    voices = {}
    count = 0
    for line in Path(args.lines).read_text(encoding="utf8").splitlines():
        name, lang, text, pitch = line.split("\t")
        jobs = [(name, lang)]
        if lang == "la":
            jobs.append((name.replace("/la/", "/la-church/"), "la-church"))
        for name, folder in jobs:
            path = Path(args.out) / name
            if (path.exists() and not args.again) or (args.only and args.only not in name):
                continue
            if lang == "ja":
                if "ja" not in voices:
                    import japanese
                    voices["ja"] = japanese.Voice(args.models)
                audio, rate = sf.read(io.BytesIO(voices["ja"].say(text, pitch)), dtype="float32")
            else:
                if "kokoro" not in voices:
                    import western
                    voices["kokoro"] = western.Voice(args.models)
                audio, rate = voices["kokoro"].say(folder, text), voices["kokoro"].rate
            encode(level(trim(audio, rate)), rate, path)
            count += 1
    for text, kana, heard in getattr(voices.get("ja"), "guessed", []):
        print(f"reading corrected: {text} {kana} (was {heard})", file=sys.stderr)
    print(f"{count} clips")


if __name__ == "__main__":
    main()
