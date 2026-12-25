# Made by Khoj

Khoj's own optional apps, such as the scholarship tracker and the career explorer, are Flatpak apps in their own
remote, **Made by Khoj**. They are not in the OS image and they update on their own schedule: a Made by Khoj release
does not wait for an OS update. The core apps (Books, Ask, Practice, Typing and Life skills) stay in the image.

- **An app** is `apps/<app id>/<app id>.yml`, a flatpak-builder manifest (runtime `org.freedesktop.Platform`,
  `org.gnome.Platform` or `org.kde.Platform` from Flathub, which the Khoj Apps Flathub subset lets through), plus an
  entry in `../catalog.json` with `"remote": "made-by-khoj"` and `"categories": ["khoj", ...]`. App ids start with
  `io.github.roshanasingh4.KhojOS.`.
- **Building:** `store.yml`, job `made-by-khoj`, runs `build-repo.sh` on every push (unsigned, as a test). Run the
  workflow by hand with `publish` to build and sign it with the OS key (`KHOJ_SIGNING_KEY`; the job refuses a key that
  is not in `updates/keys/`) and attach it to a GitHub release `made-by-khoj-<date>` as `made-by-khoj-repo.tar.zst`.
- **Hosting:** `updates/publish/publish.sh` runs `site.sh` when it assembles the Pages site. It puts the latest
  release's repository at `https://roshanasingh4.github.io/khoj-os/apps/repo/` after checking its checksums and that
  its summary is signed by a key in `updates/keys/` (docs/contracts.md, "Khoj Apps").
- **The key:** the OS key, secret `KHOJ_SIGNING_KEY` (fingerprint `045FF61667843CFC000808F7ADC1AA63D3C5B87F`). Its
  public key is `updates/keys/khoj-os-updates.asc`, which every image installs, so the remote is on everywhere.
- **On a computer:** `khoj-store setup` adds the remote `made-by-khoj` (collection `io.github.roshanasingh4.KhojOS.Apps`)
  with the OS public keys from `/usr/share/khoj-os/updates/keys/` and a filter made from the catalog. It is on in every
  image, since images carry `updates/keys/khoj-os-updates.asc`.
