-- Initialize database with extensions and basic setup
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Create indexes for better performance
-- These will be created by GORM migrations, but having them here ensures they exist
-- even if migrations haven't run yet

-- Note: Actual table creation will be handled by GORM migrations
-- This file is for database initialization that needs to happen before the application starts