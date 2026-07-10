CREATE TABLE IF NOT EXISTS subscriptions (
    id INT PRIMARY KEY,
    user_id TEXT NOT NULL,
    service_name TEXT NOT NULL,
    price INT NOT NULL,
    start_date TEXT NOT NULL,
    end_date TEXT
);

CREATE INDEX IF NOT EXISTS idx_user_id ON subscriptions (user_id);
CREATE INDEX IF NOT EXISTS idx_service_name ON subscriptions (service_name);
CREATE INDEX IF NOT EXISTS idx_start_date ON subscriptions (start_date);
