package camp

import (
	"slices"
	"strings"
)

type rosterName struct{ first, last, school string }
type rosterMatch struct {
	id, version, group string
	ambiguous          bool
}

// The lookup lives only for this preview. Commit still locks and verifies each matched version.
type importLookup struct {
	groups   map[string]string
	occupied map[string]int
	codes    map[string]rosterMatch
	names    map[rosterName]rosterMatch
	retired  map[string]bool
	seen     map[string]bool
}

func (r *request) importLookup(kind string, items []importRow, invalidFields []string) (*importLookup, error) {
	lookup := &importLookup{
		groups: make(map[string]string), occupied: make(map[string]int),
		codes: make(map[string]rosterMatch), names: make(map[rosterName]rosterMatch),
		retired: make(map[string]bool), seen: make(map[string]bool),
	}
	var groups, codes, firstNames []string
	for i, item := range items {
		if invalidFields[i] != "" {
			continue
		}
		if kind == "groups" {
			groups = append(groups, item.Code)
			continue
		}
		if item.Group != "" {
			groups = append(groups, item.Group)
		}
		if item.Code != "" {
			codes = append(codes, item.Code)
		} else {
			firstNames = append(firstNames, text(item.Profile, "firstName"))
		}
	}
	if len(groups) > 0 {
		if err := lookup.loadGroups(r, groups, kind == "staff"); err != nil {
			return nil, err
		}
	}
	if len(codes) > 0 {
		if err := lookup.loadRetired(r, codes); err != nil {
			return nil, err
		}
	}
	if len(codes)+len(firstNames) > 0 {
		if err := lookup.loadPeople(r, kind, codes, firstNames); err != nil {
			return nil, err
		}
	}
	return lookup, nil
}

func (l *importLookup) loadGroups(r *request, groups []string, countStaff bool) error {
	rows, err := r.tx.Query(r.ctx, `
		SELECT g.code, g.id::text, count(p.id)
		FROM groups g
		LEFT JOIN camp_people p ON $2 AND p.group_id = g.id AND p.kind = 'staff'
		WHERE g.code = ANY($1::text[])
		GROUP BY g.id`, groups, countStaff)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var code, id string
		var count int
		if err := rows.Scan(&code, &id, &count); err != nil {
			return err
		}
		l.groups[code] = id
		l.occupied[id] = count
	}
	return rows.Err()
}

func (l *importLookup) loadRetired(r *request, codes []string) error {
	rows, err := r.tx.Query(r.ctx, `SELECT code FROM retired_roster_codes WHERE code = ANY($1::text[])`, codes)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return err
		}
		l.retired[code] = true
	}
	return rows.Err()
}

func (l *importLookup) loadPeople(r *request, kind string, codes, firstNames []string) error {
	personType := "participant"
	if kind == "staff" {
		personType = "staff"
	}
	rows, err := r.tx.Query(r.ctx, `
		SELECT id::text, xmin::text, coalesce(group_id::text,''), coalesce(code,''),
		       coalesce(profile->>'firstName',''), coalesce(profile->>'lastName',''), coalesce(profile->>'school','')
		FROM camp_people
		WHERE kind = $1 AND (code = ANY($2::text[]) OR profile->>'firstName' = ANY($3::text[]))`, personType, codes, firstNames)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var match rosterMatch
		var name rosterName
		var code string
		if err := rows.Scan(&match.id, &match.version, &match.group, &code, &name.first, &name.last, &name.school); err != nil {
			return err
		}
		if code != "" {
			l.codes[code] = match
		}
		// A unique code still identifies a person even if several people share a name.
		if len(firstNames) > 0 {
			_, match.ambiguous = l.names[name]
			l.names[name] = match
		}
	}
	return rows.Err()
}

// Validate in spreadsheet order so earlier valid rows reserve group slots.
func (l *importLookup) validate(kind string, item *importRow) string {
	if kind == "groups" {
		if l.groups[item.Code] != "" || l.seen[item.Code] {
			return "code"
		}
		l.seen[item.Code] = true
		return ""
	}
	if item.Group != "" {
		item.Group = l.groups[item.Group]
		if item.Group == "" {
			return "groupCode"
		}
	}
	key := item.Code
	match := l.codes[key]
	if key == "" {
		name := rosterName{text(item.Profile, "firstName"), text(item.Profile, "lastName"), text(item.Profile, "school")}
		match = l.names[name]
		key = strings.Join([]string{name.first, name.last, name.school}, "/")
	}
	item.ID, item.Version = match.id, match.version
	if item.ID != "" {
		key = item.ID
	}
	if l.retired[item.Code] || match.ambiguous || l.seen[key] || (kind == "faculty_results" && item.ID == "") {
		return "code"
	}
	if kind == "staff" {
		adding := item.Group != "" && item.Group != match.group
		if adding && l.occupied[item.Group] >= 3 {
			return "groupCode"
		}
		if match.group != "" && !slices.Contains(item.Departments, "GROUP") {
			return "departments"
		}
		if adding {
			l.occupied[item.Group]++
		}
	}
	l.seen[key] = true
	return ""
}
