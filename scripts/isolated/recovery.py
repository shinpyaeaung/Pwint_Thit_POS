"""Run with python3 -B scripts/isolated/recovery.py from the repository."""
from concurrent.futures import ThreadPoolExecutor
import subprocess as sp
import time

from stack import Stack, order, wait_until


def require(condition, label):
    if not condition:
        raise RuntimeError(label)
    print('PASS', label, flush=True)


def main():
    with Stack() as s, ThreadPoolExecutor(max_workers=3) as workers:
        def quote():
            body = order()
            body['quote_hash'] = s.expect('/pos/quote', body)['quote_hash']
            return body

        def sleeping():
            return s.sql("SELECT count(*) FROM pg_stat_activity WHERE wait_event='PgSleep'") == '1'

        def reconcile(body):
            return s.expect('/pos/checkout/reconcile', dict(request_id=body['request_id']))

        def delay(seconds):
            s.sql(f"""CREATE OR REPLACE FUNCTION app.test_pause() RETURNS trigger LANGUAGE plpgsql AS $$
                BEGIN IF NEW.action='sales.post' THEN PERFORM pg_sleep({seconds}); END IF; RETURN NEW; END $$;""")

        def check_sales(n, units=None):
            counts = s.sql("""SELECT (SELECT count(*) FROM app.sales WHERE status='POSTED'),
             (SELECT count(*) FROM app.inventory_movements WHERE movement_type='SALE'),
             (SELECT count(*) FROM app.account_entries WHERE payment_id IS NOT NULL),
             (SELECT count(*) FROM app.audit_logs WHERE action='sales.post'),
             (SELECT sum(available_quantity)::int FROM app.inventory)""")
            sold = n if units is None else units
            require(counts == '|'.join(map(str, [n,n,n,n,8-sold])), 'consistent effects for ' + str(n) + ' posted sales')
            require(s.sql("SELECT coalesce(sum(amount_mmk),0)::bigint FROM app.account_entries WHERE payment_id IS NOT NULL")
                    == str(sold * 40000), 'exact cash received')

        delay(2)
        s.sql("""CREATE TRIGGER test_pause AFTER INSERT ON app.audit_logs
                 FOR EACH ROW EXECUTE FUNCTION app.test_pause()""")
        body = quote()
        job = workers.submit(s.request, '/pos/checkout', body)
        wait_until(sleeping, 'first posting')
        s.stop_api(crash=True)
        try:
            job.result(timeout=5)
            raise RuntimeError('response unexpectedly completed')
        except ConnectionError:
            pass
        s.start_api()
        require(reconcile(body)['status']=='closed', 'API killed before commit, recovery closed unposted request')
        s.expect('/pos/checkout', body, 409)
        check_sales(0)

        body = quote()
        job = workers.submit(s.request, '/pos/checkout', body)
        wait_until(sleeping, 'second posting')
        sp.run(['docker','stop','-t','4',s.db], check=True, stdout=sp.DEVNULL)
        require(job.result(timeout=16)[0]==503, 'database loss during checkout')
        require(s.request('/health/live')[0]==200 and s.request('/health')[0]==503, 'live but not ready')
        sp.run(['docker','start',s.db], check=True, stdout=sp.DEVNULL)
        s.ready_db()
        wait_until(lambda:s.request('/health')[0]==200, 'pool reconnect')
        require(reconcile(body)['status']=='closed', 'database rollback and pool recovery without API restart')
        check_sales(0)

        delay(17)
        body = quote()
        start = time.monotonic()
        s.expect('/pos/checkout',body,503)
        elapsed=time.monotonic()-start
        require(9 < elapsed < 16, f'slow write bounded in {elapsed:.2f}s')
        require(reconcile(body)['status']=='closed','deadline rollback')
        check_sales(0)

        delay(1)
        body = quote()
        job = workers.submit(s.request, '/pos/checkout', body)
        wait_until(sleeping,'posting before graceful restart')
        recover = workers.submit(reconcile, body)
        response = job.result()
        require(response[0]==201 and recover.result()['status']=='posted', 'recovery serialized with in-flight commit')
        posted = reconcile(body)
        s.stop_api()
        sp.run(['docker','restart',s.db],check=True,stdout=sp.DEVNULL)
        s.ready_db()
        s.start_api()
        require(reconcile(body)==posted, 'invoice and session survive API and Docker restart')
        require(s.expect('/pos/checkout',body,201)['id']==posted['id'],'same request retrieves original sale')
        check_sales(1)
        second = s.sql("""INSERT INTO app.users(username,display_name,password_hash,role_code)
            VALUES('cashier2','Second cashier','test-hash-not-a-real-password','SUPER_ADMIN') RETURNING id""")
        s.add_session(second)
        attempts = []
        for i in range(2):
            item = order()
            item['items'][0]['quantity'] = '7'
            item['tender_mmk'] = '280000'
            item['quote_hash'] = s.expect('/pos/quote', item, user=i)['quote_hash']
            attempts.append(item)
        jobs = [workers.submit(s.request, '/pos/checkout', item, i) for i, item in enumerate(attempts)]
        results = [job.result()[0] for job in jobs]
        require(sorted(results) == [201, 409], 'two cashiers competing for the last seven units')
        winner = results.index(201)
        ref = dict(request_id=attempts[winner]['request_id'])
        for i in range(2):
            outcome = s.expect('/pos/checkout/reconcile', ref, user=i)
            require(outcome['status'] == ('posted' if i == winner else 'closed'),
                    'checkout recovery is cashier-specific')
        check_sales(2, 8)
        s.verify()


if __name__ == '__main__':
    main()
