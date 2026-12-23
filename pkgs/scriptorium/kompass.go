package main

import (
 "crypto/rand"
 "crypto/subtle"
 "database/sql"
 "encoding/hex"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "log"
 "net/http"
 "strings"
 "time"
)

// The original snapshot table and sync implementation remain authoritative for
// external information. Kompass only writes its own local tables.
const kompassMaxBody = 8 << 20
const kompassCookie = "scriptorium_csrf"

// State is deliberately versioned independently of the sync snapshot. Flexible
// record fields allow local notebooks to evolve without a schema migration.
type kompassState struct {
 Version int `json:"version"`
 Days map[string]json.RawMessage `json:"days"`
 Records []json.RawMessage `json:"records"`
 Moods []json.RawMessage `json:"moods"`
}
type kompassEnvelope struct {
 Revision int64 `json:"revision"`
 State kompassState `json:"state"`
}
type kompassResponse struct {
 kompassEnvelope
 Date string `json:"date"`
 Clock string `json:"clock"`
 CSRF string `json:"csrf"`
 Snapshot *Snapshot `json:"snapshot"`
 SnapshotError bool `json:"snapshotError"`
 TomorrowSnapshot *Snapshot `json:"tomorrowSnapshot,omitempty"`
 TomorrowSnapshotError bool `json:"tomorrowSnapshotError,omitempty"`
 Calendars []CalendarContext `json:"calendars"`
 CalendarHistory map[string][]Event `json:"calendarHistory"`
}

