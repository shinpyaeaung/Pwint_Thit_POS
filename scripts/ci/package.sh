#!/usr/bin/env bash
# Produce a private candidate only after both application images pass scanning.
set -euo pipefail
umask 077
cd "$(dirname "$0")/../.."
out=${1:?provide a new absolute path outside the checkout}
[[ $out == /* && ! -e $out ]] || exit 1
mkdir -m 700 "$out"
release="v$(node -p 'require("./frontend/package.json").version')-$(git rev-parse HEAD)"
scanner=aquasec/trivy:0.69.3@sha256:bcc376de8d77cfe086a917230e818dc9f8528e3c852f7b1aff648949b6258d1c
cache=${SCANNER_CACHE:-"$out/cache"}
[[ $cache == /* ]] || exit 1
mkdir -p "$cache"
for component in backend frontend; do
  tag="pwint-$component:$release"
  docker build -f "docker/$component.Dockerfile" -t "$tag" .
  docker image save -o "$out/$component.tar" "$tag"
  # Stream the archive even when Docker runs in a VM without host file sharing.
  docker run --rm -i -v "$cache:/root/.cache/trivy" --entrypoint /bin/sh "$scanner" -ec \
    'cat >/tmp/input.tar
     exec trivy image --input /tmp/input.tar --scanners vuln --severity HIGH,CRITICAL --exit-code 1 --no-progress' \
    <"$out/$component.tar"
done
(
  cd "$out"
  printf '%s\n' "$release" > RELEASE
  shasum -a 256 RELEASE backend.tar frontend.tar > SHA256SUMS
  shasum -a 256 -c SHA256SUMS
)
