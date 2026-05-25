INSERT INTO teams (name, strength)
VALUES
    ('Manchester United', 20),
    ('Liverpool', 20),
    ('Arsenal', 14),
    ('Manchester City', 10)
ON CONFLICT (name)
DO UPDATE SET strength = EXCLUDED.strength;
