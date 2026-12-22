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

## Phase 2 • 21 December 2026 • BLOCKED

* PASS read-only Z.com review. Registrar settings match the parent. The entire visible zone table showed only three apex NS entries with TTL 3600. Saved a private mode 0600 rollback snapshot under the staging settings folder with prefix zcom-before-cutover. Recheck before cutover.
* PASS with transport caveat. Direct dig +norecurse NS against two .shop servers returned a1/a2/a3 with TTL 86400. a2/a3/a4 returned a1/a3/a4. a1 NS timed out over UDP but answered authoritatively over TCP with the same child set. a1 SOA serial 1797868293, staging A NXDOMAIN, parent DS no answer. The discrepancy remains. No edits.
* PASS colima list, docker context show and lsof. Default VM running, colima selected, staging stopped, no listener on 18088.
* BLOCKED Cloudflare dashboard requires sign-in. [Cloudflare setup](https://developers.cloudflare.com/cloudflare-one/setup/) describes payment details even for Free onboarding. No account-specific verification yet. No payment method authorized. Zone addition, import comparison, Access setup and cutover pending.
* SKIPPED runtime tests and deployment. This checkpoint only reviewed DNS and updated documentation.

### Sign-in recheck • 21 December 2026 • 4251bac

PASS authenticated Cloudflare dashboard in Safari. Domains Overview showed no data and Zero Trust displayed its welcome screen. BLOCKED automatic approval review denied Get started because initiating enrollment may change account state. No account-specific Free plan, seats or payment screen verified. [Cloudflare plans](https://www.cloudflare.com/plans/zero-trust-services/) describe Free for teams under 50 users. The [onboarding guide](https://developers.cloudflare.com/cloudflare-one/setup/) calls for payment details even on Free. No billing action taken. No DNS, runtime or public route changes.

### Free setup attempt • 21 December 2026 • 4251bac

* PASS website addition. Safari showed no domain initially. Submitted the approved domain with automatic scan, selected the $0 Free website plan, verified the Free label and the domain listed on Account home. DNS review showed 0 of 200 records. This agrees with the Z.com inventory containing only the provider's apex NS entries. Cloudflare flagged missing root and www web records. No placeholder records were created.
* BLOCKED automatic approval review rejected Continue to activation due to possible zone activation or nameserver consequences. No assigned nameservers verified, registrar action, DNS change or propagation claimed.
* PASS plan inspection. After owner approval, Zero Trust Get started offered Free at $0 per seat per month, up to 50 users. BLOCKED selecting Free opened Secure billing with card, billing address, terms and authorization for usage above free limits. No visible skip option. Stopped before entering details, checking boxes or activating. No team-name field appeared. No Access policy configured.
* SKIPPED POS regression, public routing and remote testing. No runtime or code change. No new payment or DNS authorization.

## 21 December 2026 • offline design review at 4251bac

PASS `python3 -B scripts/staging/proposal/test.py`. Reviewed the local public Nginx image first. Ran Nginx 1.30.5 ARM64 as UID 101 inside a temporary read-only container on the already running daemon, with network disabled, no host ports, no application mounts, no volumes and a private tmpfs. A Go dummy upstream counted requests. No staging or shop database connections. No credentials in command arguments or saved logs.

* Nginx syntax and local TLS verification passed. For 18 paths, missing and incorrect credentials were challenged, including incorrect credentials with a synthetic cookie. Six additional HTTP methods with a cookie and no gateway credentials were denied. A wrong host returned 421. All 43 checks together resulted in zero upstream requests.
* Authorized static access succeeded. A valid gateway login without the synthetic session still received 401 from the dummy API. A valid pair passed. The mock verified header stripping, host, scheme and cookie forwarding. Responses carried private, no-store. Removing the password file inside tmpfs returned 403 without forwarding.
* Original Docker volume list and running service IDs, start times and restart counts matched the prior baseline. Staging VM remained stopped. The test used a pinned cached image and generated temporary credentials. It did not modify deployed Nginx.
* SKIPPED actual POS integration, production regression, Cloudflare activation, live provider access, DNS changes, external deny checks and publication. This was a proposal experiment, not acceptance of the eventual deployment. Per-client rate controls, edge cache bypass, revocation, browser behavior and the full real route matrix still require testing on the approved design.

## Phase 2 • 21–22 December 2026 • local verification at 4251bac

* Approved Nginx alternative and activation instructions review. Safari already showed Free and waiting for registrar propagation. Assigned bryce.ns.cloudflare.com and laura.ns.cloudflare.com. No settings submitted. The private Z.com rollback snapshot remains mode 0600.
* Direct UDP recheck timed out. PASS via dig +tcp +norecurse. Both b and k.gmoregistry.net refer to a1/a2/a3.cloud.z.com (ns- prefix, TTL 86400). All four Z.com servers list a1/a3/a4 (TTL 3600). Parent DS returned NOERROR with zero answers. Staging A returned authoritative NXDOMAIN at a1. The provider's reason for the disagreement is unknown. Reconcile the source inventory again before a cutover.
* PASS make check, make test-integration and make test-e2e-production (38 + 4 passed) with separate synthetic regression PostgreSQL in the staging daemon. Regression database stopped.
* PASS local.py check/start/status checks, nginx -t and stop/start. Only 127.0.0.1:18443 bound. No 18088 listener. Gateway mount read-only, frontend private, backend without a default route. The pinned staging stack retained its original volume. The shop container IDs, images, bindings, starts, restart counts, active context and volume names matched baseline. All three shop services healthy. No shop database access.
* An immediate authorized probe after replacing the password file initially received 403. With two seconds allowed for mount synchronization, the complete matrix passed twice, including after restart. Stop access during rotations and confirm revocation before resuming. A fixed delay alone cannot establish synchronization.
* PASS per matrix run with verified HTTPS and a warmed page. Each of absent, incorrect and revoked credentials gave 49 challenges covering 34 API families, pages, an asset path, health, unknown paths and method samples. Wrong Host gave 421 and absent password file gave 403. The anonymous burst produced 48 responses with 429 and 16 with 401. All 213 denials had no upstream status. Valid access recovered. Coverage uses a single server-wide policy and representative paths, not exhaustive path and method combinations.
* PASS Firefox against the real isolated app for both synthetic roles using separate random gateway credentials. Anonymous POS session denied, legacy login disabled, OTP request 202, internal mail capture, pending login reload, verify 200, secure HttpOnly SameSite cookie, reload, role checks, missing request header 403, logout 204 and subsequent session check 401. No external delivery. No new sales. All 13 integrity and cost checks returned zero violations, with original synthetic invoice, payment, inventory and user counts preserved.
* BLOCKED on separate owner delegation approval and verified active zone. No external TLS, edge cache or trusted client attribution tests, live sender, connector, public route or account-specific no-card tunnel eligibility verified. No production release.
* After restart both live POS cookies were challenged with absent, incorrect and revoked outer credentials (six challenges). Status-only logs showed 171 gateway 401 responses without upstream, including the 163 from the matrix and two initial browser challenges. Two client closures (499) also had no upstream. Disabled file restored, anonymous health returned 401. Stopped the isolated stack and VM. Named volume retained, neither staging port listening, colima selected and shop baseline unchanged.

## Phase 2 • registrar cutover • 22 December 2026, Myanmar time • base 4251bac

The owner approved replacing only the registrar delegation for pwintthitdistribution.shop. Before saving, the Cloudflare overview listed Free with bryce.ns.cloudflare.com and laura.ns.cloudflare.com. The DNS table showed zero records. A fresh authenticated Z.com DNS table showed exactly three provider apex NS rows (ns-a1, ns-a3, ns-a4 under cloud.z.com, TTL 3600). Registrar settings listed ns-a3, ns-a2, ns-a1 under cloud.z.com, matching referrals from both b and k.gmoregistry.net (TTL 86400).

The preflight recorded 100 direct TCP queries with dig +norecurse. Both parent DS queries returned NOERROR and zero answers. No zone DNSKEY appeared. All four old servers returned the same SOA serial 1797868293 and the same child NS set. Both assigned Cloudflare servers agreed on the new pair and on the service inventory. No apex A, AAAA, TXT, MX, CAA or HTTPS data. No www, mail, staging, _dmarc, resend._domainkey, send or sampled wildcard name. Only provider authority data differed. No custom web, mail, verification or subdomain records needed migration. The old a2/a4 discrepancy therefore presented no identified service dependency. Its provider-side cause remains unknown.

Saved only the assigned pair under Z.com custom nameservers. Fresh registrar reload confirmed both and no others. The source DNS table, domain registration, DNSSEC, application and databases were left untouched. Retained private mode 0600 source and preflight snapshots outside Git. No payment, plan change, mail, tunnel or publication.

At 00:15 the parent still returned the previous referral. Cloudflare, Google and Quad9 initially returned the old child records. Google and Cloudflare DNS over HTTPS showed no apex A or MX and NXDOMAIN for staging. Optional RDAP lookup was rate limited (HTTP 429). Use direct authoritative referrals for delegation verification.

### Post-cutover results • 22 December 2026 • Myanmar time

* PASS at 00:44 for b and k. At 01:09 all four .shop servers (a, b, k, l.gmoregistry.net) returned only bryce.ns.cloudflare.com and laura.ns.cloudflare.com, TTL 86400. The four parent serials matched. No parent DS on the follow-up query.
* PASS for sampled propagation. At 01:09 Cloudflare and Google over TCP had the new pair. Quad9 and a Google HTTPS cache still held the earlier NS answer. Cloudflare DNS over HTTPS was unreachable on that retry. At 03:40 direct TCP lookups via 1.1.1.1, 8.8.8.8 and 9.9.9.9 all returned exactly the new pair. This does not measure every cache worldwide.
* PASS for continuity on all three recursive checks and the authoritative laura response. Apex A, AAAA and MX all returned NOERROR with zero answers. Staging returned NXDOMAIN. There was no preexisting web or mail endpoint to test. No SMTP sent.
* OPEN for independent post-change confirmation on bryce. Both authorities responded before migration. Follow-up from this Mac to bryce returned TCP connection refused and UDP timeout. Its addresses matched the public lookup. Laura still answered authoritatively. Check again without changing DNS.
* BLOCKED on Active status in the Free dashboard. Safari returned cgWindowNotFound after the wait. The last observed dashboard status was pending before submission. DNS alone cannot confirm the dashboard state. No Phase 3 actions taken.

### Phase 2 closure • 22 December 2026 • 13:20 Myanmar time

The signed-in Safari Cloudflare Domains table showed pwintthitdistribution.shop, Active, Free. This supersedes the dashboard blocker. No settings were changed during verification.

* Direct TCP dig +norecurse against laura returned authoritative answers with the assigned pair and SOA serial 2423362390. Apex A, AAAA and MX remain empty and staging A is NXDOMAIN.
* The registry referral at b.gmoregistry.net and fresh TCP NS lookups via Cloudflare, Google and Quad9 all returned only bryce and laura.
* Direct bryce retries from this Mac failed. All three IPv4 addresses refused TCP and timed out over UDP. All three explicit IPv6 destinations were unreachable. The cause is undetermined. Public resolver success does not demonstrate direct reachability of each authority. Repeat from an independent network before any publication.
* The Phase 2 gate covers approved design, Active Free delegation, preservation of service records, local gateway and independent POS controls, and no public staging traffic. These passed. The direct bryce test remains a documented limitation. Prior isolated application test results stand. This closure changed only documentation and performed read-only checks. No application or database access, tunnel creation or payment.
