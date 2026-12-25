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
| `hi_IN-pratham-medium` | Hindi, male | No (only with `KHOJ_LANG_VOICES=all`) | **CC BY-NC-SA 4.0**, as the model card states. The card names a text corpus (AI4Bharat IndicNLP), not the recordings, so where the audio came from is unclear. | **Non-commercial only**, share-alike. Not in the image by default, because a school or vendor could not use it commercially, and its source is unclear. |
| `hi_IN-priyamvada-medium` | Hindi, female | No (only with `KHOJ_LANG_VOICES=all`) | **CC BY-NC-SA 4.0**, as for `pratham` | As for `pratham`. |

**There is no Hindi female voice in the image by default.** The only female Hindi Piper voice (`priyamvada`) is
non-commercial. A permissively licensed one would need training, for example from IIT Madras Indic TTS "Hindi Mono
Female" under the same EULA as `rohan`. There is no Indian English Piper voice either; `cori` is British English.

Notices that must stay with the voices:

- `hi_IN-rohan-medium`: "COPYRIGHT 2016 TTS Consortium, TDIL, Meity represented by Hema A Murthy & S Umesh,
  DEPARTMENT OF Computer Science and Engineering and Electrical Engineering, IIT Madras. ALL RIGHTS RESERVED"
  (the redistribution notice the EULA requires).
- `en_GB-cori-medium`: voice of Cori Samuel (LibriVox reader). Dataset: E. Bakhturina, V. Lavrukhin, B. Ginsburg and
  Y. Zhang, "Hi-Fi Multi-Speaker English TTS Dataset", Interspeech 2021, NVIDIA Corporation, CC BY 4.0
  (https://www.openslr.org/109/). Piper voice by the Piper project (MIT).

## Software

| Component | Version | Licence | Notes |
|---|---|---|---|
| piper-tts (`OHF-Voice/piper1-gpl`), the speech engine | 1.9.2 (PyPI wheel, sha256 in `ci-prebuild.sh`) | **GPL-3.0-or-later** | The wheel bundles espeak-ng (GPL-3.0-or-later) and its data for phonemes. The corresponding source, `piper_tts-1.9.2.tar.gz`, is pinned by sha256 and kept with the prebuild outputs (`lang/out/piper/`). A release of Khoj OS must offer that source next to the image (GPL-3.0 section 6), not only a link to PyPI. The older `rhasspy/piper` (MIT) is archived and cannot run the newer voices (`rohan` and `cori` need Piper 1.5 or later). |
| ONNX Runtime (Debian `python3-onnxruntime`) | trixie | MIT | Runs the voice models. |
| NumPy (Debian `python3-numpy`) | trixie | BSD-3-Clause | |
| speech-dispatcher (Debian) | trixie | GPL-2.0-or-later, LGPL-2.1-or-later | Lets Orca use the same voices through the `khoj-piper` module. |
| Fcitx5 (Debian `fcitx5`, `fcitx5-modules`) | trixie | LGPL-2.1-or-later | The input method framework. |
| fcitx5-varnam (Debian) | trixie | GPL-3.0-or-later | Fcitx5 engine for GoVarnam. |
| GoVarnam (Debian `libgovarnam1`) | trixie | **AGPL-3.0** (one file MPL-2.0, one CC BY-SA 4.0) | Phonetic transliteration. It runs locally and offers no network service, so AGPL's network clause does not come into play; its source is in Debian. |
| Varnam schemes (Debian `varnam-schemes-hi`) | trixie | MPL-2.0 | The Hindi transliteration scheme. |
| xkeyboard-config (Debian `xkb-data`) | trixie | MIT/X11 | The InScript layout (`in`). |
| cage, rebuilt as `<debian version>+khoj1` | Debian trixie 0.2.0 + `cage/ime-relay.patch` | MIT | The patch adds a text-input-v3 and input-method-v2 relay to Cage. It comes from Cage pull request 417 (based on Sway's relay, MIT), adapted to wlroots 0.18. The Khoj changes are that a candidate popup never takes focus and is never re-placed as a window. |
| Noto fonts (Debian `fonts-noto-core`, `fonts-noto-ui-core`) | trixie | SIL OFL 1.1 | Noto Sans and Serif Devanagari and the other Indic scripts. |
| glibc locales (Debian `locales`) | trixie | LGPL-2.1-or-later, locale data under free licences | `hi_IN.UTF-8`, `en_IN.UTF-8`. |

Debian's own copyright file for each package is in the image under `/usr/share/doc/<package>/copyright`.
