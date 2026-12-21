# Private staging audit • 21 December 2026

Read-only Phase 0 at clean main 9171cf0. Prior owner UAT accepted. Production holds include QA2, target security, recovery, monitoring and release enforcement. No operational gate is closed here.

| Check | Result |
|---|---|
| git status -sb, git log, frontend/package.json, database/migrations | PASS main matched tracked origin/main, v1.2.0, latest 000055_checkout_recovery.sql. |
| sw_vers, uname, sysctl, memory_pressure -Q, df -h | PASS macOS 26.7.3 arm64, 24 GiB RAM, memory pressure tool reported 80% free, 238 GiB host disk available. |
| colima list, docker version, docker-compose version, guest df and free | HOLD default ARM64 VM running, 2 CPUs, 2 GiB RAM with 1.6 GiB available. Docker 29.5.2, Compose 5.5.1. Only 698 MiB free on 30 GiB guest disk. No cleanup attempted. |
| docker-compose ls, docker volume ls, docker network ls, docker ps -a, lsof | PASS project pwint-thit, network pwint-thit_default, volume pwint-thit_postgres_data. Containers pwint-thit-frontend-1 and pwint-thit-backend-1 use matching project images pwint-thit-frontend and pwint-thit-backend. pwint-thit-postgres-1 uses postgres:17-alpine. Three healthy. pwint-thit-migrate-1 exited 0 using backend image. Loopback 8088 and 5432 published, backend 8080 internal. No listener observed on 18088. |
| brew --version, command lookup, date -u, pgrep, systemsetup, curl | PARTIAL Homebrew 7.0.18, cloudflared absent. Host, guest and HTTPS response dates agreed to displayed seconds in paired checks. timed running. Administrator-only network time setting unverified. HTTPS reached Cloudflare with HTTP 403. |
| Public RDAP, dig NS/DS/SOA, direct SOA and DNS over HTTPS | BLOCKED. Registry showed active domain, ns-a1.cloud.z.com, ns-a2.cloud.z.com and ns-a3.cloud.z.com, delegationSigned false. No DS answer via Google. No authoritative SOA from any listed server. Local resolver gave empty answers, SERVFAIL or timeouts. Google returned no answers for apex NS/SOA/A/AAAA/MX/TXT/CAA, www and staging A/AAAA/CNAME or sampled mail records. Cloudflare resolver HTTPS requests failed. No proof of an empty zone, staging availability or owner control. |
| make check, make test-integration, make test-e2e, make test-e2e-production | SKIPPED in read-only audit. No staging database or stack created. Refer to [prior review](production-testing-report.md#phase-12-final-verification) only for earlier evidence. |

Owner feedback on this design pending. No account eligibility check, installation, live OTP or remote test performed.

## Phase 0 recheck • 21 December 2026, 22:25 Myanmar time

PASS for local isolation. The owner supplied the two record sets and approved the design. No screenshot files were visible for separate review. Direct dig +norecurse queries to b and k.gmoregistry.net returned ns-a1/ns-a2/ns-a3.cloud.z.com (parent referral TTL 86400). Registry RDAP agreed. All four ns-a1 through ns-a4.cloud.z.com servers returned authoritative NS answers listing a1/a3/a4 (TTL 3600), SOA serial 1797868293 and authoritative NXDOMAIN for staging A. The parent returned no DS and RDAP reported unsigned. Direct a1 checks found no apex A/AAAA/MX/CAA/TXT or sampled www, staging alias or mail records after correcting an initially malformed apex query.

The parent delegation and child NS sets differ even in direct queries. This is not explained by recursive caching alone. a2 serves the zone without being named in it. a4 serves it without a parent referral. The provider's intended set and change history are unknown. Do not elect one by guesswork. Confirm the zone inventory and intended delegation with Z.com before DNS work. No public record is needed for the local lab.

## Phase 1 • 21 December 2026 • local PASS

Source e4efe2b plus scripts/staging and documentation. Tests on the owner's Apple Silicon Mac. The original service baseline was taken before profile startup. No existing database was queried. No stage of this test involved a public endpoint.

| Command or observation | Expected and observed result |
|---|---|
| colima start pwint-staging with --activate=false, 2 CPUs, 4 GiB RAM, 40 GiB disk and a single read-only shared directory | PASS new daemon started with no containers or volumes. Guest mount inspection confirmed one read-only VirtioFS share. Separate context colima-pwint-staging. |
| docker image load, host Go cross-build and frontend production compilation, docker build | PASS after correcting a shell tag interpolation error. Reused only public Alpine, Node, Go and PostgreSQL base images from the local cache. No shop container, application image or volume copied. The staging build used the runtime parts of the original Dockerfiles. |
| make check, make test-integration, make test-e2e-production • 22:29:03–22:31:49 | PASS race tests, vet, lint, 13 frontend tests, production build, database tests and 38 + 4 Chromium/WebKit cases. Separate staging-daemon regression project was stopped. Development Vite suite skipped in favor of compiled preview. |
| python3 -B scripts/staging/local.py start | First attempts failed because the restrictive build umask prevented non-root execution of migrate and reading the Nginx configuration. Fixed only staging build copies with executable modes for programs and readable static/config files. Retried on the same staging volume. PASS 55 migrations as pwint_owner, zero users before seed, grants completed, frontend and API UID 101. nginx -t passed with a read-only error-log path warning. |
| docker inspect, network inspect, lsof and curl /api/v1/health | PASS only Nginx bound on 127.0.0.1:18088, database connected, no API, mailbox or database host binding. Verified internal app, mail and database networks. Backend had no default route. No external volumes. PostgreSQL data in pwint-thit-tunnel-staging_data. The PostgreSQL grants helper also received a separate anonymous image volume. |
| python3 -B scripts/staging/seed.py | PASS transactional fixture with two fake identities, synthetic accounts, supplier, purchase, shipment, batches, stock and reservation. No production credentials. |
| Private Firefox Playwright probe via pnpm exec node | PASS ephemeral profile trusted only the local test CA in addition to standard roots. Hostname and certificate verification enabled. Local CONNECT proxy restricted to the intended hostname and forwarded to the loopback origin. The first NSS profile preparation needed initialization of its temporary store. No system CA or hosts edits. |
| OTP, authorization and checkout in Firefox | PASS anonymous 401, password endpoint 404, staff and owner challenge request 202 and verification 200 through HTTPS mock. Reload during and after login succeeded, cookie Secure and HttpOnly with restrictive SameSite. Staff denied users and checkout with 403. Sign-out 204 then 401. Owner quote, 40,000 MMK cash checkout and retry returned one invoice. The browser rendered the invoice. This sample did not reproduce QA2 or establish its root cause. |
| local.py stop, start, SQL totals and scripts/verify-integrity.sql plus scripts/verify-cost-layers.sql | PASS stopped listener disappeared. Restart restored healthy services, one posted invoice, 40,000 MMK linked cash, seven available units and two users. All eight integrity and five cost checks returned zero violations. |
| local.py stop and colima stop --profile pwint-staging | PASS stopped lab, named volume retained, no 18088 listener. Colima changed the active Docker CLI selector to default. Restored colima and verified again. |
| docker ps, volume ls, selected inspect fields compared before and after | PASS original project container IDs, tags, bindings, service start times, restart counts and volume inventory identical. Original frontend, backend and database healthy. No inference about live row contents was made. |

SKIPPED by scope: public routing, account actions, DNS edits, real email, device testing over mobile networks and production changes. No owner remote acceptance claimed.
