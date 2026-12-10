CREATE TABLE users (
     id BIGINT PRIMARY KEY,
     name TEXT NOT NULL,
     timezone TEXT
);

CREATE TABLE memories (
     id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
     user_id BIGINT NOT NULL REFERENCES users(id),
     description TEXT,
     photo_file_id TEXT,
     created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
     memory_date DATE NOT NULL,

     CHECK (
          photo_file_id IS NOT NULL 
          OR COALESCE(description, '') ~ '[^[:space:]]'
     ),

     UNIQUE (user_id, memory_date)
);