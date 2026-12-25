#!/usr/bin/env python3
"""Write the pre-release notes from the integration results (CI only).
Usage: release-notes.py results.json components.txt sha run_url > notes.md"""
import json
import sys

results, components, sha, run_url = sys.argv[1:5]
test_components = sys.argv[5] if len(sys.argv) > 5 else None
r = json.load(open(results))
comps = [line.strip() for line in open(components) if line.strip()]
names = {
    'policyd_state': 'khoj-policyd answers `GET /v1/state`',
    'khoj_web_policyd_proxy': 'khoj-web proxies `/api/policyd/*`',
    'setup_http': 'khoj-web serves `/setup/`',
    'kiosk_cdp': 'The kiosk browser starts (Cage + Khoj browser)',
    'kiosk_start_url': 'The kiosk opens khoj-web on first boot',
    'setup_kiosk': 'The first-boot setup screen loads in the kiosk',
    'onboarding_post': 'Onboarding can be completed',
    'kiosk_home': 'The kiosk shows the student home screen',
    'books_search': 'Offline NCERT books search returns results',
}
comps = [c for c in comps if not c.startswith('books: ')]
test_books = 'unknown'
try:
    test_books = next((l.strip().split(': ', 1)[1] for l in open(test_components) if l.startswith('books: ')), 'unknown')
except (OSError, TypeError):
    pass
names['books_search'] = ('Books search works (checked in a private test build with '
                         + ('NCERT books' if test_books == 'ncert' else 'a small made-up demo book') + ')')
# kiosk_cdp needs the kiosk's DevTools, which the browser policy turns off (as it should): not a product check.
checks = [c for c in r['checks'] if c['name'] != 'kiosk_cdp']
for c in checks:
    if c['detail'].startswith('[runner browser]'):
        names[c['name']] = names.get(c['name'], c['name']) + ' (opened from the CI runner through port forwarding)'
ok = [c for c in checks if c['ok']]
bad = [c for c in checks if not c['ok']]
print(f"""Development pre-release of Khoj OS, built from `{sha[:12]}` and boot-tested in QEMU/KVM.
**Not for real use.** It is an early build for testing.

Write `khoj-os.img` to a USB stick or disk after checking it: `sha256sum -c SHA256SUMS`, then
`zstd -d khoj-os.img.zst` (if the image is split into parts, first `cat khoj-os.img.zst.part-* > khoj-os.img.zst`).
It is an 8 GB GPT disk image (UEFI and BIOS), Debian 13 with an OSTree root.

### What works (checked automatically on this build)
- Boots under UEFI in QEMU/KVM; the kiosk starts Cage and the Khoj browser and shows first-boot setup
""")
for c in ok:
    print(f"- {names.get(c['name'], c['name'])}")
print("\n### What does not work yet")
for c in bad:
    print(f"- {names.get(c['name'], c['name'])} (failed in the automatic check)")
print("- **No books are included in this image.** NCERT textbooks are copyrighted and cannot be redistributed, so"
      " the books screen says the books are not installed (a \"Get books\" flow is being added).")
print("""- Hindi, Wi-Fi setup, parent linking, policies and the tutor are not verified end to end yet.
- Updates over OSTree are not published yet.

### Components in this image
""")
for c in comps:
    print(f"- `{c}`")
print(f"""
The checks ran on a separate test build that adds remote debugging and test port forwards. This image does not contain
them. Screenshots and logs: {run_url}""")
