# Pwint Thit POS v1.2 deployment guide

**Release on hold.** Use these instructions on an authorized private staging VPS first. Production provisioning, data transfer, credential changes and opening public access each require approval. Never run production commands against the development Compose project.

## Host and decisions

* Confirm usage and budget with the owner. Trial a dedicated Linux host with 4 vCPU, 8 GiB RAM and 80 GiB SSD per the [short load tests](production-testing-report.md). Quote the server and disk, separate staging, domain and DNS, mail volume, encrypted offsite capacity, egress and support before purchase. Measure sustained demand and backup space before sizing. Choose jurisdiction and approve recovery objectives.
* Use a supported patched Linux distribution, synchronized time, key-only SSH for named administrators, restricted sudo and private recovery access. Install Docker Engine with Compose v2-compatible CLI, host Nginx, ACME client, Python 3, curl, Bash, age, shasum and flock. Restrict Docker socket and environment access as root privileges. Record versions, container digests and release commit. Build on a trusted builder matching the target architecture. Recheck dependency and image scans and pin reviewed base digests for the final candidate. The release Dockerfiles use digest pins. Review those pins on each upgrade.
* Deny inbound traffic by default at provider and host for IPv4 and IPv6. Allow administrator SSH only from the management network. Keep staging private. For approved public ingress expose only TCP 443 and TCP 80 for ACME and redirect. Audit Docker forwarding rules and verify externally that 5432, 8080 and the loopback port cannot be reached. Allow required DNS, time, HTTPS mail, registry and approved backup traffic. No privileged containers or Docker socket mounts.
* Place the reviewed checkout at /opt/pwint. Install the two reviewed images by digest with local tags pwint-backend and pwint-frontend using the same immutable RELEASE tag. The Dockerfiles use multi-stage Go and frozen pnpm builds. PostgreSQL 17 stays on the internal network with its own project volume. DB transport uses an isolated single-host bridge without TLS. Never extend it across hosts. Only the non-root Nginx frontend publishes a host port on 127.0.0.1. The non-root API has outbound connectivity for Resend. The deployment file has independent memory and CPU caps, bounded logs, health checks, read-only app filesystems and restart policies. A failed health check alone does not restart the service.

## Environment separation

Development uses docker-compose.yml and local .env. Use compose.production.yaml alone for the other environments. Copy docker/production.env.example outside the checkout to /etc/pwint/staging.env or /etc/pwint/production.env, mode 0600. Keep distinct hosts, Compose projects pwint-staging and pwint-production, databases pwint_staging and pwint_production, ports, volumes, sender credentials and secrets. Use a separate unshared Docker host where possible. Neither environment may point at the local database. Never use an override to merge development ports into this configuration.

Set POS_ENV to staging or production, WEB_PORT to an unused port such as 18088 or 18089, RELEASE to the approved tag and PUBLIC_HOST to the bare DNS name. Generate independent random 32-byte hex strings in a secret manager for each DB password and OTP_HMAC_SECRET. Configure a fresh dedicated Resend key and a verified sender address per environment. Verify domain ownership, SPF, DKIM and DMARC alignment. Do not reuse disclosed keys or the onboarding sender. Keep these settings out of Vite, image builds, shell history and logs. Docker administrators can read container environments. Editing an env file does not rotate existing DB passwords.

Run the file check against each file, or both on a protected provisioning system to detect shared settings. The check does not establish randomness or domain ownership. In a clean deployment shell select one approved file. Use the same shell function for every command. The empty inherited environment prevents an exported development setting from overriding deployment values. Never print expanded Compose configuration.

```bash
cd /opt/pwint
settings=/etc/pwint/staging.env
python3 -B scripts/ops/check-environment.py "$settings"
pwint_compose() {
  env -i HOME="$HOME" PATH="$PATH" docker compose --env-file "$settings" -f compose.production.yaml "$@"
}
pwint_compose config -q
```

## Migration and private smoke test

1. Verify host, project, release hashes and volume ownership. Block edge traffic and drain writers. For an upgrade stop frontend and backend, preserve the old images, run and verify the [pre-release backup](backup-and-disaster-recovery.md). Do not install over an unreviewed volume. A fresh volume runs docker/bootstrap.sql exactly once. Existing clusters require a separately authorized role and data migration rehearsal. Never reinitialize them. For a new empty installation, arrange separately approved owner onboarding before traffic. Do not load fixtures.
2. On the builder use the commands below with the approved RELEASE exported. Transfer images through the approved private process. Confirm the target already has the approved postgres:17-alpine image. On the host run the gated Compose startup. Migration and grant jobs must exit zero before the API starts. Stop on any failure.

