CREATE TYPE "user_type" AS ENUM('normal', 'guest');

CREATE TABLE IF NOT EXISTS "users" (
	"id" uuid primary key,
	"name" varchar(255) NOT NULL,
	"email" varchar(255) NOT NULL UNIQUE,
	"password" text NOT NULL,
	"type" "user_type" DEFAULT 'normal'::"user_type" NOT NULL,
	"created_at" timestamptz DEFAULT now() NOT NULL
);

CREATE INDEX IF NOT EXISTS "type_idx" ON "users" ("type");