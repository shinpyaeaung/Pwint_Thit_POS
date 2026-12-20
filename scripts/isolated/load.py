"""Repeatable local measurements. Run python3 -B scripts/isolated/load.py after make check."""
from collections import Counter
from concurrent.futures import ThreadPoolExecutor
from datetime import datetime, timedelta, timezone
import gzip
import hashlib
import json
import math
import re
import subprocess as sp
from threading import Barrier, Event
from time import perf_counter
import uuid

from stack import ROOT, Stack, fixture_id, order

LEVELS = (5, 10, 25, 50)
ROUNDS = 5
PHOTO = (ROOT / 'frontend/public/branding/pwint-thit.png').read_bytes()
WAREHOUSE = fixture_id(12)


def bundle():
    dist = ROOT / 'frontend/dist'
    entry = re.findall(r'"/(assets/[^"]+)"', (dist / 'index.html').read_text())
    for label, files in [('entry', [dist / f for f in entry]),
                         ('all JS/CSS', [f for f in dist.rglob('*') if f.suffix in ('.js', '.css')])]:
        blobs = [f.read_bytes() for f in files]
        print(label, len(files), 'raw bytes', sum(map(len, blobs)),
              'gzip-6 bytes', sum(len(gzip.compress(b, 6)) for b in blobs))


def seed(s):
    users = s.sql("""INSERT INTO app.users(username,display_name,password_hash,role_code)
        SELECT 'load'||i,'Test cashier '||i,'test-hash-not-a-real-password','SUPER_ADMIN'
        FROM generate_series(1,49) i RETURNING id""")
    for actor in users.splitlines():
        s.add_session(actor)
    s.sql("""INSERT INTO app.products(sku,name,base_unit_code)
        SELECT 'LOAD-'||lpad(i::text,4,'0'),'Load bottle '||i,'BOTTLE' FROM generate_series(1,1000) i;
        INSERT INTO app.product_units(product_id,unit_code,units_per_pack,retail_price_mmk,wholesale_price_mmk)
        SELECT id,'BOTTLE',1,40000,35000 FROM app.products WHERE sku LIKE 'LOAD-%';""")
    rows = s.sql("SELECT id,version FROM app.products WHERE sku LIKE 'LOAD-%' ORDER BY sku LIMIT 100")
    products = []
    when = (datetime.now(timezone.utc) - timedelta(hours=1)).isoformat()
    for row in rows.splitlines():
        product, version = row.split('|')
        s.expect('/inventory/manual-stock', dict(request_id=str(uuid.uuid4()), product_id=product,
                 warehouse_id=WAREHOUSE, version=version, unit_code='BOTTLE', quantity='100',
                 unit_cost_mmk='30000', retail_price_mmk='40000', wholesale_price_mmk='35000',
                 received_at=when, expires_on='', reason='Synthetic opening stock'), 201)
        products.append(product)
    s.sql(f"""INSERT INTO app.product_images(product_id,content,content_type,content_hash)
        SELECT id,decode('{PHOTO.hex()}','hex'),'image/png','{hashlib.sha256(PHOTO).hexdigest()}'
        FROM app.products WHERE sku LIKE 'LOAD-%' ORDER BY sku LIMIT 100;
        ANALYZE;""")
    for product in products:
        data = order()
        data['items'][0]['product_id'] = product
        data['quote_hash'] = s.expect('/pos/quote', data)['quote_hash']
        s.expect('/pos/checkout', data, 201)
    return products


def client(s, product, user, gate, rounds):
    samples = []

    def hit(name, path, data=None, status=200):
        start = perf_counter()
        try:
            code, body = s.request(path, data, user)
        except (OSError, EOFError):
            code, body = 0, b''
        elapsed = (perf_counter() - start) * 1000
        if code == status:
            try:
                result = body if name == 'image' else json.loads(body)
                if (name == 'image' and result != PHOTO) or not result:
                    code = -1
            except ValueError:
                code = -1
        samples.append((name, elapsed, code if code != status else None))
        if code == status:
            return result

    gate.wait(timeout=30)
    for i in range(rounds):
        hit('catalog', '/products?q=Load&page=1&page_size=20')
        hit('stock', '/inventory?warehouse_id=' + WAREHOUSE + '&q=Load&page=1&page_size=20')
        hit('pos', '/pos/products?warehouse_id=' + WAREHOUSE + '&q=Load')
        hit('image', '/products/' + product + '/image')
        if i % 2 == 0:
            data = order()
            data['items'][0]['product_id'] = product
            quote = hit('quote', '/pos/quote', data)
            if quote:
                data['quote_hash'] = quote['quote_hash']
                hit('checkout', '/pos/checkout', data, 201)
        hit('accounts', '/accounts')
        hit('report', '/reports/sales?period=month&page=1&page_size=25')
    return samples


