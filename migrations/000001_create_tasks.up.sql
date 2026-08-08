CREATE TABLE IF NOT EXISTS tasks (
                                     id         BIGSERIAL    PRIMARY KEY,
                                     title      TEXT         NOT NULL,
                                     done       BOOLEAN      NOT NULL DEFAULT FALSE,
                                     created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
    );

-- makes ORDER BY created_at DESC fast
-- without this, Postgres scans every row for every list query
CREATE INDEX IF NOT EXISTS idx_tasks_created_at ON tasks(created_at DESC);