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
