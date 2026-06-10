-- Create stocks table if it doesn't exist.
CREATE TABLE IF NOT EXISTS stocks (

    -- Unique stock identifier.
    stockid SERIAL PRIMARY KEY,

    -- Stock name.
    name VARCHAR(100) NOT NULL,

    -- Stock price.
    price BIGINT NOT NULL,

    -- Company name.
    company VARCHAR(100) NOT NULL
);