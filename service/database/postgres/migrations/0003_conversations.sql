-- 0003_conversations.sql
-- Private chats and groups, and who is in them.

CREATE TABLE conversations (
    id         TEXT PRIMARY KEY DEFAULT gen_random_uuid()::text,
    type       TEXT NOT NULL CHECK (type IN ('private', 'group')),
    name       TEXT,        -- only for groups
    pair       TEXT UNIQUE, -- only for private chats: the IDs of the two users
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE members (
    conversation_id TEXT NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
    user_id         TEXT NOT NULL REFERENCES users(id),
    received_up_to  BIGINT NOT NULL DEFAULT 0,
    read_up_to      BIGINT NOT NULL DEFAULT 0,
    PRIMARY KEY (conversation_id, user_id)
);
