ALTER TABLE mailboxes
    ADD COLUMN IF NOT EXISTS notify boolean NOT NULL DEFAULT true;

ALTER TABLE users
    ADD COLUMN IF NOT EXISTS push_previews boolean NOT NULL DEFAULT true;
