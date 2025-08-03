-- Add currency column to bills table
ALTER TABLE bills ADD COLUMN currency VARCHAR(10) NOT NULL DEFAULT 'USD';