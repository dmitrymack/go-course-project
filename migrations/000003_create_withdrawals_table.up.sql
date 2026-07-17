CREATE TABLE withdrawals (
        id SERIAL PRIMARY KEY,
        user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
        order_id INT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
        sum FLOAT NOT NULL,
        processed_at TIMESTAMP NOT NULL DEFAULT NOW()
);