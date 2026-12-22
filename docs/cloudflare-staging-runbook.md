# Local private staging • Phase 2

The dedicated Mac lab normally stays stopped. These commands apply to the existing initialized profile only. No Cloudflare route or real mail delivery exists. The original HTTP listener is retired. Use verified HTTPS only.

## Start from the repository root

Check that the pwint-staging profile exists and 18443 is unused. If the profile or private settings are missing, or the port is taken, stop and investigate. Do not create replacement credentials for a populated database. Skip the VM start if it is already running.

```sh
colima list
lsof -nP -iTCP:18443 -sTCP:LISTEN
colima start pwint-staging --activate=false
docker context show
docker --context colima-pwint-staging volume ls
python3 -B scripts/staging/local.py check
python3 -B scripts/staging/local.py start
python3 -B scripts/staging/local.py status
host=staging.pwintthitdistribution.shop
curl --noproxy '*' --cacert "$HOME/.local/share/pwint-staging/shared/ca.crt" --connect-to "$host:443:127.0.0.1:18443" -sS -o /dev/null -w '%{http_code}\n' "https://$host/api/v1/health"
```

Expect 401 for the anonymous probe. Expect default context colima, separate staging volume pwint-thit-tunnel-staging_data, healthy PostgreSQL, API and Nginx, running mailbox and successful one-shot migrate/grants exits. Verify the listener is loopback only. The guard checks the staging daemon name and resolved Compose configuration internally. Never print resolved settings. Do not run seed.py again. It expects an empty staging database.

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

Run with DOCKER_CONTEXT and DOCKER_HOST unset. Colima 0.10.3 switched the CLI selector to default during the shutdown test. The original selector was restored to colima. Confirm the staging daemon has no other active work before stopping the VM. Keep the named data volume, regression volume and private settings. This is the default cleanup. For a service restart use stop then start on the wrapper, without stopping the VM. Never prune, remove volumes, reset Colima, run an unqualified Compose command or stop the default profile. If shutdown fails, inspect only the dedicated profile. There is no connector to stop.

## Local diagnostics

* Private settings and local certificate material live under the owner's ~/.local/share/pwint-staging directory outside Git. Only its shared subfolder is mounted, read-only. Keep the env file owner-only. Do not send logs, developer traces, keys or codes.
* The HTTPS mail sink handles only the two synthetic identities. Mock and browser leaf certificates expire 4 January 2027 at 16:00 UTC. Renew privately before further tests after expiry. Never disable trust checks. The Firefox test used a temporary profile and a loopback CONNECT relay, closed after use. No system trust change was made.
* A 401 after login requires a check of the VM clock, session lifecycle and OTP delivery. Preserve authorization and revocation checks. The old QA2 issue is still open. See the [test record](cloudflare-staging-test-report.md).
* Never connect the synthetic mail sink to a published route. Reassess the mail path and access controls before any remote use. Mac sleep, internet or Docker downtime interrupts remote use.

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
