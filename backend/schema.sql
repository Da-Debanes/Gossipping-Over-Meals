DROP TABLE IF EXISTS topics;
DROP TABLE IF EXISTS users;

CREATE TABLE users (
    user_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_name varchar(80) NOT NULL
);

CREATE UNIQUE INDEX user_name_lower_unique on users (LOWER(user_name));

CREATE TABLE topics (
    topic_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name varchar(80) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    created_by BIGINT NOT NULL REFERENCES users(user_id)
);

CREATE UNIQUE INDEX topics_name_lower_unique ON topics (LOWER(name));
