#!/bin/sh
# Run a debos recipe in the debos container (CI only): debos.sh <recipe> [debos options, e.g. -t office:no].
# The artifact dir is the repo root, so recipes can reach debs/, overlay/ and the component folders; results go to
# out/. Runners have 4 vCPUs and 16 GB of RAM.
set -eu
recipe=$1; shift
docker run --rm --device /dev/kvm --user "$(id -u)" --workdir /work \
  --mount type=bind,source="$PWD",destination=/work --security-opt label=disable \
  "${DEBOS_IMAGE:-godebos/debos:latest}" --memory=12G --cpus=4 --scratchsize=16G --artifactdir=/work "$@" "$recipe"
