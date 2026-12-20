package camp

import (
	"net/url"
	"slices"
	"strings"
	"unicode/utf8"
)

// Keep names out of browser history and request URLs. Older clients use q.
func (r *request) rosterSearch() (string, error) {
	r.Set("Cache-Control", "private, no-store")
	raw := r.Get("X-Roster-Search")
	if raw == "" {
		return r.Query("q"), nil
	}
	q, err := url.PathUnescape(raw)
	if err != nil || !utf8.ValidString(q) || strings.ContainsRune(q, 0) {
		return "", invalid("q")
	}
	return q, nil
}

type directoryResult struct {
	Items  []object                  `json:"items"`
	Counts map[string]int            `json:"counts"`
	Total  int                       `json:"total"`
	Meals  map[string]map[string]int `json:"mealSummary"`
}

// Both repeated query parameters and comma-separated tags are accepted.
func directoryTags(values [][]byte) []string {
	var filters []string
	for _, value := range values {
		for _, tag := range strings.Split(string(value), ",") {
			if tag != "" {
				filters = append(filters, tag)
			}
		}
	}
	return filters
}

func filterDirectory(rows []object, filters []string, attentionOnly, includeMeals bool) directoryResult {
	result := directoryResult{Items: []object{}, Counts: map[string]int{}}
	if includeMeals {
		result.Meals = map[string]map[string]int{}
	}
	for _, row := range rows {
		tags, _ := row["tags"].([]any)
		if attentionOnly && len(tags) == 0 {
			continue
		}
		// Counts describe the search population before applying tag filters.
		for _, value := range tags {
			if tag, ok := value.(string); ok {
				result.Counts[tag]++
			}
		}
		if !matchesDirectoryTags(tags, filters) {
			continue
		}
		inCamp := row["_inCamp"] == true
		delete(row, "_inCamp")
		result.Items = append(result.Items, row)
		if includeMeals && inCamp {
			result.countMeal("all", row["type"] == "staff")
			result.addMeal(tags, row["type"] == "staff")
		}
	}
	result.Total = len(result.Items)
	return result
}

func matchesDirectoryTags(tags []any, filters []string) bool {
	for _, tag := range filters {
		if !slices.Contains(tags, any(tag)) {
			return false
		}
	}
	return true
}

func (result directoryResult) addMeal(tags []any, staff bool) {
	// Allergy can overlap a dietary restriction. Only unrestricted meals are normal.
	special := false
	if slices.Contains(tags, any("halal")) {
		result.countMeal("halal", staff)
		special = true
	}
	if slices.Contains(tags, any("vegetarian")) || slices.Contains(tags, any("jay")) {
		result.countMeal("vegetarian", staff)
		special = true
	}
	if slices.Contains(tags, any("food_allergy")) {
		result.countMeal("foodAllergy", staff)
		special = true
	}
	if !special {
		result.countMeal("normal", staff)
	}
}

func (result directoryResult) countMeal(diet string, staff bool) {
	if result.Meals[diet] == nil {
		result.Meals[diet] = map[string]int{"total": 0, "participants": 0, "staff": 0}
	}
	meal := result.Meals[diet]
	meal["total"]++
	if staff {
		meal["staff"]++
	} else {
		meal["participants"]++
	}
}
