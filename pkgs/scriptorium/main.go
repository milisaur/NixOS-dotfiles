package main

import (
	"context"
	"database/sql"
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	_ "github.com/mattn/go-sqlite3"
	_ "time/tzdata"
)

//go:embed web/*
var assets embed.FS

type Config struct {
	Listen           string   `json:"listen"`
	Database         string   `json:"database"`
	Instance         string   `json:"instance"`
	CalendarTag      string   `json:"calendar_tag"`
	QuestTag         string   `json:"quest_tag"`
	MealTitles       []string `json:"meal_titles"`
	CalendarSourcesDir string `json:"calendar_sources_dir"`
 CalendarURLFile  string   `json:"calendar_url_file"`
	HabiticaUserFile string   `json:"habitica_user_file"`
	HabiticaKeyFile  string   `json:"habitica_key_file"`
	HabitPauseDates  []string `json:"habit_pause_dates"`
}
type Snapshot struct {
	Date    string
	Updated time.Time
	Events  []Event
	Tasks   []Task
	Stats   Stats
	Actions []Action
	DryRun  bool
	Message string
}

func loadConfig(path string) (Config, error) {
	c := Config{Listen: "127.0.0.1:8787", Database: "scriptorium.db", CalendarTag: "📅 Kalender", QuestTag: "⚡ Quest", MealTitles: []string{"Breakfast", "Lunch", "Dinner", "Frühstück", "Mittagessen", "Abendessen"}}
	b, e := os.ReadFile(path)
	if e != nil {
		return c, e
	}
	dec := json.NewDecoder(strings.NewReader(string(b)))
	dec.DisallowUnknownFields()
	if e = dec.Decode(&c); e != nil {
		return c, e
	}
	if !namespacePattern.MatchString(c.Instance) {
		return c, fmt.Errorf("instance must be 8–64 alphanumeric, underscore or hyphen characters")
	}
	for _, day := range c.HabitPauseDates {
		if !validHabitDate(day) {
			return c, fmt.Errorf("invalid habit pause date: %q", day)
		}
	}
	return c, nil
}
func secret(path, name string) (string, error) {
	if d := os.Getenv("CREDENTIALS_DIRECTORY"); d != "" {
		path = filepath.Join(d, name)
	}
	if path == "" {
		return "", fmt.Errorf("missing credential: %s", name)
	}
	b, e := os.ReadFile(path)
	if e != nil {
		return "", fmt.Errorf("cannot read credential: %s", name)
	}
	s := strings.TrimSpace(string(b))
	if s == "" {
		return "", fmt.Errorf("empty credential: %s", name)
	}
	return s, nil
}
func openDB(path string) (*sql.DB, error) {
	if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		return nil, e
	}
	db, e := sql.Open("sqlite3", path+"?_busy_timeout=5000&_journal_mode=WAL")
	if e != nil {
		return nil, e
	}
	db.SetMaxOpenConns(1)
	_, e = db.Exec("CREATE TABLE IF NOT EXISTS snapshot (id INTEGER PRIMARY KEY CHECK(id=1), body BLOB NOT NULL)")
	if e != nil {
		db.Close()
		return nil, e
	}
	if e = initTomorrowSnapshot(db); e != nil {
 db.Close()
 return nil,e
 }
 if e = kompassInit(db); e != nil {
		db.Close()
		return nil, e
	}
	if e = habitsInit(db); e != nil {
		db.Close()
		return nil, e
	}
	return db, nil
}
func save(db *sql.DB, s Snapshot) error {
	b, e := json.Marshal(s)
	if e != nil {
		return e
	}
	_, e = db.Exec("INSERT INTO snapshot(id,body) VALUES(1,?) ON CONFLICT(id) DO UPDATE SET body=excluded.body", b)
	if e != nil { return e }
	// Archived calendar data is local context; an archive error must not trigger a retry of remote writes.
	if e = kompassArchive(db, s); e != nil { log.Printf("Kompass calendar archive: %v", e) }
	return nil
}
func read(db *sql.DB) (Snapshot, error) {
	var s Snapshot
	var b []byte
	e := db.QueryRow("SELECT body FROM snapshot WHERE id=1").Scan(&b)
	if e != nil {
		return s, e
	}
	e = json.Unmarshal(b, &s)
	return s, e
}
func httpClient() *http.Client {
	return &http.Client{Timeout: 45 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error { return http.ErrUseLastResponse }}
}
func download(ctx context.Context, raw string) ([]byte, error) {
	u, e := url.Parse(raw)
	if e != nil || u.Scheme != "https" || u.Hostname() != "calendar.google.com" || u.User != nil || u.Port() != "" {
		return nil, fmt.Errorf("calendar credential must be a Google Calendar HTTPS iCal URL")
	}
	req, e := http.NewRequestWithContext(ctx, "GET", raw, nil)
	if e != nil {
		return nil, fmt.Errorf("invalid calendar request")
	}
	res, e := httpClient().Do(req)
	if e != nil {
		return nil, fmt.Errorf("calendar download failed")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("calendar HTTP %d", res.StatusCode)
	}
	b, e := io.ReadAll(io.LimitReader(res.Body, 16<<20+1))
	if e != nil || len(b) > 16<<20 {
		return nil, fmt.Errorf("calendar download incomplete or too large")
	}
	return b, nil
}
func syncRun(c Config, db *sql.DB, apply, deleteStale, tomorrow bool, migration *MigrationOptions) error {
 if err:=validateTomorrowMode("sync", tomorrow, deleteStale, migration != nil);err!=nil{return err}
	lock, e := os.OpenFile(c.Database+".sync.lock", os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		return e
	}
	defer lock.Close()
	if e = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); e != nil {
		return fmt.Errorf("sync already running")
	}
	defer syscall.Flock(int(lock.Fd()), syscall.LOCK_UN)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	raw, e := secret(c.CalendarURLFile, "calendar-url")
	if e != nil {
		return e
	}
	user, e := secret(c.HabiticaUserFile, "habitica-user")
	if e != nil {
		return e
	}
	key, e := secret(c.HabiticaKeyFile, "habitica-key")
	if e != nil {
		return e
	}
	loc, e := time.LoadLocation("Europe/Berlin")
	if e != nil {
		return e
	}
	now := time.Now().In(loc)
 target := syncTarget(now,loc,tomorrow)
 day := target.Format("2006-01-02")
 log.Printf("Sync target: %s (Europe/Berlin; tomorrow: %t; dry run: %t)",day,tomorrow,!apply)
 data, e := download(ctx, raw)
	if e != nil {
		return e
	}
	ev, e := calendarEvents(strings.NewReader(string(data)), target, loc, c.MealTitles)
	if e != nil {
		return fmt.Errorf("calendar parse failed")
	}
	for i := range ev { ev[i].Calendar="claude" }
 if migration == nil {
  extra,configured,err:= extraCalendar(c,"study")
  if err!=nil { return err }
  if configured {
   b,err:=download(ctx,extra); if err!=nil {return fmt.Errorf("Lernblöcke: %w",err)}
   blocks,err:=calendarEvents(strings.NewReader(string(b)),target,loc,c.MealTitles); if err!=nil {return fmt.Errorf("Lernblöcke calendar parse failed")}
   ev=mergeSyncCalendars(ev,blocks)
  }
  // With additional sources, never infer deletions from a missing feed.
  if c.CalendarSourcesDir!="" && deleteStale { return fmt.Errorf("stale deletions are disabled in multi-calendar mode") }
 }
 if err:=validateTargetEvents(ev,day,loc);err!=nil{return err}
 h := &Habitica{base: "https://habitica.com/api/v3", user: user, key: key, http: httpClient(), delay: 2100 * time.Millisecond}
	u, tags, tasks, e := h.read(ctx)
	if e != nil {
		return e
	}
	ct, e := findTag(tags, c.CalendarTag)
	if e != nil {
		return e
	}
	qt, e := findTag(tags, c.QuestTag)
	if e != nil {
		return e
	}
	if migration != nil {
		return runMigration(ctx, h, tasks, ev, c.Instance, day, user, ct, *migration, apply)
	}
	actions, e := plan(ev, tasks, c.Instance, day, ct, qt, deleteStale)
	if e != nil {
		return e
	}
	log.Printf("%s: %d events, %d proposed changes (dry run: %t)", day, len(ev), len(actions), !apply)
	for _, a := range actions {
		log.Printf("%s %q (%s)", a.Kind, a.Title, a.ID)
		for _, change := range a.Changes {
			log.Print("  " + change)
		}
	}
	s := Snapshot{Date: day, Updated: now, Events: ev, Tasks: tasks, Stats: u.Stats, Actions: actions, DryRun: !apply, Message: "Preview only — no remote changes."}
	if apply {
		s.Message = "Sync in progress; remote state not yet verified."
		if e = saveSyncSnapshot(db, s, tomorrow); e != nil {
			return e
		}
		for _, a := range actions {
			if e = h.apply(ctx, a); e != nil {
				return fmt.Errorf("sync interrupted; rerun preview before applying: %w", e)
			}
		}
		u, _, tasks, e = h.read(ctx)
		if e != nil {
			return fmt.Errorf("writes completed but refresh failed: %w", e)
		}
        moved, sortErr := h.sortCalendarTodos(ctx, tasks, c.Instance, ct)
        if sortErr != nil {
            return fmt.Errorf("calendar writes completed; todo sorting interrupted: %w", sortErr)
        }
        if moved {
            u, _, tasks, e = h.read(ctx)
            if e != nil { return fmt.Errorf("todo sorting completed but refresh failed: %w", e) }
        }
		s.Tasks = tasks
		s.Stats = u.Stats
		s.Updated = time.Now().In(loc)
		s.Message = "Sync applied and remote task list refreshed."
	}
	return saveSyncSnapshot(db, s, tomorrow)
}
func demo(db *sql.DB) error {
	loc, _ := time.LoadLocation("Europe/Berlin")
	now := time.Now().In(loc)
	day := now.Format("2006-01-02")
	at := func(h, m int) time.Time { return time.Date(now.Year(), now.Month(), now.Day(), h, m, 0, 0, loc) }
	return save(db, Snapshot{Date: day, Updated: now, Events: []Event{{Key: "demo1", Title: "Mathematics · Analysis", Description: "- Review limits\n- Solve one exercise", Start: at(9, 0), End: at(10, 10), Quest: true}, {Key: "demo2", Title: "Psychology · M3b", Start: at(11, 0), End: at(12, 0)}, {Key: "demo3", Title: "Walk with Chunky", Start: at(16, 30), End: at(17, 0)}}, Tasks: []Task{{Text: "Review lecture notes", Type: "todo"}, {Text: "Read course announcements", Type: "todo", Completed: true}}, Stats: Stats{Level: 12, Gold: 42, HP: 48}, DryRun: true, Message: "DEMO DATA — not connected to Google Calendar or Habitica."})
}

