INSERT INTO users (user_name, password_hash) 
    VALUES ('Admin', '$2a$10$fDB0GRpThUJp7TCniWuiKukry53TqhjSyAvCHGk9kOTA3JZKiU9Mq') -- Admin Password for local deployment: sudoRM-rf
    ON CONFLICT DO NOTHING;

INSERT INTO topics (name, description, created_by) VALUES 
    ('Italian', 'Pizza, Pasta and everything in between', 1),
    ('Indian', 'North to South, Spice is life', 1),
    ('Mexican', 'I love Taco Tuesdays', 1)
    ON CONFLICT DO NOTHING;

INSERT INTO posts (topic_id, created_by, restaurant_name, rating, review) VALUES
    (1, 1, 'The Spread', 5, 'They have a delicous spicy garlicky arrabiata pasta which just hits the spot.'),
    (1, 1, 'Io Italian Osterio', 5, 'nice arrabiata pasta but expensive'),
    (3, 1, 'Cafe Iguana', 4, 'awesome Mexican best ever , super cute expensive')
    ON CONFLICT DO NOTHING;

INSERT INTO comments(post_id, created_by, content) VALUES
    (1, 1, 'Prices are exteremely reasonable at around $7 for the arrabiata (after tax) and around $8-9 for the burrata pasta.'),
    (1, 1, 'They do have a tendency to undercook the pasta so its always good to ask them to overcook is (2-3x overcooked).')
    ON CONFLICT DO NOTHING;