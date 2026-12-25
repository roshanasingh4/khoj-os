/* What a key press gives back: a short click (ALSA, when "Click sound" is on), a short buzz on hardware with a
 * vibration motor (evdev force feedback, when "Vibration" is on), a flash of the key, and the key's name announced
 * to the screen reader (AT-SPI). In a password field the screen reader only hears "key". */
#include "osk.h"
#include <alsa/asoundlib.h>
#include <fcntl.h>
#include <linux/input.h>
#include <math.h>
#include <string.h>
#include <sys/ioctl.h>
#include <unistd.h>

/* ---- click ---- */
#define RATE 48000
static gint playing;

static gpointer click_thread(gpointer d) {
  (void)d;
  snd_pcm_t *pcm = NULL;
  if (snd_pcm_open(&pcm, "default", SND_PCM_STREAM_PLAYBACK, 0) == 0 &&
      snd_pcm_set_params(pcm, SND_PCM_FORMAT_S16_LE, SND_PCM_ACCESS_RW_INTERLEAVED, 1, RATE, 1, 30000) == 0) {
    /* 9 ms: a soft wooden tap, a 1.6 kHz tone with a fast decay. */
    enum { N = RATE * 9 / 1000 };
    static gint16 buf[N];
    for (int i = 0; i < N; i++) {
      double t = (double)i / RATE;
      buf[i] = (gint16)(9000.0 * sin(2 * M_PI * 1600 * t) * exp(-t * 650));
    }
    snd_pcm_writei(pcm, buf, N);
    snd_pcm_drain(pcm);
  }
  if (pcm) snd_pcm_close(pcm);
  g_atomic_int_set(&playing, 0);
  return NULL;
}

static void click(void) {
  if (!g_atomic_int_compare_and_exchange(&playing, 0, 1)) return;
  GThread *t = g_thread_try_new("osk-click", click_thread, NULL, NULL);
  if (t) g_thread_unref(t); else g_atomic_int_set(&playing, 0);
}

/* ---- vibration ---- */
static int ff_fd = -2;
static int ff_id = -1;

#define BITS_LONG (sizeof(long) * 8)
#define TEST_BIT(b, a) (((a)[(b) / BITS_LONG] >> ((b) % BITS_LONG)) & 1)

static void ff_open(void) {
  ff_fd = -1;
  GDir *d = g_dir_open("/dev/input", 0, NULL);
  if (!d) return;
  const char *n;
  while ((n = g_dir_read_name(d)) && ff_fd < 0) {
    if (!g_str_has_prefix(n, "event")) continue;
    g_autofree char *p = g_build_filename("/dev/input", n, NULL);
    int fd = open(p, O_RDWR | O_CLOEXEC | O_NONBLOCK);
    if (fd < 0) continue;
    unsigned long bits[(FF_MAX + BITS_LONG) / BITS_LONG] = { 0 };
    if (ioctl(fd, EVIOCGBIT(EV_FF, sizeof bits), bits) >= 0 && TEST_BIT(FF_RUMBLE, bits)) {
      struct ff_effect e = { .type = FF_RUMBLE, .id = -1 };
      e.u.rumble.strong_magnitude = 0x5000;
      e.u.rumble.weak_magnitude = 0x5000;
      e.replay.length = 18;
      if (ioctl(fd, EVIOCSFF, &e) >= 0) { ff_fd = fd; ff_id = e.id; continue; }
    }
    close(fd);
  }
  g_dir_close(d);
}

static void buzz(void) {
  if (ff_fd == -2) ff_open();
  if (ff_fd < 0) return;
  struct input_event ev = { .type = EV_FF, .code = (__u16)ff_id, .value = 1 };
  if (write(ff_fd, &ev, sizeof ev) < 0) { /* the device went away */ }
}

/* ---- the flash, and the screen reader ---- */
static gboolean unflash(gpointer w) {
  gtk_widget_remove_css_class(w, "pressed");
  g_object_unref(w);
  return G_SOURCE_REMOVE;
}

void press_flash(GtkWidget *b) {
  gtk_widget_add_css_class(b, "pressed");
  g_timeout_add(140, unflash, g_object_ref(b));
}

void feedback_key(GtkWidget *button, const char *spoken) {
  if (settings()->sound) click();
  if (settings()->haptic) buzz();
#if GTK_CHECK_VERSION(4, 14, 0)
  if (spoken && *spoken && kbd_window())
    gtk_accessible_announce(GTK_ACCESSIBLE(kbd_window()), spoken, GTK_ACCESSIBLE_ANNOUNCEMENT_PRIORITY_MEDIUM);
#endif
  (void)button;
}
