INSERT INTO users (user_name) 
    VALUES ('Admin')
    ON CONFLICT DO NOTHING;

INSERT INTO topics (name, created_by) VALUES 
    ('Italian', 1),
    ('Indian', 1),
    ('Mexican', 1)
    ON CONFLICT DO NOTHING;