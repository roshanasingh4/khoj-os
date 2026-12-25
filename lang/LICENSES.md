# Licences of the language components (`lang/`)

Nothing in this table is committed to the repo. `ci-prebuild.sh` downloads every item at build time and checks it
(Debian packages through apt's signed archive, everything else by a pinned sha256). This file is installed in the
image as `/usr/share/doc/khoj-os-lang/LICENSES.md`, next to `packages.tsv` (the exact Debian packages and their
sha256) and `piper-SHA256SUMS`.

## Read-aloud voices (Piper)

Source: Hugging Face `rhasspy/piper-voices`, revision `6f75de497640247e030d7607ac2a5fe335b6f8e9`, listed in
`voices.tsv`. The repository's own licence (MIT) covers the repository, not the recordings. What limits use is the
licence of the dataset each voice was trained on, as its `MODEL_CARD` states.

| Voice | Language | In the image | Dataset and licence | What it means for Khoj OS |
|---|---|---|---|---|
| `hi_IN-rohan-medium` | Hindi, male | **Yes** (default Hindi voice) | IIT Madras Indic TTS, "Hindi Mono Male", under the IIT Madras End User License Agreement. Fine-tuned from the `rdh` base voice (CC0). | The EULA grants a perpetual, worldwide, royalty-free licence to copy, modify and distribute derived works, commercial use included. Conditions: keep the notice below; and if a derived work is **sold**, tell the buyer that it has open-source parts, and the buyer may not resell, sub-license or reverse-engineer it. Free distribution of Khoj OS meets this. Anyone who sells PCs with Khoj OS should read section 2.2 of the EULA. |
| `en_GB-cori-medium` | English (British), female | **Yes** (default English voice) | Hi-Fi Multi-Speaker English TTS (NVIDIA, OpenSLR 109), reader 92 (Cori Samuel, from public-domain LibriVox recordings), **CC BY 4.0** | Any use, with attribution (below). |
| `mr_IN-google-medium` | Marathi, 9 speakers | On demand (downloaded when a family picks Marathi; eSpeak NG until then) | Google crowdsourced Marathi TTS data (OpenSLR 64), **CC BY-SA 4.0**. Fine-tuned from the `hifi_tts_92` base voice (`cori`'s dataset, CC BY 4.0). | Any use, commercial included, with attribution (below); the voice file stays under CC BY-SA 4.0 (it is fetched and copied unchanged; this notice is in the image). |
| `gu_IN-google-medium` | Gujarati, 35 speakers | On demand | Google crowdsourced Gujarati TTS data (OpenSLR 78), **CC BY-SA 4.0**; base as for `mr` | As for `mr`. |
| `bn_BD-google-medium` | Bangla (trained on Bangladesh and India Bengali), 16 speakers | On demand | Google Bengali TTS data (OpenSLR 37), **CC BY-SA 4.0**, and CMU Indic (Carnegie Mellon University, a permissive licence: keep its notice, mark modifications, no endorsement); base as for `mr` | As for `mr`, plus the CMU notice (below). |
| `kn_IN-google-medium` | Kannada, 45 speakers | On demand | Google crowdsourced Kannada TTS data (OpenSLR 79), **CC BY-SA 4.0**; base as for `mr` | As for `mr`. |
| `ta_IN-google-medium` | Tamil, 40 speakers | On demand | Google crowdsourced Tamil TTS data (OpenSLR 65), **CC BY-SA 4.0**; base as for `mr` | As for `mr`. |
| `te_IN-google-medium` | Telugu, 39 speakers | On demand | Google crowdsourced Telugu TTS data (OpenSLR 66), **CC BY-SA 4.0**; base as for `mr` | As for `mr`. |
| `hi_IN-pratham-medium` | Hindi, male | No (only by its id in `KHOJ_LANG_VOICES`) | **CC BY-NC-SA 4.0**, as the model card states. The card names a text corpus (AI4Bharat IndicNLP), not the recordings, so where the audio came from is unclear. | **Non-commercial only**, share-alike. Not in the image by default, because a school or vendor could not use it commercially, and its source is unclear. |
| `hi_IN-priyamvada-medium` | Hindi, female | No (only by its id in `KHOJ_LANG_VOICES`) | **CC BY-NC-SA 4.0**, as for `pratham` | As for `pratham`. |

**There is no Hindi female voice in the image by default.** The only female Hindi Piper voice (`priyamvada`) is
non-commercial. A permissively licensed one would need training, for example from IIT Madras Indic TTS "Hindi Mono
Female" under the same EULA as `rohan`. There is no Indian English Piper voice either; `cori` is British English.

**Size and on-demand voices.** Each `google` voice is about 77 MB (`rohan` and `cori` about 60 MB each), so only
the Hindi and English voices are in the image. The image carries the other six voices' pins
(`/usr/share/khoj-os/lang/voices/catalog.json`: Hugging Face revision, path and sha256). When a family picks one of
those languages, `khoj-tts-fetch.service` downloads its voice from a USB stick (`<stick>/khoj-voices/`), a LAN mirror
(the hub) or Hugging Face, checks both files against the pinned sha256 and keeps them in `/var/lib/khoj-tts/voices`.
Until then khoj-tts reads the language with eSpeak NG (robotic, but clear and small). The `google` voices are
multi-speaker models; khoj-tts uses speaker 0. Whoever copies the voices onto a stick or a hub
(`khoj-tts export-voices`) passes them on under the same licences, with these notices.

Other Telugu voices at the same revision, not listed: `te_IN-maya-medium` (IIT Madras Indic TTS EULA, as `rohan`),
and `te_IN-padmavathi-medium` and `te_IN-venkatesh-medium` (AI4Bharat IndicVoices-R, CC BY 4.0; single speakers,
63 MB, trained by a third party). Any of them could replace `te_IN-google-medium` after a listening test.

Notices that must stay with the voices:

- `hi_IN-rohan-medium`: "COPYRIGHT 2016 TTS Consortium, TDIL, Meity represented by Hema A Murthy & S Umesh,
  DEPARTMENT OF Computer Science and Engineering and Electrical Engineering, IIT Madras. ALL RIGHTS RESERVED"
  (the redistribution notice the EULA requires).
- `en_GB-cori-medium`: voice of Cori Samuel (LibriVox reader). Dataset: E. Bakhturina, V. Lavrukhin, B. Ginsburg and
  Y. Zhang, "Hi-Fi Multi-Speaker English TTS Dataset", Interspeech 2021, NVIDIA Corporation, CC BY 4.0
  (https://www.openslr.org/109/). Piper voice by the Piper project (MIT).
- `mr_IN-google-medium`, `gu_IN-google-medium`, `kn_IN-google-medium`, `ta_IN-google-medium`,
  `te_IN-google-medium`: "Copyright 2018, 2019 Google, Inc.", crowdsourced Marathi (https://openslr.org/64/),
  Gujarati (https://openslr.org/78/), Kannada (https://openslr.org/79/), Tamil (https://openslr.org/65/) and Telugu
  (https://openslr.org/66/) speech data, licensed CC BY-SA 4.0 (https://creativecommons.org/licenses/by-sa/4.0/).
  Dataset paper: F. He et al., "Open-source Multi-speaker Speech Corpora for Building Gujarati, Kannada, Malayalam,
  Marathi, Tamil and Telugu Speech Synthesis Systems", LREC 2020. The voices are CC BY-SA 4.0; Piper voices by the
  Piper project, fine-tuned from `hifi_tts_92` (CC BY 4.0, as for `cori`).
- `bn_BD-google-medium`: Bengali multi-speaker TTS data collected by Google (https://openslr.org/37/), CC BY-SA 4.0
  (K. Sodimana et al., SLTU 2018); and CMU Indic (http://festvox.org/cmu_indic/), "Language Technologies Institute,
  Carnegie Mellon University, Copyright (c) 2009-2017, All Rights Reserved", used under its licence (the full text
  is in the voice's `MODEL_CARD` on Hugging Face: keep the notice, mark modifications, keep the authors' names, no
  endorsement).

## Word lists for phonetic typing (GoVarnam)

Without word lists GoVarnam only knows its scheme's letter rules, and Hindi comes out wrong (namaste → नमस्टे,
bharat → ब्हरत, pani → पनि). `ci-prebuild.sh` builds a list for Hindi, Marathi and Gujarati in CI
(`ci/build-varnam-words.py`); the image installs them as `/usr/share/khoj-os/lang/varnam/words/<lang>.vst.learnings`,
and `khoj-ime` copies them into the student's GoVarnam learnings. No NCERT text is used, at any step.

| Source | What is taken | Licence | What it means for Khoj OS |
|---|---|---|---|
| **Dakshina dataset** v1.0 (Google Research; `dakshina_dataset_v1.0.tar`, size, md5 and sha256 pinned in `ci-prebuild.sh`) | For hi, mr and gu: word frequencies counted from its native-script Wikipedia text (`<lang>.wiki-filt.train.text.shuf.txt.gz`), and its romanization lexicons (`<lang>.translit.sampled.*.tsv`: how people write each word in Latin letters) as pattern => word pairs | **CC BY-SA 4.0** | The word lists are adapted material: they stay under CC BY-SA 4.0, with the attribution below. Any use, commercial included. Only the lists are in the image, not the text. |
| Wikipedia (Hindi, Marathi and Gujarati), the source of Dakshina's text | (through Dakshina) | CC BY-SA (Wikipedia's licence) | Same terms; attribution below. |
| `ime/varnam/hi-patterns.txt` | About 90 English words used at school and how Hindi writes them (school → स्कूल, teacher → टीचर); the Hindi scheme has no letter rule for them | BSD-3-Clause (Khoj OS) | Written for Khoj OS. |
| `ime/varnam/mr-patterns.txt` | About 45 everyday Marathi words as students type them (mulga → मुलगा); the Marathi scheme gives ा only for "aa", and the lexicon does not have every common word | BSD-3-Clause (Khoj OS) | Written for Khoj OS. |

Attribution (keep it with the word lists):

> Phonetic word lists for Hindi, Marathi and Gujarati, derived from the Dakshina dataset v1.0 by Google Research,
> licensed under CC BY-SA 4.0 (https://creativecommons.org/licenses/by-sa/4.0/), which includes text from
> Wikipedia (CC BY-SA). Changes: words counted and weighted, romanizations turned into GoVarnam patterns. The
> derived lists are licensed under CC BY-SA 4.0.
>
> Brian Roark, Lawrence Wolf-Sonkin, Christo Kirov, Sabrina J. Mielke, Cibu Johny, Işın Demirşahin and Keith Hall.
> 2020. "Processing South Asian Languages Written in the Latin Script: the Dakshina Dataset." Proceedings of
> LREC 2020.

Other sources considered: the Leipzig Corpora Collection (its download terms vary by corpus and some are
non-commercial, so it was not used) and AI4Bharat IndicCorp (licence terms for redistributing derived data were
less clear than Dakshina's). Dakshina also has the romanizations, which a frequency list alone does not.

## Software

| Component | Version | Licence | Notes |
|---|---|---|---|
| piper-tts (`OHF-Voice/piper1-gpl`), the speech engine | 1.9.2 (PyPI wheel, sha256 in `ci-prebuild.sh`) | **GPL-3.0-or-later** | The wheel bundles espeak-ng (GPL-3.0-or-later) and its data for phonemes. The corresponding source, `piper_tts-1.9.2.tar.gz`, is pinned by sha256 and kept with the prebuild outputs (`lang/out/piper/`). A release of Khoj OS must offer that source next to the image (GPL-3.0 section 6), not only a link to PyPI. The older `rhasspy/piper` (MIT) is archived and cannot run the newer voices (`rohan` and `cori` need Piper 1.5 or later). |
| ONNX Runtime (Debian `python3-onnxruntime`) | trixie | MIT | Runs the voice models. |
| NumPy (Debian `python3-numpy`) | trixie | BSD-3-Clause | |
| eSpeak NG (Debian `espeak-ng`, `espeak-ng-data`) | trixie | GPL-3.0-or-later | khoj-tts reads a language with it when the image has no Piper voice for it (bn, kn, ta, te by default). |
| PipeWire, pipewire-pulse, pipewire-alsa (Debian) | trixie | MIT (some parts LGPL-2.1-or-later) | The sound server in the user session; plays read-aloud to the speakers. |
| WirePlumber (Debian) | trixie | MIT | PipeWire's session manager; applies ALSA UCM profiles. |
| speech-dispatcher (Debian) | trixie | GPL-2.0-or-later, LGPL-2.1-or-later | Lets Orca use the same voices through the `khoj-piper` module. |
| Fcitx5 (Debian `fcitx5`, `fcitx5-modules`) | trixie | LGPL-2.1-or-later | The input method framework. |
| fcitx5-varnam (Debian) | trixie | GPL-3.0-or-later | Fcitx5 engine for GoVarnam. |
| GoVarnam (`libgovarnam1`), rebuilt as `<debian version>+khoj1` | Debian trixie 1.9.0 + `govarnam/exact-pattern-first.patch` | **AGPL-3.0** (one file MPL-2.0, one CC BY-SA 4.0) | Phonetic transliteration. It runs locally and offers no network service, so AGPL's network clause does not come into play. The Khoj change ranks exact pattern matches ahead of longer ones (Marathi and Gujarati "pani" give पाणी, પાણી); the patch is under AGPL-3.0 like the file it changes, kept in the repo in DEP-3 form, ready to send upstream (not sent yet). The corresponding source, Debian's `govarnam` source package and the patch, is kept with the prebuild outputs (`lang/out/sources/`); a release must offer it next to the image (AGPL-3.0 section 6), as for piper. |
| Varnam schemes (Debian `varnam-schemes-hi`, `varnam-schemes-ta`) | trixie (1.8.0) | MPL-2.0 | The Hindi and Tamil transliteration schemes. |
| Varnam scheme packs `mr`, `gu`, `bn`, `kn`, `te` (`varnamproject/schemes` release v1.8.0, sha256 in `ci-prebuild.sh`) | 1.8.0 | MPL-2.0 (scheme authors in Debian's `varnam-schemes` copyright file) | Marathi, Gujarati, Bangla, Kannada and Telugu phonetic typing; Debian does not package these. Installed unchanged as `/usr/share/varnam/schemes/<id>.vst`. MPL-2.0 asks that the source be available: it is https://github.com/varnamproject/schemes at tag v1.8.0. |
| `varnam-seed`, `ci/build-varnam-words.py` (Khoj OS) | | BSD-3-Clause | Copy or merge the word lists into the student's learnings; build them in CI. |
| xkeyboard-config (Debian `xkb-data`) | trixie | MIT/X11 | The InScript layouts: `in` (Hindi) and its variants `marathi`, `guj`, `ben_inscript`, `kan`, `tam`, `tel`. |
| cage, rebuilt as `<debian version>+khoj1` | Debian trixie 0.2.0 + `cage/ime-relay.patch` + `cage/touchpad-tap.patch` | MIT | `touchpad-tap.patch` (Khoj OS, MIT like Cage) turns on tap to click, tap and drag and natural scrolling for touchpads. The relay patch adds a text-input-v3 and input-method-v2 relay to Cage. It comes from Cage pull request 417 (based on Sway's relay, MIT), adapted to wlroots 0.18. The Khoj changes are that a candidate popup never takes focus and is never re-placed as a window. |
| Noto fonts (Debian `fonts-noto-core`, `fonts-noto-ui-core`) | trixie | SIL OFL 1.1 | Noto Sans and Serif for Devanagari, Bengali, Gujarati, Kannada, Tamil, Telugu and the other Indic scripts. |
| glibc locales (Debian `locales`) | trixie | LGPL-2.1-or-later, locale data under free licences | `hi_IN`, `en_IN`, `mr_IN`, `gu_IN`, `bn_IN`, `kn_IN`, `ta_IN`, `te_IN` (UTF-8). |

Debian's own copyright file for each package is in the image under `/usr/share/doc/<package>/copyright`.
