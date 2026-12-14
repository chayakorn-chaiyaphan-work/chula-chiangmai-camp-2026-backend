CREATE TABLE special_activities (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), owner_id uuid NOT NULL REFERENCES users(id),
 content jsonb NOT NULL, opened_at timestamptz, closes_at timestamptz, deleted_at timestamptz
);
CREATE TABLE submissions (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), activity_id uuid NOT NULL REFERENCES special_activities(id),
 group_id uuid NOT NULL REFERENCES groups(id), author uuid NOT NULL REFERENCES users(id),
 answer text NOT NULL, status text DEFAULT 'pending' NOT NULL, reason text,
 retry boolean NOT NULL DEFAULT false, created_at timestamptz DEFAULT now(), reviewed_at timestamptz,
 award uuid UNIQUE REFERENCES score_events(id)
);
CREATE UNIQUE INDEX one_active_submission ON submissions(activity_id,group_id) WHERE NOT retry;
CREATE TABLE evidence_images(id uuid PRIMARY KEY DEFAULT gen_random_uuid(), submission_id uuid REFERENCES submissions(id), mime text NOT NULL, content bytea NOT NULL);
