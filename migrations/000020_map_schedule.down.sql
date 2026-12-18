DO $$ BEGIN
 IF EXISTS (SELECT FROM camp_map WHERE staff_only) OR EXISTS (SELECT FROM map_activities)
 OR EXISTS (SELECT FROM schedule_details WHERE source_key IS NOT NULL OR camp_day=0 OR open_end)
 THEN RAISE EXCEPTION 'Review protected maps and imported schedule before rollback'; END IF;
END $$;
DROP TABLE map_activities;
ALTER TABLE camp_map DROP COLUMN title, DROP COLUMN location, DROP COLUMN description, DROP COLUMN staff_only, DROP COLUMN sort_order;
ALTER TABLE schedule_details DROP COLUMN source_key, DROP COLUMN open_end, DROP COLUMN target_end, DROP COLUMN support;
