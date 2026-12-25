/* Volume through PipeWire's default sink (ALSA's "default" control under pipewire-alsa), else the ALSA mixer of the first sound card (the student account is in the "audio" group), the same
 * control khoj-web's /api/system/volume uses. The mixer's poll descriptors are watched, so a change made anywhere
 * (keys, khoj-web, another app) shows in the tray at once. KHOJ_ALSA_CARD picks another card ("default", "hw:1"). */
#include "shell.h"
#include <alsa/asoundlib.h>
#include <glib-unix.h>

static snd_mixer_t *mixer;
static snd_mixer_elem_t *elem;
static long vmin, vmax;
static gboolean has_switch;

gboolean audio_available(void) { return elem != NULL; }

int audio_percent(void) {
  if (!elem) return 0;
  long v = 0;
  snd_mixer_selem_get_playback_volume(elem, SND_MIXER_SCHN_FRONT_LEFT, &v);
  if (vmax <= vmin) return 0;
  return (int)((v - vmin) * 100 + (vmax - vmin) / 2) / (int)(vmax - vmin);
}

gboolean audio_muted(void) {
  if (!elem || !has_switch) return FALSE;
  int on = 1;
  snd_mixer_selem_get_playback_switch(elem, SND_MIXER_SCHN_FRONT_LEFT, &on);
  return !on;
}

void audio_set_percent(int pct) {
  if (!elem) return;
  pct = CLAMP(pct, 0, 100);
  snd_mixer_selem_set_playback_volume_all(elem, vmin + (vmax - vmin) * pct / 100);
  if (has_switch && pct > 0 && audio_muted()) snd_mixer_selem_set_playback_switch_all(elem, 1);
  shell_changed();
}

void audio_set_muted(gboolean m) {
  if (!elem || !has_switch) return;
  snd_mixer_selem_set_playback_switch_all(elem, !m);
  shell_changed();
}

void audio_step(int d) { audio_set_percent(audio_percent() + d); }

static gboolean on_mixer(gint fd, GIOCondition cond, gpointer data) {
  (void)fd; (void)cond; (void)data;
  if (mixer) snd_mixer_handle_events(mixer);
  shell_changed();
  return G_SOURCE_CONTINUE;
}

void audio_init(void) {
  const char *card = g_getenv("KHOJ_ALSA_CARD");
  /* With PipeWire running (lang/'s pipewire-alsa), ALSA's "default" control is PipeWire's default sink: the same
   * volume as `wpctl set-volume @DEFAULT_AUDIO_SINK@`, which khoj-web uses through policyd's /v1/volume (capped at
   * 100%), so the slider and khoj-web agree. Without PipeWire, the first card's mixer, as before. */
  g_autofree char *pw = g_build_filename(g_get_user_runtime_dir(), "pipewire-0", NULL);
  if ((!card || !*card) && g_file_test("/usr/share/alsa/alsa.conf.d/50-pipewire.conf", G_FILE_TEST_EXISTS) &&
      g_file_test(pw, G_FILE_TEST_EXISTS)) card = "default";
  if (!card || !*card) card = "hw:0";
  g_message("audio: mixer %s", card);
  if (snd_mixer_open(&mixer, 0) < 0) { mixer = NULL; return; }
  if (snd_mixer_attach(mixer, card) < 0 || snd_mixer_selem_register(mixer, NULL, NULL) < 0 ||
      snd_mixer_load(mixer) < 0) {
    g_message("no sound card %s", card);
    snd_mixer_close(mixer);
    mixer = NULL;
    return;
  }
  const char *want[] = { "Master", "PCM", "Speaker", "Headphone", NULL };
  for (int i = 0; want[i] && !elem; i++) {
    snd_mixer_selem_id_t *sid;
    snd_mixer_selem_id_alloca(&sid);
    snd_mixer_selem_id_set_name(sid, want[i]);
    snd_mixer_elem_t *e = snd_mixer_find_selem(mixer, sid);
    if (e && snd_mixer_selem_has_playback_volume(e)) elem = e;
  }
  for (snd_mixer_elem_t *e = snd_mixer_first_elem(mixer); e && !elem; e = snd_mixer_elem_next(e))
    if (snd_mixer_selem_is_active(e) && snd_mixer_selem_has_playback_volume(e)) elem = e;
  if (!elem) { g_message("sound card %s has no playback volume", card); return; }
  snd_mixer_selem_get_playback_volume_range(elem, &vmin, &vmax);
  has_switch = snd_mixer_selem_has_playback_switch(elem);
  g_message("volume: %s on %s", snd_mixer_selem_get_name(elem), card);
  int n = snd_mixer_poll_descriptors_count(mixer);
  struct pollfd *fds = g_new0(struct pollfd, n);
  snd_mixer_poll_descriptors(mixer, fds, (unsigned)n);
  for (int i = 0; i < n; i++) g_unix_fd_add(fds[i].fd, G_IO_IN, on_mixer, NULL);
  g_free(fds);
}
