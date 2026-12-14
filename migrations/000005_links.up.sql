CREATE TABLE link_attempts (account uuid REFERENCES users(id), ip text NOT NULL, attempted_at timestamptz DEFAULT now());
CREATE INDEX link_attempts_time ON link_attempts(attempted_at);