def monitor(s, stop):
    peaks = [0] * 5
    count = 0
    while not stop.is_set():
        pool = s.sql("""SELECT count(*),count(*) FILTER(WHERE state='active')
            FROM pg_stat_activity WHERE datname=current_database() AND pid<>pg_backend_pid()
            AND backend_type='client backend'""")
        api = sp.check_output(['ps', '-o', '%cpu=,rss=', '-p', str(s.api.pid)], text=True)
        ram = sp.check_output(['docker', 'exec', s.db, 'cat', '/sys/fs/cgroup/memory.current'], text=True)
        sample = [*map(int, pool.split('|')), *map(float, api.split()), int(ram)]
        peaks = list(map(max, peaks, sample))
        count += 1
        stop.wait(.2)
    return count, peaks


def db_cpu(s):
    data = sp.check_output(['docker', 'exec', s.db, 'cat', '/sys/fs/cgroup/cpu.stat'], text=True)
    return int(re.search(r'usage_usec (\d+)', data)[1])


def summarize(samples):
    for key in ['all'] + sorted({n for n, _, _ in samples}):
        values = sorted(t for n, t, _ in samples if key == 'all' or n == key)
        print(key, len(values), *(round(values[math.ceil(len(values)*p/100)-1], 1) for p in (50,95,99)))
    errors = Counter((n, e) for n, _, e in samples if e is not None)
    if errors:
        raise RuntimeError(str(errors))


def main():
    bundle()
    with Stack() as s, ThreadPoolExecutor(max_workers=max(LEVELS)+1) as workers:
        products = seed(s)
        seen = set()
        for page in range(1, 6):
            result = s.expect(f'/inventory?warehouse_id={WAREHOUSE}&q=Load&page={page}&page_size=20')
            if result['total'] != 100 or len(result['stock']) != 20:
                raise RuntimeError('inventory page size or count mismatch')
            for row in result['stock']:
                if row['unit_cost_mmk'] != '30000.00000000' or row['available_quantity'] != '99.000000':
                    raise RuntimeError('inventory cost or quantity mismatch')
                seen.add(row['product_id'])
        if seen != set(products):
            raise RuntimeError('inventory pagination omitted a product')
        print('warmup')
        summarize(client(s, products[0], 0, Barrier(1), 2))
        size = 'SELECT pg_database_size(current_database())'
        print('database bytes', s.sql(size), 'image bytes', len(PHOTO))
        s.sql('SELECT pg_stat_statements_reset()')
        for level in LEVELS:
            stop = Event()
            watcher = workers.submit(monitor, s, stop)
            gate = Barrier(level+1)
            jobs = [workers.submit(client, s, products[i], i, gate, ROUNDS) for i in range(level)]
            try:
                cpu = db_cpu(s)
                start = perf_counter()
                gate.wait(timeout=30)
                samples = [sample for job in jobs for sample in job.result()]
                duration = perf_counter()-start
            finally:
                stop.set()
            usage = (db_cpu(s)-cpu)/1e6/duration
            print('users seconds req/s DB cores samples peaks(pool active api_cpu rss_KiB db_bytes)',
                  level, round(duration,2), round(len(samples)/duration,1), round(usage,2), watcher.result())
            summarize(samples)
        print('DB bytes', s.sql(size), 'SQL calls mean max ms by family')
        print(s.sql("""SELECT CASE
            WHEN query ILIKE '%pos_eligible_stock%' THEN 'POS'
            WHEN query ILIKE '%app.pos_sale(%' THEN 'posting+quote'
            WHEN query ILIKE '%app.inventory_cost(%' THEN 'stock'
            WHEN query ILIKE '%app.profit_sales_events%' THEN 'report'
            WHEN query ILIKE '%app.product_document(%' THEN 'catalog'
            WHEN query ILIKE '%app.product_images%' THEN 'images'
            ELSE 'other' END AS family,
            sum(calls),round((sum(total_exec_time)/sum(calls))::numeric,3),
            round(max(max_exec_time)::numeric,3)
            FROM pg_stat_statements WHERE dbid=(SELECT oid FROM pg_database WHERE datname=current_database())
            GROUP BY 1 ORDER BY sum(total_exec_time) DESC"""))
        count = 100 + 1 + sum(LEVELS)*((ROUNDS+1)//2)
        totals = s.sql("""SELECT (SELECT count(*) FROM app.sales WHERE status='POSTED'),
            (SELECT sum(amount_mmk)::bigint FROM app.account_entries WHERE payment_id IS NOT NULL),
            (SELECT sum(available_quantity)::int FROM app.inventory)""")
        if totals != f'{count}|{count*40000}|{10008-count}':
            raise RuntimeError('sales, payments or stock mismatch')
        print('sales cash stock', totals)
        s.verify()


if __name__ == '__main__':
    main()
