package main

import (
 "database/sql"
 "encoding/json"
 "net/http/httptest"
 "path/filepath"
 "strings"
 "testing"
 "time"
)

func TestTomorrowCivilDate(t *testing.T) {
 loc:=day(t).Location()
 cases:=[]struct{now,want string}{
  {"2026-12-20T23:30:00Z","2026-12-22"},
  {"2026-12-31T12:00:00Z","2027-01-01"},
  {"2026-03-29T00:30:00Z","2026-03-30"},
  {"2026-10-25T00:30:00Z","2026-10-26"},
  {"2026-12-20T19:05:00Z","2026-12-21"},
 }
 for _,c:=range cases{
  now,err:=time.Parse(time.RFC3339,c.now);if err!=nil{t.Fatal(err)}
  target:=syncTarget(now,loc,true)
  if target.Format("2006-01-02")!=c.want||target.Hour()!=0||!target.Equal(syncTarget(target.Add(12*time.Hour),loc,false)){t.Fatalf("%s => %v",c.now,target)}
 }
}

func TestTomorrowFiltersAndMergedCalendar(t *testing.T){
 loc:=day(t).Location()
 now:=time.Date(2026,12,20,20,5,0,0,loc)
 target:=syncTarget(now,loc,true)
 raw:=`BEGIN:VCALENDAR
VERSION:2.0
BEGIN:VEVENT
UID:daily
DTSTART;TZID=Europe/Berlin:20261220T090000
DTEND;TZID=Europe/Berlin:20261220T101000
RRULE:FREQ=DAILY;COUNT=3
SUMMARY:Math
DESCRIPTION:- Read
END:VEVENT
BEGIN:VEVENT
UID:utc
DTSTART:20261220T233000Z
SUMMARY:Early
END:VEVENT
BEGIN:VEVENT
UID:all
DTSTART;VALUE=DATE:20261221
SUMMARY:Birthday
END:VEVENT
BEGIN:VEVENT
UID:opt
DTSTART:20261221T150000
SUMMARY:Practice (optional)
END:VEVENT
BEGIN:VEVENT
UID:meal
DTSTART:20261221T120000
SUMMARY:Lunch
END:VEVENT
BEGIN:VEVENT
UID:later
DTSTART:20261222T100000
SUMMARY:Later
END:VEVENT
END:VCALENDAR`
 events,err:=calendarEvents(strings.NewReader(raw),target,loc,[]string{"Lunch"})
 if err!=nil||len(events)!=2{t.Fatalf("%+v %v",events,err)}
 if events[0].Title!="Early"||events[1].Title!="Math"||events[0].Start.Hour()!=0{t.Fatal(events)}
 study:=events[1]
 study.Key="study-second";study.Title="Physics"
 merged:=mergeSyncCalendars(append([]Event{},events...),[]Event{events[1],study})
 if len(merged)!=3{t.Fatal(merged)}
 if err=validateTargetEvents(merged,"2026-12-21",loc);err!=nil{t.Fatal(err)}
 if err=validateTargetEvents(merged,"2026-12-20",loc);err==nil{t.Fatal("mixed date permitted")}
 normal,err:=calendarEvents(strings.NewReader(raw),target.Add(8*time.Hour),loc,[]string{"Lunch"})
 if err!=nil||len(normal)!=len(events)||normal[1].Key!=events[1].Key{t.Fatal(normal,err)}
}

