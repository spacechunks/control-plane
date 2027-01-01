-- migrate:up
ALTER TYPE image_state ADD VALUE 'DELETING';

-- migrate:down
