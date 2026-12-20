#!/usr/bin/env bash
# Only the manual, reviewed main workflow should retain the encrypted output.
set -euo pipefail
umask 077
[[ ${GITHUB_REF:-} == refs/heads/main && ${GITHUB_EVENT_NAME:-} == workflow_dispatch ]] || exit 1
[[ ${GITHUB_SHA:-} =~ ^[0-9a-f]{40}$ && $GITHUB_SHA == "$(git rev-parse HEAD)" ]] || exit 1
[[ ${RECIPIENT:-} =~ ^age1[a-z0-9]+$ ]] || exit 1
cd "${RUNNER_TEMP:?}/candidate"
[[ $(cat RELEASE) == *-"$GITHUB_SHA" ]] || exit 1
shasum -a 256 -c SHA256SUMS
tar -cf - RELEASE SHA256SUMS backend.tar frontend.tar | age -r "$RECIPIENT" -o ../candidate.tar.age
candidate="$GITHUB_SHA:$(shasum -a 256 ../candidate.tar.age | cut -d' ' -f1)"
echo "candidate=$candidate" >> "${GITHUB_OUTPUT:?}"
echo "Encrypted candidate $candidate" >> "${GITHUB_STEP_SUMMARY:?}"
