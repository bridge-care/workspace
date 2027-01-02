\set ON_ERROR_STOP on
\set VERBOSITY terse
SET log_error_verbosity = 'terse';
SET log_statement = 'none';
SET log_min_error_statement = 'panic';
SET log_min_duration_statement = -1;
SET log_min_duration_sample = -1;
SET log_transaction_sample_rate = 0;
SET password_encryption = 'scram-sha-256';

\getenv identity IDENTITY_DB_PASSWORD
\getenv booking BOOKING_DB_PASSWORD
\getenv consultation CONSULTATION_DB_PASSWORD
\getenv ambulance AMBULANCE_DB_PASSWORD
\getenv payment PAYMENT_DB_PASSWORD
\getenv notification NOTIFICATION_DB_PASSWORD
\getenv reporting REPORTING_DB_PASSWORD

CREATE TEMP TABLE service_roles (
    name name PRIMARY KEY,
    password text NOT NULL
);
INSERT INTO service_roles VALUES
    ('identity', :'identity'), ('booking', :'booking'), ('consultation', :'consultation'),
    ('ambulance', :'ambulance'), ('payment', :'payment'), ('notification', :'notification'), ('reporting', :'reporting');

DO $$
BEGIN
    IF EXISTS (SELECT FROM service_roles WHERE password !~ '^[A-Za-z0-9._~-]+$') THEN
        RAISE EXCEPTION 'Kata sandi database layanan kosong atau memuat karakter yang tidak diizinkan';
    END IF;
    IF current_user <> 'bridgecare_admin' OR current_database() <> 'postgres' THEN
        RAISE EXCEPTION 'Gunakan PostgreSQL khusus Compose sebagai bridgecare_admin pada database postgres';
    END IF;
    IF EXISTS (
        SELECT FROM pg_database d LEFT JOIN service_roles s ON d.datname = s.name
        WHERE s.name IS NULL AND d.datname NOT IN ('postgres', 'template0', 'template1', 'template_postgis')
    ) THEN
        RAISE EXCEPTION 'Klaster Compose memuat database di luar daftar layanan';
    END IF;
    IF EXISTS (
        SELECT FROM service_roles s JOIN pg_roles r ON r.rolname = s.name
        WHERE r.rolsuper OR r.rolcreatedb OR r.rolcreaterole OR r.rolreplication OR r.rolbypassrls OR NOT r.rolcanlogin
           OR EXISTS (SELECT FROM pg_auth_members m WHERE m.member = r.oid OR m.roleid = r.oid)
    ) OR EXISTS (
        SELECT FROM service_roles s JOIN pg_database d ON d.datname = s.name
        WHERE pg_get_userbyid(d.datdba) <> s.name
    ) THEN
        RAISE EXCEPTION 'Pemilik database atau hak peran layanan tidak sesuai';
    END IF;
END
$$;

SELECT format('REVOKE CONNECT ON DATABASE %I FROM PUBLIC', datname) FROM pg_database
\gexec
SELECT format('CREATE ROLE %I LOGIN PASSWORD %L', s.name, s.password)
FROM service_roles s LEFT JOIN pg_roles r ON r.rolname = s.name WHERE r.oid IS NULL
\gexec
SELECT format('CREATE DATABASE %I OWNER %I TEMPLATE template0', s.name, s.name)
FROM service_roles s LEFT JOIN pg_database d ON d.datname = s.name WHERE d.oid IS NULL
\gexec
SELECT format('REVOKE CONNECT ON DATABASE %I FROM PUBLIC', name) FROM service_roles
\gexec
SELECT format('REVOKE CONNECT ON DATABASE %I FROM %I', d.datname, s.name)
FROM pg_database d CROSS JOIN service_roles s WHERE d.datname <> s.name
\gexec
DROP TABLE service_roles;

\connect identity
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
\connect booking
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS btree_gist;
\connect consultation
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
\connect ambulance
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS postgis;
\connect payment
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
