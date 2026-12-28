# Local private staging • operations and final review

The dedicated Mac lab normally stays stopped. These commands apply to the existing initialized profile only. A public DNS route exists, and the foreground connector makes it reachable on demand. The staging backend uses the configured Resend API. The synthetic mailbox remains an isolated offline fixture and is never connected to the published gateway. The original HTTP listener is retired. Use verified HTTPS only.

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
host=staging.pwintthitdistribution.shop
curl --noproxy '*' --cacert "$HOME/.local/share/pwint-staging/shared/ca.crt" --connect-to "$host:443:127.0.0.1:18088" -sS -o /dev/null -w '%{http_code}\n' "https://$host/api/v1/health"
```

Expect 401 for the anonymous probe. Expect default context colima, separate staging volume pwint-thit-tunnel-staging_data, healthy PostgreSQL, API and Nginx, a private offline mailbox fixture and successful one-shot migrate/grants exits. Verify the listener is loopback only. The guard checks the staging daemon name and resolved Compose configuration internally. Never print resolved settings. Do not run seed.py again. It expects an empty staging database.

## Offline verification and revocation

Keep shared/gateway mode 0700 under the private lab directory. Its nginx.conf must match scripts/staging/gateway.conf exactly. Use mode 0600 for users, tls.key and tls.crt. The disabled users file contains only `# No testers enabled` with a trailing newline. Never clear an occupied file for testing. Stop on drift or certificate expiry.

Run `python3 -B scripts/staging/verify_gateway.py` on this initialized Mac with an empty tester list and no concurrent traffic. It uses the existing private pwint-nss-lab.py helper, Firefox libraries, lab CA and Playwright browsers. Only a temporary Firefox profile trusts the lab CA. The local CONNECT relay allows the exact hostname and sends encrypted bytes to loopback. Temporary credentials and the profile are discarded. After an interruption check the file and revoke any remaining synthetic entries before further use.

No humans enrolled. With approval, use `python3 -B scripts/staging/tester.py add tester-id` from a private terminal. Generate a separate random 43-character password in a password manager per person. Use the hidden prompts and approved individual sharing. Only bcrypt cost 10 hashes persist. Revoke with `python3 -B scripts/staging/tester.py revoke tester-id`. Stop access during changes, allow the read-only mount to synchronize, verify rejection with the old credentials and close all private browser windows. POS logout cannot clear browser Basic credentials. Leave access stopped if uncertain.

Local Nginx limits each TCP peer to 6 requests/s with burst 42, 16 concurrent requests and a 750 ms challenge delay. The aggregate limit is 12/s with burst 70. Future tunnel clients may share a peer. Verify trusted client attribution, load, TLS and hostname-wide edge cache bypass separately before any public route. Never run this mock configuration publicly.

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

Run with DOCKER_CONTEXT and DOCKER_HOST unset. Stop the foreground cloudflared process before stopping the staging stack. Colima 0.10.3 switched the CLI selector to default during the shutdown test. The original selector was restored to colima. Confirm the staging daemon has no other active work before stopping the VM. Keep the named data volume, regression volume and private settings. This is the default cleanup. For a service restart use stop then start on the wrapper, without stopping the VM. Never prune, remove volumes, reset Colima, run an unqualified Compose command or stop the default profile. If shutdown fails, inspect only the dedicated profile.

## Local diagnostics

* Private settings and local certificate material live under the owner's ~/.local/share/pwint-staging directory outside Git. Only its shared subfolder is mounted, read-only. Keep the env file owner-only. Do not send logs, developer traces, keys or codes.
* The HTTPS mail sink handles only the two synthetic identities and remains an offline fixture. The published staging backend uses Resend. Mock and browser leaf certificates expire 4 January 2027 at 16:00 UTC. Renew privately before further tests after expiry. Never disable trust checks. The Firefox test used a temporary profile and a loopback CONNECT relay, closed after use. No system trust change was made.
* A 401 after login requires a check of the VM clock, session lifecycle and OTP delivery. Preserve authorization and revocation checks. The old QA2 issue is still open. See the [test record](cloudflare-staging-test-report.md).
* Never connect the synthetic mail sink to a published route. The Resend path requires outbound HTTPS from the backend. Mac sleep, internet or Docker downtime interrupts remote use.

## DNS after the approved 22 December registrar change

Z.com holds registration and renewal. Do not resubmit the saved change on a cache mismatch. Check both parent authorities, both assigned authorities and independent recursive resolvers. Compare against the [cutover inventory](cloudflare-staging-test-report.md) and the authenticated Cloudflare Free overview. Keep the former zone intact during propagation.

