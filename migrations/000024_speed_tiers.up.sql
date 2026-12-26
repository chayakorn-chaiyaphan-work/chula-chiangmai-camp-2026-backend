ALTER TABLE submissions DROP CONSTRAINT submissions_speed_rank_check,
 ADD CONSTRAINT submissions_speed_rank_check CHECK(speed_rank BETWEEN 1 AND 10);

CREATE OR REPLACE VIEW mission_scores WITH (security_invoker=true) AS
SELECT s.id, s.status='pending' AND earlier.approved < 10 AND earlier.waiting AS waiting,
 CASE WHEN s.status='approved' THEN s.speed_rank
 WHEN s.status='pending' AND earlier.approved < 10 AND NOT earlier.waiting THEN earlier.approved+1 END AS speed_rank,
 CASE WHEN s.status='approved' THEN s.bonus_points
 WHEN s.status='pending' AND NOT earlier.waiting THEN
   ((a.content->>'points')::int * CASE
     WHEN earlier.approved < 3 THEN 10
     WHEN earlier.approved < 6 THEN 8
     WHEN earlier.approved < 10 THEN 5
     ELSE 0 END + 50)/100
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
