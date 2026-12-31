-- migrate:up
CREATE TYPE image_state AS ENUM ('UPLOAD_PENDING', 'CREATED', 'ERROR');

ALTER TABLE image ADD COLUMN state image_state NOT NULL DEFAULT 'UPLOAD_PENDING';

-- migrate:down
