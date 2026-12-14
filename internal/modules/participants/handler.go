package participants

import (
	"context"
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v3"

	store "github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/database/sqlc"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/middleware"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/models"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
)

type participantStore interface {
	UpsertParticipant(ctx context.Context, arg store.UpsertParticipantParams) (store.Participant, error)
}

type Handler struct{ store participantStore }

func NewHandler(store participantStore) *Handler { return &Handler{store: store} }

type registerRequest struct {
	FirstName             string `json:"firstName"`
	LastName              string `json:"lastName"`
	Nickname              string `json:"nickname"`
	Phone                 string `json:"phone"`
	Faculty               string `json:"faculty"`
	AcademicYear          int32  `json:"academicYear"`
	DietaryRequirements   string `json:"dietaryRequirements"`
	FoodAllergies         string `json:"foodAllergies"`
	MedicalNotes          string `json:"medicalNotes"`
	EmergencyContactName  string `json:"emergencyContactName"`
	EmergencyContactPhone string `json:"emergencyContactPhone"`
}

func (h *Handler) Register(c fiber.Ctx) error {
	principal, _ := middleware.PrincipalFrom(c)
	if principal.Role != models.RoleParticipant {
		return response.Forbidden("only participants can register")
	}
	var request registerRequest
	if err := response.DecodeJSON(c, &request); err != nil {
		return err
	}
	request.normalize()
	if fields := request.validate(); len(fields) > 0 {
		return response.Validation(fields)
	}
	participant, err := h.store.UpsertParticipant(c.Context(), store.UpsertParticipantParams{
		UserID: principal.UserID, FirstName: request.FirstName, LastName: request.LastName,
		Nickname: request.Nickname, Phone: request.Phone, Faculty: request.Faculty,
		AcademicYear: request.AcademicYear, DietaryRequirements: request.DietaryRequirements,
		FoodAllergies: request.FoodAllergies, MedicalNotes: request.MedicalNotes, EmergencyContactName: request.EmergencyContactName,
		EmergencyContactPhone: request.EmergencyContactPhone,
	})
	if err != nil {
		return response.Internal(fmt.Errorf("save participant registration: %w", err))
	}
	return response.JSON(c, fiber.StatusOK, participant)
}

func (r *registerRequest) normalize() {
	r.FirstName = strings.TrimSpace(r.FirstName)
	r.LastName = strings.TrimSpace(r.LastName)
	r.Nickname = strings.TrimSpace(r.Nickname)
	r.Phone = strings.TrimSpace(r.Phone)
	r.Faculty = strings.TrimSpace(r.Faculty)
	r.DietaryRequirements = strings.TrimSpace(r.DietaryRequirements)
	r.FoodAllergies = strings.TrimSpace(r.FoodAllergies)
	r.MedicalNotes = strings.TrimSpace(r.MedicalNotes)
	r.EmergencyContactName = strings.TrimSpace(r.EmergencyContactName)
	r.EmergencyContactPhone = strings.TrimSpace(r.EmergencyContactPhone)
}

func (r registerRequest) validate() fiber.Map {
	fields := fiber.Map{}
	required := map[string]string{
		"firstName": r.FirstName, "lastName": r.LastName, "nickname": r.Nickname,
		"phone": r.Phone, "faculty": r.Faculty, "emergencyContactName": r.EmergencyContactName,
		"emergencyContactPhone": r.EmergencyContactPhone,
	}
	for name, value := range required {
		if value == "" {
			fields[name] = "is required"
		} else if len([]rune(value)) > 255 {
			fields[name] = "must be at most 255 characters"
		}
	}
	if r.AcademicYear < 1 || r.AcademicYear > 10 {
		fields["academicYear"] = "must be between 1 and 10"
	}
	if len([]rune(r.DietaryRequirements)) > 1000 {
		fields["dietaryRequirements"] = "must be at most 1000 characters"
	}
	if len([]rune(r.FoodAllergies)) > 1000 {
		fields["foodAllergies"] = "must be at most 1000 characters"
	}
	if len([]rune(r.MedicalNotes)) > 2000 {
		fields["medicalNotes"] = "must be at most 2000 characters"
	}
	return fields
}
