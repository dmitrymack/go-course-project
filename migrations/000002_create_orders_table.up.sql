CREATE TABLE orders (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id),
    number TEXT NOT NULL,
    accrual FLOAT,
    status VARCHAR(32) NOT NULL DEFAULT 'NEW',
    uploaded_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_order_number ON orders(number);