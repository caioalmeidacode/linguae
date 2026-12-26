# Linguae

Language course for Windows: Latin, English, Japanese and French, with lessons, spaced review, tests and recorded voices. No points, levels or streaks: it shows what you know and when to see it again.

## Course

| Module | Content |
| --- | --- |
| Body, Time, Colors, Greetings, Pronouns, Family and friends, Actions, Buying and money, Food and drink, Weapons | Words with voice, transcription, grammar and picture; sentences that use them; notes on the language |
| Numbers and math | Numbers, ordinals, operations, fractions, shapes; drills with random numbers; Roman numerals and kanji; any number up to 999,999 in the four languages |
| Judo (Japanese) | Words of the dojo, the 62 throws, holds, chokes and locks of the notebook with Kodokan videos, rules and history, exam of each belt from white and gray to purple |

| Language | Detail |
| --- | --- |
| Latin | Vowel quantities, declensions and present tense; classical or church pronunciation |
| English | Verb forms; meanings always in Portuguese |
| Japanese | Kanji with kana above, rōmaji, pitch accent, verb and adjective forms |
| French | Gender with the article, present tense |

Meanings and notes are in Portuguese or English (Settings).

## Study

| Mode | What it does |
| --- | --- |
| Lesson | Up to 8 new words: shown, recognized, recalled, heard, written and used in a sentence. A missed question comes back a few steps later |
| Review | The words due today, up to 25, harder as the memory gets stronger |
| Practice | The 15 weakest words |
| Drill | 12 random numbers: read, write, listen, sums, Roman numerals or kanji |
| Test | 20 questions of one module, corrected only at the end. New words answered right count as learned |
| Exam | 40 questions of every module |
| Belt exam | 20 questions of what the belt asks for and of the earlier belts |

Each word has its own memory state (FSRS-6): stability, difficulty and the chance to recall it today. Accents, long vowels, articles and small typos in a lesson are accepted and pointed out; another word of the course is never taken for a typo.

## Requirements

| | |
| --- | --- |
| Build | Go 1.22+ (standard library only) |
| Run | Windows 10/11 with Microsoft Edge (Chrome or Brave as fallback). Everything works offline but the videos |

## Build

```
build.bat
```

```
sh build.sh
```

Output: `dist/Linguae.exe`. Windows resources (icon, version info, manifest) live in `cmd/linguae/rsrc_windows_amd64.syso`. Regenerate the icon set, then the resources:

```
go run ./tools/icon
go run tools/winres/main.go
```

## Signing

`build.bat` signs the executable as `carnaleffigy` with a certificate of its own, created by the first build on the machine and shared by every app. `build.sh` signs only where the key exists.

| Path | Content |
| --- | --- |
| `%APPDATA%\carnaleffigy\signing.key` | Private key, encrypted for the Windows user (DPAPI); never leaves the machine |
| `%APPDATA%\carnaleffigy\carnaleffigy.cer` | Public certificate |

`tools\sign\trust.bat` installs the certificate as trusted (administrator, once per PC). On another PC, copy the `.cer` there and drop it on `trust.bat`. Without that step Windows shows the publisher as unknown.

The version is fixed at `33.25.12.7` in `tools/winres/main.go`.

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `-data` | `%APPDATA%\Linguae` | Data folder |
| `-port` | `47670` | Fixed local port |
| `-no-window` | `false` | Run the server without opening a window |

## Keys

| Keys | Action |
| --- | --- |
| `Q`, `E` | Previous and next language |
| `R`, `L` | Review, next lesson |
| `1` to `4`, `Enter` | Answer, check and continue |
| `Space` | Listen again (`Ctrl+Space` while typing, `Shift+Space` slowly) |
| `T`, `/` | In a module: test, find a word |
| `Esc` | Back |

## Data

`%APPDATA%\Linguae` (`LINGUAE_DATA` overrides it).

| Path | Content |
| --- | --- |
| `progress.json` | Settings, memory of each word and results of the tests |
| `webview/` | Window profile |
| `session.json` | Port and token of the running instance |

