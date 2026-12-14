DROP INDEX IF EXISTS activity_checkins_group_activity_idx;

ALTER TABLE activity_checkins
    DROP CONSTRAINT IF EXISTS activity_checkins_activity_user_unique,
    ADD COLUMN participant_id UUID REFERENCES participants(id) ON DELETE CASCADE;

UPDATE activity_checkins ac
SET participant_id = p.id
FROM participants p
WHERE ac.user_id = p.user_id;

DELETE FROM activity_checkins WHERE participant_id IS NULL;

ALTER TABLE activity_checkins
    ALTER COLUMN participant_id SET NOT NULL,
    DROP COLUMN user_id,
    DROP COLUMN group_id,
    ADD CONSTRAINT activity_checkins_activity_participant_unique UNIQUE (activity_id, participant_id);

ALTER TABLE participants DROP COLUMN food_allergies;