```sh
domain=pwintthitdistribution.shop
for server in b.gmoregistry.net k.gmoregistry.net; do
  dig +tcp +norecurse "@$server" "$domain" NS +noall +comments +authority +answer
  dig +tcp +norecurse "@$server" "$domain" DS +noall +comments +authority +answer
done
for server in bryce.ns.cloudflare.com laura.ns.cloudflare.com 1.1.1.1 8.8.8.8 9.9.9.9; do
  dig +tcp "@$server" "$domain" NS +noall +comments +answer
  dig +tcp "@$server" "staging.$domain" A +noall +comments +answer +authority
done
```

Rollback requires specific approval. Check the owner-only zcom-before-cutover and delegation snapshots under ~/.local/share/pwint-staging. Confirm the old servers still serve the full current zone, reconcile later changes and check DS compatibility first. Restore the recorded registrar list only if approved. Check registry, resolving clients and service continuity again. Never mix providers or copy old provider apex NS rows into Cloudflare.

## Public DNS and foreground connector

Use `python3 -B scripts/staging/tunnel.py` for local configuration and rule validation only. It refuses unexpected existing content. Do not repeat login or tunnel creation. The private lab holds tunnel-admin/cert.pem for management and tunnel-runtime/pwint-pos-staging.json plus config.yml for runtime. Directories are 0700, files 0600. Keep these outside Git and the VM share. Both directories belong to the Mac owner. Separate file locations alone do not isolate processes running as that user. Before operating a public connector, isolate the management certificate from its runtime identity and provide only the tunnel JSON, verified CA and configuration. Never print credentials or run a background service.

The offline config matches only staging.pwintthitdistribution.shop, verifies the origin certificate using the local CA and hostname, and rejects other hosts with 404. Never start a connector against the offline POS and mock mailbox. For a separately approved canary, replace the upstream with harmless content behind the gate, verify credentials, edge HTTPS, origin trust, cache bypass, client attribution, throttles and shutdown readiness first. Verify public denial externally before any separately approved POS switch. Stop foreground connector first on any failure. Do not remove the tunnel or change DNS without approval.

Before every public validation run, start the foreground connector and execute `python3 -B scripts/staging/connector_ready.py`. It requires HTTP 200 from the local readiness endpoint and at least four ready connections within 45 seconds. Do not send public requests before this gate passes. Record only response status, elapsed time, cache headers and Cloudflare Ray IDs. Never record credentials, cookies, request bodies or authorization values.

The Phase 3/4 acceptance run completed with this gate at `status=200`, `readyConnections=4`. The approved staging tester identities are stored only in `~/.local/share/pwint-staging/tester-credentials.json`. Share them privately and revoke them before stopping the route. The public URL is `https://staging.pwintthitdistribution.shop`. Browser access first presents the Nginx Basic Authentication challenge, followed by the normal Resend-backed POS OTP sign-in page. Use the confirmed owner identity for functional acceptance. Use the staff identity only for restricted-permission checks.


## Phase 5 final operating state • 27 December 2026

Phase 4 owner mobile acceptance is confirmed. No mobile login or OTP test is required for this phase. The final staging configuration uses `https://api.resend.com` from the backend `web` network. The synthetic mailbox remains isolated on the `mail` network and is not reachable from the gateway or published route. The owner fixture record is `shinpyaung4@gmail.com`.

For an on-demand session, start the dedicated Colima profile, run `python3 -B scripts/staging/local.py check`, then `python3 -B scripts/staging/local.py start`. In a separate foreground terminal run the named connector with the private tunnel runtime configuration. Before any public request, run `python3 -B scripts/staging/connector_ready.py` and require HTTP 200 with four ready connections. Stop the foreground connector first. Then run `python3 -B scripts/staging/local.py stop` and stop only `pwint-staging` with `colima stop --profile pwint-staging`. Keep the named volume and private settings. Never run an unqualified Compose command or stop the default Colima profile.

The Phase 5 stop and restart drill passed. The staging stack exposed only `127.0.0.1:18088`, anonymous HTTPS returned 401 with `private, no-store`, the Resend endpoint passed outbound TLS reachability, and the synthetic database retained 2 users, 1 supplier, 1 purchase, 3 sales, 1 batch and 4 movements across restart. Integrity and FIFO reconciliation returned zero violations. A temporary PostgreSQL custom-format backup restored to a disposable database with 2 users and 3 sales, then the temporary database was removed. The staging VM and connector are stopped after verification. The DNS route remains unchanged and disconnected.

