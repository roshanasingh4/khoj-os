# Khoj Apps (`store/`)

The curated app store of Khoj OS: learning apps picked by Khoj, free to use, installed as Flatpaks into
`/var/lib/flatpak` (the OSTree root stays read-only). The contract other components rely on is in
`docs/contracts.md`, "Khoj Apps".

- **Two remotes.** `khoj-apps`, a filtered Flathub subset (only the apps in `catalog.json` and their runtimes), and
  `made-by-khoj`, Khoj's own optional apps, signed with the OS key and built in CI (`made-by-khoj/`).
- **The catalog** (`catalog.json`) lists each app's Flathub ID, subjects, the age it suits, whether it works offline,
  its licence and a summary in English and Hindi. `ci/flathub.py meta` adds Flathub's name, description, sizes,
  runtime, icon and screenshots at build time (nothing is fetched on the computer except the apps themselves).
  `not_included` records apps that were considered and why they are not in (not on Flathub, or already in the image).
- **Licences.** `ci/flathub.py licences` (store.yml, weekly too) fails when an app's Flathub licence changes, an app
  reaches end of life, its age rating is above the catalog's age, or a non-free licence has no reviewed exception
  (GeoGebra: free for non-commercial use, noted on its page).
- **Who may install.** Only the `khoj-store` system user may change Flatpak apps (`polkit/40-khoj-store.rules`). The
  backend allows an install when the policy has `install_allowed`, the app is in `allowed_apps`, a guardian's request
  was approved through `requests/`, or the guardian types the PIN at the computer; never in exam mode, outside the
  computer's hours, or when khoj-policyd can't be reached.
- **Without internet.** `sudo /usr/lib/khoj-os/store/khoj-store export-usb /media/usb org.kde.kbruch ...` copies
  installed apps and their runtimes to a stick (`flatpak create-usb`); other Khoj computers install from it under
  "Without internet". A school hub can share the same folder at `http://<hub address>:8765/apps/`; the store finds the hub
  this computer enrolled with, or one on the network by mDNS.

## Files

| Path | What |
|---|---|
| `cmd/khoj-store`, `internal/store` | The backend (Go): pages and API on `127.0.0.1:8747`, `setup` (remotes), `filter`, `export-usb` |
| `lib/khoj-store-flatpak` | The Flatpak worker (Python, libflatpak): install, uninstall, list, with progress as JSON lines |
| `www/` | The store pages (Abhrak design system, English and Hindi) |
| `catalog.json` | The curated list |
| `polkit/`, `systemd/` | The polkit rule, the socket and the service, the remotes' setup, its user and `/var/lib/flatpak`. Not started at boot: `khoj-store.socket` starts the service on the first request, and it exits after 10 minutes without one, but not while an install runs or a guardian request waits for its answer. `khoj-store-setup.service` (root) adds or repairs the remotes once per boot, before the first start. |
| `ci-prebuild.sh`, `ci/` | Build, filters, Flathub key, metadata and pictures, Debian packages (trixie), remote check |
| `install-into-rootfs.sh` | Installs the packages offline and the files into `/usr` |
| `made-by-khoj/` | Khoj's own apps: manifests and the signed repository build |
| `tests/` | Fakes for policyd and requests, the end-to-end test with real Flatpak, the screenshot script |

## Adding an app

Add an entry to `catalog.json` with the exact Flathub ID and licence string (from `flathub.org/api/v2/appstream/<id>`),
at least one subject, the youngest age it suits and `offline` (`yes`, or `partly` with an `offline_note`). Push: the
store workflow checks the licence and that the filtered remote shows it, and takes new screenshots.

Nothing here is built or tested on a developer machine: only in GitHub Actions (`.github/workflows/store.yml`).
