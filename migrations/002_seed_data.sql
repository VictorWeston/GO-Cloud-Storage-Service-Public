-- Insert a test user (password: "password123")
-- Password hash generated with bcrypt cost 10
INSERT INTO cloudusers (username, email, password_hash) VALUES 
('testuser', 'test@example.com', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy');

-- Note: In production, users should be created through the API
-- This is for testing purposes only
