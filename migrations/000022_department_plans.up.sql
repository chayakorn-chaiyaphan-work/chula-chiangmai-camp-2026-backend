ALTER TABLE schedule_details ADD COLUMN department_plans jsonb NOT NULL DEFAULT '{}'
 CHECK (jsonb_typeof(department_plans) = 'object');
