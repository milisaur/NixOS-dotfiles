package main

// Habit Observatory has its own additive tables and never sends writes to Habitica.
import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const habitDayLayout = "2006-01-02"

type habitHistory struct {
	Date json.RawMessage `json:"date"`
	Up   *int            `json:"scoredUp"`
	Down *int            `json:"scoredDown"`
	Done *bool           `json:"completed"`
}
type habitTask struct {
	Task
	Due     *bool          `json:"isDue"`
	Done    *bool          `json:"completed"`
	Streak  *int           `json:"streak"`
	History []habitHistory `json:"history"`
}
type habitUser struct {
	LastCron    json.RawMessage `json:"lastCron"`
	Preferences struct {
		DayStart *int `json:"dayStart"`
		Sleep    bool `json:"sleep"`
	} `json:"preferences"`
}

func habitsInit(db *sql.DB) error {
	_, err := db.Exec(`
CREATE TABLE IF NOT EXISTS habit_observatory_meta (
 id INTEGER PRIMARY KEY CHECK(id=1), account TEXT NOT NULL, fetched_at TEXT NOT NULL, daily_note TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS habit_observatory_task (
 id TEXT PRIMARY KEY, kind TEXT NOT NULL CHECK(kind IN ('habit','daily')),
 title TEXT NOT NULL, tags TEXT NOT NULL, active INTEGER NOT NULL,
 streak INTEGER
);
CREATE TABLE IF NOT EXISTS habit_observatory_day (
 task_id TEXT NOT NULL, day TEXT NOT NULL, recorded_ms INTEGER NOT NULL,
 status TEXT NOT NULL CHECK(status IN ('done','open','off','unknown','clicks','reported')),
 positive INTEGER, negative INTEGER, checklist_done INTEGER, checklist_total INTEGER,
 PRIMARY KEY(task_id,day)
);
CREATE INDEX IF NOT EXISTS habit_observatory_day_date ON habit_observatory_day(day);
`)
	return err
}

func parseHabitDate(raw json.RawMessage) (time.Time, bool) {
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return time.Time{}, false
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		t, err := time.Parse(time.RFC3339Nano, s)
		if err == nil {
			return t, true
		}
		return time.Time{}, false
	}
	var ms int64
	if json.Unmarshal(raw, &ms) != nil || ms <= 0 {
		return time.Time{}, false
	}
	return time.UnixMilli(ms), true
}

// Habitica may still show yesterday's Dailies until cron runs. Use the
// account's configured day boundary; don't force cron or guess a date.
func habitLogicalDay(t time.Time, loc *time.Location, start int) string {
	t = t.In(loc)
	if t.Hour() < start {
		t = t.AddDate(0, 0, -1)
	}
	return t.Format(habitDayLayout)
}

func habitDailyDay(u habitUser, now time.Time, loc *time.Location) (string, string) {
	if u.Preferences.DayStart == nil || *u.Preferences.DayStart < 0 || *u.Preferences.DayStart > 23 {
		return "", "Daily date not verified: Habitica day-start preference unavailable."
	}
	cron, ok := parseHabitDate(u.LastCron)
	start := *u.Preferences.DayStart
	day := habitLogicalDay(now, loc, start)
	if !ok || cron.After(now) || habitLogicalDay(cron, loc, start) != day {
		return "", "Daily date not verified: waiting for Habitica's daily reset."
	}
	if u.Preferences.Sleep {
		return day, "Habitica is in Rest mode; today's Dailies are excluded."
	}
	return day, "Daily observations use Habitica's day start in Europe/Berlin."
}

func habitCollect(c Config, db *sql.DB) error {
	// Same lock as sync/tomorrow: no competing API calls or premature retries.
	lock, err := os.OpenFile(c.Database+".sync.lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return fmt.Errorf("Habit collection deferred: another sync is running")
	}
	defer syscall.Flock(int(lock.Fd()), syscall.LOCK_UN)
	user, err := secret(c.HabiticaUserFile, "habitica-user")
	if err != nil {
		return err
	}
	key, err := secret(c.HabiticaKeyFile, "habitica-key")
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	h := &Habitica{base: "https://habitica.com/api/v3", user: user, key: key, http: httpClient(), delay: 2100 * time.Millisecond}
	return collectHabits(ctx, h, db, time.Now)
}