type View struct {
	Snapshot
	Stale, Empty bool
	Open, Done   []Task
 Tomorrow *Snapshot
 TomorrowError bool
 Error        string
}

func webHandler(db *sql.DB, habitPauseDates ...string) http.Handler {
	t := template.Must(template.New("page.html").Funcs(template.FuncMap{"clock": func(t time.Time) string { return t.Format("15:04") }, "fdate": func(t time.Time) string { return t.Format("Jan 2, 15:04 MST") }}).ParseFS(assets, "web/page.html"))
	mux := http.NewServeMux()
	static, _ := fs.Sub(assets, "web")
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(static))))
	render := func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			http.Error(w, "Method not allowed", 405)
			return
		}
		s, e := read(db)
		v := View{Snapshot: s, Empty: errors.Is(e, sql.ErrNoRows)}
		if e != nil && !v.Empty {
			v.Error = "Unable to read local snapshot."
		}
		loc, _ := time.LoadLocation("Europe/Berlin")
		v.Tomorrow, v.TomorrowError = currentTomorrowSnapshot(db,time.Now().In(loc),loc)
 v.Stale = !v.Empty && (s.Date != time.Now().In(loc).Format("2006-01-02") || time.Since(s.Updated) > 24*time.Hour)
		for _, task := range s.Tasks {
			if task.Type != "todo" {
				continue
			}
			if task.Completed {
				v.Done = append(v.Done, task)
			} else {
				v.Open = append(v.Open, task)
			}
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		name := "page.html"
		if r.URL.Path == "/dashboard" {
			name = "dashboard"
		} else if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		if e = t.ExecuteTemplate(w, name, v); e != nil {
			log.Print("template rendering failed")
		}
	}
	mux.HandleFunc("/", render)
	mux.HandleFunc("/dashboard", render)
	registerKompass(mux, db)
	registerHabits(mux, db, habitPauseDates)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'; object-src 'none'")
		mux.ServeHTTP(w, r)
	})
}
func run() error {
	if len(os.Args) < 2 || os.Args[1] == "--help" || os.Args[1] == "-h" {
		fmt.Println("Scriptorium v0.3.0\nUsage: scriptorium serve|sync|context|habits|demo|migrate -config FILE\nRun a command with -help for its options.")
		return nil
	}
	if os.Args[1] == "--version" || os.Args[1] == "version" {
		fmt.Println("Scriptorium v0.3.0")
		return nil
	}
	cmd := os.Args[1]
	f := flag.NewFlagSet(cmd, flag.ContinueOnError)
	config := f.String("config", "config.json", "configuration file")
	apply := f.Bool("apply", false, "write changes to Habitica")
 tomorrow := f.Bool("tomorrow", false, "sync only the next calendar date in Europe/Berlin (sync only; no stale deletion)")
	del := f.Bool("delete-stale", false, "include safe same-day stale deletions")
	legacy := f.String("legacy", "", "exact legacy task ID (migrate only)")
	target := f.String("target", "", "exact owned target task ID (migrate only)")
	confirm := f.String("confirm", "", "confirmation hash from migration preview (migrate only)")
	if e := f.Parse(os.Args[2:]); e != nil {
		if errors.Is(e, flag.ErrHelp) {
			return nil
		}
		return e
	}
	if f.NArg() != 0 {
		return fmt.Errorf("unexpected arguments")
	}
	if e:=validateTomorrowMode(cmd,*tomorrow,*del,false); e!=nil{return e}
 if cmd != "sync" && *del {
		return fmt.Errorf("delete-stale only valid with sync")
	}
	if cmd != "sync" && cmd != "migrate" && *apply {
		return fmt.Errorf("apply only valid with sync or migrate")
	}
	if cmd != "migrate" && (*legacy != "" || *target != "" || *confirm != "") {
		return fmt.Errorf("migration flags only valid with migrate")
	}
	if cmd == "migrate" && ((*apply && (*confirm == "" || *legacy == "" || *target == "")) || (!*apply && *confirm != "")) {
		return fmt.Errorf("migration application requires -legacy, -target, -apply and -confirm from preview")
	}

	c, e := loadConfig(*config)
	if e != nil {
		return e
	}
	db, e := openDB(c.Database)
	if e != nil {
		return e
	}
	defer db.Close()
	switch cmd {
	case "habits":
		return habitCollect(c, db)
	case "context":
 return refreshCalendarContext(c,db)
 case "sync":
		return syncRun(c, db, *apply, *del, *tomorrow, nil)
	case "migrate":
		return syncRun(c, db, *apply, false, false, &MigrationOptions{*legacy, *target, *confirm})
	case "demo":
		var count int
		if e = db.QueryRow("SELECT COUNT(*) FROM snapshot").Scan(&count); e != nil {
			return e
		}
		if count != 0 {
			return fmt.Errorf("demo requires an empty database")
		}
		return demo(db)
	case "serve":
		host, _, e := net.SplitHostPort(c.Listen)
		if e != nil {
			return e
		}
		ip := net.ParseIP(host)
		if ip == nil || !ip.IsLoopback() {
			return fmt.Errorf("listen must be loopback; use a private authenticated VPN proxy")
		}
		srv := &http.Server{Addr: c.Listen, Handler: webHandler(db, c.HabitPauseDates...), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
		log.Printf("Dashboard listening on http://%s", c.Listen)
		return srv.ListenAndServe()
	default:
		return fmt.Errorf("unknown command")
	}
}
func main() {
	syscall.Umask(0077)
	if e := run(); e != nil {
		log.Fatal(e)
	}
}
