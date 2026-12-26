package raff

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

// The gateway sends "" for unset optional fields (no VPC, payg billing, not
// paused, a backup still running). These must decode, or every list with
// such a database fails.
func TestDatabaseDecodesEmptyOptionalFields(t *testing.T) {
	body := `{"id":"5b0d7b8a-7c3e-4f53-9a55-3a8f0d2f6b11","database_id":"a1b2c3d4","project_id":"0c7e3f3e-1f1d-4b7a-8a59-0e1f7d6c2b3a",
		"name":"orders","engine":"postgres","engine_version":"18","status":"running","status_message":"","region":"us-east",
		"vpc_id":"","subscription_id":"","suspended_at":"","public_access":false,"public_port":0,
		"created_at":"2026-10-05T10:00:00Z","updated_at":"2026-10-05T10:00:05Z"}`
	var d Database
	if err := json.Unmarshal([]byte(body), &d); err != nil {
		t.Fatalf("decode database: %v", err)
	}
	if StringValue(d.DatabaseID) != "a1b2c3d4" || d.Status == nil || *d.Status != DatabaseStatusRunning {
		t.Fatalf("unexpected database: %+v", d)
	}

	backup := `{"id":"9e1f5a7e-5f39-4f0e-9d43-0b8f4a6f7c21","database_id":"5b0d7b8a-7c3e-4f53-9a55-3a8f0d2f6b11","backup_type":"on_demand",
		"status":"running","size_bytes":0,"backup_timestamp":"","created_at":"2026-10-05T10:00:00Z","completed_at":"","expires_at":"",
		"restorable":false,"restore_window_start":""}`
	var b DatabaseBackup
	if err := json.Unmarshal([]byte(backup), &b); err != nil {
		t.Fatalf("decode backup: %v", err)
	}

	metrics := `{"success":true,"cpu_used_millicores":0,"metrics_updated_at":""}`
	if _, _, err := decodeFlat[DatabaseMetrics](200, nil, []byte(metrics)); err != nil {
		t.Fatalf("decode metrics: %v", err)
	}
}

const upgradeDBID = "a1b2c3d4"

// upgradeDB is a database body in the shape the API answers with.
func upgradeDB(status, engineVersion, upgrade string) string {
	return `{"success":true,"database":{"database_id":"` + upgradeDBID + `","name":"orders","engine":"postgres","engine_version":"` + engineVersion +
		`","status":"` + status + `","status_message":"","last_version_upgrade":` + upgrade + `}}`
}

func upgradeRecord(state, message string) string {
	finished := ""
	if state == "done" || state == "analyzing" || state == "failed" {
		finished = "2026-11-25T10:01:10Z"
	}
	return `{"from_version":"18","to_version":"19","state":"` + state + `","message":"` + message +
		`","started_at":"2026-11-25T10:00:00Z","finished_at":"` + finished + `"}`
}

// Upgrade posts the version to the upgrade path and decodes the database it
// answers with; a 412 refusal comes back with the API's message unchanged.
func TestDatabaseUpgrade(t *testing.T) {
	const refusal = "Column public.events.payload uses type abstime, which PostgreSQL 19 cannot carry over."
	var gotMethod, gotPath, gotBody string
	status := http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		gotMethod, gotPath, gotBody = r.Method, r.URL.Path, string(b)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if status == http.StatusPreconditionFailed {
			_, _ = w.Write([]byte(`{"success":false,"error":"` + refusal + `"}`))
			return
		}
		_, _ = w.Write([]byte(`{"success":true,"database":{"database_id":"` + upgradeDBID + `","engine_version":"18","status":"upgrading",` +
			`"status_message":"Upgrading to PostgreSQL 19: taking a backup first","last_version_upgrade":` + upgradeRecord("backing_up", "") + `}}`))
	}))
	defer srv.Close()
	client := NewFromToken("test", SetBaseURL(srv.URL))

	db, _, err := client.Databases.Upgrade(context.Background(), upgradeDBID, "19")
	if err != nil {
		t.Fatalf("upgrade: %v", err)
	}
	if gotMethod != http.MethodPost || gotPath != "/api/v1/databases/"+upgradeDBID+"/upgrade" {
		t.Errorf("request %s %s", gotMethod, gotPath)
	}
	if strings.TrimSpace(gotBody) != `{"version":"19"}` {
		t.Errorf("body %s", gotBody)
	}
	if db.Status == nil || *db.Status != DatabaseStatusUpgrading || StringValue(db.StatusMessage) != "Upgrading to PostgreSQL 19: taking a backup first" {
		t.Errorf("unexpected database: %+v", db)
	}
	if u := db.LastVersionUpgrade; u == nil || u.State == nil || *u.State != DatabaseUpgradeBackingUp || StringValue(u.FinishedAt) != "" {
		t.Errorf("unexpected upgrade: %+v", db.LastVersionUpgrade)
	}

	status = http.StatusPreconditionFailed
	_, resp, err := client.Databases.Upgrade(context.Background(), upgradeDBID, "19")
	var apiErr *ErrorResponse
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusPreconditionFailed || apiErr.Message != refusal {
		t.Fatalf("refusal: %v", err)
	}
	if resp == nil || resp.StatusCode != http.StatusPreconditionFailed {
		t.Errorf("refusal response %+v", resp)
	}
}

