CREATE TABLE line_outbox(post uuid PRIMARY KEY REFERENCES camp_posts(id), recipients text[] NOT NULL, message text NOT NULL, attempts int NOT NULL DEFAULT 0, due timestamptz DEFAULT now());
