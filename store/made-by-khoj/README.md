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
- **Hosting:** the Pages site (`updates/`) serves the latest release's repository at
  `https://roshanasingh4.github.io/khoj-os/apps/repo/` (docs/contracts.md, "Khoj Apps").
- **On a computer:** `khoj-store setup` adds the remote `made-by-khoj` (collection `io.github.roshanasingh4.KhojOS.Apps`)
  with the OS public keys from `/usr/share/khoj-os/updates/keys/` and a filter made from the catalog. Until a public key
  is there, the remote is not added and Made by Khoj apps show as unavailable.
