#!/bin/sh
# perf/: tuning for 4 GB, 2-core PCs, in every image (release and test). Measured by .github/workflows/perf.yml
# (perf_tuning off measures without it); the numbers are in perf/baseline.json and the perf.yml run summaries.
# Only /usr is written (docs/contracts.md): sysctl.d, systemd units and drop-ins under /usr/lib.
set -eu
: "${ROOTDIR:?ROOTDIR must be set to the image root}"
HERE=$(cd "$(dirname "$0")" && pwd)
L=$ROOTDIR/usr/lib
install -d "$L/sysctl.d" "$L/systemd/system" "$L/khoj-os/perf" "$L/systemd/system/sysinit.target.wants"

# Memory: swap goes to zram (zram-tools, zstd, 50% of RAM; scripts/configure-rootfs.sh). Swapping to compressed RAM
# costs microseconds, re-reading dropped page cache from a 100 MB/s disk costs milliseconds, so prefer swapping idle
# anonymous pages (background renderers, an idle tutor) over dropping the browser's and the model's file pages.
# swappiness and page-cluster as in Fedora's and Pop!_OS's zram defaults.
cat > "$L/sysctl.d/60-khoj-perf.conf" <<'EOF'
# Khoj OS (perf/): zram swap on 4 GB PCs.
vm.swappiness = 180
# zram has no seek cost: read one page per fault, not 8.
vm.page-cluster = 0
# No extra reclaim bursts after fragmentation events. (watermark_scale_factor is left at the default: 125 kept about
# 90 MiB more free and cost as much in MemAvailable, the idle RAM budget's measure, in the perf.yml runs.)
vm.watermark_boost_factor = 0
EOF

# OOM order: when memory runs out, the kernel should kill the tutor's model first (khoj-tutor already has
# OOMScoreAdjust=500, and loads the model again on the next question), then background renderers (Chromium raises
# their scores itself), never the kiosk's browser process or the services the home screen needs.
d=$L/systemd/system/khoj-kiosk.service.d; install -d "$d"
cat > "$d/60-khoj-perf.conf" <<'EOF'
# Khoj OS (perf/): protect the kiosk session from the OOM killer (Chromium still raises its renderers' scores).
[Service]
OOMScoreAdjust=-300
EOF
for u in khoj-web khoj-policyd; do
  d=$L/systemd/system/$u.service.d; install -d "$d"
  cat > "$d/60-khoj-perf.conf" <<'EOF'
# Khoj OS (perf/): the home screen and the policy daemon must survive memory pressure.
[Service]
OOMScoreAdjust=-500
EOF
done

# Boot: on 2 cores, the services that start beside the kiosk (kiwix-serve opening its ZIM files, Fcitx5 loading
# every keyboard layout, the hub switch, the coding server) compete with Cage and the browser for the CPU. Give the
# kiosk the larger share while they all start; nothing changes when the CPU is idle.
for u in khoj-wiki khoj-coding khoj-hub-ctl khoj-ime khoj-tts; do
  d=$L/systemd/system/$u.service.d; install -d "$d"
  cat > "$d/60-khoj-perf.conf" <<'EOF'
# Khoj OS (perf/): background to the kiosk when the CPU is busy (boot, page loads).
[Service]
CPUWeight=20
Nice=10
EOF
done

# Boot: read the kiosk's files in one sequential pass at the start of userspace (preload/khoj-preload). It is ordered
# before nothing, so it never delays a unit; it turns the browser's later page faults into page cache hits.
install -m 0755 "$HERE/preload/khoj-preload" "$L/khoj-os/perf/khoj-preload"
install -m 0644 "$HERE/preload/preload.list" "$L/khoj-os/perf/preload.list"
cat > "$L/systemd/system/khoj-preload.service" <<'EOF'
[Unit]
Description=Khoj OS: read the kiosk's files into memory early in boot
DefaultDependencies=no
After=local-fs.target
Conflicts=shutdown.target
Before=shutdown.target

[Service]
Type=oneshot
ExecStart=/usr/lib/khoj-os/perf/khoj-preload
Nice=10
IOSchedulingClass=best-effort
IOSchedulingPriority=7
ProtectSystem=strict
ProtectHome=yes
PrivateNetwork=yes
NoNewPrivileges=yes

[Install]
WantedBy=sysinit.target
EOF
ln -sf ../khoj-preload.service "$L/systemd/system/sysinit.target.wants/khoj-preload.service"
echo "perf: sysctl, OOM order and boot preload installed"
