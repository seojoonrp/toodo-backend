ALTER TABLE users 
ADD CONSTRAINT check_provider_type 
CHECK (provider IN ('GOOGLE', 'APPLE', 'KAKAO', 'TEST'));