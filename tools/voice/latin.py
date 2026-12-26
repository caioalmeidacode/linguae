import re

LONG = dict(zip("āēīōūȳ", "aeiouy"))
VOWELS = set("aeiouy") | set(LONG)
DIPHTHONGS = ("ae", "oe", "au")
UNSTRESSED = {"et", "in", "ad", "per", "ex", "est", "sunt", "nōn", "mē", "tē", "sē", "nōs", "vōs", "quam", "cum", "sī", "an", "dē", "prō", "sum"}
FRONT = set("eiyēīȳ")
CLASSICAL = {"c": "k", "g": "ɡ", "qu": "kw", "gu": "ɡw", "v": "w", "x": "ks", "ph": "p", "th": "t", "ch": "k"}
CHURCH = {"qu": "kw", "gu": "ɡw", "x": "ks", "z": "ʣ", "ph": "f", "th": "t", "ch": "k", "g": "ɡ"}
SHORT = {"e": "ɛ", "i": "ɪ", "o": "ɔ", "u": "ʊ"}


def letters(word):
    word = word.lower().replace("xs", "x")
    out, i = [], 0
    while i < len(word):
        c, pair = word[i], word[i:i + 2]
        after = word[i + 2:i + 3]
        before = word[i - 1] if i else ""
        if pair in DIPHTHONGS:
            out.append(pair)
            i += 2
        elif pair == "qu" or (pair == "gu" and before == "n" and after in VOWELS and after):
            out.append(pair)
            i += 2
        elif pair == "su" and word[i:i + 4] in ("suāv", "suād", "suēs"):
            out += ["s", "v"]
            i += 2
        elif len(pair) == 2 and c in "pct" and pair[1] == "h":
            out.append(pair)
            i += 2
        elif c == "i" and pair[1:] in VOWELS and pair[1:] and word not in ("iī", "iīs") and (i == 0 or (before in VOWELS and word[i - 2:i] != "qu")):
            out += ["j", "j"] if i else ["j"]
            i += 1
        else:
            if c.isalpha():
                out.append(c)
            i += 1
    return out


def is_vowel(x):
    return x in DIPHTHONGS or x in VOWELS


def stressed(units):
    at = [i for i, x in enumerate(units) if is_vowel(x)]
    if len(at) < 3:
        return at[0] if at else -1
    last, penult = at[-1], at[-2]
    between = units[penult + 1:last]
    heavy = units[penult] in LONG or units[penult] in DIPHTHONGS or "x" in between or "z" in between
    if len(between) > 1 and not (len(between) == 2 and between[1] in "lr" and between[0] in ("p", "b", "t", "d", "c", "g", "ph", "th", "ch", "f")):
        heavy = True
    return penult if heavy else at[-3]


def doubled(text):
    text = re.sub(r"([bdɡkpt])(ˈ?)\1", r"\1ː\2", text)
    return text


def classical(word):
    units = letters(word)
    peak = stressed(units)
    if word.lower() in UNSTRESSED:
        peak = -1
    out = ""
    for i, x in enumerate(units):
        after = units[i + 1] if i + 1 < len(units) else ""
        if is_vowel(x):
            out += "ˈ" if i == peak else ""
            if x in DIPHTHONGS:
                out += {"ae": "aɪ", "oe": "ɔɪ", "au": "aʊ"}[x]
            else:
                out += LONG[x] + "ː" if x in LONG else SHORT.get(x, x)
        elif x == "n" and after in ("c", "g", "qu", "gu", "ch", "x"):
            out += "ŋ"
        elif x == "g" and after == "n":
            out += "ŋ"
        elif x == "b" and after in ("s", "t"):
            out += "p"
        else:
            out += CLASSICAL.get(x, x)
    return doubled(out)


def soft(x):
    return x in ("ae", "oe") or (x[:1] in FRONT if x else False)


def church(word):
    fixed = {"mihi": "mˈiki", "nihil": "nˈikil"}
    if word.lower() in fixed:
        return fixed[word.lower()]
    units = letters(word)
    peak = stressed(units)
    if word.lower() in UNSTRESSED:
        peak = -1
    out = ""
    for i, x in enumerate(units):
        after = units[i + 1] if i + 1 < len(units) else ""
        then = units[i + 2] if i + 2 < len(units) else ""
        before = units[i - 1] if i else ""
        if is_vowel(x):
            out += "ˈ" if i == peak else ""
            if x in DIPHTHONGS:
                out += "aʊ" if x == "au" else "ɛ"
            else:
                plain = LONG.get(x, x)
                out += {"e": "ɛ", "o": "ɔ", "y": "i"}.get(plain, plain)
        elif x == "c" and after == "c" and soft(then):
            out += "t"
        elif x == "s" and after == "c" and soft(then):
            continue
        elif x == "c":
            out += ("ʃ" if before == "s" else "ʧ") if soft(after) else "k"
        elif x == "g" and after == "n":
            continue
        elif x == "n" and before == "g":
            out += "ɲ"
        elif x == "g" and soft(after):
            out += "ʤ"
        elif x == "t" and after == "i" and is_vowel(then) and before not in ("s", "t", "x"):
            out += "ʦ"
        elif x == "h":
            continue
        elif x == "s" and is_vowel(before) and is_vowel(after):
            out += "z"
        else:
            out += CHURCH.get(x, x)
    return doubled(out)


def phonemes(text, style):
    say = {"classical": classical, "church": church}[style]
    out = []
    for token in re.findall(r"[^\W\d_]+|[.,?!;:]+", text):
        if token[0].isalpha():
            out.append(" " + ("ɡˈaːjus" if token.lower() == "gāius" else say(token)))
        else:
            out.append(token[0])
    return "".join(out).strip()
