# shellcheck shell=bash
# Constants and helpers are used by the scripts that source this file; single-quoted $ in `bash -c` is on purpose.
# shellcheck disable=SC2034,SC2016,SC2329
# Shared helpers for khoj-lab (lab mode, power-cut resilience, recovery). Sourced, never run.
# Everything here runs as root on the device.

KL_LIB=/usr/lib/khoj-lab
KL_VAR=/var/lib/khoj-lab
KL_CONF=$KL_VAR/lab.conf              # written by khoj-policyd (docs/contracts.md) or by `khoj-lab mode`
KL_RUN=/run/khoj-lab
NOTIFY_DIR=/run/khoj-notify           # system notices shown by the shell (docs/contracts.md)
STUDENT=student
STUDENT_HOME=/var/home/student
MYWORK_NAME="My work"
MYWORK_STORE=$KL_VAR/my-work
POLICYD=127.0.0.1:8731

# A line for the journal (stdout of the unit) and, when there is one, the serial console (the CI tests read it).
say() {
  local m="khoj-lab: $*"
  echo "$m"
  if [ -c /dev/ttyS0 ]; then timeout 2 sh -c 'printf "%s\r\n" "$1" > /dev/ttyS0' sh "$m" 2>/dev/null || true; fi
}
die() { say "error: $*" >&2; exit 1; }

# ---- lab.conf: KEY=value lines; unknown keys are ignored, bad values fall back to the default ----
conf_get() { # key default
  local v=""
  if [ -f "$KL_CONF" ]; then v=$(sed -n "s/^$1=//p" "$KL_CONF" | tail -1 | tr -d '\r"'"'"' '); fi
  echo "${v:-$2}"
}
lab_mode_on() { case $(conf_get LAB_MODE off) in on|1|true|yes) return 0 ;; esac; return 1; }
my_work_mode() {
  local v; v=$(conf_get MY_WORK usb)
  case $v in off|usb|hub) echo "$v" ;; *) echo usb ;; esac
}
conf_set() { # key value: rewrites lab.conf atomically
  install -d -m 0755 "$KL_VAR"
  local t="$KL_CONF.tmp.$$"
  { [ -f "$KL_CONF" ] && grep -v "^$1=" "$KL_CONF"; echo "$1=$2"; } > "$t" || true
  chmod 0644 "$t" && sync "$t" && mv -f "$t" "$KL_CONF" && sync "$KL_VAR"
}

