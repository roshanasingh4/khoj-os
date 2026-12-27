#!/bin/bash
# Build and publish the signed Khoj OS update channels canary, beta and stable (GitHub Actions only; updates/README.md).
#
#   publish.sh commit REPO CHANNEL BASE VERSION [OVERLAY_DIR]
#       Make a signed commit on khoj-os/amd64/CHANNEL with the tree of BASE (a commit or ref), plus the files in
#       OVERLAY_DIR if given (owned by root). Its parent is the channel's previous head. It is bound to all three
#       channel refs, so promotion can move another channel to this same signed commit. Prints the new checksum.
#   publish.sh rollout REPO FILE
#       Make the signed rollout commit (khoj-os/amd64/rollout) holding FILE as /rollout.conf.
#   publish.sh deltas REPO TO FROM...
#       Static deltas FROM -> TO (skips FROMs that are not in REPO). No fallback objects, so a delta-only mirror
#       (GitHub Pages) can serve them.
#   publish.sh site REPO OUT [BUDGET_MB]
#       Write the Pages copy of REPO to OUT/repo: config, refs, summary, commits and signatures, the rollout commit,
#       and the static deltas to each channel head. The biggest deltas are dropped while it is over BUDGET_MB.
#   publish.sh release
#       The publish job. Env: MODE = image (sign the commit inside the image release $IMAGE_TAG onto $CHANNEL),
#       promote (move $CHANNEL to the signed head of $FROM_CHANNEL) or rollout (only the rollout); PERCENT and
#       HALT for the channel's rollout line; site: only rebuild the Pages site (for example after a new Made by Khoj
#       release, served at apps/repo/). Uploads the full repo as a GitHub release (image and promote) and
#       writes the Pages site to $WORK/site. Writes "published=true|false" to $GITHUB_OUTPUT.
#
# Environment: GNUPGHOME and GPG_KEY_ID (the signing key), COLLECTION_ID; for `release` also PAGES_URL, VERSION
# (optional: the image's IMAGE_VERSION, from release.yml), KHOJ_HEALTH_URL (optional: the promotion gate),
# GITHUB_REPOSITORY, GH_TOKEN, WORK.
set -euo pipefail
COLLECTION_ID=${COLLECTION_ID:-io.github.roshanasingh4.KhojOS}
ROLLOUT_REF=khoj-os/amd64/rollout
CHANNELS="canary beta stable"
HERE=$(cd "$(dirname "$0")" && pwd)

say() { echo "publish: $*" >&2; }
die() { echo "::error::publish: $*" >&2; exit 1; }
gpg_args() { echo "--gpg-sign=${GPG_KEY_ID:?GPG_KEY_ID must be set}" "--gpg-homedir=${GNUPGHOME:?GNUPGHOME must be set}"; }
ref_of() { echo "khoj-os/amd64/$1"; }
rev() { ostree rev-parse --repo="$1" "$2" 2>/dev/null || true; }

init_repo() { # REPO
  if [ ! -f "$1/config" ]; then
    ostree init --repo="$1" --mode=archive --collection-id="$COLLECTION_ID"
  fi
  ostree config --repo="$1" set core.collection-id "$COLLECTION_ID"
}

root_tree() { # REPO REV -> contents and metadata checksums of the root folder
  ostree ls --repo="$1" -C -d "$2" / | awk '{print $5, $6}'
}

cmd_commit() {
  local repo=$1 channel=$2 base=$3 version=$4 overlay=${5:-} ref parent args=() tmp=""
  ref=$(ref_of "$channel")
  init_repo "$repo"
  parent=$(rev "$repo" "$ref")
  if [ -n "$parent" ]; then args+=(--parent="$parent"); fi
  args+=(--tree=ref="$base")
  if [ -n "$overlay" ]; then
    # The overlay as its own throwaway commit, owned by root; then both trees merged without re-reading the base.
    tmp=khoj-publish/overlay-$$
    chmod -R u+rwX,go+rX,go-w "$overlay"
    ostree commit --repo="$repo" -b "$tmp" --no-bindings --owner-uid=0 --owner-gid=0 \
      --tree=dir="$overlay" --subject=overlay >/dev/null
    args+=(--tree=ref="$tmp")
  fi
  local csum c
  for c in $CHANNELS; do args+=(--bind-ref="$(ref_of "$c")"); done
  # shellcheck disable=SC2046  # gpg_args prints two separate options
  csum=$(ostree commit --repo="$repo" -b "$ref" "${args[@]}" $(gpg_args) \
    --subject="Khoj OS $version" --add-metadata-string=version="$version" \
    --add-metadata-string=khoj.base-commit="$(rev "$repo" "$base")")
  if [ -n "$tmp" ]; then ostree refs --repo="$repo" --delete "$tmp"; fi
  echo "$csum"
}