func kompassEmpty() kompassState {
 return kompassState{Version:1, Days:map[string]json.RawMessage{}, Records:[]json.RawMessage{}, Moods:[]json.RawMessage{}}
}
func kompassInit(db *sql.DB) error {
 _, e := db.Exec(`CREATE TABLE IF NOT EXISTS kompass_state (id INTEGER PRIMARY KEY CHECK(id=1), revision INTEGER NOT NULL, body BLOB NOT NULL);
 CREATE TABLE IF NOT EXISTS kompass_calendar (day TEXT PRIMARY KEY, updated TEXT NOT NULL, body BLOB NOT NULL);
 CREATE TABLE IF NOT EXISTS calendar_sources (id TEXT PRIMARY KEY, body BLOB NOT NULL);
 CREATE TABLE IF NOT EXISTS calendar_source_history (day TEXT NOT NULL, source TEXT NOT NULL, body BLOB NOT NULL, PRIMARY KEY(day,source));`)
 return e
}
func kompassRead(db *sql.DB) (kompassEnvelope,error) {
 v:=kompassEnvelope{State:kompassEmpty()}
 var b []byte
 e:=db.QueryRow("SELECT revision,body FROM kompass_state WHERE id=1").Scan(&v.Revision,&b)
 if errors.Is(e,sql.ErrNoRows) {return v,nil}
 if e!=nil{return v,e}
 e=json.Unmarshal(b,&v.State)
 if e!=nil{return v,e}
 if e=kompassValidate(v.State);e!=nil{return v,e}
 return v,nil
}
func kompassDate(s string) bool {t,e:=time.Parse("2006-01-02",s);return e==nil && t.Format("2006-01-02")==s}
func kompassObject(b json.RawMessage) bool {
 var m map[string]json.RawMessage
 return json.Unmarshal(b,&m)==nil && m!=nil
}
func kompassOneOf(s string, allowed ...string) bool { for _,a:=range allowed {if s==a{return true}};return false }
func kompassValidate(s kompassState) error {
 if s.Version!=1 || s.Days==nil || s.Records==nil || s.Moods==nil {return errors.New("unsupported or incomplete state")}
 if len(s.Days)>5000 || len(s.Records)>10000 || len(s.Moods)>50000 {return errors.New("state limit exceeded")}
 for day,b:=range s.Days {
  var p struct {
   Confirmed bool `json:"confirmed"`
   Energy string `json:"energy"`
   Load string `json:"load"`
   Next string `json:"next"`
   Lunch string `json:"lunch"`
   Alternative string `json:"alternative"`
   Midday string `json:"midday"`
   Tomorrow string `json:"tomorrow"`
   Reflection string `json:"reflection"`
   History []struct { At string `json:"at"`; Changes []string `json:"changes"` } `json:"history"`
   Items []struct {
    ID string `json:"id"`; Title string `json:"title"`; Kind string `json:"kind"`; Status string `json:"status"`; Source string `json:"source"`; Start string `json:"start"`; End string `json:"end"`; Goal string `json:"goal"`; Note string `json:"note"`
   } `json:"items"`
  }
  if !kompassDate(day)||!kompassObject(b)||json.Unmarshal(b,&p)!=nil||p.Items==nil||p.History==nil||len(p.Items)>200||len(p.History)>100{return errors.New("invalid day record")}
  if p.Confirmed && (!kompassOneOf(p.Energy,"low","mid","high")||!kompassOneOf(p.Load,"light","heavy")){return errors.New("invalid confirmed day mode")}
  seen:=map[string]bool{}
  for _,i:=range p.Items {
   if i.ID==""||seen[i.ID]||strings.TrimSpace(i.Title)==""||!kompassOneOf(i.Kind,"study","fixed","rest","other")||!kompassOneOf(i.Source,"calendar","week","local")||!kompassOneOf(i.Status,"open","done","adjusted","moved","cancelled"){return errors.New("invalid plan item")};seen[i.ID]=true
   if i.Status=="moved"&&strings.TrimSpace(i.Note)==""{return errors.New("missing move destination")}
   if i.Start!=""||i.End!="" {a,e1:=time.Parse("15:04",i.Start);z,e2:=time.Parse("15:04",i.End);if e1!=nil||e2!=nil||!z.After(a){return errors.New("invalid plan time window")}}
  }
 }
 ids:=map[string]bool{}
 for _,b:=range s.Records {
  var r struct { ID string `json:"id"`; Type string `json:"type"`; Title string `json:"title"`; Status string `json:"status"`; Date string `json:"date"`; Due string `json:"due"`; Next string `json:"next"`; Notes string `json:"notes"`; Goal string `json:"goal"`; Module string `json:"module"`; Start string `json:"start"`; End string `json:"end"` }
  if !kompassObject(b)||json.Unmarshal(b,&r)!=nil||r.ID==""||ids[r.ID]||strings.TrimSpace(r.Title)==""||!kompassOneOf(r.Type,"semester","week","study","materials","review","care","reflection","meal","stock","home","chunky","admin","finance","hobby","contact","project","milestone","habit")||r.Status==""||(r.Date!=""&&!kompassDate(r.Date))||(r.Due!=""&&!kompassDate(r.Due)){return errors.New("invalid notebook record")};ids[r.ID]=true
 }
 for _,b:=range s.Moods {
  var m struct { Kind string `json:"kind"`; Date string `json:"date"`; Time string `json:"time"`; Zone string `json:"zone"`; Energy *int `json:"energy"`; Rating *int `json:"rating"`; NamedSenses string `json:"named_senses"`; Feelings string `json:"feelings"` }
  if !kompassObject(b)||json.Unmarshal(b,&m)!=nil||!kompassDate(m.Date)||!kompassOneOf(m.Kind,"entry","rating"){return errors.New("invalid mood record")}
  if m.Kind=="entry" {if _,e:=time.Parse("15:04",m.Time);e!=nil||m.Zone==""{return errors.New("invalid mood time")};if m.Energy!=nil&&(*m.Energy<1||*m.Energy>10){return errors.New("invalid energy scale")}}else if m.Rating==nil||*m.Rating<1||*m.Rating>10{return errors.New("invalid rating")}
 }
 return nil
}
var kompassConflict=errors.New("local state changed")
func kompassWrite(db *sql.DB,v kompassEnvelope) (int64,error) {
 if v.Revision<0 || v.Revision>=1<<53 {return 0,errors.New("invalid revision")}
 if e:=kompassValidate(v.State);e!=nil{return 0,e}
 b,e:=json.Marshal(v.State);if e!=nil{return 0,e}
 if len(b)>kompassMaxBody-1024 {return 0,errors.New("state too large")}
 // One atomic compare-and-swap is safe even if two browsers save at once.
 var r sql.Result
 if v.Revision==0 {
  r,e=db.Exec("INSERT INTO kompass_state(id,revision,body) VALUES(1,1,?) ON CONFLICT(id) DO NOTHING",b)
 }else{
  r,e=db.Exec("UPDATE kompass_state SET revision=revision+1,body=? WHERE id=1 AND revision=?",b,v.Revision)
 }
 if e!=nil{return 0,e};n,e:=r.RowsAffected();if e!=nil{return 0,e};if n!=1{return 0,kompassConflict};return v.Revision+1,nil
}
func kompassArchive(db *sql.DB,s Snapshot) error {
 if !kompassDate(s.Date) || s.Updated.IsZero() || strings.HasPrefix(s.Message,"DEMO DATA") {return nil}
 b,e:=json.Marshal(s.Events);if e!=nil{return e}
 _,e=db.Exec(`INSERT INTO kompass_calendar(day,updated,body) VALUES(?,?,?) ON CONFLICT(day) DO UPDATE SET updated=excluded.updated,body=excluded.body WHERE excluded.updated>=kompass_calendar.updated`,s.Date,s.Updated.UTC().Format("2006-01-02T15:04:05.000000000Z"),b)
 return e
}
func kompassHistory(db *sql.DB) (map[string][]Event,error) {
 out:=map[string][]Event{}
 // Last 366 archived days; older records stay in SQLite.
 rows,e:=db.Query("SELECT day,body FROM kompass_calendar ORDER BY day DESC LIMIT 366")
 if e!=nil{return nil,e};defer rows.Close()
 for rows.Next(){var day string;var b []byte;var events []Event;if e=rows.Scan(&day,&b);e!=nil{return nil,e};if e=json.Unmarshal(b,&events);e!=nil{return nil,e};out[day]=events}
 if e=rows.Err();e!=nil{return nil,e}
 if e=rows.Close();e!=nil{return nil,e} // One SQLite connection.
 return mergeContextHistory(db,out)
}
func kompassToken() (string,error) {var b [32]byte;_,e:=rand.Read(b[:]);return hex.EncodeToString(b[:]),e}
func kompassCookieToken(w http.ResponseWriter,r *http.Request) (string,error) {
 if c,e:=r.Cookie(kompassCookie);e==nil && len(c.Value)==64 {if _,e=hex.DecodeString(c.Value);e==nil{return c.Value,nil}}
 token,e:=kompassToken();if e!=nil{return "",e}
 http.SetCookie(w,&http.Cookie{Name:kompassCookie,Value:token,Path:"/kompass",HttpOnly:true,SameSite:http.SameSiteStrictMode,Secure:r.TLS!=nil||r.Header.Get("X-Forwarded-Proto")=="https"})
 return token,nil
}
func kompassCSRF(r *http.Request) bool {
 c,e:=r.Cookie(kompassCookie);if e!=nil||len(c.Value)!=64{return false}
 if _,e=hex.DecodeString(c.Value);e!=nil{return false}
 if r.Header.Get("Sec-Fetch-Site")=="cross-site"{return false}
 return subtle.ConstantTimeCompare([]byte(c.Value),[]byte(r.Header.Get("X-Scriptorium-CSRF")))==1
}
func kompassJSON(w http.ResponseWriter,status int,v any) {
 w.Header().Set("Content-Type","application/json; charset=utf-8")
 w.WriteHeader(status)
 if e:=json.NewEncoder(w).Encode(v);e!=nil{log.Print("Kompass response failed")}
}
func registerKompass(mux *http.ServeMux,db *sql.DB) {
 // Initialization also occurs when the regular sync CLI is run. Existing
 // installations need no migration of their original snapshot.
 mux.HandleFunc("/kompass",func(w http.ResponseWriter,r *http.Request){
  if r.Method!="GET"{http.Error(w,"Method not allowed",405);return}
  b,e:=assets.ReadFile("web/kompass.html");if e!=nil{http.Error(w,"Compass unavailable",500);return}
  w.Header().Set("Content-Type","text/html; charset=utf-8");_,_=w.Write(b)
 })
 mux.HandleFunc("/kompass/api",func(w http.ResponseWriter,r *http.Request){
  fail:=func(status int,msg string){kompassJSON(w,status,map[string]string{"error":msg})}
  switch r.Method {
  case "GET":
   csrf,e:=kompassCookieToken(w,r);if e!=nil{fail(500,"Cannot initialize session");return}
   v,e:=kompassRead(db);if e!=nil{log.Printf("Kompass read: %v",e);fail(500,"Local state could not be read; nothing changed");return}
   loc,e:=time.LoadLocation("Europe/Berlin");if e!=nil{fail(500,"Time zone unavailable");return};now:=time.Now().In(loc)
   res:=kompassResponse{kompassEnvelope:v,Date:now.Format("2006-01-02"),Clock:now.Format("15:04"),CSRF:csrf}
   s,e:=read(db);if e==nil{res.Snapshot=&s}else if !errors.Is(e,sql.ErrNoRows){res.SnapshotError=true}
   res.TomorrowSnapshot,res.TomorrowSnapshotError=currentTomorrowSnapshot(db,now,loc)
   res.CalendarHistory,e=kompassHistory(db);if e!=nil{log.Printf("Kompass history: %v",e);fail(500,"Calendar history could not be read");return}
   res.Calendars,e=readCalendarContexts(db);if e!=nil{fail(500,"Calendar sources could not be read");return}
   kompassJSON(w,200,res)
  case "POST":
   if !kompassCSRF(r){fail(403,"Session expired or request blocked; reload the page");return}
   if !strings.HasPrefix(r.Header.Get("Content-Type"),"application/json"){fail(415,"JSON required");return}
   r.Body=http.MaxBytesReader(w,r.Body,kompassMaxBody)
   var v kompassEnvelope
   d:=json.NewDecoder(r.Body);d.DisallowUnknownFields()
   if e:=d.Decode(&v);e!=nil{fail(400,"Invalid or oversized local state");return}
   if e:=d.Decode(new(any));e!=io.EOF{fail(400,"Unexpected trailing data");return}
   if e:=kompassValidate(v.State);e!=nil{fail(400,e.Error());return}
   rev,e:=kompassWrite(db,v);if errors.Is(e,kompassConflict){fail(409,"Another tab changed the local state. Reload before saving; your proposal was not applied.");return}
   if e!=nil{log.Printf("Kompass write: %v",e);fail(500,"Local save failed; no confirmation recorded");return}
   kompassJSON(w,200,map[string]int64{"revision":rev})
  default:w.Header().Set("Allow","GET, POST");fail(405,fmt.Sprintf("Method %s not allowed",r.Method))
  }
 })
}
