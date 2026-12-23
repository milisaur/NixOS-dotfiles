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

func habitTestTime(t *testing.T, s string) time.Time {
	t.Helper()
	v, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t.Fatal(err)
	}
	return v
}
func habitPtr[T any](v T) *T { return &v }
func habitTestUser(cron string, start int, sleep bool) habitUser {
	var u habitUser
	u.LastCron = json.RawMessage(fmt.Sprintf("%q", cron))
	u.Preferences.DayStart = &start
	u.Preferences.Sleep = sleep
	return u
}
func TestHabitCollectionReadOnlyIdempotentAndArchive(t *testing.T) {
	db, err := openDB(filepath.Join(t.TempDir(), "old.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	// Existing calendar snapshot must survive analytics.
	if err = save(db, Snapshot{Date: "2026-12-23", Message: "keep me"}); err != nil {
		t.Fatal(err)
	}
	phase := 1
	requests := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if r.Method != "GET" || r.Header.Get("x-api-user") != "mili" || r.Header.Get("x-api-key") != "fake" {
			t.Error("unexpected request")
		}
		var data string
		switch r.URL.RequestURI() {
		case "/user?userFields=lastCron,preferences":
			data = `{"lastCron":"2026-12-23T08:00:00+01:00","preferences":{"dayStart":4,"sleep":false}}`
		case "/tags":
			data = `[{"id":"music","name":"Music"},{"id":"home","name":"Home"}]`
		case "/tasks/user?type=habits":
			switch phase {
			case 1:
				data = `[{"id":"habit1","text":"Trumpet <script>","type":"habit","tags":["music"],"history":[{"date":"2026-12-22T13:00:00+01:00","scoredUp":2,"scoredDown":0},{"date":1798020000000,"scoredUp":19,"scoredDown":0},{"date":"2026-12-21T18:00:00+01:00","value":-1},{"date":"2026-12-23T09:00:00+01:00","scoredUp":1,"scoredDown":1}]}]`
			case 2:
				data = `[{"id":"habit1","text":"Trumpet renamed","type":"habit","tags":["music"],"history":[{"date":"2026-12-23T15:00:00+01:00","scoredUp":4,"scoredDown":1}]}]`
			default:
				data = `[]`
			}
		case "/tasks/user?type=dailys":
			if phase == 4 {
				http.Error(w, "unavailable", 503)
				return
			}
			if phase == 1 {
				data = `[{"_id":"d1","text":"Morning","type":"daily","tags":["home"],"isDue":true,"completed":false,"checklist":[{"completed":true},{"completed":false}],"streak":2,"history":[{"date":"2026-12-20T13:00:00+01:00","isDue":true,"completed":true},{"date":"2026-12-21T08:00:00+01:00","isDue":true,"completed":false}]},{"id":"d2","text":"Rest","type":"daily","isDue":false,"completed":false},{"id":"d3","text":"Unknown due","type":"daily","completed":true}]`
			} else {
				data = `[{"id":"d1","text":"Morning","type":"daily","tags":["home"],"isDue":true,"completed":true,"streak":3}]`
			}
		default:
			t.Error("unexpected endpoint", r.URL)
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"success":true,"data":%s}`, data)
	}))
	defer srv.Close()
	h := &Habitica{base: srv.URL, user: "mili", key: "fake", http: srv.Client()}
	first := habitTestTime(t, "2026-12-23T10:00:00+01:00")
	later := habitTestTime(t, "2026-12-23T16:00:00+01:00")
	collect := func(now time.Time) error {
		return collectHabits(context.Background(), h, db, func() time.Time { return now })
	}
	if err = collect(first); err != nil {
		t.Fatal(err)
	}
	if err = collect(first); err != nil {
		t.Fatal(err)
	}
	v, err := habitViewData(db, first, 7, "", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if v.Due != 1 || v.Done != 0 || v.Positive != 3 || v.Negative != 1 || v.Active != 4 || v.PositiveRecords != 2 {
		t.Fatalf("unexpected first view %+v", v)
	}
	for _, row := range v.Rows {
		if row.ID == "d1" && (row.Reported != 1 || row.Cells[3].Status != "reported" || row.Cells[2].Status != "unknown") {
			t.Fatalf("historical record misclassified: %+v", row)
		}
	}
	w := httptest.NewRecorder()
	webHandler(db).ServeHTTP(w, httptest.NewRequest("GET", "/habits?days=7&tag=Music", nil))
	body := w.Body.String()
	if w.Code != 200 || !strings.Contains(body, "Trumpet &lt;script&gt;") || strings.Contains(body, "Trumpet <script>") || strings.Contains(body, "Unknown due") {
		t.Fatalf("bad rendered view %d: %s", w.Code, body)
	}
	phase = 2
	if err = collect(later); err != nil {
		t.Fatal(err)
	}
	v, err = habitViewData(db, later, 7, "", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if v.Due != 1 || v.Done != 1 || v.Positive != 6 || v.Negative != 1 || v.Active != 2 || v.Rate != "100%" {
		t.Fatalf("bad update %+v", v)
	}
	v, err = habitViewData(db, later, 7, "Home", "daily", []string{"2026-12-23"})
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Rows) != 1 || v.Due != 0 || v.Rate != "—" || v.Rows[0].Cells[0].Status != "off" {
		t.Fatalf("pause/filter %+v", v)
	}
	phase = 3
	if err = collect(later); err != nil {
		t.Fatal(err)
	}
	v, err = habitViewData(db, later, 7, "Music", "habit", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Rows) != 1 || v.Rows[0].Active || v.Rows[0].Title != "Trumpet renamed" || v.Positive != 6 {
		t.Fatalf("archive lost %+v", v)
	}
	phase = 4
	if err = collect(later); err == nil {
		t.Fatal("failed collection was accepted")
	}
	v, err = habitViewData(db, later, 7, "Music", "habit", nil)
	if err != nil || v.Positive != 6 {
		t.Fatal("failure changed history", err, v)
	}
	if err = storeHabits(db, "other", habitUser{}, nil, nil, later); err == nil {
		t.Fatal("account mixing allowed")
	}
	s, err := read(db)
	if err != nil || s.Message != "keep me" {
		t.Fatal("old snapshot changed", err, s)
	}
	if requests != 20 {
		t.Fatalf("expected 20 read-only requests, got %d", requests)
	}
	w = httptest.NewRecorder()
	webHandler(db).ServeHTTP(w, httptest.NewRequest("POST", "/habits", nil))
	if w.Code != 405 {
		t.Fatal(w.Code)
	}
}

func TestHabitWearUnknownAndReset(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.db")
	db, err := openDB(path)
	if err != nil {
		t.Fatal(err)
	}
	now := habitTestTime(t, "2026-12-24T02:00:00+01:00")
	day, note := habitDailyDay(habitTestUser("2026-12-23T09:00:00+01:00", 4, false), now, time.FixedZone("Berlin", 3600))
	if day != "2026-12-23" {
		t.Fatal(day, note)
	}
	task := habitTask{Task: Task{ID: "d", Type: "daily", Text: "Rest"}, Due: habitPtr(true), Done: habitPtr(true)}
	if err = storeHabits(db, "mili", habitTestUser("2026-12-23T09:00:00+01:00", 4, true), nil, []habitTask{task}, now); err != nil {
		t.Fatal(err)
	}
	now = habitTestTime(t, "2026-12-24T10:00:00+01:00")
	if err = storeHabits(db, "mili", habitTestUser("2026-12-23T09:00:00+01:00", 4, false), nil, []habitTask{task}, now); err != nil {
		t.Fatal(err)
	}
	db.Close()
	db, err = openDB(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	v, err := habitViewData(db, now, 7, "", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if v.Due != 0 || len(v.Rows) != 1 || v.Rows[0].Cells[0].Status != "unknown" || v.Rows[0].Cells[1].Status != "off" || !strings.Contains(v.Note, "reset") {
		t.Fatalf("reset/persistence %+v", v)
	}
	ms, ok := parseHabitDate(json.RawMessage("1766505600000"))
	if !ok || ms.UnixMilli() != 1766505600000 {
		t.Fatal("Unix ms")
	}
	if _, ok = parseHabitDate(json.RawMessage("null")); ok {
		t.Fatal("null date")
	}
}

func TestHabitsEmptyAndMigration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.db")
	db, err := openDB(path)
	if err != nil {
		t.Fatal(err)
	}
	// Simulate older on-disk schema (all existing tables remain intact).
	if err = save(db, Snapshot{Date: "2026-12-23", Message: "old data"}); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec("DROP TABLE habit_observatory_day; DROP TABLE habit_observatory_task; DROP TABLE habit_observatory_meta;"); err != nil {
		t.Fatal(err)
	}
	db.Close()
	db, err = openDB(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s, err := read(db)
	if err != nil || s.Message != "old data" {
		t.Fatal("migration lost data", err)
	}
	w := httptest.NewRecorder()
	webHandler(db).ServeHTTP(w, httptest.NewRequest("GET", "/habits", nil))
	if w.Code != 200 || !strings.Contains(w.Body.String(), "No habit history yet") {
		t.Fatal(w.Code, w.Body.String())
	}
	if habitFilterDays("garbage") != 30 || habitFilterDays("365") != 365 || validHabitDate("2026-02-30") {
		t.Fatal("invalid input")
	}
}
