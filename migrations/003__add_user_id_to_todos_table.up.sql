ALTER TABLE "todos" ADD COLUMN "user_id" uuid NOT NULL;

CREATE INDEX IF NOT EXISTS "user_id_idx" ON "todos"("user_id");

ALTER TABLE "todos" ADD CONSTRAINT "fk_todos_user" FOREIGN KEY ("user_id") REFERENCES "users"("id") ON DELETE CASCADE;