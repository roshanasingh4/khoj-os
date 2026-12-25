# CI runners

khoj-os uses two kinds of runners:

| Runner | Labels | What it has | What it lacks |
|---|---|---|---|
| GitHub-hosted | `ubuntu-24.04` | KVM, a fresh VM per job, many jobs at once | Nothing persists between jobs |
| The self-hosted runner (`khoj-build-1`) | `self-hosted, linux, x64, khoj-cache` | Persistent caches on disk, an apt cache, a Docker Hub pull-through cache, spare CPU and disk (4 vCPU, 15 GB RAM, about 190 GB disk) | **No KVM.** One job at a time. |

GitHub's free runners still carry most of the work. They run in parallel, so split work across jobs and use matrices
freely. The self-hosted runner is an extra: use it where persistent caches save real time.

## Security rule: push and workflow_dispatch only

This repo is public. A job on the self-hosted runner runs code from the repo on a persistent machine, so untrusted code must
never reach it.

- Jobs with `runs-on: [self-hosted, khoj-cache]` may only run on `push` (to `main`) and `workflow_dispatch`.
- **Never** on `pull_request`, `pull_request_target`, `issue_comment`, or `workflow_run` started by a PR. The same applies to
  any other trigger that a fork can cause.
- A workflow that has a `pull_request` trigger and also uses the self-hosted runner must guard that job:

  ```yaml
  if: github.event_name == 'push' || github.event_name == 'workflow_dispatch'
  ```

  The safest approach is to put self-hosted jobs in workflows that have no PR trigger at all.
- Fork PR workflows need approval for all outside contributors (`approval_policy=all_external_contributors`). This is a
  second line of defence, not a reason to relax the rule above.
- Do not store secrets on the runner. Do not use `pull_request_target` together with a checkout of PR code anywhere in this repo.

How the machine is set up: the runner runs as an unprivileged `runner` user (in the `docker` group, without sudo) and is a
systemd service set to restart always. Its work folder is `/srv/runner-work`, kept apart from the runner install and the
caches. Unattended security upgrades are on. The firewall allows only SSH in. The caches listen on `127.0.0.1` only.

## What the self-hosted runner offers

| Thing | Where | Env var on the runner |
|---|---|---|
| Persistent cache root | `/srv/khoj-cache` | `KHOJ_CACHE` |
| NCERT PDFs | `/srv/khoj-cache/ncert` | |
| ZIM files (Kiwix) | `/srv/khoj-cache/zim` | |
| Models (GGUF etc.) | `/srv/khoj-cache/models` | |
| llama.cpp builds | `/srv/khoj-cache/llama.cpp` | |
| apt-cacher-ng | `http://127.0.0.1:3142` | `KHOJ_APT_PROXY` |
| Docker Hub pull-through cache | `http://127.0.0.1:5000` (Docker on the runner already uses it as its registry mirror) | `KHOJ_REGISTRY_MIRROR` |

Notes:

- The caches bind to localhost. To use them from a container, run it with `--network host`, for example
  `docker run --network host -e http_proxy=$KHOJ_APT_PROXY ubuntu:24.04 ...`. You can also set
  `Acquire::http::Proxy "http://127.0.0.1:3142";` for apt. HTTPS apt sources go straight through without caching.
- The runner user has no sudo. Do things that need root inside a Docker container.
- Write into `/srv/khoj-cache/<kind>/` with content-addressed or versioned names, such as
  `ncert/<class>-<subject>-<sha256>.pdf` or `llama.cpp/<commit>/`. Check a hash before reusing a file. Write to a temp name
  and `mv` it into place, so a cancelled job never leaves a half-written file behind.
- Only one job runs at a time on this runner, and jobs queue while it is offline. Do not put it on the path of anything
  urgent. Set `timeout-minutes` on every job.

## Which jobs go where

### Use the self-hosted runner (`runs-on: [self-hosted, khoj-cache]`)

Use it for heavy downloads and data prep, where a persistent cache saves time:

- **`web/ci-prebuild.sh` fetching NCERT PDFs:** cache in `$KHOJ_CACHE/ncert`.
- **`apps/` fetching ZIM files:** cache in `$KHOJ_CACHE/zim`.
- **The tutor's llama.cpp build** (and model downloads): cache builds by commit in `$KHOJ_CACHE/llama.cpp`, and models in
  `$KHOJ_CACHE/models`.

These jobs hand their outputs to the GitHub-hosted jobs through `actions/upload-artifact` / `actions/download-artifact` (or
`actions/cache` for small outputs). The runner's disk is not visible to GitHub-hosted runners, so the artifact is the
hand-off.

### Keep on GitHub-hosted `ubuntu-24.04`

- Anything that needs **KVM**: the debos image build and the boot test (UEFI and BIOS) in `build.yml`.
- Unit tests, linting, Go builds, and anything that runs on `pull_request`.
- Anything that benefits from fan-out: use matrices.

### Pattern

```yaml
on:
  push:
    branches: [main]
  workflow_dispatch:

jobs:
  prep-data:
    runs-on: [self-hosted, khoj-cache]
    timeout-minutes: 60
    if: github.event_name == 'push' || github.event_name == 'workflow_dispatch'
    steps:
      - uses: actions/checkout@v4
      - run: ./web/ci-prebuild.sh   # reads/writes $KHOJ_CACHE/ncert
      - uses: actions/upload-artifact@v4
        with:
          name: web-prebuild
          path: web/bin/
          retention-days: 3

  image:
    needs: prep-data
    runs-on: ubuntu-24.04          # KVM lives here
    steps:
      - uses: actions/checkout@v4
      - uses: actions/download-artifact@v4
        with:
          name: web-prebuild
          path: web/bin/
      # ... debos build and boot test ...
```

A component's `ci-prebuild.sh` should still work without the cache: if `KHOJ_CACHE` is unset, download into a temp folder.
That way it also runs on GitHub-hosted runners.

## Checking the runner

`.github/workflows/runner-smoke.yml` (manual, `workflow_dispatch` only) prints the cache status: the cache folders and their
sizes, apt-cacher-ng, the registry mirror, Docker, disk, and confirms there is no KVM. Run it from the Actions tab after any
change to the machine.
