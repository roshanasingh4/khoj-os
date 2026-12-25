#!/bin/bash
# Khoj OS sound set, synthesised from nothing but sox's own oscillators and noise. Run in CI only
# (branding/tools/build-all.sh):  bash branding/sounds/build-sounds.sh branding/sounds/khoj/stereo
#
# Each tone is a soft struck note: a sine with a quiet second and third partial that die away faster, shaped with a
# logarithmic decay. The tunings come from Sa, Pa and upper Sa (D, A, D), so the start-up sound is the opening
# of a tanpura drone. Everything is mono, 48 kHz, Ogg Vorbis, and normalised to the same level (see normalise below).
set -euo pipefail
OUT=${1:?usage: build-sounds.sh <output dir>}
RATE=48000
T=$(mktemp -d)
trap 'rm -rf "$T"' EXIT
mkdir -p "$OUT"
SOX=(sox -R -q)   # -R: repeatable random numbers, so the noise in the shutter is the same on every build

# note <out> <freq Hz> <length s> <start s> <gain dB>
note() {
  local out=$1 f=$2 len=$3 at=$4 g=$5 i=0 part
  local parts=()
  for part in "1 0 1" "2 -13 0.55" "3 -24 0.3"; do
    read -r mult db frac <<<"$part"
    local l
    l=$(echo "$len * $frac" | bc -l)
    "${SOX[@]}" -n -r $RATE -c 1 -b 24 "$T/p$i.wav" synth "$l" sine "$(echo "$f * $mult" | bc -l)" \
      fade l 0.004 "$l" "$(echo "$l - 0.004" | bc -l)" gain "$(echo "$g + $db" | bc -l)" pad "$at" 0
    parts+=("$T/p$i.wav")
    i=$((i + 1))
  done
  "${SOX[@]}" -m "${parts[@]}" "$out"
}

# click <out> <centre Hz> <width Hz> <start s> <gain dB>: a short band of noise, for the shutter
click() {
  "${SOX[@]}" -n -r $RATE -c 1 -b 24 "$1" synth 0.032 whitenoise sinc "$(( $2 - $3 / 2 ))-$(( $2 + $3 / 2 ))" \
    fade q 0.001 0.032 0.028 gain "$5" pad "$4" 0
}

# finish <name> <files...>: mix, soften the edges, add a small room, then normalise and encode.
finish() {
  local name=$1
  shift
  if [ $# -gt 1 ]; then "${SOX[@]}" -m "$@" "$T/mix.wav"; else cp "$1" "$T/mix.wav"; fi
  "${SOX[@]}" "$T/mix.wav" "$T/room.wav" pad 0 0.35 highpass 140 lowpass 9500 reverb 14 50 35 100 0 0 channels 1 \
    reverse silence 1 0.01 -66d fade q 0.03 reverse
  normalise "$name"
}

# The level everything is matched to: the loudest 50 ms window (RMS peak) at -20 dBFS, with the true sample peak
# kept under -3 dBFS. Short UI sounds have no meaningful integrated loudness, so a windowed RMS is the fair measure.
TARGET_RMS=-20
CEILING=-3
normalise() {
  local name=$1 stats rmspk peak gain
  stats=$("${SOX[@]}" "$T/room.wav" -n stats -w 0.05 2>&1)
  rmspk=$(awk '/RMS Pk dB/ {print $4}' <<<"$stats")
  peak=$(awk '/Pk lev dB/ {print $4}' <<<"$stats")
  gain=$(echo "$TARGET_RMS - ($rmspk)" | bc -l)
  if [ "$(echo "$peak + $gain > $CEILING" | bc -l)" = 1 ]; then gain=$(echo "$CEILING - ($peak)" | bc -l); fi
  "${SOX[@]}" "$T/room.wav" -C 4 -t ogg "$OUT/$name.oga" gain "$gain"
  stats=$("${SOX[@]}" "$OUT/$name.oga" -n stats -w 0.05 2>&1)
  printf '%-22s %6.2f s  RMS peak %6s dBFS  peak %6s dBFS\n' "$name" \
    "$(awk '/Length s/ {print $3}' <<<"$stats")" "$(awk '/RMS Pk dB/ {print $4}' <<<"$stats")" "$(awk '/Pk lev dB/ {print $4}' <<<"$stats")"
}

D4=293.66; A4=440.00; D5=587.33; A5=880.00; E4=329.63; C4=261.63; D3=146.83; E6=1318.51

# Start-up: Sa, Pa, upper Sa, struck one after another over a quiet low Sa.
note "$T/s1.wav" $D4 1.7 0.00 -6
note "$T/s2.wav" $A4 1.6 0.15 -8
note "$T/s3.wav" $D5 1.5 0.30 -10
"${SOX[@]}" -n -r $RATE -c 1 -b 24 "$T/s4.wav" synth 2.0 sine $D3 fade q 0.35 2.0 1.2 gain -20
finish desktop-login "$T/s1.wav" "$T/s2.wav" "$T/s3.wav" "$T/s4.wav"

# Notification: two light notes, a fifth apart, going up.
note "$T/n1.wav" $A5 0.45 0.00 -6
note "$T/n2.wav" $E6 0.50 0.09 -10
finish message-new-instant "$T/n1.wav" "$T/n2.wav"

# Error: two low, soft notes going down a third. Rounded, never a buzzer.
note "$T/e1.wav" $E4 0.24 0.00 -6
note "$T/e2.wav" $C4 0.34 0.11 -6
"${SOX[@]}" -m "$T/e1.wav" "$T/e2.wav" "$T/e.wav" lowpass 2600
finish dialog-error "$T/e.wav"

# Plug in: Sa then Pa, quick and rising. Unplug: the same, falling.
note "$T/a1.wav" $D5 0.26 0.00 -6
note "$T/a2.wav" $A5 0.32 0.07 -8
finish device-added "$T/a1.wav" "$T/a2.wav"
note "$T/r1.wav" $A5 0.26 0.00 -8
note "$T/r2.wav" $D5 0.32 0.07 -6
finish device-removed "$T/r1.wav" "$T/r2.wav"

# Screenshot: a two-blade shutter, two short bands of noise with a faint tick.
click "$T/c1.wav" 3200 2400 0.000 -4
click "$T/c2.wav" 2200 1800 0.070 -7
"${SOX[@]}" -n -r $RATE -c 1 -b 24 "$T/c3.wav" synth 0.02 sine 2400 fade q 0.001 0.02 0.018 gain -22
finish screen-capture "$T/c1.wav" "$T/c2.wav" "$T/c3.wav"

cat > "$OUT/../index.theme" <<'EOF'
[Sound Theme]
Name=Khoj
Comment=Khoj OS sounds, synthesised by branding/sounds/build-sounds.sh
Inherits=freedesktop
Directories=stereo

[stereo]
OutputProfile=stereo
EOF
