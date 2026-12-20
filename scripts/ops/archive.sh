#!/usr/bin/env bash
# See docs/backup-and-disaster-recovery.md. Only a new recovery database is allowed.
set -euo pipefail
umask 077
: "${DB_CONTAINER:?}" "${DB_OWNER:?}"
[[ $DB_OWNER =~ ^[a-z_][a-z0-9_]*$ ]] || exit 1
pg() { docker exec -i -u postgres "$DB_CONTAINER" "$@"; }
case "${1:-}" in
  backup)
    : "${DB_NAME:?}" "${BACKUP_DIR:?}" "${AGE_RECIPIENT:?}"
    [[ $DB_NAME =~ ^[a-z_][a-z0-9_]*$ && $AGE_RECIPIENT == age1* ]] || exit 1
    mkdir -p "$BACKUP_DIR"
    work=$(mktemp -d "$BACKUP_DIR/.partial.XXXXXXXX")
    trap 'rm -f "$work/data.age" "$work/sha256"; rmdir "$work" 2>/dev/null || true' EXIT
    pg pg_dump -U "$DB_OWNER" -d "$DB_NAME" -Fc --no-acl --no-owner --lock-wait-timeout=30s \
      --exclude-table-data=app.user_sessions --exclude-table-data=app.email_otp_challenges \
      | age -r "$AGE_RECIPIENT" -o "$work/data.age"
    (cd "$work" && shasum -a 256 data.age >sha256 && shasum -a 256 -c sha256 >&2)
    final="$BACKUP_DIR/$DB_NAME-$(date -u +%Y%m%dT%H%M%SZ)-${work##*.}"
    mv "$work" "$final"
    trap - EXIT
    echo "$final"
    ;;
  restore)
    : "${RECOVERY_DB:?}" "${AGE_IDENTITY:?}" "${2:?archive directory}"
    [[ $RECOVERY_DB =~ ^restore_[a-z0-9_]{1,48}$ ]] || exit 1
    # Check the single expected file, never arbitrary paths in an external manifest.
    [[ $(cd "$2" && shasum -a 256 data.age) == "$(cat "$2/sha256")" ]] || exit 1
    work=$(mktemp -d "${TMPDIR:-/tmp}/pwint-restore.XXXXXXXX")
    trap 'rm -f "$work/archive"; rmdir "$work"' EXIT
    age -d -i "$AGE_IDENTITY" -o "$work/archive" "$2/data.age"
    pg pg_restore --list <"$work/archive" >/dev/null
    if [[ $DB_OWNER == pwint_migrate ]]; then
      pg createdb -U postgres -T template0 -O pwint_owner "$RECOVERY_DB"
      pg psql -X -U postgres -v ON_ERROR_STOP=1 -d "$RECOVERY_DB" <<'SQL'
BEGIN;
REVOKE ALL ON DATABASE :"DBNAME" FROM PUBLIC;
GRANT CONNECT ON DATABASE :"DBNAME" TO pwint_migrate, pwint_api;
ALTER ROLE pwint_migrate IN DATABASE :"DBNAME" SET role TO pwint_owner;
COMMIT;
SQL
    else
      pg createdb -U postgres -T template0 -O "$DB_OWNER" "$RECOVERY_DB"
    fi
    pg pg_restore -U "$DB_OWNER" --single-transaction --exit-on-error --no-owner --no-acl \
      -d "$RECOVERY_DB" <"$work/archive"
    ;;
  *) echo 'Use backup or restore ARCHIVE_DIRECTORY' >&2; exit 2 ;;
esac
