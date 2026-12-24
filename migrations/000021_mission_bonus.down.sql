DROP VIEW mission_scores;
ALTER TABLE submissions DROP COLUMN speed_rank, DROP COLUMN bonus_points;
ALTER TABLE score_events DROP CONSTRAINT score_events_points_check,
 ADD CONSTRAINT score_events_points_check CHECK(points BETWEEN -1000000 AND 1000000 AND points <> 0) NOT VALID;
