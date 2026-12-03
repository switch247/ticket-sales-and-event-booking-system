DROP TABLE IF EXISTS password_reset_tokens;
DROP TABLE IF EXISTS sessions;
ALTER TABLE users DROP CONSTRAINT IF EXISTS fk_users_organizer_profile;
DROP TABLE IF EXISTS organizer_profiles;
DROP TABLE IF EXISTS users;
