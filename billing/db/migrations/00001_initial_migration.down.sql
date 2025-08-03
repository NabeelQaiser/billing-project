-- Drop tables (bill_items first due to foreign key constraint)
DROP TABLE IF EXISTS bill_items;
DROP TABLE IF EXISTS bills;

-- Drop UUID extension
DROP EXTENSION IF EXISTS "uuid-ossp";