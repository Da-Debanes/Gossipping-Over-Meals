INSERT INTO users (user_name) 
    VALUES ('Admin')
    ON CONFLICT DO NOTHING;

INSERT INTO topics (name, description, created_by) VALUES 
    ('Italian', 'Pizza, Pasta and everything in between', 1),
    ('Indian', 'North to South, Spice is life', 1),
    ('Mexican', 'I love Taco Tuesdays', 1)
    ON CONFLICT DO NOTHING;

INSERT INTO posts (topic_id, created_by, restaurant_name, review) VALUES
    (1, 1, 'The Spread', 'They have a delicous spicy garlicky arrabiata pasta which just hits the spot. Though they have a tendency to undercook the pasta so its always good to ask them to overcook is (2-3x overcooked). They also sell a spaghetti burratina which is a tomato based pasta with burrata and it tastes really fresh and good too though its not avaiulable all the time.')
    ON CONFLICT DO NOTHING;