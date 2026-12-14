-- Dev-only seed, run by the `seed-dev` service (compose profile "dev") after `migrate`.
-- Runs on every `docker compose --profile dev up`; ON CONFLICT keeps it idempotent.
-- The API reads the current terms as `ORDER BY version DESC LIMIT 1`, so keep
-- versions sortable as text (YYYY-MM-DD).
INSERT INTO terms (version, content)
VALUES ('2026-12-01', 'Điều khoản sử dụng HarmoTrek (bản dev).')
ON CONFLICT (version) DO NOTHING;
