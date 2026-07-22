CREATE TABLE withdrawals (
        id SERIAL PRIMARY KEY,
        user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
        order_num VARCHAR NOT NULL,
        sum FLOAT NOT NULL,
        processed_at TIMESTAMP NOT NULL DEFAULT NOW()
);