func collectHabits(ctx context.Context, h *Habitica, db *sql.DB, clock func() time.Time) error {
	var u habitUser
	var tags []Tag
	var habits, dailies []habitTask
	// Separate new API model avoids changing equality checks in the existing sync.
	for _, r := range []struct {
		path string
		out  any
	}{
		{"/user?userFields=lastCron,preferences", &u},
		{"/tags", &tags}, {"/tasks/user?type=habits", &habits}, {"/tasks/user?type=dailys", &dailies},
	} {
		if err := h.request(ctx, http.MethodGet, r.path, nil, r.out); err != nil {
			return err
		}
	}
	if tags == nil || habits == nil || dailies == nil {
		return fmt.Errorf("incomplete Habitica habit collection")
	}
	seen := map[string]bool{}
	for _, group := range []struct {
		kind  string
		tasks []habitTask
	}{{"habit", habits}, {"daily", dailies}} {
		for _, t := range group.tasks {
			if t.Type != group.kind || t.id() == "" || seen[t.id()] {
				return fmt.Errorf("unexpected or duplicate Habitica task")
			}
			seen[t.id()] = true
		}
	}
	return storeHabits(db, h.user, u, tags, append(habits, dailies...), clock())
}

func storeHabits(db *sql.DB, account string, u habitUser, tags []Tag, tasks []habitTask, now time.Time) error {
	loc, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		return err
	}
	day, note := habitDailyDay(u, now, loc)
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var old string
	err = tx.QueryRow("SELECT account FROM habit_observatory_meta WHERE id=1").Scan(&old)
	if err != nil && err != sql.ErrNoRows {
		return err
	}
	if err == nil && old != account {
		return fmt.Errorf("Habit Observatory belongs to a different Habitica account")
	}
	if _, err = tx.Exec("UPDATE habit_observatory_task SET active=0"); err != nil {
		return err
	}
	tagNames := map[string]string{}
	for _, tag := range tags {
		tagNames[tag.ID] = tag.Name
	}
	for _, t := range tasks {
		names := []string{}
		for _, id := range t.Tags {
			if name, ok := tagNames[id]; ok && name != "" {
				names = append(names, name)
			}
		}
		sort.Strings(names)
		encoded, err := json.Marshal(names)
		if err != nil {
			return err
		}
		_, err = tx.Exec(`INSERT INTO habit_observatory_task(id,kind,title,tags,active,streak) VALUES(?,?,?,?,1,?)
ON CONFLICT(id) DO UPDATE SET kind=excluded.kind,title=excluded.title,tags=excluded.tags,active=1,streak=excluded.streak`,
			t.id(), t.Type, t.Text, string(encoded), t.Streak)
		if err != nil {
			return err
		}
		if t.Type == "habit" {
			for _, entry := range t.History {
				at, ok := parseHabitDate(entry.Date)
				if !ok || at.After(now) || (entry.Up == nil && entry.Down == nil) ||
					(entry.Up != nil && *entry.Up < 0) || (entry.Down != nil && *entry.Down < 0) {
					continue
				}
				// Counts are cumulative for the API history entry, never additive.
				// A repeated import updates in place and preserves days no longer returned.
				if err = habitUpsertDay(tx, t.id(), at.In(loc).Format(habitDayLayout), at.UnixMilli(), "clicks", entry.Up, entry.Down, nil, nil); err != nil {
					return err
				}
			}
		} else {
			// A completed historical record is useful as a signal, but its API
			// timestamp can represent a late check. Incomplete history entries
			// are created during cron and cannot be mapped confidently to a date.
			for _, entry := range t.History {
				at, ok := parseHabitDate(entry.Date)
				if !ok || at.After(now) || entry.Done == nil || !*entry.Done {
					continue
				}
				if err = habitUpsertDay(tx, t.id(), at.In(loc).Format(habitDayLayout), at.UnixMilli(), "reported", nil, nil, nil, nil); err != nil {
					return err
				}
			}
			if day == "" {
				continue
			}
			status := "unknown"
			if u.Preferences.Sleep || t.Due != nil && !*t.Due {
				status = "off"
			} else if t.Due != nil && *t.Due && t.Done != nil {
				if *t.Done {
					status = "done"
				} else {
					status = "open"
				}
			}
			n := 0
			for _, it := range t.Checklist {
				if it.Completed {
					n++
				}
			}
			if err = habitUpsertDay(tx, t.id(), day, now.UnixMilli(), status, nil, nil, n, len(t.Checklist)); err != nil {
				return err
			}
		}
	}
	_, err = tx.Exec(`INSERT INTO habit_observatory_meta(id,account,fetched_at,daily_note) VALUES(1,?,?,?)
ON CONFLICT(id) DO UPDATE SET fetched_at=excluded.fetched_at,daily_note=excluded.daily_note`, account, now.In(loc).Format(time.RFC3339), note)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func habitUpsertDay(tx *sql.Tx, id, day string, ms int64, status string, up, down, checked, total any) error {
	_, err := tx.Exec(`INSERT INTO habit_observatory_day(task_id,day,recorded_ms,status,positive,negative,checklist_done,checklist_total)
VALUES(?,?,?,?,?,?,?,?) ON CONFLICT(task_id,day) DO UPDATE SET recorded_ms=excluded.recorded_ms,status=excluded.status,
positive=excluded.positive,negative=excluded.negative,checklist_done=excluded.checklist_done,checklist_total=excluded.checklist_total
WHERE (excluded.status='reported' AND habit_observatory_day.status='reported' AND excluded.recorded_ms>=habit_observatory_day.recorded_ms)
OR (excluded.status<>'reported' AND (habit_observatory_day.status='reported' OR excluded.recorded_ms>=habit_observatory_day.recorded_ms))`, id, day, ms, status, up, down, checked, total)
	return err
}