cmd_rollout() {
  local repo=$1 file=$2 dir
  init_repo "$repo"
  dir=$(mktemp -d)
  chmod 0755 "$dir"
  install -m 0644 "$file" "$dir/rollout.conf"
  # shellcheck disable=SC2046
  ostree commit --repo="$repo" -b "$ROLLOUT_REF" --owner-uid=0 --owner-gid=0 --tree=dir="$dir" $(gpg_args) \
    --subject="Khoj OS rollout" >/dev/null
  rm -rf "$dir"
  rev "$repo" "$ROLLOUT_REF"
}

cmd_deltas() {
  local repo=$1 to=$2 from
  shift 2
  for from in "$@"; do
    [ -n "$from" ] || continue
    from=$(ostree rev-parse --repo="$repo" "$from" 2>/dev/null) || { say "no $from in the repo; no delta from it"; continue; }
    [ "$from" = "$to" ] && continue
    say "static delta $from -> $to"
    ostree static-delta generate --repo="$repo" --if-not-exists --min-fallback-size=0 --from="$from" --to="$to"
  done
}

heads() { # REPO -> the checksum of every channel head
  local c
  for c in $CHANNELS; do rev "$1" "$(ref_of "$c")"; done | grep . || true
}

cmd_site() {
  local repo=$1 out=$2 budget=${3:-950} site f name total size hs
  site=$out/repo
  hs=$(heads "$repo")
  rm -rf "$site"; mkdir -p "$site"
  init_repo "$site"
  # The rollout commit first, whole (it is tiny): pull-local would skip its files if the commit were copied already.
  if [ -n "$(rev "$repo" "$ROLLOUT_REF")" ]; then ostree pull-local --repo="$site" "$repo" "$ROLLOUT_REF" >/dev/null; fi
  while IFS= read -r f; do
    case $f in objects/*.commit|objects/*.commitmeta|refs/heads/*|deltas/*|delta-indexes/*) ;; *) continue ;; esac
    if [ -e "$site/$f" ]; then continue; fi
    mkdir -p "$site/${f%/*}"; cp -p "$repo/$f" "$site/$f"
  done < <(cd "$repo" && for d in refs objects deltas delta-indexes; do if [ -d "$d" ]; then find "$d" -type f; fi; done)
  # Only the channel refs and the rollout are offered (not khoj-publish/*).
  rm -rf "$site/refs/heads/khoj-publish"
  # Only deltas to a channel head.
  while IFS= read -r name; do
    if ! grep -qx "${name#*-}" <<<"$hs"; then ostree static-delta delete --repo="$site" "$name" >/dev/null; fi
  done < <(ostree static-delta list --repo="$site" 2>/dev/null | grep -E '^[0-9a-f]{64}(-[0-9a-f]{64})?$' || true)
  delta_sizes() {
    local n
    for n in $(ostree static-delta list --repo="$site" 2>/dev/null | grep -E '^[0-9a-f]{64}-' || true); do
      echo "$(ostree static-delta show --repo="$site" "$n" | sed -n 's/^Total Size: \([0-9]*\).*/\1/p') $n"
    done | sort -rn
  }
  delta_sizes | while read -r size name; do say "delta $name: $(( ${size:-0} / 1048576 )) MB"; done
  total=$(du -sm "$site" | cut -f1)
  while [ "$total" -gt "$budget" ]; do
    name=$(delta_sizes | head -1 | cut -d' ' -f2)
    [ -n "$name" ] || break
    echo "::warning::publish: dropping delta $name from Pages (site over ${budget} MB); those PCs need an update stick"
    ostree static-delta delete --repo="$site" "$name"
    total=$(du -sm "$site" | cut -f1)
  done
  # shellcheck disable=SC2046
  ostree summary --repo="$site" --update $(gpg_args)
  say "Pages repo: ${total} MB"
}

