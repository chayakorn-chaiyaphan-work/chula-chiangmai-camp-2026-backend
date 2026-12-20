package camp

import "testing"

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
