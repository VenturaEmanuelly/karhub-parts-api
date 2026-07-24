CREATE TABLE IF NOT EXISTS parts (
    id UUID PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    category VARCHAR(100) NOT NULL,
    current_stock INT NOT NULL,
    minimum_stock INT NOT NULL,
    average_daily_sales INT NOT NULL,
    lead_time_days INT NOT NULL,
    unit_cost NUMERIC(10, 2) NOT NULL,
    criticality_level INT NOT NULL
);