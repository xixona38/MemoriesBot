ALTER TABLE users
ADD COLUMN created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
ADD COLUMN next_prompt_at TIMESTAMPTZ NOT NULL DEFAULT now() + INTERVAL '24 hours';

CREATE INDEX idx_users_next_prompt_at
ON users(next_prompt_at);