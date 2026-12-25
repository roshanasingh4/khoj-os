#!/bin/bash
# CI only (.github/workflows/branding.yml): builds every generated brand file, in Debian trixie, from the repo root.
#   docker run --rm -v "$PWD:/w" -w /w debian:trixie bash branding/tools/build-all.sh
# Then compares the result with what is committed (tools/check-sync.py) and leaves the new files in branding/.
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive
apt-get update -qq
apt-get install -y -qq --no-install-recommends python3 python3-fonttools python3-pip python3-pil librsvg2-bin \
  grub-common sox libsox-fmt-all bc nodejs fonts-noto-core fontconfig ca-certificates >/dev/null
# HarfBuzz for Python (shaping the Devanagari wordmark) is not packaged in Debian.
pip install -q --break-system-packages 'uharfbuzz>=0.37,<1'
# The sheet's captions use the identity's own fonts.
mkdir -p /usr/local/share/fonts/khoj && cp design/desktop/fonts/*.ttf /usr/local/share/fonts/khoj/ && fc-cache -f >/dev/null
rm -rf /tmp/committed && cp -a branding /tmp/committed
echo "== wallpapers" && node branding/tools/extract-wallpapers.mjs design/desktop/2-abhrak branding/wallpapers
echo "== logo, icons, splash, GRUB, sheet" && python3 branding/tools/build_assets.py
echo "== sounds" && bash branding/sounds/build-sounds.sh branding/sounds/khoj/stereo | tee branding/sounds/levels.txt
echo "== compare with the committed files" && python3 branding/tools/check-sync.py /tmp/committed branding
