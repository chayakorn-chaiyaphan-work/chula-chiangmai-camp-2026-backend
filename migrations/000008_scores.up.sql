CREATE TABLE score_sources(event_id uuid PRIMARY KEY REFERENCES score_events(id), batch_id uuid, source text NOT NULL);
