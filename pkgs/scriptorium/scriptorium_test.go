package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func day(t *testing.T) time.Time {
	t.Helper()
	l, e := time.LoadLocation("Europe/Berlin")
	if e != nil {
		t.Fatal(e)
	}
	return time.Date(2026, 12, 19, 12, 0, 0, 0, l)
}
func TestCalendarRecurrenceAndFilters(t *testing.T) {
	d := day(t)
	raw := `BEGIN:VCALENDAR
VERSION:2.0
BEGIN:VEVENT
UID:weekly
DTSTART;TZID=Europe/Berlin:20261212T090000
DTEND;TZID=Europe/Berlin:20261212T101000
RRULE:FREQ=WEEKLY;COUNT=3
SUMMARY:Math
DESCRIPTION:QUEST\n- Review limits\n- Solve 
 one exercise
END:VEVENT
BEGIN:VEVENT
UID:weekly
RECURRENCE-ID;TZID=Europe/Berlin:20261219T090000
DTSTART;TZID=Europe/Berlin:20261219T110000
DTEND;TZID=Europe/Berlin:20261219T121000
SUMMARY:Rescheduled math
DESCRIPTION:QUEST\n- Review
END:VEVENT
BEGIN:VEVENT
UID:cancel
DTSTART;TZID=Europe/Berlin:20261218T090000
DTEND;TZID=Europe/Berlin:20261218T100000
RRULE:FREQ=DAILY;COUNT=4
EXDATE;TZID=Europe/Berlin:20261219T090000
SUMMARY:Excluded
END:VEVENT
BEGIN:VEVENT
UID:utc
DTSTART:20261219T140000Z
DTEND:20261219T150000Z
SUMMARY:Appointment
END:VEVENT
BEGIN:VEVENT
UID:meal
DTSTART:20261219T120000
SUMMARY:Lunch
END:VEVENT
BEGIN:VEVENT
UID:optional
DTSTART:20261219T180000
SUMMARY:Study (optional)
END:VEVENT
BEGIN:VEVENT
UID:all
DTSTART;VALUE=DATE:20261219
SUMMARY:All-day
END:VEVENT
END:VCALENDAR`
	events, e := calendarEvents(strings.NewReader(raw), d, d.Location(), []string{"Lunch"})
	if e != nil {
		t.Fatal(e)
	}
	if len(events) != 2 || events[0].Title != "Rescheduled math" || events[0].Start.Hour() != 11 || !events[0].Quest || events[1].Start.Hour() != 15 {
		t.Fatalf("unexpected events: %#v", events)
	}
}
func TestCalendarMalformed(t *testing.T) {
	d := day(t)
	for _, s := range []string{"<html>error</html>", "BEGIN:VCALENDAR\nBEGIN:VEVENT\nUID:x\nEND:VEVENT", "BEGIN:VCALENDAR\nBEGIN:VEVENT\nUID:x\nSUMMARY:Oops\nEND:VEVENT\nEND:VCALENDAR"} {
		if _, e := calendarEvents(strings.NewReader(s), d, d.Location(), nil); e == nil {
			t.Fatal("accepted incomplete/invalid calendar")
		}
	}
}
func mkEvent(t *testing.T) Event {
	d := day(t)
	return Event{Key: "event-id", Title: "Math", Description: "QUEST\n- Read\n- Solve", Start: d, End: d.Add(time.Hour), Quest: true}
}
func TestPlanOwnershipAndIdempotence(t *testing.T) {
	ev := mkEvent(t)
	ns, date := "my-library", "2026-12-19"
	actions, e := plan([]Event{ev}, nil, ns, date, "cal", "quest", false)
	if e != nil || len(actions) != 1 || actions[0].Kind != "create" {
		t.Fatalf("%v %v", actions, e)
	}
	a := actions[0]
	task := Task{ID: a.ID, Type: "todo", Text: ev.Title, Notes: a.Payload["notes"].(string), Tags: a.Payload["tags"].([]string), Checklist: a.Payload["checklist"].([]Checklist)}
	task.Checklist[0].Completed = true
	actions, e = plan([]Event{ev}, []Task{task}, ns, date, "cal", "quest", false)
	if e != nil || len(actions) != 0 {
		t.Fatalf("not idempotent %v %v", actions, e)
	}
	ev.Description += "\n- Check"
	actions, e = plan([]Event{ev}, []Task{task}, ns, date, "cal", "quest", false)
	if e != nil || len(actions) != 1 || actions[0].Kind != "update" || !actions[0].Payload["checklist"].([]Checklist)[0].Completed {
		t.Fatalf("checklist lost %v %v", actions, e)
	}
	task.Completed = true
	actions, e = plan([]Event{ev}, []Task{task}, ns, date, "cal", "quest", true)
	if e != nil || len(actions) != 0 {
		t.Fatal("completed task modified")
	}
	task.Completed = false
	task.Notes = "human task"
	if _, e = plan([]Event{ev}, []Task{task}, ns, date, "cal", "quest", true); e == nil {
		t.Fatal("unowned collision allowed")
	}
}
func TestDeletionGuards(t *testing.T) {
	ev := mkEvent(t)
	ns, date := "my-library", "2026-12-19"
	h := hashKey("gone")
	ownedTask := Task{ID: taskID(ns, date, h), Text: "Gone", Notes: marker(ns, date, h) + "\nold", Type: "todo", Tags: []string{"cal"}}
	manual := Task{ID: "manual", Text: "Mine", Type: "todo", Tags: []string{"cal"}}
	old := ownedTask
	old.ID = taskID(ns, "2026-12-18", h)
	old.Notes = marker(ns, "2026-12-18", h)
	a, e := plan([]Event{ev}, []Task{ownedTask, manual, old}, ns, date, "cal", "quest", true)
	if e != nil || len(a) != 2 || a[1].ID != ownedTask.ID || a[1].Kind != "delete" {
		t.Fatalf("%v %v", a, e)
	}
	if _, e = plan(nil, []Task{ownedTask}, ns, date, "cal", "quest", true); e == nil {
		t.Fatal("empty feed deletion")
	}
	a, e = plan([]Event{ev}, []Task{ownedTask}, ns, date, "cal", "quest", false)
	if e != nil || len(a) != 1 {
		t.Fatal("deletion enabled implicitly")
	}
}
func TestHabiticaAuthStopAndRead(t *testing.T) {
	calls := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Header.Get("x-api-user") != "u" || r.Header.Get("x-api-key") != "k" || r.Header.Get("x-client") != "u-Scriptorium" {
			t.Error("missing headers")
		}
		if calls == 2 {
			w.WriteHeader(403)
			return
		}
		fmt.Fprint(w, `{"success":true,"data":{"stats":{"lvl":3,"gp":4,"hp":5}}}`)
	}))
	defer s.Close()
	h := Habitica{base: s.URL, user: "u", key: "k", http: s.Client()}
	var u User
	if e := h.request(context.Background(), "GET", "/user", nil, &u); e != nil || u.Stats.Level != 3 {
		t.Fatalf("response: %v %v", u, e)
	}
	if e := h.request(context.Background(), "GET", "/tags", nil, nil); e == nil {
		t.Fatal("accepted forbidden")
	}
	if e := h.request(context.Background(), "GET", "/user", nil, nil); e == nil || calls != 2 {
		t.Fatal("client did not stop")
	}
}
func TestSQLiteDashboard(t *testing.T) {
	db, e := openDB(filepath.Join(t.TempDir(), "data.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	handler := webHandler(db)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if w.Code != 200 || !strings.Contains(w.Body.String(), "Welcome to Scriptorium") {
		t.Fatal("empty dashboard")
	}
	if e = demo(db); e != nil {
		t.Fatal(e)
	}
	s, e := read(db)
	if e != nil || len(s.Events) != 3 {
		t.Fatal("missing snapshot")
	}
	s.Events[0].Title = "<script>alert(1)</script>"
	if e = save(db, s); e != nil {
		t.Fatal(e)
	}
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest("GET", "/dashboard", nil))
	if w.Code != 200 || !strings.Contains(w.Body.String(), "&lt;script&gt;") || strings.Contains(w.Body.String(), "<script>alert") {
		t.Fatal("HTML escaping failed")
	}
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest("POST", "/dashboard", nil))
	if w.Code != 405 {
		t.Fatal("write route accepted")
	}
	b, e := json.Marshal(s)
	if e != nil || len(b) == 0 {
		t.Fatal("snapshot serialization")
	}
}

