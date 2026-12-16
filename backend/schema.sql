DROP TABLE IF EXISTS posts;
DROP TABLE IF EXISTS topics;
DROP TABLE IF EXISTS users;

CREATE TABLE users (
    user_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_name varchar(80) NOT NULL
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
    restaurant_name varchar(100) NOT NULL,
    review varchar(10_000) NOT NULL DEFAULT '' -- Keep in sync with MaxPostReviewLength in models/post.go
);