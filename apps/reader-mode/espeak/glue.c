/* Small C API over libespeak-ng for the WebAssembly build: synthesise one chunk of text synchronously and keep the
 * samples and word events in memory for the worker to copy out. Built by build-espeak.sh. GPL-3.0-or-later, like
 * eSpeak NG itself. */
#include <stdlib.h>
#include <string.h>
#include <emscripten/emscripten.h>
#include <espeak-ng/speak_lib.h>

static short *samples; static int nsamples, capsamples;
static int *events; static int nevents, capevents; /* pairs: text position (code points, from 1), audio time (ms) */

static int on_synth(short *wav, int n, espeak_EVENT *ev) {
  if (wav && n > 0) {
    if (nsamples + n > capsamples) {
      capsamples = (nsamples + n) * 2;
      samples = realloc(samples, (size_t)capsamples * sizeof(short));
      if (!samples) return 1;
    }
    memcpy(samples + nsamples, wav, (size_t)n * sizeof(short));
    nsamples += n;
  }
  for (; ev && ev->type != espeakEVENT_LIST_TERMINATED; ev++) {
    if (ev->type != espeakEVENT_WORD) continue;
    if (nevents + 1 > capevents) {
      capevents = (nevents + 16) * 2;
      events = realloc(events, (size_t)capevents * 2 * sizeof(int));
      if (!events) return 1;
    }
    events[nevents * 2] = ev->text_position;
    events[nevents * 2 + 1] = ev->audio_position;
    nevents++;
  }
  return 0;
}

EMSCRIPTEN_KEEPALIVE int kh_init(void) {
  /* The data is preloaded at /espeak-ng-data in the virtual file system; the path is the folder that holds it. */
  int rate = espeak_Initialize(AUDIO_OUTPUT_SYNCHRONOUS, 0, "/", 0);
  if (rate <= 0) return -1;
  espeak_SetSynthCallback(on_synth);
  return rate;
}

EMSCRIPTEN_KEEPALIVE int kh_voice(const char *name) { return espeak_SetVoiceByName(name) == EE_OK ? 0 : -1; }

EMSCRIPTEN_KEEPALIVE int kh_rate(int wpm) { return espeak_SetParameter(espeakRATE, wpm, 0) == EE_OK ? 0 : -1; }

EMSCRIPTEN_KEEPALIVE int kh_synth(const char *text) {
  nsamples = 0; nevents = 0;
  if (espeak_Synth(text, strlen(text) + 1, 0, POS_CHARACTER, 0, espeakCHARS_UTF8, NULL, NULL) != EE_OK) return -1;
  espeak_Synchronize();
  return nsamples;
}

EMSCRIPTEN_KEEPALIVE short *kh_samples(void) { return samples; }
EMSCRIPTEN_KEEPALIVE int *kh_events(void) { return events; }
EMSCRIPTEN_KEEPALIVE int kh_nevents(void) { return nevents; }
