package camp

import (
	"bytes"
	"context"
	"errors"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/session"
	"github.com/google/uuid"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

type testStore struct {
	data map[string][]byte
	fail bool
}

func (s *testStore) Put(_ context.Context, key, _ string, data []byte) error {
	s.data[key] = data
	if s.fail {
		return errors.New("upload failed")
	}
	return nil
}
func (s *testStore) Delete(_ context.Context, key string) error        { delete(s.data, key); return nil }
func (s *testStore) Get(_ context.Context, key string) ([]byte, error) { return s.data[key], nil }
func TestPrivateImages(t *testing.T) {
	s := &testStore{map[string][]byte{}, true}
	f := setupWithLegacy(t, false, s)
	f.exec("UPDATE camp_people SET user_id=$1", f.participant)
	a := f.call(f.admin, "POST", "/staff/special-activities", `{"title":"Image","points":1,"durationMinutes":10,"evidenceTypes":["IMAGE"]}`, 201).(object)
	path := "/special-activities/" + a["id"].(string)
	f.call(f.admin, "POST", "/staff"+path+"/open", "", 200)
	f.upload(f.participant, path+"/submissions", 500)
	if len(s.data) != 0 {
		t.Fatal("orphaned upload")
	}
	s.fail = false
	f.upload(f.participant, path+"/submissions", 201)
	var id string
	if err := f.pool.QueryRow(t.Context(), "SELECT id::text FROM evidence_images WHERE content IS NULL AND object_key IS NOT NULL").Scan(&id); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("GET", "/evidence/"+id, nil)
	token, _, err := f.tokens.Issue(uuid.MustParse(f.participant), 1)
	if err != nil {
		t.Fatal(err)
	}
	req.AddCookie(&http.Cookie{Name: session.CookieName, Value: token})
	res, err := f.app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	if err != nil || res.StatusCode != 200 || !bytes.HasPrefix(b, []byte("\x89PNG")) {
		t.Fatal(res.StatusCode, err)
	}
	f.exec("UPDATE camp_people SET group_id=NULL")
	f.call(f.participant, "GET", "/evidence/"+id, "", 404)
}
