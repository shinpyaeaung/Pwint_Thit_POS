#!/usr/bin/env bash
# Synthetic archives only. No GitHub credentials or outbound traffic.
set -euo pipefail
umask 077
cd "$(dirname "$0")/../.."
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
export RUNNER_TEMP=$work GITHUB_REF=refs/heads/main GITHUB_EVENT_NAME=workflow_dispatch
export GITHUB_OUTPUT=$work/output GITHUB_STEP_SUMMARY=$work/summary
GITHUB_SHA=$(git rev-parse HEAD)
export GITHUB_SHA
age-keygen -o "$work/identity" 2>/dev/null
RECIPIENT=$(age-keygen -y "$work/identity")
export RECIPIENT
mkdir "$work/candidate"
(
  cd "$work/candidate"
  echo "test-$GITHUB_SHA" >RELEASE
  echo synthetic >backend.tar
  echo synthetic >frontend.tar
  shasum -a 256 RELEASE backend.tar frontend.tar >SHA256SUMS
)
reject() {
  if "$@" >/dev/null 2>&1; then echo "Gate accepted an invalid input at line ${BASH_LINENO[0]}" >&2; exit 1; fi
}
reject env GITHUB_EVENT_NAME=pull_request bash scripts/ci/seal.sh
reject env GITHUB_REF=refs/heads/other bash scripts/ci/seal.sh
reject env GITHUB_SHA=wrong bash scripts/ci/seal.sh
reject env RECIPIENT= bash scripts/ci/seal.sh
mv "$work/candidate/frontend.tar" "$work/original"
echo modified > "$work/candidate/frontend.tar"
reject bash scripts/ci/seal.sh
mv "$work/original" "$work/candidate/frontend.tar"
test ! -e "$work/output"
bash scripts/ci/seal.sh
mkdir "$work/opened"
age -d -i "$work/identity" "$work/candidate.tar.age" | tar -xf - -C "$work/opened"
(cd "$work/opened" && shasum -a 256 -c SHA256SUMS)
candidate=$(cut -d= -f2 "$work/output")
test "$candidate" = "$GITHUB_SHA:$(shasum -a 256 "$work/candidate.tar.age" | cut -d' ' -f1)"
review() { test -n "$1" && test "$1" = "$2"; }
reject review "" ""
reject review "$candidate" ""
reject review "$candidate" "$candidate-stale"
review "$candidate" "$candidate"
echo "PASS protected inputs, checksum rejection, encrypted round trip and review comparisons"
