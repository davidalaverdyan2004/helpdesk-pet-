CREATE TABLE users(
    id SERIAL PRIMARY KEY,
    full_name VARCHAR(100) NOT NULL,
    phone_number VARCHAR,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()  
);
