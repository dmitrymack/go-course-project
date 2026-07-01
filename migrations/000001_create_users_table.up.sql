CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    login VARCHAR(255) NOT NULL,
    password TEXT NOT NULL
);

CREATE UNIQUE INDEX idx_user_login ON users(login);