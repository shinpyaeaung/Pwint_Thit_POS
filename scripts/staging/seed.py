"""One-time initialization of the empty Phase 1 lab only."""
from local import check, compose, require, ROOT

check()
args = ('exec','-T','-u','postgres','postgres','psql','-XAtq','-v','ON_ERROR_STOP=1',
        '-U','pwint_migrate','-d','pwint_staging')
require(compose(*args, data="""SELECT current_database(),current_user,
    (SELECT count(*) FROM public.schema_migrations),count(*) FROM app.users;""")
        == 'pwint_staging|pwint_owner|55|0', 'Expected empty staging users and 55 migrations')
compose(*args, data='BEGIN;\n'+(ROOT/'database/tests/fixture.sql').read_text()+"""
INSERT INTO app.product_units(product_id,unit_code,units_per_pack,retail_price_mmk,wholesale_price_mmk)
VALUES ('00000000-0000-0000-0000-000000000020','BOTTLE',1,40000,35000);
UPDATE app.batches SET finalized_at=now();
UPDATE app.users
SET email=CASE username
    WHEN 'owner' THEN 'shinpyaung4@gmail.com'
    ELSE username||'@example.invalid'
END
WHERE username IN ('owner','staff');
COMMIT;""")
print('PASS synthetic owner, restricted staff and stock fixture')
