-- +goose Up
CREATE TABLE "feeds" (
	"id" uuid PRIMARY KEY DEFAULT gen_random_uuid() NOT NULL,
	"created_at" timestamp DEFAULT now() NOT NULL,
	"updated_at" timestamp DEFAULT now() NOT NULL,
	"url" text NOT NULL,
	"user_id" UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	"name" text NOT NULL,
	CONSTRAINT "feeds_url_unique" UNIQUE("url")
);


-- +goose Down
DROP TABLE feeds;