CREATE TABLE schedule_details(activity_id uuid PRIMARY KEY REFERENCES activities(id) ON DELETE CASCADE,camp_day int NOT NULL,departments text[] NOT NULL DEFAULT '{}',notes text NOT NULL DEFAULT '');