# ---------------------------------------------------------------- the publish job

fetch_apps() { # DIR: download and unpack the newest made-by-khoj-* release into DIR/repo; 1 if there is none
  local dir=$1 tag
  tag=$(gh release list -R "$GITHUB_REPOSITORY" -L 100 --json tagName,createdAt -q '.[] | "\(.createdAt) \(.tagName)"' |
    { grep ' made-by-khoj-' || true; } | sort -r | head -1 | cut -d' ' -f2)
  [ -n "$tag" ] || { say "no Made by Khoj release yet"; return 1; }
  rm -rf "$dir"; mkdir -p "$dir/dl" "$dir/x"
  gh release download "$tag" -R "$GITHUB_REPOSITORY" -p made-by-khoj-repo.tar.zst -p SHA256SUMS -D "$dir/dl" --clobber
  grep -q ' made-by-khoj-repo\.tar\.zst$' "$dir/dl/SHA256SUMS" || die "$tag: SHA256SUMS has no line for the repository"
  (cd "$dir/dl" && sha256sum -c --ignore-missing SHA256SUMS) || die "$tag: the download does not match SHA256SUMS"
  # Only repo/ and plain files and folders inside it.
  if grep -Evq '^[d-]' < <(zstd -dc "$dir/dl/made-by-khoj-repo.tar.zst" | tar -tv); then
    die "$tag: the archive holds links or devices"
  fi
  if grep -Evq '^(\./)?repo(/|$)' < <(zstd -dc "$dir/dl/made-by-khoj-repo.tar.zst" | tar -t); then
    die "$tag: the archive holds files outside repo/"
  fi
  zstd -dc "$dir/dl/made-by-khoj-repo.tar.zst" | tar -x --no-same-owner --no-same-permissions -C "$dir/x"
  [ -f "$dir/x/repo/config" ] || die "$tag: no repo/config in the archive"
  chmod -R u+rwX,go+rX,go-w "$dir/x/repo"
  mv "$dir/x/repo" "$dir/repo"; rm -rf "$dir/dl" "$dir/x"
  echo "$tag" > "$dir/tag"
}

rollout_line() { # FILE CHANNEL COMMIT PERCENT HALT: replace the channel's line
  local file=$1 channel=$2 commit=$3 pct=$4 halt=$5
  case $pct in ''|*[!0-9]*) die "rollout percent must be 0-100" ;; esac
  [ "$pct" -le 100 ] || die "rollout percent must be 0-100"
  { grep -v "^$channel " "$file" 2>/dev/null || true; echo "$channel $commit $pct $halt"; } | sort > "$file.new"
  mv "$file.new" "$file"
}