func TestTomorrowOwnershipAndChecklistIdempotent(t *testing.T){
 ev:=mkEvent(t)
 ev.Start=ev.Start.AddDate(0,0,1);ev.End=ev.End.AddDate(0,0,1)
 const ns="my-library"
 const today="2026-12-19"
 const tomorrow="2026-12-20"
 h:=hashKey(ev.Key)
 old:=Task{ID:taskID(ns,today,h),Type:"todo",Text:"today",Notes:compactMarker(today,h),Tags:[]string{"cal"}}
 a,err:=plan([]Event{ev},[]Task{old},ns,tomorrow,"cal","quest",false)
 if err!=nil||len(a)!=1||a[0].Kind!="create"||a[0].ID==old.ID{t.Fatal(a,err)}
 if a[0].ID!=taskID(ns,tomorrow,h)||!strings.Contains(a[0].Payload["notes"].(string),tomorrow){t.Fatal(a)}
 done:=Task{ID:a[0].ID,Type:"todo",Text:ev.Title,Notes:a[0].Payload["notes"].(string),Tags:a[0].Payload["tags"].([]string),Checklist:a[0].Payload["checklist"].([]Checklist)}
 done.Checklist[0].ID="existing-read";done.Checklist[0].Completed=true
 a,err=plan([]Event{ev},[]Task{old,done},ns,tomorrow,"cal","quest",false)
 if err!=nil||len(a)!=0{t.Fatal("morning duplicated evening task",a,err)}
 ev.Description+="\n- Review"
 a,err=plan([]Event{ev},[]Task{old,done},ns,tomorrow,"cal","quest",false)
 if err!=nil||len(a)!=1||a[0].Kind!="update"{t.Fatal(a,err)}
 cl:=a[0].Payload["checklist"].([]Checklist)
 if len(cl)!=3||cl[0].ID!="existing-read"||!cl[0].Completed{t.Fatal(cl)}
 done.Completed=true
 a,err=plan([]Event{ev},[]Task{old,done},ns,tomorrow,"cal","quest",false)
 if err!=nil||len(a)!=0{t.Fatal("completed task modified",a,err)}
 done.Completed=false;done.Notes=compactMarker(today,h)
 if _,err=plan([]Event{ev},[]Task{old,done},ns,tomorrow,"cal","quest",false);err==nil{t.Fatal("wrong-date marker accepted")}
 done.ID="foreign-id";done.Notes=compactMarker(tomorrow,h)
 if _,err=plan([]Event{ev},[]Task{done},ns,tomorrow,"cal","quest",false);err==nil{t.Fatal("wrong ID accepted")}
 if _,err=plan([]Event{ev,ev},nil,ns,tomorrow,"cal","quest",false);err==nil{t.Fatal("duplicate event accepted")}
}

func TestTomorrowSourceChangeBlocksDuplicate(t *testing.T){
 ev:=mkEvent(t)
 const ns="my-library"
 const date="2026-12-19"
 a,err:=plan([]Event{ev},nil,ns,date,"cal","quest",false)
 if err!=nil||len(a)!=1{t.Fatal(a,err)}
 old:=Task{ID:a[0].ID,Type:"todo",Text:ev.Title,Notes:a[0].Payload["notes"].(string),Tags:[]string{"cal"}}
 ev.Key="calendar:study:"+ev.Key
 if _,err=plan([]Event{ev},[]Task{old},ns,date,"cal","quest",false);err==nil{t.Fatal("source change duplicated owned slot")}
 old.Notes="**12:00–13:00** (Berlin)\n\n"+compactMarker(date,hashKey("event-id"))
 if _,err=plan([]Event{ev},[]Task{old},ns,date,"cal","quest",false);err==nil{t.Fatal("prior notes format duplicated owned slot")}
 old.ID="manual"
 if a,err=plan([]Event{ev},[]Task{old},ns,date,"cal","quest",false);err!=nil||len(a)!=1{t.Fatal("unowned task must not be adopted",a,err)}
}

func TestTomorrowModeGuards(t *testing.T){
 for _,c:=range []struct{cmd string;del,migration bool}{{"sync",true,false},{"migrate",false,false},{"sync",false,true},{"context",false,false},{"serve",false,false}}{
  if validateTomorrowMode(c.cmd,true,c.del,c.migration)==nil{t.Fatal(c)}
 }
 if err:=validateTomorrowMode("sync",true,false,false);err!=nil{t.Fatal(err)}
 if err:=validateTomorrowMode("migrate",false,false,true);err!=nil{t.Fatal(err)}
}

