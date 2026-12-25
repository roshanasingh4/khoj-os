# Repo-wide checks (`ci/`)

[`.github/workflows/lint.yml`](../.github/workflows/lint.yml) runs these checks on every push to `main` and on
`workflow_dispatch`. They run in GitHub Actions only, like everything else in this repo. Each check skips folders and
file types that don't exist yet, so new components (`policyd/`, `web/`, `dashboard/`) are picked up when they land.

| Job | Script | Fails the run? |
|---|---|---|
| Privacy scan | `privacy-scan.py`, gitleaks with [`.gitleaks.toml`](../.gitleaks.toml) | Yes, always |
| Large files, documents and book data | `check-files.py` | Yes, always |
| shellcheck | `shellcheck.sh` | Yes (`STRICT_SHELLCHECK` is `"1"`) |
| yamllint | `yamllint.sh`, `yamllint.yml`, `yaml_detemplate.py` | Yes (`STRICT_YAMLLINT` is `"1"`) |
| actionlint | `actionlint.sh`, `actionlint.yaml` | Yes (`STRICT_ACTIONLINT` is `"1"`) |
| gofmt and go vet | `go-modules.sh`, `go-check.sh` | Yes (`STRICT_GO` is `"1"`) |

The style checks started as warnings while the components were first written. Main is clean now, so every `STRICT_*` value
in `lint.yml` is `"1"` and findings fail the run. Set one back to `"0"` only for a short time, with a reason in the commit.

Tool versions and SHA-256 checksums are pinned in `install-tools.sh` and the tools are cached between runs. Actions are
pinned to commit SHAs. To update a tool, change the version and checksum together (the checksum is on the release page).

## What is checked

The repo is public. Nothing private may be pushed, not even in a commit that is deleted again later.

### Privacy scan

The scan covers every tracked file (its content and its path), every line added by the pushed commits, and the pushed
commits' messages, author and committer. The pushed commits are `github.event.before..github.sha`. On the first push,
when `before` is all zeros, or after a force push, only the pushed commit is checked (`ci/commit-range.sh`).
Newer pushes cancel older lint runs, so the range starts at the commit of the last push run that ran to the end
(`ci/last-good.sh`) when that is further back than `before`: the commits of cancelled runs are still checked.
To check the whole history once, run the workflow by hand with **full_history** ticked
(Actions, Lint and privacy, Run workflow).

Before the real scan, `selftest.sh` plants each kind of problem in throwaway repos and checks that the scanners find it,
so a broken pattern can't pass silently. Add a case there when you change a pattern.

| Check | Finds | Allowed |
|---|---|---|
| `local-path` | macOS and Windows home folders, and Linux home folders of a named person | `/home/student` and other generic accounts listed in `GENERIC_HOMES` (`runner`, `user`, ...) |
| `email` | email addresses | `<id>+<login>` at `users.noreply.github.com`, GitHub's own `noreply` address, any domain with `example` as one of its labels (`example.com`, `dash.example.in`), and the `.invalid`, `.test`, `.localhost` domains. Prefer `example.com`, `example.org`, `example.net` or `.invalid`, which are reserved. systemd units like `getty` + `@tty1.service` are not addresses. |
| `phone` | numbers with `+91` or another `+` country code, and `(NNN) NNN-NNNN` | A bare 10-digit Indian mobile number is only reported on a line that mentions a phone, mobile, call, contact, SMS or WhatsApp, to keep false positives low. |
| `ai-credit` | the name of the AI coding assistant, and co-author trailers, in any case | Nothing. Never allowlisted. |
| `identity` | pushed commits whose author or committer email is not a `users.noreply.github.com` address | Commits that GitHub itself commits (its `noreply` address) as committer only. Never allowlisted. |
| `denylist` | terms in the optional `PRIVACY_DENYLIST` repository secret | See below. |
| secrets | private keys, API keys and tokens: gitleaks' default rules plus `khoj-device-token` | Allowlists in `.gitleaks.toml` |

Matches are partly masked in the log (emails and phone numbers), so the log doesn't republish them.

**Optional denylist.** Private names that must never appear (unpublished projects, people, places) can't be listed in a
public repo. Put them in a repository secret called `PRIVACY_DENYLIST`, one term per line, case-insensitive. The log only
says that a denylisted term was found, never which one.

### Large files, documents and book data

NCERT books and other content are downloaded or prepared in CI (`<folder>/ci-prebuild.sh`), never committed. The check
covers tracked files and every file added by the pushed commits.

| Check | Fails on |
|---|---|
| `file-size` | any file over 5 MiB |
| `file-type` | PDFs, e-books, Office documents, archives, ZIM files, databases, model weights, disk images, `.deb` and `.bin` files, by extension, and by content for PDF, ZIP/EPUB, ELF binaries, SQLite, GGUF and common archives |
| `book-data` | text with the reprint notice printed on NCERT pages; files with `ncert` in their path that are not code or docs; `.txt`, `.json`, `.jsonl`, `.csv`, `.tsv` and `.xml` files over 1 MiB |

### Style

- **shellcheck** runs on every tracked `*.sh` file and on extensionless files that start with a `sh`, `bash`, `dash` or
  `ksh` shebang (such as `overlay/rootfs/usr/local/bin/khoj-session`). Use `# shellcheck disable=SCxxxx` with a reason
  for intended exceptions.
- **yamllint** runs on YAML under `.github/`, `recipes/` and `ci/`, with `yamllint.yml`. debos recipes are Go templates,
  which are not valid YAML, so files containing `{{` are first copied with `yaml_detemplate.py`: lines that are only a
  template action become comments and inline `{{ ... }}` become a plain word of the same width. Line and column numbers
  in the report still match the original file.
- **actionlint** runs on `.github/workflows/`, and uses shellcheck on `run:` blocks. Path-specific ignores go in
  `actionlint.yaml`, each with a reason.
- **gofmt and go vet** run in every directory with a tracked `go.mod` (except `vendor/` and `testdata/`), with Go 1.27.

## Fixing a finding

Fix the file, then push a new commit. If the finding is in a commit that was already pushed, it is public: tell the
owner, because the history may need to be rewritten and any secret must be revoked. Never just delete the line and
move on.

## Allowlisting a false positive

Keep allowlists short. Every entry needs a comment saying why the match is not private data.

1. **One line:** add `privacy-scan: allow` to the line (for example in a comment). This skips the `local-path`, `email`
   and `phone` checks for that line only.
2. **Whole files:** add `<check> <path-glob>` to [`privacy-allowlist.txt`](privacy-allowlist.txt). Checks:
   `local-path`, `email`, `phone`, `denylist`, `file-size`, `file-type`, `book-data`. Globs use Python `fnmatch`, where
   `*` also matches `/`.
3. **Secrets:** add an `[[allowlists]]` entry to `.gitleaks.toml` (by path, by regex, or by a commit), or put
   `gitleaks:allow` on the line.

The `ai-credit` and `identity` checks have no allowlist.
