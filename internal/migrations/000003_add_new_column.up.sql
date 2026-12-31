CREATE TABLE users (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(200) NOT NULL
);

ALTER TABLE transactions 
    ADD COLUMN user_id BIGINT REFERENCES users(id),
    DROP COLUMN author;

CREATE INDEX ON transactions (user_id);