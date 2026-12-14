ALTER TABLE participants
    ADD COLUMN food_allergies TEXT NOT NULL DEFAULT '';

ALTER TABLE activity_checkins
    ADD COLUMN user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    ADD COLUMN group_id UUID REFERENCES groups(id) ON DELETE SET NULL;

UPDATE activity_checkins ac
SET user_id = p.user_id,
    group_id = gm.group_id
FROM participants p
LEFT JOIN group_members gm ON gm.user_id = p.user_id
WHERE ac.participant_id = p.id;

ALTER TABLE activity_checkins
    ALTER COLUMN user_id SET NOT NULL,
    DROP COLUMN participant_id,
    ADD CONSTRAINT activity_checkins_activity_user_unique UNIQUE (activity_id, user_id);

CREATE INDEX activity_checkins_group_activity_idx
    ON activity_checkins(group_id, activity_id, checked_in_at DESC);
