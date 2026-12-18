ALTER TABLE camp_map
 ADD COLUMN title text NOT NULL DEFAULT 'แผนที่ค่าย' CHECK (btrim(title) <> ''),
 ADD COLUMN location text NOT NULL DEFAULT '',
 ADD COLUMN description text NOT NULL DEFAULT '',
 ADD COLUMN staff_only boolean NOT NULL DEFAULT true,
 ADD COLUMN sort_order integer NOT NULL DEFAULT 0 CHECK (sort_order >= 0);
UPDATE camp_map SET staff_only = (category='activity'),
 title = CASE WHEN category='activity' THEN 'แผนผังกิจกรรม' ELSE 'แผนที่ค่าย' END;
CREATE TABLE map_activities (
 map_id uuid REFERENCES camp_map(version) ON DELETE CASCADE,
 activity_id uuid REFERENCES activities(id) ON DELETE CASCADE,
 PRIMARY KEY(map_id,activity_id)
);
CREATE INDEX map_activities_activity ON map_activities(activity_id);
ALTER TABLE schedule_details ADD COLUMN source_key text UNIQUE,
 ADD COLUMN open_end boolean NOT NULL DEFAULT false,
 ADD COLUMN target_end text NOT NULL DEFAULT '',
 ADD COLUMN support text NOT NULL DEFAULT '';