// upgradeServer answers each GET with the next body; the last one repeats.
func upgradeServer(t *testing.T, bodies ...string) (*httptest.Server, *int) {
	t.Helper()
	polls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/databases/"+upgradeDBID {
			t.Errorf("request %s %s", r.Method, r.URL.Path)
		}
		body := bodies[min(polls, len(bodies)-1)]
		polls++
		w.Header().Set("Content-Type", "application/json")
		if body == "404" {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"success":false,"error":"Database not found"}`))
			return
		}
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv, &polls
}

// WaitForUpgrade keeps polling through the upgrade's steps and returns the
// database once it runs on the new version.
func TestDatabaseWaitForUpgradeSucceeds(t *testing.T) {
	srv, polls := upgradeServer(t,
		upgradeDB("upgrading", "18", upgradeRecord("backing_up", "")),
		upgradeDB("upgrading", "19", upgradeRecord("finishing", "")),
		upgradeDB("running", "19", upgradeRecord("analyzing", "")),
	)
	client := NewFromToken("test", SetBaseURL(srv.URL))
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	db, err := client.Databases.WaitForUpgrade(ctx, upgradeDBID, "19")
	if err != nil {
		t.Fatalf("wait: %v", err)
	}
	if StringValue(db.EngineVersion) != "19" || *polls != 3 {
		t.Errorf("engine_version %q after %d polls", StringValue(db.EngineVersion), *polls)
	}
}

// A failed upgrade ends the wait with the API's own sentence; an earlier
// upgrade to another version does not count.
func TestDatabaseWaitForUpgradeFailed(t *testing.T) {
	const reason = "The upgrade to PostgreSQL 19 could not be completed, so your database is back on PostgreSQL 18, unchanged. What PostgreSQL reported: could not load library."
	srv, _ := upgradeServer(t,
		upgradeDB("running", "18", `{"from_version":"17","to_version":"18","state":"failed","message":"old","started_at":"","finished_at":""}`),
		upgradeDB("running", "18", upgradeRecord("failed", reason)),
	)
	client := NewFromToken("test", SetBaseURL(srv.URL))
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	db, err := client.Databases.WaitForUpgrade(ctx, upgradeDBID, "19")
	var upErr *UpgradeError
	if !errors.As(err, &upErr) || upErr.Message != reason || upErr.Version != "19" {
		t.Fatalf("error %v", err)
	}
	if err.Error() != "upgrade to version 19 did not complete: "+reason {
		t.Errorf("error text %q", err.Error())
	}
	if db == nil || StringValue(db.EngineVersion) != "18" {
		t.Errorf("database %+v", db)
	}
}

// A Valkey upgrade runs in status resizing and ends like a PostgreSQL one:
// done on the new version and running, or failed with the API's sentence.
func TestDatabaseWaitForUpgradeValkey(t *testing.T) {
	valkey := func(status, engineVersion, state, message string) string {
		return `{"success":true,"database":{"database_id":"` + upgradeDBID + `","name":"cache","engine":"valkey","engine_version":"` + engineVersion +
			`","status":"` + status + `","status_message":"","last_version_upgrade":{"from_version":"8","to_version":"9","state":"` + state +
			`","message":"` + message + `","started_at":"2026-12-07T10:00:00Z","finished_at":""}}}`
	}
	srv, polls := upgradeServer(t,
		valkey("resizing", "8", "backing_up", ""),
		valkey("resizing", "9", "upgrading", ""),
		valkey("resizing", "9", "done", ""),
		valkey("running", "9", "done", ""),
	)
	client := NewFromToken("test", SetBaseURL(srv.URL))
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	db, err := client.Databases.WaitForUpgrade(ctx, upgradeDBID, "9")
	if err != nil || StringValue(db.EngineVersion) != "9" || *polls != 4 {
		t.Fatalf("wait: %v after %d polls", err, *polls)
	}

	const kept = "The upgrade to Valkey 9 did not complete every step. Your database stays on Valkey 9 with all its data."
	srv, _ = upgradeServer(t,
		valkey("resizing", "9", "upgrading", ""),
		valkey("resizing", "9", "failed", kept),
	)
	client = NewFromToken("test", SetBaseURL(srv.URL))
	_, err = client.Databases.WaitForUpgrade(ctx, upgradeDBID, "9")
	var upErr *UpgradeError
	if !errors.As(err, &upErr) || upErr.Message != kept {
		t.Fatalf("error %v", err)
	}
}

