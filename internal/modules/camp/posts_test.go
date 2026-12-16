package camp

import (
	"context"
	"testing"
)

type fakeSender struct{ count int }

func TestPendingAudienceChange(t *testing.T) {
	f := setup(t)
	f.api.LineDelivery = true
	f.exec("UPDATE camp_people SET user_id=$1", f.participant)
	api := API{Pool: f.pool}
	sender := &fakeSender{}
	for _, change := range []string{"retarget", "suspend"} {
		post := f.call(f.admin, "POST", "/admin/announcements", `{"title":"Hi","message":"Private","audience":"participants"}`, 201).(object)
		if change == "retarget" {
			f.call(f.admin, "PATCH", "/admin/announcements/"+post["id"].(string), `{"audience":"staff"}`, 200)
		} else {
			f.exec("UPDATE camp_people SET suspended=true")
		}
		if err := api.deliver(t.Context(), sender); err != nil || sender.count != 0 {
			t.Fatal(change, err, sender.count)
		}
	}
}

func (s *fakeSender) SendText(_ context.Context, to []string, _, _ string) error {
	s.count += len(to)
	return nil
}
func TestPostQueue(t *testing.T) {
	f := setup(t)
	f.api.LineDelivery = true
	f.exec("UPDATE camp_people SET user_id=$1", f.participant)
	f.call(f.admin, "POST", "/admin/announcements", `{"title":"Hi","message":"Test","audience":"participants"}`, 201)
	sender := &fakeSender{}
	api := API{Pool: f.pool}
	if err := api.deliver(t.Context(), sender); err != nil || sender.count != 1 {
		t.Fatal(err, sender.count)
	}
	if len(f.call(f.participant, "GET", "/announcements", "", 200).([]any)) != 1 {
		t.Fatal("missing announcement")
	}
}

func TestWebOnlyAnnouncements(t *testing.T) {
	f := setup(t)
	for _, option := range []string{"", `,"sendLine":true`} {
		post := f.call(f.admin, "POST", "/admin/announcements", `{"title":"Welcome","message":"Hello","audience":"all"`+option+"}", 201).(object)
		if post["sendLine"] != false || post["deliveryStatus"] != "none" || post["status"] != "published" {
			t.Fatal(post)
		}
	}
	var queued int
	if err := f.pool.QueryRow(t.Context(), "SELECT count(*) FROM line_outbox").Scan(&queued); err != nil || queued != 0 {
		t.Fatalf("queue count %d, error %v", queued, err)
	}
}
