CREATE TABLE IF NOT EXISTS "todos" (
    "id" uuid primary key,
    "title" varchar(255) NOT NULL,
    "description" text,
    "completed" boolean DEFAULT FALSE,
    "created_at" timestamptz DEFAULT now() NOT NULL,
    "updated_at" timestamptz DEFAULT now() NOT NULL
);

CREATE INDEX IF NOT EXISTS "completed_idx" ON "todos" ("completed");