#!/bin/bash
# Starts khoj-policyd, khoj-web and khoj-profiles unprivileged (dry runs) with a demo family, for the UI
# screenshots. CI only. Run from the repository root after the three binaries are built.
# Prints nothing on success; logs go to $T/*.log.
set -euo pipefail
T=${1:?usage: screenshot-env.sh WORKDIR}
GPIN=5926
mkdir -p "$T/pd" "$T/root" "$T/kp" "$T/run" "$T/books"
export TZ=Asia/Kolkata

policyd/bin/khoj-policyd -dry-run -state-dir "$T/pd" -root "$T/root" -socket "$T/pd.sock" -tz Asia/Kolkata > "$T/policyd.log" 2>&1 &
web/bin/khoj-web -www web/www -books "$T/books" -no-system > "$T/web.log" 2>&1 &
for _ in $(seq 1 30); do curl -fsS http://127.0.0.1:8731/v1/state >/dev/null 2>&1 && break; sleep 0.5; done
curl -fsS -H 'Content-Type: application/json' -X POST http://127.0.0.1:8731/v1/onboarding \
  -d "{\"mode\":\"home\",\"language\":\"en\",\"device_name\":\"Family PC\",\"guardian_pin\":\"$GPIN\"}" >/dev/null

start_profiles() {
  KHOJ_DRY_DESKTOP=1 profiles/bin/khoj-profiles -dry-run -state-dir "$T/kp" -run-dir "$T/run" -socket "$T/kp.sock" \
    -ui profiles/www -www web/www -tz Asia/Kolkata >> "$T/profiles.log" 2>&1 &
  echo $! > "$T/profiles.pid"
  for _ in $(seq 1 30); do curl -fsS http://127.0.0.1:8740/v1/profiles >/dev/null 2>&1 && return 0; sleep 0.5; done
  echo "khoj-profiles did not start"; cat "$T/profiles.log"; exit 1
}
ctl() { KHOJ_PROFILES_SOCKET="$T/kp.sock" profiles/bin/khoj-profiles ctl "$@" >/dev/null; }

start_profiles
now_min=$((10#$(date +%H) * 60 + 10#$(date +%M)))
hm() { printf '%02d:%02d' $(($1 / 60)) $(($1 % 60)); }
# Meena's hours start two hours from now, so her tile shows when she can start.
m_start=$(( (now_min + 120) % 1440 / 5 * 5 )); m_end=$(( (m_start + 90) % 1440 ))
ctl PUT /v1/profiles/student '{"profile":{"name":"Kabir","avatar":"kite","daily_limit_minutes":120}}'
ctl POST /v1/profiles '{"profile":{"id":"asha","name":"Asha","avatar":"peacock","pin":"4821","daily_limit_minutes":90}}'
ctl POST /v1/profiles '{"profile":{"id":"ravi","name":"Ravi","avatar":"drum","daily_limit_minutes":60}}'
ctl POST /v1/profiles "{\"profile\":{\"id\":\"meena\",\"name\":\"Meena\",\"avatar\":\"sun\",\"daily_limit_minutes\":60,\"run_hours\":[{\"days\":[\"sun\",\"mon\",\"tue\",\"wed\",\"thu\",\"fri\",\"sat\"],\"start\":\"$(hm "$m_start")\",\"end\":\"$(hm "$m_end")\"}]}}"
ctl PUT /v1/profiles/parent '{"profile":{"name":"Sunita"}}'
# Fair turns for Asha and Kabir around now (when the window fits in the day).
r_start=$(( (now_min - 30) / 5 * 5 ))
if [ "$r_start" -ge 0 ] && [ $((r_start + 120)) -le 1440 ]; then
  ctl POST /v1/rota/fair "{\"start\":\"$(hm "$r_start")\",\"end\":\"$(hm $((r_start + 120)))\",\"profiles\":[\"asha\",\"student\"],\"strict\":false}"
fi
# Minutes already used today (written into the state file while the daemon is stopped).
kill "$(cat "$T/profiles.pid")"; sleep 1
today=$(date +%F)
jq --arg d "$today" '.usage_seconds.student[$d]=4500 | .usage_seconds.asha[$d]=1200 | .usage_seconds.ravi[$d]=3600' \
  "$T/kp/state.json" > "$T/kp/state.new" && mv "$T/kp/state.new" "$T/kp/state.json"
chmod 600 "$T/kp/state.json"
start_profiles
