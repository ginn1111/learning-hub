-- Optional after Lab 01. Apply once inside a fresh lab database.
BEGIN;
CREATE SCHEMA study;
SET LOCAL search_path = study;
CREATE TABLE clients (
 id text PRIMARY KEY,
 confidential boolean NOT NULL,
 service_enabled boolean NOT NULL DEFAULT false,
 CHECK (NOT service_enabled OR confidential)
);
CREATE TABLE redirects (
 client_id text REFERENCES clients,
 uri text NOT NULL,
 PRIMARY KEY(client_id,uri)
);
CREATE TABLE users (id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, display_name text NOT NULL);
CREATE TABLE grants (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 client_id text NOT NULL REFERENCES clients,
 owner_id bigint REFERENCES users,
 audience text NOT NULL,
 scopes text[] NOT NULL,
 revoked_at timestamptz
);
CREATE TABLE codes (
 digest bytea PRIMARY KEY CHECK (octet_length(digest)=32),
 grant_id bigint NOT NULL REFERENCES grants,
 redirect_uri text NOT NULL,
 challenge text NOT NULL,
 expires_at timestamptz NOT NULL,
 used_at timestamptz
);
CREATE TABLE families (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 grant_id bigint NOT NULL REFERENCES grants,
 revoked_at timestamptz,
 UNIQUE(id,grant_id)
);
CREATE TABLE tokens (
 digest bytea PRIMARY KEY CHECK (octet_length(digest)=32),
 grant_id bigint NOT NULL REFERENCES grants,
 family_id bigint,
 kind text NOT NULL CHECK(kind IN ('access','refresh')),
 expires_at timestamptz NOT NULL,
 spent_at timestamptz,
 revoked_at timestamptz,
 FOREIGN KEY(family_id,grant_id) REFERENCES families(id,grant_id),
 CHECK(kind <> 'refresh' OR family_id IS NOT NULL)
);
CREATE UNIQUE INDEX one_current_refresh ON tokens(family_id)
 WHERE kind='refresh' AND spent_at IS NULL AND revoked_at IS NULL;
INSERT INTO clients(id,confidential) VALUES ('demo',false);
INSERT INTO redirects VALUES ('demo','http://localhost:8082/callback');
COMMIT;
