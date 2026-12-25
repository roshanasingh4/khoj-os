# Licences: reading coach

Everything the reading coach ships or downloads, and what CI uses only to test it. Downloads are pinned by sha256 in
`models.tsv` (shipped) and `tests/ci-downloads.tsv` (CI only). Nothing here is committed to the repository except the
story texts in `content/`.

## In the image

| What | Where it comes from | Licence | Notes |
|---|---|---|---|
| The server (`server/`), pages (`www/`), scripts | this repository | the repository's licence | |
| Vosk 0.3.45, `libvosk.so` (Kaldi inside) | github.com/alphacep/vosk-api releases | Apache-2.0 | Kaldi is Apache-2.0 too |
| `vosk-model-small-en-in-0.4` (Indian English) | alphacephei.com/vosk/models | Apache-2.0 | shipped for `en` |
| `vosk-model-small-hi-0.22` (Hindi) | alphacephei.com/vosk/models | Apache-2.0 | shipped for `hi` |
| `vosk-model-small-gu-0.42` (Gujarati) | alphacephei.com/vosk/models | Apache-2.0 | shipped for `gu` if CI accuracy allows (see `models.tsv`) |
| `vosk-model-small-te-0.42` (Telugu) | alphacephei.com/vosk/models | Apache-2.0 | shipped for `te` if CI accuracy allows (see `models.tsv`) |
| Stories, word and sentence sets (`content/`) | Pratham Books StoryWeaver, through github.com/global-asp/pb-source | CC BY 4.0 | every item carries its authors, illustrators, translators and source; `content/ATTRIBUTION.md` lists them all and is installed with the app |
| Letter sets (`content/*/<lang>-letters-*.json`) | made for Khoj OS | CC0 1.0 | |
| Read-aloud voices | khoj-tts and eSpeak NG from `lang/` and `apps/reader-mode/` | see `lang/LICENSES.md` | not part of this app |

The coach also reads NCERT books that the family downloaded to the computer (through khoj-web). NCERT text is never
committed, built into an image or sent anywhere; the coach keeps no copy.

## Used only by CI (never in the image, never published)

| What | Licence | Use |
|---|---|---|
| `vosk-model-small-en-us-0.15` | Apache-2.0 | compared with the Indian English model |
| piper-tts 1.9.2 (wheel from PyPI) | GPL-3.0-or-later | synthesises test readings |
| Piper voices `hi_IN-rohan-medium` | IITM Indic TTS EULA (see `lang/LICENSES.md`) | test readings |
| `en_GB-cori-medium` | CC BY 4.0 | test readings |
| `en_US-lessac-medium` | Blizzard 2013 Lessac data licence (non-commercial) | test readings, non-commercial use only |
| `hi_IN-priyamvada-medium` | CC BY-NC-SA 4.0 (dataset) | test readings, non-commercial use only |
| `mr_IN`, `gu_IN`, `te_IN` `-google-medium` | CC BY-SA 4.0 | test readings |
| whisper.cpp v1.9.6 | MIT | built in CI to compare with Vosk |
| `ggml-tiny-q5_1.bin`, `ggml-base-q5_1.bin` (OpenAI Whisper weights) | MIT | compared with Vosk |

The test audio exists only inside CI runs (and their 7-day artifacts, for review); no voice of a child is ever recorded.

## Looked at, not used

| Model | Licence | Why not (yet) |
|---|---|---|
| AI4Bharat IndicConformer (600M multilingual; per-language CTC/RNNT) | MIT (code and the per-language exports); some checkpoints CC BY 4.0 | The only models for Marathi, Bengali, Tamil and Kannada. The int8 ONNX CTC exports (OpenVoiceOS-Model-Exports/ai4bharat-indicconformer-*-onnx, 138 MB each, sha256 in README.md) are open, but have no runtime grammar: following a page would need forced alignment of CTC output over the page's words. Planned; see README.md. |
| Meta MMS (1B all, ASR adapters) | CC BY-NC 4.0 | Non-commercial: not allowed in Khoj OS. |
| Stock Whisper tiny/base for Indic languages | MIT | Word error near 100% for Hindi and worse for the other Indic languages at these sizes; CI measures it for Hindi. |
| vasista22 whisper fine-tunes (Telugu, Kannada, Gujarati) | Apache-2.0 | Whisper small and medium: too slow on a 2-core PC next to the browser. |
| Dolphin base CTC | Apache-2.0 | No Kannada; no grammar. |
| `alphacep/vosk-model-small-streaming-bn` (k2 zipformer) | Apache-2.0 | Not a Kaldi model, so no runtime grammar in libvosk. |

IndicConformer int8 ONNX CTC exports looked at (Hugging Face `OpenVoiceOS-Model-Exports/ai4bharat-indicconformer-<lang>-onnx`,
`model.int8.onnx`, 137,677,313 bytes each), for when a CTC aligner is added:

| Language | sha256 |
|---|---|
| mr | `df2d4fb0af1a2b395e6f21f6536c5dfd6510e7db9b567b634f0bc0b412d34c93` |
| bn | `800f1dd216bc85ebd0ab9b18f35e83d34665b61f24db382683a68616922bf753` |
| ta | `b96af48383b0bd4b31014cddf3810e253c89865776264562a88926bfec339b48` |
| te | `d615acecbfcffca3fa04ed8bc62284ba30cf48f90f537d4d0040b1b0e75f0b1c` |
| gu | `a8e5612fac4960c333ea34b8826a34c94999d5b7655666399505da129e29eec7` |
| kn | `40f8b318a22bb2f1ba943bb7d897369776707b98b746821e914420aa82619813` |
