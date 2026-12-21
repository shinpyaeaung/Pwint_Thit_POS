# Local private staging • Phase 1

The dedicated Mac lab normally stays stopped. These commands apply to the existing initialized profile only. No Cloudflare route or real mail delivery exists. The local HTTP origin is for health checks. The application requires HTTPS for login.

## Start from the repository root

Check that the pwint-staging profile exists and 18088 is unused. If the profile or private settings are missing, or the port is taken, stop and investigate. Do not create replacement credentials for a populated database. Skip the VM start if it is already running.

```sh
colima list
lsof -nP -iTCP:18088 -sTCP:LISTEN
colima start pwint-staging --activate=false
docker context show
docker --context colima-pwint-staging volume ls
python3 -B scripts/staging/local.py check
python3 -B scripts/staging/local.py start
python3 -B scripts/staging/local.py status
curl -fsS http://127.0.0.1:18088/api/v1/health
```

Expect default context colima, separate staging volume pwint-thit-tunnel-staging_data, healthy PostgreSQL, API and Nginx, running mailbox and successful one-shot migrate/grants exits. Verify the listener is loopback only. The guard checks the staging daemon name and resolved Compose configuration internally. Never print resolved settings. Do not run seed.py again. It expects an empty staging database.

## Stop, clean up and restart

```sh
python3 -B scripts/staging/local.py stop
docker --context colima-pwint-staging ps
docker --context colima-pwint-staging volume ls
previous_context=$(docker context show)
colima stop --profile pwint-staging
if [ "$(docker context show)" != "$previous_context" ]; then docker context use "$previous_context"; fi
docker context show
```

Run with DOCKER_CONTEXT and DOCKER_HOST unset. Colima 0.10.3 switched the CLI selector to default during the shutdown test. The original selector was restored to colima. Confirm the staging daemon has no other active work before stopping the VM. Keep the named data volume, regression volume and private settings. This is the default cleanup. For a service restart use stop then start on the wrapper, without stopping the VM. Never prune, remove volumes, reset Colima, run an unqualified Compose command or stop the default profile. If shutdown fails, inspect only the dedicated profile. There is no connector to stop.

## Local diagnostics

* Private settings and local certificate material live under the owner's ~/.local/share/pwint-staging directory outside Git. Only its shared subfolder is mounted, read-only. Keep the env file owner-only. Do not send logs, developer traces, keys or codes.
* The HTTPS mail sink handles only the two synthetic identities. Mock and browser leaf certificates expire 4 January 2027 at 16:00 UTC. Renew privately before further tests after expiry. Never disable trust checks. The Firefox test used a temporary profile and a process-local HTTPS proxy, closed after use. No system trust change was made.
* A 401 after login requires a check of the VM clock, session lifecycle and OTP delivery. Preserve authorization and revocation checks. The old QA2 issue is still open. See the [test record](cloudflare-staging-test-report.md).
* Never connect the synthetic mail sink to a published route. Reassess the mail path and access controls before any remote use. Mac sleep, internet or Docker downtime interrupts remote use.