# ---- notices for the shell: one JSON file per notice in /run/khoj-notify (docs/contracts.md) ----
jesc() { local s=${1//\\/\\\\}; s=${s//\"/\\\"}; printf '%s' "$s"; }
# Notice texts are in lab/i18n/<lang>.json (en and hi required, mr bn ta te gu kn as translated; i18n.yml checks
# them), installed to /usr/share/khoj-lab/i18n. A notice carries every language its catalogs have.
KL_I18N=${KL_I18N:-/usr/share/khoj-lab/i18n}
notify() { # id kind catalog-key [timeout_ms]: the texts are <key>.title and <key>.body
  install -d -m 0755 "$NOTIFY_DIR"
  local t="$NOTIFY_DIR/.$1.tmp" titles
  titles=$(python3 -I - "$KL_I18N" "$1" "$2" "$3" "${4:-0}" "$(date -Iseconds)" "$t" <<'PY'
import glob, json, os, sys
cat, nid, kind, key, timeout, created, out = sys.argv[1:8]
title, body = {}, {}
for f in sorted(glob.glob(os.path.join(cat, "*.json"))):
    loc = os.path.basename(f)[:-5]
    try:
        with open(f, encoding="utf-8") as fh:
            m = json.load(fh)
    except (OSError, ValueError):
        continue
    if isinstance(m.get(key + ".title"), str) and m[key + ".title"]:
        title[loc] = m[key + ".title"]
        if isinstance(m.get(key + ".body"), str):
            body[loc] = m[key + ".body"]
if "en" not in title:
    title["en"] = key
with open(out, "w", encoding="utf-8") as fh:
    json.dump({"id": nid, "kind": kind, "title": title, "body": body, "created": created,
               "timeout_ms": int(timeout)}, fh, ensure_ascii=False)
    fh.write("\n")
print(title["en"] + "\t" + title.get("hi", title["en"]))
PY
  ) || { rm -f "$t"; say "notice $1: could not be written"; return 0; }
  chmod 0644 "$t" && mv -f "$t" "$NOTIFY_DIR/$1.json"
  say "notice $1: ${titles%%$'\t'*}"
  # During shutdown or boot the splash may be up instead of the shell.
  if command -v plymouth >/dev/null && plymouth --ping 2>/dev/null; then
    plymouth display-message --text="${titles%%$'\t'*} / ${titles#*$'\t'}" 2>/dev/null || true
  fi
}
unnotify() { rm -f "$NOTIFY_DIR/$1.json"; }

# ---- the root filesystem and /boot ----
root_dev() { # the block device holding the OSTree sysroot
  local s
  s=$(findmnt -no SOURCE /sysroot 2>/dev/null || findmnt -no SOURCE /)
  echo "${s%%\[*}"
}
root_disk() { # the whole disk holding the sysroot, e.g. /dev/sda
  local p; p=$(lsblk -no PKNAME "$(root_dev)" 2>/dev/null | head -1)
  [ -n "$p" ] && echo "/dev/$p"
}
boot_dir() { # KL_BOOT (a /boot to use instead, for grub-block at image build time) wins
  local d
  if [ -n "${KL_BOOT:-}" ]; then echo "$KL_BOOT"; return 0; fi
  for d in /boot /sysroot/boot; do
    if [ -d "$d/loader/entries" ] || [ -f "$d/grub/grub.cfg" ]; then echo "$d"; return 0; fi
  done
  return 1
}
# Run a command with /boot (and /sysroot) writable, in a private mount namespace, as ostree itself does.
with_rw_boot() {
  unshare -m -- bash -c '
    for m in /sysroot /boot; do
      mountpoint -q "$m" && mount -o remount,bind,rw "$m" 2>/dev/null
    done
    exec "$@"' bash "$@"
}
# Make metadata written to /boot reach its final place on disk: GRUB reads ext4 without replaying the journal.
settle_boot() {
  local b m; b=$(boot_dir) || return 0
  sync
  m=$(stat -c %m "$b" 2>/dev/null) || return 0
  if [ -n "$m" ] && fsfreeze --freeze "$m" 2>/dev/null; then fsfreeze --unfreeze "$m" || fsfreeze --unfreeze "$m"; fi
  return 0
}

# ---- OSTree boot entries, newest (the default deployment) first ----
bls_entries() {
  local b e v; b=$(boot_dir) || return 0
  for e in "$b"/loader/entries/*.conf; do
    [ -f "$e" ] || continue
    v=$(sed -n 's/^version //p' "$e" | head -1)
    printf '%s\t%s\n' "${v:-0}" "$e"
  done | sort -t "$(printf '\t')" -k1,1nr | cut -f2
}
bls_get() { sed -n "s/^$2 //p" "$1" | head -1; } # file key

# ---- the guardian PIN, checked by khoj-policyd (POST /v1/pin/check) over loopback HTTP ----
# Prints the HTTP status code (000 when policyd cannot be reached) and, on a second line, the body.
policyd_http() { # method path [json]
  local body=${3:-} resp code
  resp=$(timeout 10 bash -c '
    exec 3<>/dev/tcp/${0%:*}/${0#*:} || exit 1
    printf "%s %s HTTP/1.0\r\nHost: 127.0.0.1\r\nContent-Type: application/json\r\nContent-Length: %s\r\nConnection: close\r\n\r\n%s" \
      "$1" "$2" "${#3}" "$3" >&3
    cat <&3' "$POLICYD" "$1" "$2" "$body" 2>/dev/null) || { printf '000\n\n'; return 0; }
  code=$(printf '%s' "$resp" | head -1 | awk '{print $2}')
  printf '%s\n%s\n' "${code:-000}" "$(printf '%s' "$resp" | sed '1,/^\r\{0,1\}$/d')"
}

# Before a factory reset: khoj-policyd tells the linked parent dashboard (erase) and the school (a notice), each in at
# most 30 s (POST /v1/factory-reset/notify, admin socket, docs/contracts.md). Prints "dashboard=X school=Y", each
# sent, failed, not_supported or none, or unknown when policyd did not answer. Never fails: the reset goes on.
factory_reset_notify() {
  local out d s
  out=$(timeout 75 /usr/bin/khoj-policyd ctl POST /v1/factory-reset/notify '{}' 2>/dev/null) || out=""
  d=$(printf '%s' "$out" | grep -o '"dashboard" *: *"[a-z_]*"' | sed 's/.*"\([a-z_]*\)"$/\1/' | head -1)
  s=$(printf '%s' "$out" | grep -o '"school" *: *"[a-z_]*"' | sed 's/.*"\([a-z_]*\)"$/\1/' | head -1)
  echo "dashboard=${d:-unknown} school=${s:-unknown}"
  return 0
}

# ---- signatures. Images and their checksums are signed with the Khoj OS key, the same one as the updates
# (docs/contracts.md, "Signing"): SHA256SUMS with a detached SHA256SUMS.asc (or .sig).
KEYS_DIR=/usr/share/khoj-os/updates/keys
dearmor() { # armored OpenPGP public key on stdin -> binary on stdout
  awk '/^-----BEGIN PGP PUBLIC KEY BLOCK-----/ { h = 1; next }
       h == 1 && /^[[:space:]]*$/ { h = 2; next }
       h == 1 { next }
       h == 2 && (/^=/ || /^-----END/) { h = 0; next }
       h == 2 { print }' | base64 -d
}
verify_signed() { # SUMS-FILE SIGNATURE-FILE: is the file signed by a trusted Khoj OS key?
  local tmp k rc=1
  command -v gpgv >/dev/null || { say "signature: gpgv is missing"; return 1; }
  compgen -G "$KEYS_DIR/*.asc" >/dev/null || { say "signature: no trusted key in $KEYS_DIR"; return 1; }
  tmp=$(mktemp -d) || return 1
  for k in "$KEYS_DIR"/*.asc; do dearmor < "$k" >> "$tmp/keys.gpg" 2>/dev/null; done
  if GNUPGHOME=$tmp gpgv --keyring "$tmp/keys.gpg" "$2" "$1" >"$tmp/out" 2>&1; then rc=0; fi
  sed 's/^/signature: /' "$tmp/out" >&2
  rm -rf "$tmp"
  return $rc
}

# ---- device ownership (khoj-policyd's state.json, docs/contracts.md "Device ownership modes")
POLICYD_STATE=/var/lib/khoj-policyd/state.json
school_owned() { # a school_lab or school_issued computer
  [ -f "$POLICYD_STATE" ] && grep -qE '"ownership" *: *"school_(lab|issued)"' "$POLICYD_STATE"
}
