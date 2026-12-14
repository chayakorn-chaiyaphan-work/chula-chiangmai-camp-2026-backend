package profiles

import (
	"encoding/json"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	store "github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/database/sqlc"
)

type UserView struct {
	ID          uuid.UUID `json:"id"`
	DisplayName string    `json:"displayName"`
	PictureURL  string    `json:"pictureUrl"`
	Role        string    `json:"role"`
}

type ProfileView struct {
	FirstName             string          `json:"firstName"`
	LastName              string          `json:"lastName"`
	Nickname              string          `json:"nickname"`
	ContactChannels       json.RawMessage `json:"contactChannels"`
	Faculty               string          `json:"faculty"`
	AcademicYear          *int32          `json:"academicYear"`
	DietaryRequirements   string          `json:"dietaryRequirements"`
	FoodAllergies         string          `json:"foodAllergies"`
	MedicalNotes          string          `json:"medicalNotes"`
	EmergencyContactName  string          `json:"emergencyContactName"`
	EmergencyContactPhone string          `json:"emergencyContactPhone"`
	Religion              string          `json:"religion"`
	OtherInformation      string          `json:"otherInformation"`
	RegistrationStatus    string          `json:"registrationStatus"`
}

type GroupView struct {
	ID         uuid.UUID `json:"id"`
	Code       string    `json:"code"`
	Name       string    `json:"name"`
	MemberType string    `json:"memberType"`
}

type PersonSummary struct {
	User     UserView   `json:"user"`
	Nickname string     `json:"nickname"`
	Group    *GroupView `json:"group"`
}

type PersonView struct {
	User    UserView    `json:"user"`
	Profile ProfileView `json:"profile"`
	Group   *GroupView  `json:"group"`
}

type DirectoryResult struct {
	Items []PersonSummary `json:"items"`
}

type GroupProfilesResult struct {
	Group   *GroupView      `json:"group"`
	Members []PersonSummary `json:"members"`
}

func FromDirectorySummaryRow(row store.ListCampProfileSummariesRow) PersonSummary {
	return PersonSummary{
		User:     UserView{ID: row.UserID, DisplayName: row.DisplayName, PictureURL: row.PictureUrl, Role: row.Role},
		Nickname: row.Nickname,
		Group:    directoryGroup(row.GroupID, row.GroupCode, row.GroupName, row.MemberType),
	}
}

func FromGroupSummaryRow(row store.ListCampProfileSummariesByGroupIDRow) PersonSummary {
	return PersonSummary{
		User:     UserView{ID: row.UserID, DisplayName: row.DisplayName, PictureURL: row.PictureUrl, Role: row.Role},
		Nickname: row.Nickname,
		Group:    &GroupView{ID: row.GroupID, Code: row.GroupCode, Name: row.GroupName, MemberType: row.MemberType},
	}
}

func FromProfileRow(row store.GetCampProfileByUserIDRow) PersonView {
	return profilePerson(
		row.UserID, row.DisplayName, row.PictureUrl, row.Role, row.FirstName, row.LastName,
		row.Nickname, row.ContactChannels, row.Faculty, row.AcademicYear, row.DietaryRequirements,
		row.FoodAllergies, row.MedicalNotes, row.EmergencyContactName, row.EmergencyContactPhone,
		row.Religion, row.OtherInformation, row.RegistrationStatus,
		row.GroupID, row.GroupCode, row.GroupName, row.MemberType,
	)
}

func FromGroupProfileRow(row store.GetCampProfileByGroupAndUserIDRow) PersonView {
	return profilePerson(
		row.UserID, row.DisplayName, row.PictureUrl, row.Role, row.FirstName, row.LastName,
		row.Nickname, row.ContactChannels, row.Faculty, row.AcademicYear, row.DietaryRequirements,
		row.FoodAllergies, row.MedicalNotes, row.EmergencyContactName, row.EmergencyContactPhone,
		row.Religion, row.OtherInformation, row.RegistrationStatus,
		row.GroupID, row.GroupCode, row.GroupName, row.MemberType,
	)
}

func FromStaffProfile(row store.StaffProfile) ProfileView {
	return ProfileView{
		ContactChannels:     validContactChannels(row.ContactChannels),
		DietaryRequirements: row.DietaryRequirements,
		FoodAllergies:       row.FoodAllergies,
		Religion:            row.Religion,
		OtherInformation:    row.OtherInformation,
	}
}

func profilePerson(
	userID uuid.UUID,
	displayName, pictureURL, role string,
	firstName, lastName, nickname string,
	contactChannels json.RawMessage,
	faculty string,
	academicYear pgtype.Int4,
	dietaryRequirements, foodAllergies, medicalNotes, emergencyContactName, emergencyContactPhone string,
	religion, otherInformation, registrationStatus string,
	groupID *uuid.UUID,
	groupCode, groupName, memberType pgtype.Text,
) PersonView {
	return PersonView{
		User: UserView{ID: userID, DisplayName: displayName, PictureURL: pictureURL, Role: role},
		Profile: ProfileView{
			FirstName: firstName, LastName: lastName, Nickname: nickname,
			ContactChannels: validContactChannels(contactChannels), Faculty: faculty,
			AcademicYear: int4Pointer(academicYear), DietaryRequirements: dietaryRequirements,
			FoodAllergies: foodAllergies, MedicalNotes: medicalNotes,
			EmergencyContactName: emergencyContactName, EmergencyContactPhone: emergencyContactPhone,
			Religion: religion, OtherInformation: otherInformation, RegistrationStatus: registrationStatus,
		},
		Group: directoryGroup(groupID, groupCode, groupName, memberType),
	}
}

func int4Pointer(value pgtype.Int4) *int32 {
	if !value.Valid {
		return nil
	}
	result := value.Int32
	return &result
}

func directoryGroup(id *uuid.UUID, code, name, memberType pgtype.Text) *GroupView {
	if id == nil || !code.Valid || !name.Valid || !memberType.Valid {
		return nil
	}
	return &GroupView{ID: *id, Code: code.String, Name: name.String, MemberType: memberType.String}
}

func validContactChannels(value json.RawMessage) json.RawMessage {
	if len(value) == 0 || !json.Valid(value) {
		return json.RawMessage("[]")
	}
	return value
}
