DROP INDEX IF EXISTS idx_users_next_prompt_at;

ALTER TABLE users
DROP COLUMN next_prompt_at,
DROP COLUMN created_at;