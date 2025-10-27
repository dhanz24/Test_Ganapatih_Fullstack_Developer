-- schema sql inisialisasi database newsfeed

-- delete table if exists (for clean resetup)
DROP TABLE IF EXISTS "user_sessions";
DROP TABLE IF EXISTS "follows";
DROP TABLE IF EXISTS "posts";
DROP TABLE IF EXISTS "users";

-- table Users
CREATE TABLE "users" (
    "id" SERIAL PRIMARY KEY,
    "username" VARCHAR(50) UNIQUE NOT NULL,
    "password_hash" VARCHAR(255) NOT NULL,
    "created_at" TIMESTAMPTZ DEFAULT NOW(),
    CONSTRAINT "uni_users_username" UNIQUE ("username")
);

-- Table Posts
CREATE TABLE "posts" (
    "id" SERIAL PRIMARY KEY,
    "user_id" INT NOT NULL REFERENCES "users"("id") ON DELETE CASCADE,
    "content" VARCHAR(200) NOT NULL,
    "created_at" TIMESTAMPTZ DEFAULT NOW()
);

-- Table Follows
CREATE TABLE "follows" (
    "follower_id" INT NOT NULL REFERENCES "users"("id") ON DELETE CASCADE,
    "followee_id" INT NOT NULL REFERENCES "users"("id") ON DELETE CASCADE,
    "created_at" TIMESTAMPTZ DEFAULT NOW(),
    PRIMARY KEY ("follower_id", "followee_id")
);

-- add constraint to prevent user from following themselves
ALTER TABLE "follows"
ADD CONSTRAINT "check_follower_not_followee"
CHECK ("follower_id" != "followee_id");

-- 4. Table UserSessions
CREATE TABLE "user_sessions" (
    "id" SERIAL PRIMARY KEY,
    "user_id" INT NOT NULL REFERENCES "users"("id") ON DELETE CASCADE,
    "refresh_token" TEXT UNIQUE NOT NULL,
    "expires_at" TIMESTAMPTZ NOT NULL,
    "created_at" TIMESTAMPTZ DEFAULT NOW(),
    CONSTRAINT "uni_user_sessions_refresh_token" UNIQUE ("refresh_token")
);

-- index for optimization user id on posts table for faster retrieval of posts by user
CREATE INDEX "idx_posts_user_id" ON "posts" ("user_id");

-- Index in follows table for optimization folloewer_id for faster retrieval of followers
CREATE INDEX "idx_follows_followee_id" ON "follows" ("followee_id");