cmd_release() {
  : "${PAGES_URL:?}" "${GITHUB_REPOSITORY:?}" "${WORK:?}"
  local mode=${MODE:-image} channel=${CHANNEL:-canary} out=${GITHUB_OUTPUT:-/dev/null}
  # The releases call the first channel "dev" (os-release KHOJ_CHANNEL); its update channel is canary.
  if [ "$channel" = dev ]; then channel=canary; fi
  if [ "${FROM_CHANNEL:-}" = dev ]; then FROM_CHANNEL=canary; fi
  local img=$WORK/image repo=$WORK/repo site=$WORK/site prev_tag="" image_sum=""
  local percent=${PERCENT:-100} halt=0
  [ "${HALT:-false}" = true ] && halt=1
  case " $CHANNELS " in *" $channel "*) ;; *) die "unknown channel $channel" ;; esac
  echo "published=false" >> "$out"
  mkdir -p "$img" "$site"

  if curl -fsSL "$PAGES_URL/latest.txt" -o "$WORK/latest.txt"; then
    cat "$WORK/latest.txt"
    prev_tag=$(sed -n 's/^tag=//p' "$WORK/latest.txt")
  else
    say "no published channel yet; starting a new one"
  fi
  curl -fsSL "$PAGES_URL/rollout.conf" -o "$WORK/rollout.conf" || : > "$WORK/rollout.conf"

  if [ "$mode" = image ]; then
    : "${IMAGE_TAG:?}"
    # The unversioned integration build only ever goes to the first channel.
    if [ "$IMAGE_TAG" = v0.0.1-dev ] && [ "$channel" != canary ]; then die "v0.0.1-dev is published to canary only"; fi
    gh release download "$IMAGE_TAG" -R "$GITHUB_REPOSITORY" -p SHA256SUMS -D "$img" --clobber
    grep -Eq '[[:space:]]\*?khoj-os\.img\.zst(\.part-[0-9]+)?$' "$img/SHA256SUMS" ||
      die "$IMAGE_TAG's SHA256SUMS has no line for the image"
    image_sum=$(sha256sum "$img/SHA256SUMS" | cut -c1-64)
    if [ "${FORCE:-false}" != true ] && grep -qx "image_sha256_$channel=$image_sum" "$WORK/latest.txt" 2>/dev/null; then
      say "this image is already published on $channel"; return 0
    fi
  fi

  # The previous full repo (all channels; needed for deltas and for promotion).
  rm -rf "$repo"; mkdir -p "$repo"
  if [ -n "$prev_tag" ]; then
    mkdir -p "$WORK/prev"
    gh release download "$prev_tag" -R "$GITHUB_REPOSITORY" -p 'khoj-os-repo.tar.part-*' -p SHA256SUMS -D "$WORK/prev" --clobber
    (cd "$WORK/prev" && grep 'khoj-os-repo\.tar\.part-' SHA256SUMS | sha256sum -c)
    cat "$WORK"/prev/khoj-os-repo.tar.part-* | tar -x -C "$repo"
    rm -rf "$WORK/prev"
  fi
  init_repo "$repo"

  local ref base="" prev prev2="" head="" version
  ref=$(ref_of "$channel")
  prev=$(rev "$repo" "$ref")
  version=$(date -u +%Y.%m.%d).${GITHUB_RUN_NUMBER:-0}
  case $mode in
    image)
      gh release download "$IMAGE_TAG" -R "$GITHUB_REPOSITORY" -p 'khoj-os.img.zst*' -D "$img" --clobber
      # SHA256SUMS lists every asset of the release; only the image was downloaded.
      (cd "$img" && sha256sum -c --ignore-missing SHA256SUMS)
      if [ -f "$img/khoj-os.img.zst" ]; then zstd -d --sparse "$img/khoj-os.img.zst" -o "$img/khoj-os.img"
      else cat "$img"/khoj-os.img.zst.part-* | zstd -d --sparse -o "$img/khoj-os.img"; fi
      rm -f "$img"/khoj-os.img.zst*
      local loop mnt=$WORK/mnt
      loop=$(sudo losetup -Pf --show "$img/khoj-os.img")
      mkdir -p "$mnt"
      sudo mount -o ro,noload "${loop}p3" "$mnt"
      base=$(basename "$(sudo sh -c "ls -d '$mnt'/ostree/deploy/khoj/deploy/*.0" | head -1)" .0)
      [ ${#base} = 64 ] || die "no OSTree deployment in the image"
      say "image commit $base"
      sudo ostree pull-local --repo="$repo" "$mnt/ostree/repo" "$base"
      sudo umount "$mnt"; sudo losetup -d "$loop"; rm -f "$img/khoj-os.img"
      sudo chown -R "$(id -u):$(id -g)" "$repo"
      # The same version string as the image's os-release IMAGE_VERSION (release/), when it has one.
      local iv
      iv=$(ostree cat --repo="$repo" "$base" /usr/lib/os-release 2>/dev/null | sed -n 's/^IMAGE_VERSION=//p' | tr -d '"' | head -1 || true)
      if [ -n "$iv" ]; then version=$iv; fi
      # The release workflow passes the version it wrote to os-release; it wins.
      if [ -n "${VERSION:-}" ]; then version=$VERSION; fi
      # Keep the last two image commits: PCs installed from those images get deltas from them.
      local prev_image; prev_image=$(rev "$repo" khoj-publish/image/current)
      ostree refs --repo="$repo" --delete khoj-publish/image/previous 2>/dev/null || true
      if [ -n "$prev_image" ]; then ostree refs --repo="$repo" --create=khoj-publish/image/previous "$prev_image"; fi
      ostree refs --repo="$repo" --delete khoj-publish/image/current 2>/dev/null || true
      ostree refs --repo="$repo" --create=khoj-publish/image/current "$base"
      ;;
    promote)
      base=$(rev "$repo" "$(ref_of "${FROM_CHANNEL:?FROM_CHANNEL must be set}")")
      [ -n "$base" ] || die "nothing published on ${FROM_CHANNEL} yet"
      [ "$base" != "$prev" ] || { say "$channel is already at $base"; return 0; }
      version=$(ostree show --repo="$repo" --print-metadata-key=version "$base" | tr -d "'")
      # The beta programme's health gate (release/ci/promote-gate.sh; no gate without KHOJ_HEALTH_URL).
      if [ -x "$HERE/../../release/ci/promote-gate.sh" ] || [ -f "$HERE/../../release/ci/promote-gate.sh" ]; then
        (cd "$HERE/../.." && bash release/ci/promote-gate.sh "$FROM_CHANNEL" "$version" "${FORCE:-false}") ||
          die "the release gate stopped promoting $FROM_CHANNEL $version to $channel"
      else
        echo "::warning::publish: release/ci/promote-gate.sh is missing; promoting without the health gate"
      fi
      ;;
    rollout|site) [ -n "$prev_tag" ] || die "nothing published yet" ;;
    *) die "MODE must be image, promote, rollout or site" ;;
  esac

  if [ -n "$base" ]; then
    if [ "$mode" = image ] && [ -n "$prev" ] && [ "${FORCE:-false}" != true ] &&
        [ "$(root_tree "$repo" "$prev")" = "$(root_tree "$repo" "$base")" ]; then
      say "$channel already has these files ($prev); nothing to publish"; return 0
    fi
    if [ "$mode" = promote ]; then
      # The same signed commit (bound to every channel ref): only the ref moves.
      ostree refs --repo="$repo" --create="$ref" --force "$base"
      head=$base
      say "moved $channel to $head (version $version)"
    else
      head=$(cmd_commit "$repo" "$channel" "$base" "$version")
      say "signed $head as $channel version $version"
    fi
    if [ -n "$prev" ]; then prev2=$(rev "$repo" "$prev^"); fi
    # Deltas, most useful first: from the base (PCs installed from this image, or on the channel promoted from),
    # the channel's previous versions, the previous image, and the other channels' heads (PCs switching channel).
    local others="" c
    for c in $CHANNELS; do [ "$c" = "$channel" ] || others="$others $(rev "$repo" "$(ref_of "$c")")"; done
    # shellcheck disable=SC2086  # a list of checksums
    cmd_deltas "$repo" "$head" "$base" "$prev" "$(rev "$repo" khoj-publish/image/previous)" "$prev2" $others
    # Deltas to commits that are no longer a channel head are useless now.
    local hs name
    hs=$(heads "$repo")
    while IFS= read -r name; do
      if ! grep -qx "${name#*-}" <<<"$hs"; then ostree static-delta delete --repo="$repo" "$name"; fi
    done < <(ostree static-delta list --repo="$repo" | grep -E '^[0-9a-f]{64}' || true)
    rollout_line "$WORK/rollout.conf" "$channel" "$head" "$percent" "$halt"
  elif [ "$mode" = rollout ]; then
    head=$(rev "$repo" "$ref")
    [ -n "$head" ] || die "nothing published on $channel yet"
    rollout_line "$WORK/rollout.conf" "$channel" "$head" "$percent" "$halt"
  fi
  say "rollout:"; cat "$WORK/rollout.conf" >&2
  if [ "$mode" != site ]; then cmd_rollout "$repo" "$WORK/rollout.conf" >/dev/null; fi
  ostree prune --repo="$repo" --refs-only --depth=1
  # shellcheck disable=SC2046
  ostree summary --repo="$repo" --update $(gpg_args)

  # The full repo as release assets: for update sticks, LAN mirrors and the next run.
  local tag=$prev_tag
  if [ "$mode" = image ] || [ "$mode" = promote ]; then
    tag=updates-$version-$channel
    local rel=$WORK/release
    rm -rf "$rel"; mkdir -p "$rel"
    tar -C "$repo" -cf - . | split -b 1900M -d -a 3 - "$rel/khoj-os-repo.tar.part-"
    cp "$HERE"/../keys/*.asc "$rel/" 2>/dev/null || true
    (cd "$rel" && sha256sum khoj-os-repo.tar.part-* > SHA256SUMS && cat SHA256SUMS)
    # canary and beta are test channels: their releases are pre-releases, never shown as the repo's latest.
    local pre=()
    if [ "$channel" != stable ]; then pre=(--prerelease); fi
    gh release create "$tag" -R "$GITHUB_REPOSITORY" --latest=false "${pre[@]}" --title "Khoj OS update $version ($channel)" \
      --notes "Signed Khoj OS update $version on the $channel channel (commit $head). The full OSTree repo with every \
channel, for update sticks (updates/stick/khoj-update-stick) and LAN mirrors. Computers on the internet get static \
deltas from $PAGES_URL/repo instead." "$rel"/*
  fi

  # Made by Khoj (store/): the newest made-by-khoj-* release's Flatpak repository at apps/repo/, inside the same
  # Pages budget. Computers check its signatures with the OS key; this only places the files.
  local apps_mb=0
  rm -rf "$site/apps"
  if fetch_apps "$WORK/apps"; then
    apps_mb=$(du -sm "$WORK/apps/repo" | cut -f1)
    if [ "$apps_mb" -gt 400 ]; then
      echo "::warning::publish: the Made by Khoj repository is ${apps_mb} MB, over its 400 MB share of Pages; not served"
      apps_mb=0
    else
      mkdir -p "$site/apps"; mv "$WORK/apps/repo" "$site/apps/repo"
      say "apps/repo: ${apps_mb} MB from $(cat "$WORK/apps/tag")"
    fi
  fi
  cmd_site "$repo" "$site" $((950 - apps_mb))
  mkdir -p "$site/keys"; cp "$HERE"/../keys/*.asc "$site/keys/" 2>/dev/null || true
  # Made by Khoj, Khoj's own apps (store/made-by-khoj/), at apps/repo/: the latest made-by-khoj-* release.
  if [ -x "$HERE/../../store/made-by-khoj/site.sh" ]; then
    "$HERE/../../store/made-by-khoj/site.sh" "$site/apps" || say "warning: Made by Khoj was not added to the site"
  fi
  cp "$WORK/rollout.conf" "$site/rollout.conf"
  {
    echo "tag=$tag"
    echo "collection_id=$COLLECTION_ID"
    for c in $CHANNELS; do
      local h; h=$(rev "$repo" "$(ref_of "$c")")
      [ -n "$h" ] || continue
      echo "$c=$(ostree show --repo="$repo" --print-metadata-key=version "$h" | tr -d "'") $h"
      if [ "$c" = "$channel" ] && [ -n "$image_sum" ]; then echo "image_sha256_$c=$image_sum"
      else grep "^image_sha256_$c=" "$WORK/latest.txt" 2>/dev/null || true; fi
    done
  } > "$site/latest.txt"
  cat "$site/latest.txt"
  printf '%s\n' '<!doctype html><meta charset="utf-8"><title>Khoj OS updates</title>' \
    '<p>Khoj OS update channels (canary, beta, stable). Computers fetch <code>repo/</code> themselves; teachers make' \
    'update sticks with <code>khoj-update-stick</code>. See' \
    '<a href="https://github.com/'"$GITHUB_REPOSITORY"'/tree/main/updates">updates/</a>.</p>' > "$site/index.html"
  touch "$site/.nojekyll"

  # Keep the three newest update releases.
  local old
  gh release list -R "$GITHUB_REPOSITORY" -L 100 --json tagName,createdAt -q '.[] | "\(.createdAt) \(.tagName)"' |
    { grep ' updates-' || true; } | sort -r | tail -n +4 | while read -r _ old; do
      say "deleting old release $old"
      gh release delete "$old" -R "$GITHUB_REPOSITORY" --yes --cleanup-tag
    done
  echo "published=true" >> "$out"
  say "published: $channel $head"
}

cmd=${1:-}
[ $# -gt 0 ] && shift
case $cmd in
  commit) cmd_commit "$@" ;;
  rollout) cmd_rollout "$@" ;;
  deltas) cmd_deltas "$@" ;;
  site) cmd_site "$@" ;;
  release) cmd_release ;;
  *) sed -n '2,/^set -euo/{/^set -euo/d;s/^# \{0,1\}//;p}' "$0" >&2; exit 2 ;;
esac
