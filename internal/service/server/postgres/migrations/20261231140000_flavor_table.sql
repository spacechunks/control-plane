-- migrate:up
CREATE TYPE flavor_arch AS ENUM ('AMD64', 'ARM64');

CREATE TABLE flavor (
    id UUID PRIMARY KEY,
    name VARCHAR(256) NOT NULL DEFAULT '',
    description TEXT,
    memory VARCHAR(64) NOT NULL,
    cpu REAL NOT NULL,
    arch flavor_arch NOT NULL,
    supervisor_image VARCHAR(512) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- migrate:down
