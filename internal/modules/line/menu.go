package line

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"slices"
)

type Menus struct {
	Guest, Participant, Staff, Mentor, Activity, Admin string
	AdminOnly                                          bool
}

var menuID = regexp.MustCompile("^richmenu-[0-9a-f]{32}$")
var subjectID = regexp.MustCompile("^U[0-9a-f]{32}$")

func (m Menus) Validate() error {
	if m.AdminOnly {
		if !menuID.MatchString(m.Admin) {
			return errors.New("valid LINE_RICH_MENU_ADMIN required for admin mode")
		}
		return nil
	}
	seen := map[string]bool{}
	for _, id := range []string{m.Guest, m.Participant, m.Staff, m.Mentor, m.Activity, m.Admin} {
		if !menuID.MatchString(id) || seen[id] {
			return errors.New("six distinct LINE rich menu IDs are required")
		}
		seen[id] = true
	}
	return nil
}

type account struct {
	subject, role, kind string
	departments         []string
	enabled, closed     bool
}

// An empty target removes the personal override, exposing the default Guest menu.
func (m Menus) target(a account) string {
	if !a.enabled || (a.closed && a.role != "admin") {
		return ""
	}
	switch a.role {
	case "admin":
		return m.Admin
	case "participant":
		if a.kind == "participant" {
			return m.Participant
		}
	case "staff":
		if a.kind != "staff" {
			return ""
		}
		// Same precedence as the web application's resolveRole.
		if slices.Contains(a.departments, "ACTIVITY") {
			return m.Activity
		}
		if slices.Contains(a.departments, "GROUP") {
			return m.Mentor
		}
		return m.Staff
	}
	return ""
}

func (c *Client) setMenu(ctx context.Context, subject, id string) error {
	if (subject != "all" && !subjectID.MatchString(subject)) || (id != "" && !menuID.MatchString(id)) || (subject == "all" && id == "") || c.accessToken == "" {
		return errors.New("invalid LINE rich menu request")
	}
	method := http.MethodDelete
	endpoint := "https://api.line.me/v2/bot/user/" + subject + "/richmenu"
	if id != "" {
		method = http.MethodPost
		endpoint += "/" + id
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, nil)
	if err != nil {
		return errors.New("invalid LINE menu endpoint")
	}
	req.Header.Set("Authorization", "Bearer "+c.accessToken)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return errors.New("LINE menu request failed")
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("LINE menu HTTP %d", resp.StatusCode)
	}
	return nil
}