### Security cleanup checkpoint • 28 December 2026

Keep the staging VM and connector stopped while credentials are being cleaned up. The owner-only Nginx gateway credential file and tester credential file were rotated without starting services. Their previous hashes and passwords are no longer usable. This action does not invalidate database-backed POS sessions, which were left untouched because the staging database remained stopped.

The Cloudflare tunnel runtime credential was not rotated or revoked in this pass. Treat it as a pending remote account action. Do not reconnect the tunnel or replace its credential until that action has been explicitly authorized and the disconnected route has been reviewed.

The exposed full-access `Pwint Thit POS` key was revoked in the signed-in Resend dashboard after its logs were reviewed. Two unused staging-named retry keys were also revoked. Resend currently has no verified sending domain, so do not create an all-domain replacement. After a verified sending domain exists, create a Sending access key restricted to that domain, install it atomically in the private `~/.local/share/pwint-staging/local.env`, and never print it. The revoked key has been cleared locally. The temporary `api.resend.com` IP pinning remains in place until DNS reachability is stable. Bryce authority reachability remains an open DNS limitation.

The staging OTP signing secret was rotated privately, invalidating pending OTP challenges. Existing POS sessions are stored as database rows and still need a database-side revoke before the next publication. Database passwords and the Cloudflare tunnel runtime credential remain pending rotation. `age` and `age-keygen` v1.4.0 are installed through Homebrew. A disposable encrypted-file backup and restoration check passed. Do not start the staging stack merely to repeat database restore evidence. The owner seed and Phase 5 record agree with the intended owner address. Other test files use synthetic addresses and must not be treated as the live staging account. No account change was made during cleanup.

### Emergency stop for the public canary

1. Interrupt the test runner first so it cannot start another cycle. From a separate terminal check the staging context and run `docker --context colima-pwint-staging kill pwint-test-link` if still running. The tested shutdown used the exact connector container ID. A separate 110-second process also targets that ID. Never use the default context.
2. Stop only pwint-test-page if still running. Both temporary containers auto-remove. Check `docker --context colima-pwint-staging ps` and ensure both are absent. Verify no host connector and zero connections in Cloudflare. Do not display credential files.
3. Check public HTTPS without credentials from independent networks. During shutdown 502 preceded 530/1033. Confirm no canary body, challenge or cached success and wait for zero connections. Do not assume an immediate 530. Any served content after shutdown requires investigation. Keep DNS unchanged unless separately authorized.
4. Only when the staging daemon is idle, stop the staging VM as above. Never start the old host tunnel config against the offline stack. The public DNS route persists while disconnected.

The canary harness uses a separate private loopback namespace and ephemeral certificate, page and credentials. Keep remote modes on hold. The existing exact 530 check at four seconds stopped the restart cycle. Review transitional errors without weakening cache checks before retesting. Use a trusted client with a working verified TLS connection for authenticated checks. Never send authentication material to public probes.

## Security cleanup completion • 28 December 2026

The stopped-state cleanup is complete. For the isolated database maintenance window, start only the dedicated `pwint-staging` Colima VM and the `postgres` service. Rotate the three database role passwords inside PostgreSQL before replacing the private `~/.local/share/pwint-staging/local.env`, revoke active `app.user_sessions` rows in the same transaction, verify the role connections, and stop the service and VM again. Never start the backend, frontend, gateway, mailbox or `cloudflared` during this maintenance. The current active owner fixture remains the existing `shinpyaung4@gmail.com` account. Do not change it without a separate identity decision.

Resend Free is configured for `mail.pwintthitdistribution.shop`. Required records are the DKIM TXT `resend._domainkey.mail`, CNAME `rsend.mail` to `rsend-apne1.forge.rmta.net`, and CNAME `send.mail` to `send.forge.rmta.net`. Receiving is disabled, so there is no MX record. Keep the replacement key restricted to this domain and the sender `otp@mail.pwintthitdistribution.shop`. Never print the key or environment file.

The Cloudflare `pwint-pos-staging` tunnel token was rotated while the tunnel was disconnected. The private `tunnel-runtime/pwint-pos-staging.json` now contains the replacement secret and `python3 -B scripts/staging/tunnel.py` is the read-only validation command. Do not reconnect the tunnel until separate approval is provided. Bryce DNS reachability and the temporary Resend IP pinning remain documented limitations.
