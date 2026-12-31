-- migrate:up
ALTER TABLE minigame_server ADD COLUMN flavor_id UUID NOT NULL REFERENCES flavor(id);

-- migrate:down
