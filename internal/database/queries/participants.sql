-- name: UpsertParticipant :one
INSERT INTO participants (
    user_id, first_name, last_name, nickname, phone, faculty, academic_year,
    dietary_requirements, food_allergies, medical_notes, emergency_contact_name,
    emergency_contact_phone, registration_status
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, 'registered')
ON CONFLICT (user_id) DO UPDATE SET
    first_name = EXCLUDED.first_name,
    last_name = EXCLUDED.last_name,
    nickname = EXCLUDED.nickname,
    phone = EXCLUDED.phone,
    faculty = EXCLUDED.faculty,
    academic_year = EXCLUDED.academic_year,
    dietary_requirements = EXCLUDED.dietary_requirements,
    food_allergies = EXCLUDED.food_allergies,
    medical_notes = EXCLUDED.medical_notes,
    emergency_contact_name = EXCLUDED.emergency_contact_name,
    emergency_contact_phone = EXCLUDED.emergency_contact_phone,
    registration_status = 'registered'
RETURNING *;

-- name: GetParticipantByUserID :one
SELECT * FROM participants WHERE user_id = $1;
