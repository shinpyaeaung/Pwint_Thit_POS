"""Rehearse encrypted recovery in the disposable PostgreSQL container only."""
import hashlib
import os
import subprocess as sp
from time import monotonic

from load import seed
from stack import ROOT, Stack

SCRIPT = ['bash', str(ROOT / 'scripts/ops/archive.sh')]
TARGET = 'restore_lab'


def fingerprint(s, name):
    # Compare canonical rows, including image bytes, invoice JSON and exact ledger entries.
    return s.sql(r"""
    SELECT format('SELECT %L, count(*), encode(sha256(convert_to(coalesce(string_agg(to_jsonb(x)::text, chr(10) ORDER BY to_jsonb(x)::text), ''''), ''UTF8'')), ''hex'') FROM %I.%I x',
        tablename, schemaname, tablename)
    FROM pg_tables WHERE (schemaname='app' AND tablename NOT IN ('user_sessions','email_otp_challenges'))
        OR (schemaname='public' AND tablename='schema_migrations') ORDER BY tablename
    \gexec
    """, name)


def main():
    with Stack() as s:
        seed(s)
        s.stop_api()
        baseline = fingerprint(s, 'postgres')
        key = str(s.path / 'test.agekey')
        sp.run(['age-keygen', '-o', key], check=True, stderr=sp.DEVNULL)
        recipient = sp.check_output(['age-keygen', '-y', key], text=True).strip()
        env = dict(os.environ, DB_CONTAINER=s.db, DB_OWNER='postgres', DB_NAME='postgres',
                   BACKUP_DIR=str(s.path), AGE_RECIPIENT=recipient)
        start = monotonic()
        folder = sp.check_output(SCRIPT+['backup'], env=env, text=True).strip()
        encrypted = s.path / folder / 'data.age'
        print('encrypted bytes', encrypted.stat().st_size, 'backup seconds', round(monotonic()-start, 2))
        env.update(RECOVERY_DB=TARGET, AGE_IDENTITY=key)
        restore = SCRIPT+['restore', folder]

        def reject():
            if not sp.run(restore, env=env, capture_output=True).returncode:
                raise RuntimeError('unsafe restore accepted')

        original = encrypted.read_bytes()
        encrypted.write_bytes(original[:-16])
        reject()
        manifest = encrypted.parent / 'sha256'
        correct = manifest.read_bytes()
        manifest.write_text(hashlib.sha256(original[:-16]).hexdigest()+'  data.age\n')
        reject()
        encrypted.write_bytes(original)
        manifest.write_bytes(correct)
        start = monotonic()
        sp.run(restore, check=True, env=env)
        restored = monotonic()
        if not baseline or fingerprint(s, TARGET) != baseline:
            raise RuntimeError('restored data differs')
        result = s.sql("""SELECT (SELECT count(*) FROM public.schema_migrations),
            (SELECT count(*) FROM app.users),(SELECT count(*) FROM app.user_sessions),
            (SELECT count(*) FROM app.email_otp_challenges),
            (SELECT count(*) FROM app.sales WHERE invoice_document IS NOT NULL),
            (SELECT sum(available_quantity)::int FROM app.inventory),
            (SELECT sum(amount_mmk)::bigint FROM app.account_entries WHERE payment_id IS NOT NULL),
            (SELECT count(*) FROM app.product_images WHERE encode(sha256(content),'hex')=content_hash)""", TARGET)
        if result != '55|51|0|0|100|9908|4000000|100':
            raise RuntimeError('unexpected restored counts '+result)
        s.verify(TARGET)
        print('tables matched', len(baseline.splitlines()), 'restore seconds', round(restored-start, 2),
              'including checks', round(monotonic()-start, 2))
        reject()
        print('PASS checksum, truncated ciphertext with replacement manifest, existing target refused')


if __name__ == '__main__':
    main()