// A database that is gone or entered failed ends the wait with an error.
func TestDatabaseWaitForUpgradeGoneOrFailed(t *testing.T) {
	cases := []struct {
		name, body, want string
	}{
		{"gone", "404", "not found"},
		{"failed", upgradeDB("failed", "18", upgradeRecord("upgrading", "")), "entered status failed"},
	}
	for _, c := range cases {
		srv, _ := upgradeServer(t, c.body)
		client := NewFromToken("test", SetBaseURL(srv.URL))
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		_, err := client.Databases.WaitForUpgrade(ctx, upgradeDBID, "19")
		cancel()
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error %v, want %q", c.name, err, c.want)
		}
	}
}

// While the upgrade runs (or is undone), WaitForUpgrade waits until ctx ends.
func TestDatabaseWaitForUpgradeContextEnds(t *testing.T) {
	for _, state := range []string{"upgrading", "reverting", "undone"} {
		srv, _ := upgradeServer(t, upgradeDB("upgrading", "18", upgradeRecord(state, "")))
		client := NewFromToken("test", SetBaseURL(srv.URL))
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		_, err := client.Databases.WaitForUpgrade(ctx, upgradeDBID, "19")
		cancel()
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("%s: error %v, want deadline exceeded", state, err)
		}
	}
}

// WaitForStatus does not stop on the upgrading status.
func TestDatabaseWaitForStatusWaitsThroughUpgrading(t *testing.T) {
	srv, polls := upgradeServer(t,
		upgradeDB("upgrading", "18", upgradeRecord("upgrading", "")),
		upgradeDB("running", "19", upgradeRecord("done", "")),
	)
	client := NewFromToken("test", SetBaseURL(srv.URL))
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if _, err := client.Databases.WaitForStatus(ctx, upgradeDBID, DatabaseStatusRunning); err != nil || *polls != 2 {
		t.Fatalf("wait: %v after %d polls", err, *polls)
	}
}

// The free plan reads 0.5 vCPU (cpu_milli 500); every other plan its vcpu.
func TestPlanVCPUs(t *testing.T) {
	half := 500
	zero := 0
	for _, c := range []struct {
		vcpu  int
		milli *int
		want  float64
	}{{1, &half, 0.5}, {2, nil, 2}, {1, &zero, 1}} {
		if got := PlanVCPUs(c.vcpu, c.milli); got != c.want {
			t.Errorf("PlanVCPUs(%d, %v) = %v, want %v", c.vcpu, c.milli, got, c.want)
		}
	}
}

