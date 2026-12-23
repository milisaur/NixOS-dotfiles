package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestMarkdownChecklistImport(t *testing.T) {
	desc := "Block A\r\n- [ ] Read\r\n* [X] Review\n+ [ ] Practice\n1. [x] Done\n[ ] Standalone\n• Bullet\n- Plain\n- [ ] Read\n```\n- [ ] literal code\n```\n<div>More notes</div><ul><li>HTML item</li></ul>"
	old := []Checklist{{ID: "existing", Text: "Read", Completed: true}, {ID: "review", Text: "Review", Completed: false}, {ID: "manual", Text: "Manual", Completed: true}}
	got := checklistFor(desc, old)
	want := []Checklist{{ID: "existing", Text: "Read", Completed: true}, {ID: "review", Text: "Review", Completed: false}, {ID: "manual", Text: "Manual", Completed: true}, {Text: "Practice"}, {Text: "Done", Completed: true}, {Text: "Standalone"}, {Text: "Bullet"}, {Text: "Plain"}, {Text: "HTML item"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v want %#v", got, want)
	}
	prose, _ := descriptionParts(desc)
	for _, part := range []string{"Block A", "More notes", "- [ ] literal code"} {
		if !strings.Contains(prose, part) {
			t.Fatal("lost prose", part)
		}
	}
	if strings.Contains(prose, "HTML item") || strings.Contains(prose, "Review") {
		t.Fatal("duplicated checklist in notes", prose)
	}
}
func TestCompactMarkerUpgradeAndSafety(t *testing.T) {
	ev := mkEvent(t)
	ns, date := "my-library", "2026-12-19"
	h := hashKey(ev.Key)
	id := taskID(ns, date, h)
	legacy := Task{ID: id, Text: ev.Title, Type: "todo", Tags: []string{"cal", "quest"}, Notes: marker(ns, date, h) + "\n12:00 – 13:00 (Europe/Berlin)\n\n" + ev.Description, Checklist: []Checklist{{ID: "read", Text: "Read", Completed: true}, {ID: "solve", Text: "Solve"}}}
	a, e := plan([]Event{ev}, []Task{legacy}, ns, date, "cal", "quest", false)
	if e != nil || len(a) != 1 || a[0].Kind != "update" || a[0].ID != id {
		t.Fatalf("not an in-place upgrade: %v %v", a, e)
	}
	if _, ok := a[0].Payload["checklist"]; ok {
		t.Fatal("unchanged checklist should not be sent")
	}
	legacy.Notes = a[0].Payload["notes"].(string)
	if !strings.HasSuffix(legacy.Notes, compactMarker(date, h)) || strings.Contains(legacy.Notes, "- Read") || !owned(legacy, ns, date, "cal") {
		t.Fatal("invalid new notes", legacy.Notes)
	}
	if owned(legacy, ns, "2026-12-20", "cal") || owned(legacy, "another-library", date, "cal") || owned(legacy, ns, date, "other") {
		t.Fatal("ownership weakened")
	}
	a, e = plan([]Event{ev}, []Task{legacy}, ns, date, "cal", "quest", false)
	if e != nil || len(a) != 0 {
		t.Fatalf("not idempotent %v %v", a, e)
	}
	other := legacy
	other.ID = "manual"
	if _, e = plan([]Event{ev}, []Task{legacy, other}, ns, date, "cal", "quest", false); e == nil {
		t.Fatal("copied marker should block")
	}
	previous := legacy
	previous.ID = taskID(ns, "2026-12-18", h)
	previous.Notes = "old\n" + compactMarker("2026-12-18", h)
	a, e = plan([]Event{ev}, []Task{previous}, ns, date, "cal", "quest", true)
	if e != nil || len(a) != 1 || a[0].Kind != "create" {
		t.Fatal("prior-day marker collision", a, e)
	}
	legacy.Completed = true
	legacy.Notes = marker(ns, date, h)
	a, e = plan([]Event{ev}, []Task{legacy}, ns, date, "cal", "quest", true)
	if e != nil || len(a) != 0 {
		t.Fatal("completed legacy-format task updated")
	}
}
func migrationFixture(t *testing.T) ([]Task, []Event, MigrationOptions) {
	ev := mkEvent(t)
	id := taskID("my-library", "2026-12-19", hashKey(ev.Key))
	source := Task{ID: "old", UserID: "u", Text: "Math old", Type: "todo", Tags: []string{"cal"}, Notes: "Claude notes", Checklist: []Checklist{{ID: "old-read", Text: "Read", Completed: true}, {ID: "old-extra", Text: "Extra", Completed: true}}}
	target := Task{ID: id, UserID: "u", Text: "Math", Type: "todo", Tags: []string{"cal"}, Notes: notesFor(ev, compactMarker("2026-12-19", hashKey(ev.Key))), Checklist: []Checklist{{ID: "new-read", Text: "Read"}, {ID: "manual", Text: "Manual", Completed: true}}}
	return []Task{source, target}, []Event{ev}, MigrationOptions{Legacy: source.ID, Target: target.ID}
}
func TestMigrationPlanAndToken(t *testing.T) {
	tasks, ev, opt := migrationFixture(t)
	a, token, _, e := migrationPlan(tasks, ev, "my-library", "2026-12-19", "u", "cal", opt)
	if e != nil || !hashPattern.MatchString(token) || a.ID != opt.Target {
		t.Fatalf("%v %s %v", a, token, e)
	}
	got := a.Payload["checklist"].([]Checklist)
	want := []Checklist{{ID: "new-read", Text: "Read", Completed: true}, {ID: "manual", Text: "Manual", Completed: true}, {Text: "Extra", Completed: true}}
	if !reflect.DeepEqual(got, want) {
		t.Fatal(got)
	}
	tasks[0].Notes += " changed"
	_, newToken, _, e := migrationPlan(tasks, ev, "my-library", "2026-12-19", "u", "cal", opt)
	if e != nil || token == newToken {
		t.Fatal("confirmation did not bind source")
	}
	tasks[1].Checklist = got
	a, _, _, e = migrationPlan(tasks, ev, "my-library", "2026-12-19", "u", "cal", opt)
	if e != nil || a.Kind != "" {
		t.Fatal("migration not idempotent")
	}
}
func TestMigrationRejectsUnsafeTasks(t *testing.T) {
	for _, caseName := range []string{"foreign", "untagged", "group", "managed", "completed target", "duplicate labels", "not current"} {
		t.Run(caseName, func(t *testing.T) {
			tasks, ev, opt := migrationFixture(t)
			switch caseName {
			case "foreign":
				tasks[0].UserID = "someone"
			case "untagged":
				tasks[0].Tags = nil
			case "group":
				tasks[0].Group.ID = "group"
			case "managed":
				tasks[0].Notes = "[S2:foreign]"
			case "completed target":
				tasks[1].Completed = true
			case "duplicate labels":
				tasks[0].Checklist = append(tasks[0].Checklist, tasks[0].Checklist[0])
			case "not current":
				ev = nil
			}
			if _, _, _, e := migrationPlan(tasks, ev, "my-library", "2026-12-19", "u", "cal", opt); e == nil {
				t.Fatal("unsafe migration accepted")
			}
		})
	}
}
func TestMigrationRequiresConfirmationAndPreservesSource(t *testing.T) {
	tasks, ev, opt := migrationFixture(t)
	remote := map[string]Task{tasks[0].id(): tasks[0], tasks[1].id(): tasks[1]}
	writes := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, "/tasks/")
		task, ok := remote[id]
		if !ok {
			w.WriteHeader(404)
			return
		}
		if r.Method == "PUT" {
			writes++
			if id != opt.Target {
				t.Error("wrong task modified")
			}
			var body struct {
				Checklist []Checklist `json:"checklist"`
			}
			if e := json.NewDecoder(r.Body).Decode(&body); e != nil {
				t.Error(e)
			}
			for i := range body.Checklist {
				if body.Checklist[i].ID == "" {
					body.Checklist[i].ID = fmt.Sprintf("assigned-%d", i)
				}
			}
			task.Checklist = body.Checklist
			remote[id] = task
		} else if r.Method != "GET" {
			t.Error("unexpected mutation", r.Method)
		}
		json.NewEncoder(w).Encode(map[string]any{"success": true, "data": task})
	}))
	defer s.Close()
	h := Habitica{base: s.URL, user: "u", key: "k", http: s.Client()}
	ctx := context.Background()
	_, token, _, e := migrationPlan(tasks, ev, "my-library", "2026-12-19", "u", "cal", opt)
	if e != nil {
		t.Fatal(e)
	}
	if e = runMigration(ctx, &h, tasks, ev, "my-library", "2026-12-19", "u", "cal", opt, false); e != nil || writes != 0 {
		t.Fatal("preview wrote", e)
	}
	opt.Confirm = "wrong"
	if e = runMigration(ctx, &h, tasks, ev, "my-library", "2026-12-19", "u", "cal", opt, true); e == nil || writes != 0 {
		t.Fatal("bad confirmation accepted")
	}
	opt.Confirm = token
	changed := tasks[0]
	changed.Notes += " changed"
	remote[opt.Legacy] = changed
	if e = runMigration(ctx, &h, tasks, ev, "my-library", "2026-12-19", "u", "cal", opt, true); e == nil || writes != 0 {
		t.Fatal("source changed but write permitted")
	}
	remote[opt.Legacy] = tasks[0]
	if e = runMigration(ctx, &h, tasks, ev, "my-library", "2026-12-19", "u", "cal", opt, true); e != nil || writes != 1 {
		t.Fatal("migration failed", e)
	}
	if !reflect.DeepEqual(remote[opt.Legacy], tasks[0]) || !remote[opt.Target].Checklist[0].Completed {
		t.Fatal("source changed or completion lost")
	}
}
func TestUpgradeKeepsConfigAndSnapshot(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	data := `{"listen":"127.0.0.1:8787","database":"test.db","instance":"existing-instance","calendar_tag":"📅 Kalender","quest_tag":"⚡ Quest","meal_titles":["Lunch"],"calendar_url_file":"secrets/calendar-url","habitica_user_file":"secrets/habitica-user","habitica_key_file":"secrets/habitica-key"}`
	if e := os.WriteFile(path, []byte(data), 0600); e != nil {
		t.Fatal(e)
	}
	c, e := loadConfig(path)
	if e != nil || c.Instance != "existing-instance" {
		t.Fatal(c, e)
	}
	db, e := openDB(filepath.Join(dir, c.Database))
	if e != nil {
		t.Fatal(e)
	}
	// A v0.1 snapshot did not store diff fields.
	_, e = db.Exec(`INSERT INTO snapshot(id,body) VALUES(1,'{"Date":"2026-12-19","Actions":[{"Kind":"update","ID":"legacy","Title":"Math"}]}')`)
	if e != nil {
		t.Fatal(e)
	}
	db.Close()
	db, e = openDB(filepath.Join(dir, c.Database))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	s, e := read(db)
	if e != nil || len(s.Actions) != 1 || s.Actions[0].ID != "legacy" {
		t.Fatal("previous snapshot lost", s, e)
	}
	b, e := os.ReadFile(path)
	if e != nil || string(b) != data {
		t.Fatal("config changed")
	}
}

func TestChecklistVerificationRejectsLostCompletion(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"success":true,"data":{"type":"todo","checklist":[{"id":"same","text":"Read","completed":false}]}}`)
	}))
	defer server.Close()
	h := Habitica{base: server.URL, user: "u", key: "k", http: server.Client()}
	if e := h.verifyChecklist(context.Background(), "/tasks/test", []Checklist{{ID: "same", Text: "Read", Completed: true}}); e == nil {
		t.Fatal("lost completion not detected")
	}
}
