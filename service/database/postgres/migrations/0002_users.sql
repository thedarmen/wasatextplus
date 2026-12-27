-- 0002_users.sql
-- People who can log in.

CREATE TABLE users (
    id   TEXT PRIMARY KEY DEFAULT gen_random_uuid()::text,
    name TEXT NOT NULL UNIQUE
);