// maintenanceUpdate is an update body in the shape the API answers with.
func maintenanceUpdate(id int, state, message string) string {
	return `{"id":` + strconv.Itoa(id) + `,"from_version":"18.7","to_version":"18.8","what":"PostgreSQL 18.8","state":"` + state +
		`","step_note":"","scheduled_for":"2026-12-13T07:00:00Z","first_date":"2026-12-13T07:00:00Z","last_date":"2026-12-27T07:00:00Z",` +
		`"postponed_count":0,"postpones_left":3,"security":false,"expected_seconds":30,"measured_ms":null,"message":"` + message +
		`","started_by":"window","started_at":"","finished_at":""}`
}

// maintenanceView is a {success, maintenance} body.
func maintenanceView(upcoming string, history ...string) string {
	return `{"success":true,"maintenance":{"window_day":2,"window_hour":3,"window_auto":false,"window_raff_only":false,` +
		`"upcoming":` + upcoming + `,"upcoming_note":"The latest fixes for PostgreSQL 18.","history":[` + strings.Join(history, ",") + `],"upgrades":[]}}`
}

// maintenanceServer records each request and answers with the next body; the
// last one repeats. A body "412" answers with a refusal.
func maintenanceServer(t *testing.T, bodies ...string) (*httptest.Server, *[]string) {
	t.Helper()
	var calls []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		calls = append(calls, r.Method+" "+r.URL.Path+" "+strings.TrimSpace(string(b)))
		body := bodies[min(len(calls)-1, len(bodies)-1)]
		w.Header().Set("Content-Type", "application/json")
		switch body {
		case "404":
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"success":false,"error":"Database not found"}`))
			return
		case "412":
			w.WriteHeader(http.StatusPreconditionFailed)
			_, _ = w.Write([]byte(`{"success":false,"error":"No update is planned for this database."}`))
			return
		}
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv, &calls
}

const maintenancePath = "/api/v1/databases/" + upgradeDBID + "/maintenance"

// Maintenance reads the view: the window, the planned update with its dates
// and the history.
func TestDatabaseMaintenance(t *testing.T) {
	srv, calls := maintenanceServer(t, maintenanceView(maintenanceUpdate(9, "scheduled", ""), maintenanceUpdate(4, "done", "")))
	client := NewFromToken("test", SetBaseURL(srv.URL))

	m, _, err := client.Databases.Maintenance(context.Background(), upgradeDBID)
	if err != nil {
		t.Fatalf("maintenance: %v", err)
	}
	if (*calls)[0] != "GET "+maintenancePath+" " {
		t.Errorf("request %q", (*calls)[0])
	}
	if m.WindowDay == nil || *m.WindowDay != 2 || m.WindowHour == nil || *m.WindowHour != 3 {
		t.Errorf("window: %+v", m)
	}
	u := m.Upcoming
	if u == nil || u.ID == nil || *u.ID != 9 || StringValue(u.State) != DatabaseUpdateScheduled || u.MeasuredMs != nil ||
		u.LastDate == nil || !u.LastDate.Equal(time.Date(2026, 12, 27, 7, 0, 0, 0, time.UTC)) || StringValue(u.StartedBy) != DatabaseUpdateByWindow {
		t.Errorf("upcoming: %+v", u)
	}
	if h := deref(m.History); len(h) != 1 || StringValue(h[0].State) != DatabaseUpdateDone {
		t.Errorf("history: %+v", h)
	}
}

// SetMaintenanceWindow sends day and hour, or {"auto": true} when both are nil.
func TestDatabaseSetMaintenanceWindow(t *testing.T) {
	srv, calls := maintenanceServer(t, maintenanceView("null"))
	client := NewFromToken("test", SetBaseURL(srv.URL))
	day, hour := 2, 0
	if _, _, err := client.Databases.SetMaintenanceWindow(context.Background(), upgradeDBID, &day, &hour); err != nil {
		t.Fatalf("set window: %v", err)
	}
	if _, _, err := client.Databases.SetMaintenanceWindow(context.Background(), upgradeDBID, nil, nil); err != nil {
		t.Fatalf("auto window: %v", err)
	}
	want := []string{
		"PUT " + maintenancePath + `/window {"day":2,"hour":0}`,
		"PUT " + maintenancePath + `/window {"auto":true}`,
	}
	for i, w := range want {
		if (*calls)[i] != w {
			t.Errorf("call %d: %q, want %q", i, (*calls)[i], w)
		}
	}
}

// PostponeUpdate sends no time for the next window, or the time asked for.
func TestDatabasePostponeUpdate(t *testing.T) {
	srv, calls := maintenanceServer(t, maintenanceView(maintenanceUpdate(9, "scheduled", "")))
	client := NewFromToken("test", SetBaseURL(srv.URL))
	if _, _, err := client.Databases.PostponeUpdate(context.Background(), upgradeDBID, nil); err != nil {
		t.Fatalf("postpone: %v", err)
	}
	to := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	if _, _, err := client.Databases.PostponeUpdate(context.Background(), upgradeDBID, &to); err != nil {
		t.Fatalf("postpone to: %v", err)
	}
	want := []string{
		"POST " + maintenancePath + `/postpone {}`,
		"POST " + maintenancePath + `/postpone {"to":"2026-12-20T10:00:00Z"}`,
	}
	for i, w := range want {
		if (*calls)[i] != w {
			t.Errorf("call %d: %q, want %q", i, (*calls)[i], w)
		}
	}
}

// UpdateNow posts to update-now; a 412 refusal comes back with the API's
// message unchanged.
func TestDatabaseUpdateNow(t *testing.T) {
	srv, calls := maintenanceServer(t, maintenanceView(maintenanceUpdate(9, "scheduled", "")), "412")
	client := NewFromToken("test", SetBaseURL(srv.URL))
	m, _, err := client.Databases.UpdateNow(context.Background(), upgradeDBID)
	if err != nil || m.Upcoming == nil {
		t.Fatalf("update now: %v %+v", err, m)
	}
	if (*calls)[0] != "POST "+maintenancePath+"/update-now " {
		t.Errorf("request %q", (*calls)[0])
	}
	_, resp, err := client.Databases.UpdateNow(context.Background(), upgradeDBID)
	var apiErr *ErrorResponse
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusPreconditionFailed || apiErr.Message != "No update is planned for this database." {
		t.Fatalf("refusal: %v", err)
	}
	if resp == nil || resp.StatusCode != http.StatusPreconditionFailed {
		t.Errorf("refusal response %+v", resp)
	}
}

// WaitForUpdate polls until the update is in the history: done returns it,
// failed returns an *UpdateError with the API's sentence.
func TestDatabaseWaitForUpdate(t *testing.T) {
	const reason = "The update to PostgreSQL 18.8 did not complete, so your database went back to the build it ran before (PostgreSQL 18.7), unchanged."
	cases := []struct {
		name  string
		final string
		ok    bool
	}{
		{"done", maintenanceView("null", maintenanceUpdate(9, "done", ""), maintenanceUpdate(4, "done", "")), true},
		{"failed", maintenanceView("null", maintenanceUpdate(9, "failed", reason)), false},
	}
	for _, c := range cases {
		srv, calls := maintenanceServer(t,
			maintenanceView(maintenanceUpdate(9, "scheduled", "")),
			maintenanceView(maintenanceUpdate(9, "running", "")),
			c.final,
		)
		client := NewFromToken("test", SetBaseURL(srv.URL))
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		u, err := client.Databases.WaitForUpdate(ctx, upgradeDBID, 9)
		cancel()
		if len(*calls) != 3 {
			t.Errorf("%s: %d polls", c.name, len(*calls))
		}
		if c.ok {
			if err != nil || u == nil || StringValue(u.State) != DatabaseUpdateDone {
				t.Errorf("%s: %v %+v", c.name, err, u)
			}
			continue
		}
		var upErr *UpdateError
		if !errors.As(err, &upErr) || upErr.Message != reason || upErr.UpdateID != 9 {
			t.Errorf("%s: error %v", c.name, err)
		}
	}
}

// An update that is no longer planned, or a database that is gone, ends the
// wait with an error.
func TestDatabaseWaitForUpdateGone(t *testing.T) {
	cases := []struct{ name, body, want string }{
		{"not planned", maintenanceView("null"), "no longer planned"},
		{"another update", maintenanceView(maintenanceUpdate(10, "scheduled", "")), "no longer planned"},
		{"gone", "404", "not found"},
	}
	for _, c := range cases {
		srv, _ := maintenanceServer(t, c.body)
		client := NewFromToken("test", SetBaseURL(srv.URL))
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		_, err := client.Databases.WaitForUpdate(ctx, upgradeDBID, 9)
		cancel()
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error %v, want %q", c.name, err, c.want)
		}
	}
}

const databasePath = "/api/v1/databases/" + upgradeDBID

// Clone posts the request and decodes the copy; a permanent database has an
// empty expires_at, which must decode too.
func TestDatabaseClone(t *testing.T) {
	srv, calls := createdServer(t, `{"success":true,"database":{"database_id":"b2c3d4e5","parent_database_id":"`+upgradeDBID+`","status":"creating","expires_at":"2026-12-27T10:00:00Z"}}`)
	client := NewFromToken("test", SetBaseURL(srv.URL))
	d, _, err := client.Databases.Clone(context.Background(), upgradeDBID, &CloneDatabaseRequest{Name: String("orders-test"), TTLHours: Int(24)})
	if err != nil {
		t.Fatalf("clone: %v", err)
	}
	if StringValue(d.DatabaseID) != "b2c3d4e5" || StringValue(d.ParentDatabaseID) != upgradeDBID || StringValue(d.ExpiresAt) != "2026-12-27T10:00:00Z" {
		t.Errorf("clone: %+v", d)
	}
	if _, _, err := client.Databases.Clone(context.Background(), upgradeDBID, nil); err != nil {
		t.Fatalf("clone with defaults: %v", err)
	}
	want := []string{"POST " + databasePath + `/clone {"name":"orders-test","ttl_hours":24}`, "POST " + databasePath + "/clone {}"}
	for i, w := range want {
		if (*calls)[i] != w {
			t.Errorf("call %d: %q, want %q", i, (*calls)[i], w)
		}
	}
	var permanent Database
	if err := json.Unmarshal([]byte(`{"database_id":"a1b2c3d4","parent_database_id":"","expires_at":""}`), &permanent); err != nil {
		t.Errorf("decode a permanent database: %v", err)
	}
}

// Rename sends only the name; SetExpiry sends the time, or clear_expiry when
// the clone is to stay.
func TestDatabaseRenameAndSetExpiry(t *testing.T) {
	srv, calls := maintenanceServer(t, upgradeDB("running", "18", "null"))
	client := NewFromToken("test", SetBaseURL(srv.URL))
	at := time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC)
	if _, _, err := client.Databases.Rename(context.Background(), upgradeDBID, "orders-v2"); err != nil {
		t.Fatalf("rename: %v", err)
	}
	if _, _, err := client.Databases.SetExpiry(context.Background(), upgradeDBID, &at); err != nil {
		t.Fatalf("set expiry: %v", err)
	}
	if _, _, err := client.Databases.SetExpiry(context.Background(), upgradeDBID, nil); err != nil {
		t.Fatalf("clear expiry: %v", err)
	}
	want := []string{
		"PATCH " + databasePath + ` {"name":"orders-v2"}`,
		"PATCH " + databasePath + ` {"expires_at":"2026-12-28T10:00:00Z"}`,
		"PATCH " + databasePath + ` {"clear_expiry":true}`,
	}
	for i, w := range want {
		if (*calls)[i] != w {
			t.Errorf("call %d: %q, want %q", i, (*calls)[i], w)
		}
	}
}

const (
	exportID   = "3d5c8a10-6a53-4a35-9a5f-0f6f6f1d2c11"
	backupID   = "9e1f5a7e-5f39-4f0e-9d43-0b8f4a6f7c21"
	exportBody = `{"id":"` + exportID + `","database_id":"5b0d7b8a-7c3e-4f53-9a55-3a8f0d2f6b11","backup_id":"","engine":"postgres","format":"pg_dump","status":"running","filename":"orders.dump","size_bytes":0,"error":"","created_at":"2026-12-26T10:00:00Z","completed_at":"","expires_at":"2026-12-27T10:00:00Z"}`
)

// CreateBackupExport sends the backup only when one is given and has no
// address while the export runs.
func TestDatabaseCreateBackupExport(t *testing.T) {
	srv, calls := createdServer(t, `{"success":true,"export":`+exportBody+`}`)
	client := NewFromToken("test", SetBaseURL(srv.URL))
	got, _, err := client.Databases.CreateBackupExport(context.Background(), upgradeDBID, "")
	if err != nil {
		t.Fatalf("create export: %v", err)
	}
	if got.Export.Status == nil || *got.Export.Status != DatabaseBackupExportRunning || got.URL != "" || got.ExpiresAt != "" {
		t.Errorf("export: %+v", got)
	}
	if _, _, err := client.Databases.CreateBackupExport(context.Background(), upgradeDBID, backupID); err != nil {
		t.Fatalf("create export of a backup: %v", err)
	}
	want := []string{"POST " + databasePath + "/backups/exports {}", "POST " + databasePath + `/backups/exports {"backup_id":"` + backupID + `"}`}
	for i, w := range want {
		if (*calls)[i] != w {
			t.Errorf("call %d: %q, want %q", i, (*calls)[i], w)
		}
	}
	if _, _, err := client.Databases.CreateBackupExport(context.Background(), upgradeDBID, "newest"); err == nil || len(*calls) != 2 {
		t.Errorf("a backup ID that is no UUID was sent: %v", err)
	}
}

func TestDatabaseBackupExports(t *testing.T) {
	srv, calls := maintenanceServer(t, `{"success":true,"exports":[`+exportBody+`]}`,
		`{"success":true,"export":`+exportBody+`,"download_url":"https://files.example.com/orders.dump","download_expires_at":"2026-12-26T10:15:00Z"}`, "412")
	client := NewFromToken("test", SetBaseURL(srv.URL))
	list, _, err := client.Databases.ListBackupExports(context.Background(), upgradeDBID)
	if err != nil || len(list) != 1 || StringValue(list[0].Filename) != "orders.dump" {
		t.Fatalf("list exports: %v %+v", err, list)
	}
	got, _, err := client.Databases.BackupExportDownload(context.Background(), upgradeDBID, exportID)
	if err != nil || got.URL != "https://files.example.com/orders.dump" || got.ExpiresAt != "2026-12-26T10:15:00Z" {
		t.Fatalf("download: %v %+v", err, got)
	}
	want := []string{"GET " + databasePath + "/backups/exports ", "GET " + databasePath + "/backups/exports/" + exportID + "/download "}
	for i, w := range want {
		if (*calls)[i] != w {
			t.Errorf("call %d: %q, want %q", i, (*calls)[i], w)
		}
	}
	var apiErr *ErrorResponse
	if _, _, err := client.Databases.BackupExportDownload(context.Background(), upgradeDBID, exportID); !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusPreconditionFailed {
		t.Errorf("refusal: %v", err)
	}
}

func TestDatabaseExtensionCatalog(t *testing.T) {
	srv, calls := maintenanceServer(t, `{"success":true,"engine":"postgres","majors":["19","18"],"extensions":[{"name":"vector","curated":true,"versions_by_major":{"18":"0.8.1"}}]}`)
	client := NewFromToken("test", SetBaseURL(srv.URL))
	got, _, err := client.Databases.ListExtensionCatalog(context.Background())
	if err != nil {
		t.Fatalf("extension catalog: %v", err)
	}
	if (*calls)[0] != "GET /api/v1/databases/extensions " {
		t.Errorf("request %q", (*calls)[0])
	}
	if len(got.Majors) != 2 || len(got.Extensions) != 1 || (*got.Extensions[0].VersionsByMajor)["18"] != "0.8.1" {
		t.Errorf("catalog: %+v", got)
	}
}

// createdServer answers every request with 201 and body, and records the requests.
func createdServer(t *testing.T, body string) (*httptest.Server, *[]string) {
	t.Helper()
	var calls []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		calls = append(calls, r.Method+" "+r.URL.Path+" "+strings.TrimSpace(string(b)))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv, &calls
}
