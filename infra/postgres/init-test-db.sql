-- Provision an isolated test user and database on the local PostgreSQL instance
-- so `go test ./tests/integration/...` never touches the dev/demo `ticketflow` DB.
DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'postgres') THEN
    CREATE ROLE postgres WITH LOGIN SUPERUSER PASSWORD 'postgres';
  END IF;
END
$$;

SELECT 'CREATE DATABASE ticketflow_test_db OWNER postgres'
WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'ticketflow_test_db')\gexec