func TestTomorrowSnapshotUpgradeAndIsolation(t *testing.T){
 path:=filepath.Join(t.TempDir(),"existing.db")
 db,err:=sql.Open("sqlite3",path);if err!=nil{t.Fatal(err)}
 _,err=db.Exec("CREATE TABLE snapshot (id INTEGER PRIMARY KEY CHECK(id=1), body BLOB NOT NULL)")
 if err!=nil{t.Fatal(err)}
 if err=kompassInit(db);err!=nil{t.Fatal(err)}
 now:=time.Date(2026,12,20,20,5,0,0,day(t).Location())
 today:=Snapshot{Date:"2026-12-20",Updated:now,Message:"original"}
 if err=save(db,today);err!=nil{t.Fatal(err)}
 v:=kompassEnvelope{State:kompassEmpty()}
 if _,err=kompassWrite(db,v);err!=nil{t.Fatal(err)}
 var before []byte
 if err=db.QueryRow("SELECT body FROM snapshot WHERE id=1").Scan(&before);err!=nil{t.Fatal(err)}
 db.Close()
 db,err=openDB(path);if err!=nil{t.Fatal(err)};defer db.Close()
 next:=Snapshot{Date:"2026-12-21",Updated:now,DryRun:true,Message:"Preview"}
 if err=saveSyncSnapshot(db,next,true);err!=nil{t.Fatal(err)}
 var after []byte
 if err=db.QueryRow("SELECT body FROM snapshot WHERE id=1").Scan(&after);err!=nil||string(after)!=string(before){t.Fatal("today overwritten",err)}
 state,err:=kompassRead(db);if err!=nil||state.Revision!=1{t.Fatal(state,err)}
 hist,err:=kompassHistory(db);if err!=nil||len(hist)!=1{t.Fatal(hist,err)}
 if _,ok:=hist[next.Date];ok{t.Fatal("future archived")}
 got,bad:=currentTomorrowSnapshot(db,now,now.Location())
 if bad||got==nil||!got.DryRun||got.Date!=next.Date{t.Fatal(got,bad)}
 next.DryRun=false;next.Message="Applied"
 if err=saveSyncSnapshot(db,next,true);err!=nil{t.Fatal(err)}
 got,bad=currentTomorrowSnapshot(db,now,now.Location())
 if bad||got==nil||got.DryRun{t.Fatal(got,bad)}
 got,bad=currentTomorrowSnapshot(db,now.Add(8*time.Hour),now.Location())
 if bad||got!=nil{t.Fatal("old future preview still shown",got,bad)}
 if err=saveSyncSnapshot(db,Snapshot{Date:next.Date,Updated:now.Add(8*time.Hour),Message:"new day"},false);err!=nil{t.Fatal(err)}
 s,err:=read(db);if err!=nil||s.Message!="new day"{t.Fatal(s,err)}
}

func TestTomorrowDashboardAndAPI(t *testing.T){
 db:=kompassTestDB(t);loc:=day(t).Location();now:=time.Now().In(loc)
 s:=Snapshot{Date:syncTarget(now,loc,true).Format("2006-01-02"),Updated:now,DryRun:true,Message:"Preview",Events:[]Event{{Title:"Tomorrow block"}}}
 if err:=saveSyncSnapshot(db,s,true);err!=nil{t.Fatal(err)}
 handler:=webHandler(db)
 w:=httptest.NewRecorder();handler.ServeHTTP(w,httptest.NewRequest("GET","/",nil))
 if w.Code!=200||!strings.Contains(w.Body.String(),"Tomorrow block")||!strings.Contains(w.Body.String(),"No snapshot yet"){t.Fatal(w.Code,w.Body.String())}
 w=httptest.NewRecorder();handler.ServeHTTP(w,httptest.NewRequest("GET","/kompass/api",nil))
 var response kompassResponse
 if err:=json.Unmarshal(w.Body.Bytes(),&response);err!=nil||response.TomorrowSnapshot==nil||response.Snapshot!=nil||response.TomorrowSnapshot.Date!=s.Date{t.Fatal(w.Code,err)}
}
