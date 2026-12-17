package camp

import (
	"maps"
	"net/http/httptest"
	"net/url"
	"slices"
	"testing"
)

func TestDirectoryFiltersAndMeals(t *testing.T) {
	rows := func() []object {
		return []object{
			{"_inCamp": true, "type": "participant", "tags": []any{"halal", "food_allergy"}},
			{"_inCamp": true, "type": "staff", "tags": []any{"halal"}},
			{"_inCamp": true, "type": "participant"},
		}
	}
	filters := directoryTags([][]byte{[]byte("halal,"), []byte("food_allergy")})
	if !slices.Equal(filters, []string{"halal", "food_allergy"}) {
		t.Fatal(filters)
	}
	got := filterDirectory(rows(), filters, false, true)
	if got.Total != 1 || len(got.Items) != 1 || got.Counts["halal"] != 2 || !maps.Equal(got.Meals["halal"], map[string]int{"total": 1, "participants": 1, "staff": 0}) {
		t.Fatalf("filtered: %+v", got)
	}
	all := filterDirectory(rows(), nil, false, true)
	if all.Meals["normal"]["participants"] != 1 || all.Meals["halal"]["staff"] != 1 {
		t.Fatal(all.Meals)
	}
	own := filterDirectory(rows(), nil, true, false)
	if own.Total != 2 || own.Meals != nil {
		t.Fatalf("attention: %+v", own)
	}
	empty := filterDirectory(nil, nil, false, true)
	if empty.Items == nil || empty.Counts == nil || empty.Meals == nil {
		t.Fatal("empty collections must not serialize as null")
	}
}

func TestDirectoryMealPresenceAndSearch(t *testing.T) {
	f := setup(t)
	f.exec(`UPDATE camp_people SET profile='{"firstName":"ทดสอบ","dietType":"halal","foodAllergies":"nuts"}' WHERE code='N010'`)
	f.exec(`INSERT INTO camp_people(kind,code,profile) VALUES ('participant','N011','{"firstName":"Other","dietType":"none"}')`)
	list := func() object { return f.call(f.admin, "GET", "/directory?type=all", "", 200).(object) }
	initial := list()
	if initial["total"] != float64(2) || len(initial["mealSummary"].(object)) != 0 {
		t.Fatal("not arrived counted")
	}
	for _, item := range initial["items"].([]any) {
		if _, ok := item.(object)["_inCamp"]; ok {
			t.Fatal("internal marker exposed")
		}
	}
	status := func(value string) {
		f.exec(`INSERT INTO presence_events(person,actor,status) SELECT id,$1,$2 FROM camp_people WHERE code='N010'`, f.admin, value)
	}
	status("in_camp")
	meals := list()["mealSummary"].(object)
	for _, key := range []string{"halal", "foodAllergy"} {
		if meals[key].(object)["participants"] != float64(1) {
			t.Fatal(meals)
		}
	}
	for _, path := range []string{"/directory?type=all", "/presence?type=participant"} {
		req := httptest.NewRequest("GET", path, nil)
		req.Header.Set("X-Roster-Search", url.PathEscape("ทดสอบ"))
		data := f.send(f.admin, req, 200).(object)
		if len(data["items"].([]any)) != 1 {
			t.Fatal("search failed", path)
		}
	}
	for _, st := range []string{"temporarily_out", "left_camp"} {
		status(st)
		if len(list()["mealSummary"].(object)) != 0 {
			t.Fatal(st)
		}
	}
}

func TestMealCategories(t *testing.T) {
	rows := []object{
		{"_inCamp": true, "type": "staff", "tags": []any{"jay"}},
		{"_inCamp": true, "type": "participant", "tags": []any{"food_allergy", "nut_allergy"}},
		{"_inCamp": true, "type": "participant", "tags": []any{"medical_condition"}},
	}
	meals := filterDirectory(rows, nil, false, true).Meals
	if meals["vegetarian"]["staff"] != 1 || meals["foodAllergy"]["participants"] != 1 || meals["normal"]["total"] != 1 {
		t.Fatal(meals)
	}
}
