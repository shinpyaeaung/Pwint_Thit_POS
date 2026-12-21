# PostgreSQL backup and disaster recovery

## Scope and objectives

Proposed for owner approval — recover to within 30 minutes of the incident (RPO) and reopen within four hours (RTO). Schedule a consistent logical snapshot every 15 minutes and require verified offsite arrival within 10 minutes. Allow five minutes for jitter. Alert immediately on a failed job, skipped lock, missing upload or verification failure. Escalate at 25 minutes since the latest verified snapshot start. Stop accepting writes if the loss window becomes unacceptable. For larger databases that cannot meet this budget, rehearse continuous WAL archiving with periodic base backups before relying on a tighter RPO.

The custom archive includes application schemas, migration checksums, users, permissions, invoice snapshots, movements, balances, audit history, checkout closures and product images in app.product_images. It deliberately excludes rows in app.user_sessions and app.email_otp_challenges. Everyone must sign in again after restoration. Cluster roles, grants, server settings, DNS, certificates, release images, environment secrets, provider configuration and decryption identities require separate protected inventories and recovery procedures. Never store credentials with the dump.

## Set up on an approved Linux host

Install Bash, Docker with Compose, age (tested 1.3.1), shasum and flock. The helper expects the official PostgreSQL 17 container with local socket access for the named roles. Docker access confers host control. Restrict it to trusted operations staff. Generate the age identity on a separate offline recovery machine with age-keygen, escrow two encrypted copies with separate custodians and test access. Pin the verified public recipient on the database host. Keep old identities until every corresponding archive expires.

Use a root-only file /etc/pwint/backup.env with shell assignments for DB_CONTAINER (current database container name), DB_NAME, DB_OWNER (database object owner), BACKUP_DIR (private absolute path outside the repository on encrypted storage), BACKUP_STATE (private absolute status directory per environment), AGE_RECIPIENT (public age1 key). Verify the container and database against the deployment inventory after every recreation. Use a separate directory and keys per environment. Test a manual run before enabling this sample root crontab entry. The command prints the completed directory only after both pipeline stages and checksum validation pass.

```cron
SHELL=/bin/bash
PATH=/usr/local/bin:/usr/bin:/bin
*/15 * * * * flock -n /run/pwint-backup.lock bash -ec 'set -a; source /etc/pwint/backup.env; bash /opt/pwint/scripts/ops/scheduled-backup.sh'
```

This automates the local encrypted snapshot only. Attach a separately approved transfer job for completed directories only, excluding .partial entries. Use TLS, immutable versioned object storage in a separate account and failure region, upload-only prefix credentials without read/delete or retention override, independent audit records and a separate recovery reader. Record object version, trusted digest, release, migration level and snapshot start in a protected inventory. Independently download and verify the digest. A neighboring checksum alone cannot authenticate the source. No offsite job, storage or live schedule has been activated.

Proposed retention — local 48 hours, offsite 15-minute points for 48 hours, daily for 35 days, monthly for 12 months, plus pre-release checkpoints through rollback acceptance. Configure storage lifecycle and deletion protection after approval. Prune local copies only after confirmed remote verification. Never expire the last known restorable copy or records under hold. Budget 192 local snapshots plus working space. Check capacity and failures daily. Verify sample restores monthly and after schema, key or hosting changes.

## Release and incident runbook

1. Name an incident lead. Stop ingress and writers, preserve evidence, record time and reconcile in-flight transactions. Before a release, drain old API instances, run the same locked backup manually, confirm independent receipt and restore a copy before migrating. Record release digest, checksums and validation results. Abort on failure.
2. Choose the last trusted snapshot before corruption. Verify the archive against the independently protected digest and object version. Restore only trusted archives on an isolated clean host with matching PostgreSQL major version, roles and extensions. Never restore into an existing business database. Set DB_CONTAINER to the **recovery** container, DB_OWNER to its pre-created migration owner, RECOVERY_DB to a fresh name beginning restore_, AGE_IDENTITY to the escrowed key path and TMPDIR to a private encrypted volume with enough free space. Export these variables. Use the restore command below. It checks integrity, decrypts before executing SQL, lists the archive, creates a new database and restores in one transaction. Failure can leave a new empty database. Investigate and choose a fresh name. Remove any residual temporary plaintext from interrupted jobs under the incident procedure.
3. Check the migration ledger against the matching release. Reapply reviewed runtime grants and connection restrictions. Run both read-only diagnostic scripts and require all 13 violation counts to be zero. Match invoice references, sales and payment totals, account balances, stock by warehouse and batch, roles, image counts and hashes with trusted records. Test readiness, restricted access, fresh OTP and invoice views privately before switching. Never open a restored copy to customer traffic during rehearsal.
4. Reconcile missing transactions since the snapshot with till and bank evidence. Require supervisor review of uncertainty, no blind reposting. Obtain approval before directing traffic to the recovered database. Keep the old system isolated, restart backups, monitor and document actual data loss, downtime and follow-up actions.

```bash
bash scripts/ops/archive.sh restore "$ARCHIVE_DIRECTORY"
for check in scripts/verify-integrity.sql scripts/verify-cost-layers.sql; do
  docker exec -i -u postgres "$DB_CONTAINER" psql -X -v ON_ERROR_STOP=1 -U "$DB_OWNER" -d "$RECOVERY_DB" < "$check"
done
```

## Rehearsal on 20 December 2026

Run `python3 -B scripts/isolated/restore.py` with Go, Docker, Python 3, shasum, age and age-keygen. On 1e38344 plus Phase 6 files the lab created a new PostgreSQL 17 container and restored into a second database there. The encrypted archive was 53,830,747 bytes. Backup took 2.76 seconds, restore 1.96 seconds and restore including data checks 3.61 seconds. All 82 compared tables matched by count and ordered row digest, including 55 migration records, 51 synthetic users, 100 invoice snapshots, 9,908 available units, 4,000,000 MMK receipts and 100 valid image hashes. No sessions or OTP challenges restored. All 13 diagnostics passed. A damaged file, truncated ciphertext with recalculated checksum and reuse of the existing recovery name were refused.

These timings exclude infrastructure, remote transfer, key retrieval, investigation, approvals and reopening. The lab used the bootstrap owner and temporary keys. Live roles, offsite recovery, retention, alert delivery and end-to-end RPO/RTO remain unverified launch gates.

### Phase 7 role-separated recovery

For the [deployment stack](production-deployment-guide.md), set DB_OWNER=pwint_migrate, the login that assumes pwint_owner. Bootstrap the same roles in a clean recovery cluster first. The helper assigns ownership and connection permissions on the new database. Reapply docker/grants.sql as pwint_migrate in the recovered database before testing as pwint_api. This path passed a second synthetic restore with a posted invoice and no restored sessions. Live recovery remains unverified.

## Phase 12 recovery decision • 21 December 2026

At c156d15, `python3 -B scripts/isolated/restore.py` created a 53,830,971-byte encrypted synthetic backup in 2.97 s. Restore took 2.33 s, 3.98 s including verification. All 82 table comparisons and 13 integrity checks passed. The fixture verified 55 migrations, 51 users, 100 invoices, 100 image hashes, 9,908 available units and 4,000,000 MMK in linked account entries. Restored sessions and OTP challenges were empty. Corruption and existing-target tests passed.

**O1 remains open.** The local drill used a disposable bootstrap environment. Before launch the owner must approve recovery objectives and the operator must demonstrate scheduled encrypted delivery, independent retrieval and key access, role-separated restoration, reconciliation, retention and alerting on approved infrastructure. Measure actual data age and total incident-to-reopen time. No production archive was created or transferred.
