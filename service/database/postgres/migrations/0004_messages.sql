-- 0004_messages.sql
-- Messages of private chats and groups.

CREATE TABLE messages (
    id              TEXT PRIMARY KEY DEFAULT gen_random_uuid()::text,
    position        BIGINT GENERATED ALWAYS AS IDENTITY UNIQUE, -- 1, 2, 3... gives the order
    conversation_id TEXT NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
    sender_id       TEXT NOT NULL REFERENCES users(id),
    text            TEXT,
    reply_to        TEXT REFERENCES messages(id) ON DELETE SET NULL,
    forwarded       BOOLEAN NOT NULL DEFAULT false,
    sent_at         TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Makes it fast to find the last messages of a conversation
CREATE INDEX messages_by_conversation ON messages (conversation_id, position);