type habitCell struct {
	Day, Status, Label, Tooltip string
}
type habitRow struct {
	ID, Kind, Title                                                               string
	Tags                                                                          []string
	Active                                                                        bool
	Streak                                                                        sql.NullInt64
	Cells                                                                         []habitCell
	Done, Due, Positive, Negative, Recorded, PositiveDays, NegativeDays, Reported int64
}
type habitDate struct {
	Key, Label string
	Paused     bool
}
type habitView struct {
	Dates                                                                                 []habitDate
	Rows                                                                                  []habitRow
	Tags                                                                                  []string
	Days                                                                                  int
	Tag, Kind, Last, Note, Today                                                          string
	Due, Done, Positive, Negative, PositiveRecords, NegativeRecords, Active, DailyRecords int64
	Rate                                                                                  string
}
type habitRecord struct {
	status                   string
	ms                       int64
	up, down, checked, total sql.NullInt64
}

func habitFilterDays(raw string) int {
	switch raw {
	case "7":
		return 7
	case "90":
		return 90
	case "365":
		return 365
	default:
		return 30
	}
}
func validHabitDate(day string) bool {
	t, err := time.Parse(habitDayLayout, day)
	return err == nil && t.Format(habitDayLayout) == day
}
func habitViewData(db *sql.DB, now time.Time, days int, tag, kind string, pauses []string) (habitView, error) {
	loc, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		return habitView{}, err
	}
	now = now.In(loc)
	v := habitView{Days: days, Tag: tag, Kind: kind, Today: now.Format(habitDayLayout), Rate: "—"}
	pauseSet := map[string]bool{}
	for _, p := range pauses {
		pauseSet[p] = true
	}
	for i := 0; i < days; i++ {
		d := now.AddDate(0, 0, -i)
		key := d.Format(habitDayLayout)
		v.Dates = append(v.Dates, habitDate{key, d.Format("02 Jan"), pauseSet[key]})
	}
	// A read transaction gives a consistent snapshot; close each cursor before
	// issuing another query (the existing database uses one connection).
	tx, err := db.Begin()
	if err != nil {
		return v, err
	}
	defer tx.Rollback()
	err = tx.QueryRow("SELECT fetched_at,daily_note FROM habit_observatory_meta WHERE id=1").Scan(&v.Last, &v.Note)
	if err != nil && err != sql.ErrNoRows {
		return v, err
	}
	rows, err := tx.Query("SELECT id,kind,title,tags,active,streak FROM habit_observatory_task ORDER BY kind,title,id")
	if err != nil {
		return v, err
	}
	allTags := map[string]bool{}
	for rows.Next() {
		var row habitRow
		var tags string
		if err = rows.Scan(&row.ID, &row.Kind, &row.Title, &tags, &row.Active, &row.Streak); err != nil {
			rows.Close()
			return v, err
		}
		if err = json.Unmarshal([]byte(tags), &row.Tags); err != nil {
			rows.Close()
			return v, err
		}
		match := tag == ""
		for _, t := range row.Tags {
			allTags[t] = true
			if t == tag {
				match = true
			}
		}
		if match && (kind == "" || kind == row.Kind) {
			v.Rows = append(v.Rows, row)
		}
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return v, err
	}
	for t := range allTags {
		v.Tags = append(v.Tags, t)
	}
	sort.Strings(v.Tags)
	records := map[string]map[string]habitRecord{}
	rows, err = tx.Query(`SELECT task_id,day,status,recorded_ms,positive,negative,checklist_done,checklist_total
FROM habit_observatory_day WHERE day>=? AND day<=?`, v.Dates[len(v.Dates)-1].Key, v.Today)
	if err != nil {
		return v, err
	}
	for rows.Next() {
		var id, day string
		var r habitRecord
		if err = rows.Scan(&id, &day, &r.status, &r.ms, &r.up, &r.down, &r.checked, &r.total); err != nil {
			rows.Close()
			return v, err
		}
		if records[id] == nil {
			records[id] = map[string]habitRecord{}
		}
		records[id][day] = r
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return v, err
	}
	if err = tx.Commit(); err != nil {
		return v, err
	}
	for i := range v.Rows {
		row := &v.Rows[i]
		if row.Active {
			v.Active++
		}
		for _, d := range v.Dates {
			r, known := records[row.ID][d.Key]
			cell := habitCell{Day: d.Key, Status: "unknown", Label: "·", Tooltip: d.Key + " · No recorded data"}
			if row.Kind == "daily" && d.Paused {
				cell.Status = "off"
				cell.Label = "–"
				cell.Tooltip = d.Key + " · Planned pause"
			} else if known {
				cell.Status = r.status
				switch r.status {
				case "done", "open", "off":
					row.Recorded++
					if r.status == "done" {
						row.Done++
						row.Due++
						cell.Label = "✓"
						cell.Tooltip = d.Key + " · Checked at last observation"
					} else if r.status == "open" {
						row.Due++
						cell.Label = "○"
						cell.Tooltip = d.Key + " · Not checked at last observation"
					} else {
						cell.Label = "–"
						cell.Tooltip = d.Key + " · Not due / Rest mode"
					}
					cell.Tooltip += " · " + time.UnixMilli(r.ms).In(loc).Format("02 Jan 15:04")
					if r.total.Valid && r.total.Int64 > 0 {
						cell.Tooltip += fmt.Sprintf(" · Checklist %d/%d", r.checked.Int64, r.total.Int64)
					}
				case "reported":
					row.Reported++
					cell.Label = "✓*"
					cell.Tooltip = d.Key + " · Historical check event (API timestamp, not a confirmed daily outcome)"
				case "clicks":
					row.Recorded++
					up, down := "?", "?"
					if r.up.Valid {
						row.Positive += r.up.Int64
						row.PositiveDays++
						up = strconv.FormatInt(r.up.Int64, 10)
					}
					if r.down.Valid {
						row.Negative += r.down.Int64
						row.NegativeDays++
						down = strconv.FormatInt(r.down.Int64, 10)
					}
					cell.Label = "+" + up + "/−" + down
					cell.Tooltip = d.Key + " · " + cell.Label + " reported clicks"
					if r.up.Int64 > 0 && r.down.Int64 > 0 {
						cell.Status = "mixed"
					} else if r.up.Int64 > 0 {
						cell.Status = "positive"
					} else if r.down.Int64 > 0 {
						cell.Status = "negative"
					} else {
						cell.Status = "neutral"
					}
				}
			}
			row.Cells = append(row.Cells, cell)
		}
		v.Done += row.Done
		v.Due += row.Due
		v.Positive += row.Positive
		v.Negative += row.Negative
		v.PositiveRecords += row.PositiveDays
		v.NegativeRecords += row.NegativeDays
		if row.Kind == "daily" {
			v.DailyRecords += row.Recorded
		}
	}
	if v.Due > 0 {
		v.Rate = fmt.Sprintf("%.0f%%", 100*float64(v.Done)/float64(v.Due))
	}
	return v, nil
}

func registerHabits(mux *http.ServeMux, db *sql.DB, pauses []string) {
	t := template.Must(template.New("habits.html").Funcs(template.FuncMap{"listDays": func() []int { return []int{7, 30, 90, 365} }}).ParseFS(assets, "web/habits.html"))
	mux.HandleFunc("/habits", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		q := r.URL.Query()
		kind := q.Get("kind")
		if kind != "habit" && kind != "daily" {
			kind = ""
		}
		v, err := habitViewData(db, time.Now(), habitFilterDays(q.Get("days")), strings.TrimSpace(q.Get("tag")), kind, pauses)
		if err != nil {
			http.Error(w, "Unable to read local habit history.", http.StatusInternalServerError)
			return
		}
		var b bytes.Buffer
		if err = t.ExecuteTemplate(&b, "habits.html", v); err != nil {
			http.Error(w, "Unable to render habit history.", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(b.Bytes())
	})
}