## Content

One text file per module in `internal/course/content/`, with the four languages side by side:

```
head | head | cabeça | head
  la caput, capitis | n.
  ja {頭:あたま} | 3
  ja! Atama is also the mind. | Atama também é a mente.
  fr la tête | f.
```

| Line | Meaning |
| --- | --- |
| `key \| English \| Portuguese \| mark` | Entry; the mark is a picture, `#rrggbb` colors or `=sign` |
| `la`, `en`, `ja`, `fr` | The word and its forms; gender or pitch accent; plural genitive or verb class |
| `xx!` | Note, in English and Portuguese |
| `xx~` | Other accepted answers |
| `xx=` | Meaning of its own in that language |
| `xx#` | Present tense or irregular cases |
| `xx+` | In a sentence, the words it uses in that language |
| `no la fr` | Languages without the entry |
| `say`, `guide`, `ask` | Sentence, note of the module, theory question |

Transcriptions are in `ipa.txt`, belts in `belts.txt`. A mistake in any file stops the build tests with its line.

## Voices and pictures

`web/voice/` holds one Opus clip per word, sentence and number. New lines are recorded with:

```
go run ./tools/lines > lines.tsv
pip install kokoro-onnx misaki[en] soundfile
pip install <voicevox_core wheel from its GitHub release>
python tools/voice/record.py lines.tsv web --models <folder>
```

| Model | Languages |
| --- | --- |
| Kokoro 82M, `kokoro-v1.0.onnx` and `voices-v1.0.bin` | Latin (phonemes written by `tools/voice/latin.py`), English, French |
| VOICEVOX Nemo, `n0.vvm`, with VOICEVOX ONNX Runtime and the Open JTalk dictionary | Japanese, with the pitch accent of each entry |

`web/img/pictures.svg` holds the pictures the course uses, from the npm package `@iconify-json/game-icons` and from `assets/pictures/`:

```
go run ./tools/pictures icons.json
```

## Layout

| Path | Purpose |
| --- | --- |
| `cmd/linguae/` | Entry point: flags, wiring, window lifetime; Windows resources (`rsrc_windows_amd64.syso`) |
| `internal/api/` | HTTP routes of the interface |
| `internal/course/` | Content files and their reader: modules, entries, sentences, belts, ruby and rōmaji |
| `internal/grammar/` | Latin declensions, verb and adjective forms |
| `internal/numbers/` | Any number in words, in the four languages, and in Roman numerals |
| `internal/memory/` | FSRS-6 schedule |
| `internal/session/` | Exercises, plans of each mode, answers and results |
| `internal/store/` | Settings, memory and tests; saved to `progress.json` |
| `internal/voice/` | Finds the clip of an entry |
| `internal/server/` | Local listener, JSON responses and the event stream hub |
| `internal/shell/` | Data folder, running instance, app window, icon and dialogs; `platform_*.go` per system |
| `web/` | Embedded interface: one module per screen in `js/`; `house.css` is the style shared by every app, `app.css` the layout of this one |
| `assets/` | Icon sources and own pictures |
| `tools/icon/`, `tools/pictures/` | Icon set and picture sheet |
| `tools/lines/`, `tools/voice/` | Lines to record and the recorder |
| `tools/winres/` | Windows resource generator |
| `tools/sign/` | Authenticode signer and the certificate installer (`trust.bat`) |

## License

| Part | Terms |
| --- | --- |
| Pictures | [game-icons.net](https://game-icons.net), by Lorc, Delapouite and contributors, CC BY 3.0 |
| Japanese voice | VOICEVOX Nemo |
| Latin, English and French voices | Kokoro 82M, Apache 2.0 |
| Fonts | Geist, Geist Mono and Geist Pixel (`web/fonts/LICENSE.txt`); Inter, Noto Sans JP and DotGothic16 (`web/fonts/LICENSE-others.txt`), SIL Open Font License |
