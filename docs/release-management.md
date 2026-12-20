# POS release procedure

This repository prepares release candidates. No workflow deploys, issues a public release, pushes images, creates paid resources or sends email. The approval jobs record review of one encrypted bundle. A successful review alone gives no authority to launch.

## Controls to activate before relying on hosted checks

1. The repository administrator must enable trusted GitHub-hosted Ubuntu runners with Docker Compose, Chrome and outbound dependency access. Review billing. Require the verify job and a reviewed PR on main, restrict branch and tag writes, protect workflow and release-script changes with independent review and disable bypass. Keep untrusted PRs away from persistent runners and deployment credentials. The workflow uses pull_request and manual dispatch, read-only contents and no persisted Git credentials.
2. Pre-create staging and production environments restricted to main, with distinct required reviewers, no self-approval or bypass. Do not set review values at repository or organization level. Confirm a deliberately failed check prevents both reviews and a rejected staging review prevents production. An environment name in YAML alone does not enforce human approval. Treat missing controls as a release blocker.
3. On a separate custody device generate and escrow an age identity for releases, distinct from backup keys. Independently verify its public recipient and configure RELEASE_AGE_RECIPIENT as a repository variable only after approval. Do not put private decryption keys in CI. Review artifact access and retention on this public repository. Even encrypted upload requires an explicit decision. No upload occurs on a PR or a default dispatch.

## Candidate checks and evidence

Workflow .github/workflows/verify.yml pins actions by commit, tool versions, Docker base digests and runtime packages. Keep the pnpm lock and Go sums committed. Toolchain or package updates require fresh scans, smoke tests and review. The public package mirrors can retire versions. Preserve approved inputs in private storage before relying on rebuilds. Record runner architecture, image IDs and artifact checksums. Reproducible inputs do not guarantee identical Docker tar bytes on another builder.

Run from a clean checkout on a disposable runner. Use Node 24.16.0, pnpm 12.3.4, Go 1.27.5, age 1.3.1, Python 3, shasum, Docker, Compose, Chrome and the pinned Playwright WebKit. Follow the dependency and sqlc checks in the workflow. Local commands include

```bash
bash scripts/ci/test-gates.sh
bash scripts/ci/verify.sh
work=$(mktemp -d)
bash scripts/ci/package.sh "$work/candidate"
export LAB_RELEASE="$(cat "$work/candidate/RELEASE")"
python3 -B scripts/isolated/deployment.py
```

Use a new directory outside the checkout and sufficient Docker storage for both builds and the advisory database. The verifier starts only its randomly named PostgreSQL project. The package script saves both application images with v<version>-<commit> tags. Trivy scans archives with no Docker socket access. Unavailable scans, HIGH or CRITICAL findings and failed tests stop the workflow. Incomplete directories are failed builds. Never promote them. The packaging script alone does not attest to the other jobs. The third-party PostgreSQL image is pinned separately. Review that image, the host and build dependencies on the actual release architecture before promotion.

## Manual handoff

* Dispatch from reviewed main with prepare enabled only when encrypted candidate retention is approved. The workflow seals the two archives, RELEASE and SHA256SUMS after checks and retains only candidate.tar.age for seven days. Record the full commit and encrypted file digest from the trusted run summary separately. Do not use a PR artifact. No logs, browser traces, .env or database dumps belong in a release.
* An authorized custodian downloads the candidate, verifies the encrypted SHA-256 against that record and decrypts it on a private machine with umask 077. Verify the exact member list before extraction into a fresh private directory. Run `shasum -a 256 -c SHA256SUMS` and compare RELEASE to the approved commit and version. Verify the trusted release registry or custody record before loading the two tar files with docker image load. Use the same artifacts for staging and production. Never rebuild between reviews.
* After separate authorization, follow the [deployment guide](production-deployment-guide.md) on private staging. Verify backup restoration, migration compatibility, grants, access, uptime, payment reconciliation and owner UAT. Record the exact candidate and evidence privately. For the staging environment only, set STAGING_REVIEW to the exact commit:encrypted-file-sha256 from the run and have an independent reviewer approve that pending job. The production reviewer must separately verify staging success, final readiness, UAT and explicit owner authorization. Set PRODUCTION_REVIEW only in production to the same value and require another manual approval. Clear per-run values after review. Jobs have no checkout or deployment access. Empty, stale and mismatched values fail. Never expose live secrets to these jobs.
* Reject on a failed or missing check, mismatched digest, expired evidence, missing reviewer or unknown schema. Keep ingress closed. Preserve sanitized failure evidence, fix on a new commit and repeat. If migrations already ran, verify the previous binary supports the new schema and closure semantics before reverting images. Otherwise use a reviewed forward fix or restore to an isolated cluster, reconcile intervening writes and obtain approval before cutover. Never run old migrations over new checksums or delete live volumes.

Local tests cover workflow syntax, synthetic gate outcomes, encrypted round trip and application checks. Hosted runner execution, branch protections, actual reviewer enforcement, retention, external transfers, deployment and rollback on a target remain unverified.
