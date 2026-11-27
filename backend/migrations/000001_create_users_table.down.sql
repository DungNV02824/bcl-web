DROP TRIGGER IF EXISTS trg_users_set_updated_at ON users;
DROP INDEX IF EXISTS idx_users_created_at;
DROP TABLE IF EXISTS users;
DROP FUNCTION IF EXISTS set_updated_at();
