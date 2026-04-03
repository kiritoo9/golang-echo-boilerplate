-- Add composite index for email and is_active (optimizes queries filtering by both)
CREATE INDEX IF NOT EXISTS idx_users_email_active ON users(email, is_active);

-- Add index for deleted_at to optimize soft delete queries
CREATE INDEX IF NOT EXISTS idx_users_deleted_at ON users(deleted_at) WHERE deleted_at IS NOT NULL;

-- Add index for created_at to support time-based queries and sorting
CREATE INDEX IF NOT EXISTS idx_users_created_at ON users(created_at DESC);

-- Add index for role to support filtering by role
CREATE INDEX IF NOT EXISTS idx_users_role ON users(role);

-- Add partial index for active users only (optimizes queries that only need active users)
CREATE INDEX IF NOT EXISTS idx_users_active ON users(id, email, full_name) WHERE is_active = true;