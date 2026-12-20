package camp

import "testing"

func TestDeleteGroup(t *testing.T) {
	f := setup(t)
	path := "/admin/groups/" + f.group
	f.call(f.participant, "DELETE", path, "", 403)
	f.call(f.admin, "DELETE", path, "", 409)
	f.exec("UPDATE camp_people SET group_id=NULL WHERE group_id=$1", f.group)
	f.exec(`INSERT INTO camp_people(kind,code,profile,departments,group_id) VALUES('staff','P077','{}','{GROUP}',$1)`, f.group)
	f.exec(`INSERT INTO score_events(group_id,points,reason,created_by) VALUES($1,1,'test',$2),($1,-1,'test',$2)`, f.group, f.admin)
	f.call(f.admin, "DELETE", path, "", 409)
	created := f.call(f.admin, "POST", "/admin/groups", `{"code":"NEW","name":"New"}`, 201).(object)
	id := created["id"].(string)
	path = "/admin/groups/" + id
	f.exec("UPDATE camp_people SET group_id=$1 WHERE code='P077'", id)
	f.call(f.admin, "DELETE", path, "", 200)
	f.call(f.admin, "DELETE", path, "", 404)
	var preserved bool
	if err := f.pool.QueryRow(t.Context(), `SELECT EXISTS(SELECT 1 FROM camp_people WHERE code='P077' AND group_id IS NULL AND 'GROUP'=ANY(departments))`).Scan(&preserved); err != nil || !preserved {
		t.Fatal("staff must remain unassigned", err)
	}
}
