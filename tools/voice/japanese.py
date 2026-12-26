import re
from pathlib import Path

from voicevox_core.blocking import Onnxruntime, OpenJtalk, Synthesizer, VoiceModelFile

SMALL = set("ャュョァィゥェォ")
ROWS = {
    "A": "アカサタナハマヤラワガザダバパャァ",
    "I": "イキシチニヒミリギジヂビピィ",
    "U": "ウクスツヌフムユルグズヅブプュゥヴ",
    "E": "エケセテネヘメレゲゼデベペェ",
    "O": "オコソトノホモヨロヲゴゾドボポョォ",
}
VOWEL = {kana: row for row, line in ROWS.items() for kana in line}
PLAIN = {"A": "ア", "I": "イ", "U": "ウ", "E": "エ", "O": "オ"}
RUBY = re.compile(r"\{([^:}]*):([^}]*)\}|([^{]+)")
APART = ("コウチ", "ロウケミ", "コウケミ")


def katakana(text):
    return "".join(chr(ord(c) + 0x60) if "ぁ" <= c <= "ゖ" else c for c in text)


def spoken(kana):
    text = katakana(kana).replace("ヅ", "ズ").replace("ヂ", "ジ").replace("ヲ", "オ")
    for word in APART:
        text = text.replace(word, word[0] + "|" + word[1:])
    out = ""
    for c in text:
        last = VOWEL.get(out[-1]) if out else None
        if c == "ー" and last:
            c = PLAIN[last]
        elif c == "ウ" and last == "O":
            c = "オ"
        elif c == "イ" and last == "E":
            c = "エ"
        out += c
    return out.replace("|", "")


def moras(kana):
    out = []
    for c in spoken(kana):
        if c in SMALL and out:
            out[-1] += c
        else:
            out.append(c)
    return out


def loose(text):
    table = str.maketrans({"ハ": "ワ", "ヘ": "エ", "、": None, "。": None, "？": None, "！": None, "・": None, "…": None})
    return spoken(text).translate(table)


class Voice:
    rate = 24000

    def __init__(self, models, style=10005):
        models = Path(models)
        library = next(models.glob("voicevox_onnxruntime-*/lib/*.so.*.*"))
        runtime = Onnxruntime.load_once(filename=str(library))
        self.engine = Synthesizer(runtime, OpenJtalk(str(next(models.glob("open_jtalk_dic*/")))), cpu_num_threads=2)
        with VoiceModelFile.open(str(models / "n0.vvm")) as model:
            self.engine.load_voice_model(model)
        self.style = style
        self.guessed = []

    def heard(self, text):
        query = self.engine.create_audio_query(text, self.style)
        return query, loose("".join(m.text for p in query.accent_phrases for m in p.moras))

    def query(self, markup, pitch):
        parts = [(base or plain, kana) for base, kana, plain in RUBY.findall(markup)]
        kana = "".join(k or b for b, k in parts)
        wanted = loose(kana)
        text = "".join(b for b, _ in parts)
        query, heard = self.heard(text)
        if heard != wanted:
            self.guessed.append((text, kana, heard))
            ruby = [i for i, (_, k) in enumerate(parts) if k]
            for swap in [[i] for i in ruby] + [ruby]:
                query, again = self.heard("".join(k if i in swap else b for i, (b, k) in enumerate(parts)))
                if again == wanted and len(ruby) > 1:
                    return query
            return self.from_kana(kana, pitch)
        if pitch.isdigit() and len(query.accent_phrases) == 1:
            phrase = query.accent_phrases[0]
            phrase.accent = int(pitch) or len(phrase.moras)
            query.accent_phrases = self.engine.replace_mora_data(query.accent_phrases, self.style)
        return query

    def from_kana(self, kana, pitch):
        phrases = []
        for piece in re.split("[、。？！]+", kana):
            if piece:
                parts = moras(piece)
                at = int(pitch) if pitch.isdigit() and 0 < int(pitch) <= len(parts) else len(parts)
                phrases.append("".join(parts[:at]) + "'" + "".join(parts[at:]))
        return self.engine.create_audio_query_from_kana("、".join(phrases), self.style)

    def say(self, markup, pitch):
        query = self.query(markup, pitch)
        query.speed_scale = 0.8 if sum(len(p.moras) for p in query.accent_phrases) < 3 else 0.92
        query.pre_phoneme_length = query.post_phoneme_length = 0.05
        return self.engine.synthesis(query, self.style)