```bash
docker build -f docker/backend.Dockerfile -t "pwint-backend:$RELEASE" .
docker build -f docker/frontend.Dockerfile -t "pwint-frontend:$RELEASE" .
# On the target with settings and pwint_compose defined above
pwint_compose up -d --no-build --pull never --wait --wait-timeout 240
pwint_compose ps -a
pwint_compose exec -T frontend nginx -t
curl -fsS http://127.0.0.1:18088/api/v1/health/live
curl -fsS http://127.0.0.1:18088/api/v1/health
curl -fsS http://127.0.0.1:18088/ -o /dev/null
```

3. Substitute the configured port. Verify SPA content, readiness, migration ledger through 55, both integrity scripts and runtime grants. The bootstrap administrator remains in the database container. Only pwint_migrate may assume the non-login pwint_owner for schema changes. docker/grants.sql reapplies application permissions after migration. The API gets pwint_api, no public migration ledger or DDL privileges. It requires application writes for invoker-rights routines, including controlled account deletion. Review those grants each release. For backup and restore set DB_OWNER=pwint_migrate and DB_CONTAINER to the current database container ID. On a new recovery cluster bootstrap the roles first, restore into a fresh restore_ database, then apply docker/grants.sql there as pwint_migrate. Keep that database isolated until approved cutover. Never simply attach it to the old writers.
4. Configure DNS only after approval. For private validation use private DNS or an approved challenge mechanism. Issue a trusted certificate, then install docker/edge.conf.example in the host Nginx http context after replacing the example hostname, port, certificate paths and unique rate-limit zone. Use a default rejecting virtual host. Verify the ACME webroot, renewal dry run, host nginx -t, reload, certificate chain, HTTP redirect, HTTPS assets and health. The template assumes direct clients. Validate OTP rate limits with actual shared-register networks. The backend also shares a proxy peer budget. Never trust arbitrary forwarded headers.
5. Test HTTPS from an authorized browser. Confirm exact HTTPS origin enforcement, Secure and HttpOnly session cookie, CSRF rejection, logout, denied password API, permissions and email recovery. Follow [account readiness](security-hardening.md) for every active operator and integration. On isolated staging verify invoice, payment, stock, reports, image recovery and restart. Do not create a live test sale. Require alerting, backup receipt, sustained load, UAT and approval before traffic.

## Rollback

If startup, smoke tests or reconciliation fail, block ingress and run `pwint_compose stop frontend backend`. Preserve evidence and the current database. If the schema and records are compatible with the previous release, select the verified prior images in a copy of the same environment file and use `pwint_compose up -d --no-build --no-deps --force-recreate backend frontend`. Check health and repeat smoke tests before reopening. Do not run an older migrator against newer checksums. Never mix checkout writers that ignore migration 55 closures. If incompatible, prefer a reviewed forward fix or restore the pre-release archive on a separate cluster with matching software and grants. Reconcile every intervening write before an approved cutover. Never drop volumes, edit applied migrations or overwrite a live database.

## Reproduce local verification

Build the two Dockerfiles with tags pwint-lab-backend:phase7 and pwint-lab-frontend:phase7. Run `python3 -B scripts/isolated/deployment.py` with Docker, Compose, Python, shasum and age on PATH. It uses random project names, ports and credentials, fake provider settings, the standard synthetic fixture and separate fresh volumes. It removes only the generated projects and tags. See the [testing record](production-testing-report.md) for measured scope. No live DNS, email, certificate, firewall, offsite transfer or public deployment was performed.

## Final review • 21 December 2026

**NO-GO for production.** The source reviewed was c156d15. No approved artifact or infrastructure is attached. The Docker build commands above illustrate isolated builder verification. For promotion use the [release workflow](release-management.md) once, verify its commit and encrypted digest, then use those same reviewed images on staging and production. Do not rebuild between reviews or substitute a Phase 10 rehearsal tag.

1. Repository administrator enables required checks and independent environment reviews. Prove failure blocks promotion. Release engineer verifies the sealed artifact, architecture, image scans and rollback inventory.
2. With separate approval, operations prepares private staging and rehearses recovery before migration. Verify migration checksums through 55, grants, clock behavior, OTP, inventory and ledger reconciliation, smoke tests, alerts and rollback. Carry the owner acceptance record forward only after reviewing differences.
3. Keep traffic closed on any failure. Review [remaining gates](production-launch-checklist.md) with the owner. A new readiness decision and explicit deployment authorization are required.
