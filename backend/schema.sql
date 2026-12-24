DROP TABLE IF EXISTS comments;
DROP TABLE IF EXISTS posts;
DROP TABLE IF EXISTS topics;
DROP TABLE IF EXISTS users;

CREATE TABLE users (
    user_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_name varchar(80) NOT NULL,
    password_hash TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX user_name_lower_unique on users (LOWER(user_name));

CREATE TABLE topics (
    topic_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name varchar(80) NOT NULL, -- Keep in sync with MaxTopicNameLength in models/topic.go
    description varchar(1000) NOT NULL DEFAULT '', -- Keep in sync with MaxTopicDescriptionLength in models/topic.go
    created_by BIGINT NOT NULL REFERENCES users(user_id)
);

CREATE UNIQUE INDEX topics_name_lower_unique ON topics (LOWER(name));

CREATE TABLE posts (
    post_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    topic_id BIGINT NOT NULL REFERENCES topics(topic_id) ON DELETE RESTRICT,
    created_by BIGINT NOT NULL REFERENCES users(user_id),
    restaurant_name varchar(100) NOT NULL, -- Keep in sync with MaxPostNameLength in models/post.go
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    rating SMALLINT NOT NULL CHECK (rating BETWEEN 1 AND 5),
    review varchar(10_000) NOT NULL DEFAULT '', -- Keep in sync with MaxPostReviewLength in models/post.go
    area varchar(80) NOT NULL DEFAULT '', -- Keep in sync with MaxPostAreaLength in models/post.go
    maps_link varchar(500) NOT NULL DEFAULT '', -- Keep in sync with MaxPostLinkLength in models/post.go
    menu_link varchar(500) NOT NULL DEFAULT '', -- same as above
    updated_at TIMESTAMPTZ
);

CREATE INDEX posts_topic_id_idx ON posts (topic_id);

CREATE TABLE comments (
    comment_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    post_id BIGINT NOT NULL REFERENCES posts(post_id) ON DELETE CASCADE,
    created_by BIGINT NOT NULL REFERENCES users(user_id),
    content varchar(2000) NOT NULL, -- Keep in sync with MaxCommentLength in models/comment.go
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ
);

CREATE INDEX comments_post_id_idx ON comments (post_id);