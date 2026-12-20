-- Official PostgreSQL entrypoint runs this only for a new volume.
\getenv migrator MIGRATION_PASSWORD
\getenv runtime RUNTIME_PASSWORD
BEGIN;
CREATE ROLE pwint_owner NOLOGIN;
CREATE ROLE pwint_migrate LOGIN NOINHERIT PASSWORD :'migrator';
CREATE ROLE pwint_api LOGIN PASSWORD :'runtime';
GRANT pwint_owner TO pwint_migrate;
REVOKE ALL ON DATABASE :"DBNAME" FROM PUBLIC;
GRANT CONNECT ON DATABASE :"DBNAME" TO pwint_migrate,pwint_api,pwint_owner;
GRANT CREATE ON DATABASE :"DBNAME" TO pwint_owner;
REVOKE CREATE ON SCHEMA public FROM PUBLIC;
GRANT CREATE ON SCHEMA public TO pwint_owner;
ALTER ROLE pwint_migrate IN DATABASE :"DBNAME" SET role TO pwint_owner;
COMMIT;
