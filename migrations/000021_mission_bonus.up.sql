-- A single reversible award includes up to 10% on a 1,000,000 point mission.
ALTER TABLE score_events DROP CONSTRAINT score_events_points_check,
 ADD CONSTRAINT score_events_points_check CHECK(points BETWEEN -1100000 AND 1100000 AND points <> 0);
ALTER TABLE submissions ADD COLUMN speed_rank smallint CHECK(speed_rank BETWEEN 1 AND 3),
 ADD COLUMN bonus_points integer NOT NULL DEFAULT 0 CHECK(bonus_points BETWEEN 0 AND 100000);

-- Pending reviews must not displace a bonus that has already been awarded.
CREATE VIEW mission_scores WITH (security_invoker=true) AS
SELECT s.id, s.status='pending' AND earlier.approved<3 AND earlier.waiting AS waiting,
 CASE WHEN s.status='approved' THEN s.speed_rank
 WHEN s.status='pending' AND earlier.approved<3 AND NOT earlier.waiting THEN earlier.approved+1 END AS speed_rank,
 CASE WHEN s.status='approved' THEN s.bonus_points
 WHEN s.status='pending' AND NOT earlier.waiting THEN
   ((a.content->>'points')::int * CASE earlier.approved WHEN 0 THEN 10 WHEN 1 THEN 5 WHEN 2 THEN 3 ELSE 0 END + 50)/100
 ELSE 0 END AS bonus_points,
 e.points AS awarded_points
FROM submissions s JOIN special_activities a ON a.id=s.activity_id
LEFT JOIN score_events e ON e.id=s.award
CROSS JOIN LATERAL (
 SELECT count(*) FILTER (WHERE prev.status='approved') AS approved,
        coalesce(bool_or(prev.status='pending'),false) AS waiting
 FROM submissions prev WHERE s.status='pending' AND prev.activity_id=s.activity_id
 AND (prev.created_at,prev.id)<(s.created_at,s.id)
) earlier;
REVOKE ALL ON mission_scores FROM PUBLIC;
