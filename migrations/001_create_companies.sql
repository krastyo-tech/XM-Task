CREATE TABLE IF NOT EXISTS companies (
    id                UUID PRIMARY KEY,
    name              VARCHAR(15) NOT NULL UNIQUE,
    description       VARCHAR(3000) DEFAULT '',
    amount_of_employees INTEGER NOT NULL DEFAULT 0,
    registered        BOOLEAN NOT NULL DEFAULT false,
    type              VARCHAR(50) NOT NULL,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_companies_name ON companies (name);
