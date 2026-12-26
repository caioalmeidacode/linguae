import re

import numpy as np
from kokoro_onnx import Kokoro
from misaki import en

import latin
from sound import trim

SPEED, SLOW = 0.95, 0.85
SHORT = 0.42
VOWELS = set("AIOWYaeiouæɑɐɒɔəɛɜɪʊʌyøœ")
SPOKEN = {"bow": "bˈO", "Mr.": "mˈɪstəɹ", "Mrs.": "mˈɪsɪz", "Ms.": "mˈɪz", "I": "ˈI", "a quarter": "ə kwˈɔɹTəɹ", "ma'am": "mˈæm"}
ENGLISH = {"tʃ": "ʧ", "dʒ": "ʤ", "eɪ": "A", "aɪ": "I", "oʊ": "O", "aʊ": "W", "ɔɪ": "Y", "ɚ": "əɹ", "ɜː": "ɜɹ", "ː": ""}


def stressed(phonemes):
    if "ˈ" in phonemes:
        return phonemes
    at = next(i for i, c in enumerate(phonemes) if c in VOWELS)
    return phonemes[:at] + "ˈ" + phonemes[at:]


class Voice:
    rate = 24000

    def __init__(self, models):
        self.kokoro = Kokoro(f"{models}/kokoro-v1.0.onnx", f"{models}/voices-v1.0.bin")
        self.english = en.G2P(trf=False, british=False, fallback=self.spell)

    def spell(self, token):
        text = self.kokoro.tokenizer.phonemize(token.text, "en-us")
        for a, b in ENGLISH.items():
            text = text.replace(a, b)
        return text, 1

    def phonemes(self, folder, text):
        if folder == "en":
            return SPOKEN.get(text) or self.english(text)[0]
        if folder == "fr":
            text = text.replace(" ?", "?").replace(" !", "!").replace(" ;", ";")
            return self.kokoro.tokenizer.phonemize(text, "fr-fr").replace("tʃ", "ʧ").replace("dʒ", "ʤ")
        return latin.phonemes(text, "church" if folder == "la-church" else "classical")

    def speak(self, folder, phonemes, speed):
        voice, lang = {"en": ("af_heart", "en-us"), "fr": ("ff_siwis", "fr-fr")}.get(folder, ("if_sara", "it"))
        audio, _ = self.kokoro.create(phonemes, voice=voice, speed=speed, lang=lang, is_phonemes=True)
        return np.asarray(audio, dtype=np.float32)

    def say(self, folder, text):
        phonemes = self.phonemes(folder, text)
        audio = self.speak(folder, phonemes, SPEED)
        if len(trim(audio, self.rate)) < SHORT * self.rate:
            audio = self.speak(folder, stressed(phonemes) + ".", SLOW)
        return audio