func TestApplyRechecksAndVerifies(t *testing.T) {
	ev := mkEvent(t)
	a, e := plan([]Event{ev}, nil, "my-library", "2026-12-19", "cal", "quest", false)
	if e != nil {
		t.Fatal(e)
	}
	var remote *Task
	writes := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			if remote == nil {
				w.WriteHeader(404)
				return
			}
			json.NewEncoder(w).Encode(map[string]any{"success": true, "data": remote})
			return
		}
		writes++
		if r.Method == "POST" {
			var v Task
			if e := json.NewDecoder(r.Body).Decode(&v); e != nil {
				t.Error(e)
			}
			remote = &v
			json.NewEncoder(w).Encode(map[string]any{"success": true, "data": remote})
			return
		}
		if r.Method == "PUT" {
			var payload Task
			json.NewDecoder(r.Body).Decode(&payload)
			remote.Text = payload.Text
			remote.Notes = payload.Notes
			remote.Tags = payload.Tags
			json.NewEncoder(w).Encode(map[string]any{"success": true, "data": remote})
			return
		}
		if r.Method == "DELETE" {
			remote = nil
			fmt.Fprint(w, `{"success":true,"data":{}}`)
			return
		}
		t.Error("unexpected method", r.Method)
	}))
	defer server.Close()
	h := Habitica{base: server.URL, user: "u", key: "k", http: server.Client()}
	if e = h.apply(context.Background(), a[0]); e != nil || writes != 1 {
		t.Fatalf("create: %v", e)
	}
	if e = h.apply(context.Background(), a[0]); e == nil || writes != 1 {
		t.Fatal("duplicate create not blocked")
	}
	ev.Title = "Renamed"
	a, e = plan([]Event{ev}, []Task{*remote}, "my-library", "2026-12-19", "cal", "quest", false)
	if e != nil || len(a) != 1 {
		t.Fatalf("update plan: %v", e)
	}
	if e = h.apply(context.Background(), a[0]); e != nil || writes != 2 || remote.Text != "Renamed" {
		t.Fatalf("update: %v", e)
	}
	a, e = plan([]Event{{Key: "different", Title: "New", Start: ev.Start, End: ev.End}}, []Task{*remote}, "my-library", "2026-12-19", "cal", "quest", true)
	if e != nil || len(a) != 2 {
		t.Fatal("delete plan")
	}
	remote.Completed = true
	if e = h.apply(context.Background(), a[1]); e == nil || writes != 2 {
		t.Fatal("concurrent completion overwritten")
	}
	remote.Completed = false
	if e = h.apply(context.Background(), a[1]); e != nil || writes != 3 || remote != nil {
		t.Fatalf("delete: %v", e)
	}
}
