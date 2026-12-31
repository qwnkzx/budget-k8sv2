ALTER TABLE transactions
    DROP COLUMN user_id,
    ADD COLUMN author VARCHAR(200);
DROP TABLE users;