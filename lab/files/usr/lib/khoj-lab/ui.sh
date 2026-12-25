# shellcheck shell=bash
# shellcheck disable=SC2329
# Text console helpers for Khoj recovery: every message in English and Hindi. Sourced, never run.
# The text console of a PC (tty1) has no Devanagari font, so there Hindi is shown in Latin letters (as people
# type Hinglish); other consoles (the serial port) show Devanagari.

KL_VT=0
case $(tty 2>/dev/null) in /dev/tty[0-9]*) KL_VT=1 ;; esac

t() { # english hindi-devanagari hindi-latin
  printf '%s\n' "$1"
  if [ "$KL_VT" = 1 ]; then printf '  %s\n' "$3"; else printf '  %s\n' "$2"; fi
}
rule() { printf '%s\n' "------------------------------------------------------------------------"; }
pause() {
  t "Press Enter to continue." "आगे बढ़ने के लिए Enter दबाएँ।" "Aage badhne ke liye Enter dabaiye."
  read -r _ || sleep 5
}
# The answer must be YES or HAAN (हाँ); anything else goes back.
confirm() {
  t "Type YES to go ahead. Anything else goes back." \
    "आगे बढ़ने के लिए HAAN लिखें। कुछ और लिखने पर वापस जाएँगे।" \
    "Aage badhne ke liye HAAN likhiye. Kuch aur likhne par wapas jaayenge."
  local a
  read -r -p "> " a || return 1
  case ${a^^} in YES|HAAN|HAAN.|HAN|"हाँ"|"हां") return 0 ;; esac
  t "Nothing was changed." "कुछ नहीं बदला गया।" "Kuch nahi badla gaya."
  return 1
}
