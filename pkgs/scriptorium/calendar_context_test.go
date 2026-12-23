package main

import (
 "os"
 "path/filepath"
 "strings"
 "testing"
 "time"
)
func TestContextCalendarWindowAndSyncFilters(t *testing.T) {
 loc,err:=time.LoadLocation("Europe/Berlin");if err!=nil{t.Fatal(err)}
 day:=time.Date(2026,12,21,10,0,0,0,loc)
 raw:=`BEGIN:VCALENDAR
BEGIN:VEVENT
UID:holiday
SUMMARY:Winter break
DTSTART;VALUE=DATE:20261220
DTEND;VALUE=DATE:20261223
END:VEVENT
BEGIN:VEVENT
UID:birthday
SUMMARY:Birthday
DTSTART;VALUE=DATE:20261222
END:VEVENT
BEGIN:VEVENT
UID:study
SUMMARY:Math
DTSTART;TZID=Europe/Berlin:20261221T090000
DTEND;TZID=Europe/Berlin:20261221T101000
END:VEVENT
BEGIN:VEVENT
UID:meal
SUMMARY:Lunch
DTSTART;TZID=Europe/Berlin:20261221T120000
DTEND;TZID=Europe/Berlin:20261221T130000
END:VEVENT
END:VCALENDAR`
 sync,err:=calendarEvents(strings.NewReader(raw),day,loc,[]string{"Lunch"})
 if err!=nil||len(sync)!=1||sync[0].Key!="study"{t.Fatal(sync,err)}
 context,err:=calendarWindow(strings.NewReader(raw),day,loc,nil,8,true)
 if err!=nil||len(context)!=4{t.Fatal(context,err)}
 if !context[0].AllDay||context[0].End.Day()!=23||!context[3].AllDay||context[3].End.Day()!=23{t.Fatal(context)}
}
func TestMergeCalendarSources(t *testing.T){
 start:=time.Date(2026,12,21,9,0,0,0,time.UTC)
 a:=Event{Key:"same",Title:"Math",Start:start,End:start.Add(time.Hour)}
 b:=a;b.Key="other"
 c:=a;c.Title="Seminar"
 got:=mergeSyncCalendars([]Event{a},[]Event{b,c})
 if len(got)!=2||got[0].Key!="same"||got[0].Calendar!="claude"||got[1].Key!="calendar:study:same"||got[1].Calendar!="Lernblöcke"{t.Fatal(got)}
 again:=mergeSyncCalendars([]Event{a},[]Event{b,c})
 if again[1].Key!=got[1].Key{t.Fatal("unstable source key")}
}
func TestCalendarSourceStorageAndCredentialLookup(t *testing.T){
 db:=kompassTestDB(t);defer db.Close()
 sources,err:=readCalendarContexts(db)
 if err!=nil||len(sources)!=8||!sources[0].Sync||!sources[1].Sync||sources[2].Sync{t.Fatal(sources,err)}
 for _,s:=range sources{if s.Status!="not_connected"{t.Fatal(s)}}
 dir:=t.TempDir();c:=Config{CalendarSourcesDir:dir}
 if _,configured,err:=extraCalendar(c,"study");configured||err!=nil{t.Fatal(configured,err)}
 if _,_,err:=extraCalendar(c,"../study");err==nil{t.Fatal("path traversal accepted")}
 if err=os.WriteFile(filepath.Join(dir,"study"),[]byte(""),0600);err!=nil{t.Fatal(err)}
 if _,_,err=extraCalendar(c,"study");err==nil{t.Fatal("empty credential accepted")}
}
func TestCalendarHistoryIncludesContextWithoutReplacingOtherSources(t *testing.T){
 db:=kompassTestDB(t);defer db.Close()
 loc,e:=time.LoadLocation("Europe/Berlin");if e!=nil{t.Fatal(e)}
 now:=time.Date(2026,12,21,10,0,0,0,loc)
 a:=Event{Key:"one",Title:"Class",Start:now,End:now.Add(time.Hour),Calendar:"claude"}
 b:=Event{Key:"two",Title:"Birthday",Start:time.Date(2026,12,21,0,0,0,0,loc),End:time.Date(2026,12,22,0,0,0,0,loc),AllDay:true,Calendar:"Birthdays"}
 if e=kompassArchive(db,Snapshot{Date:"2026-12-21",Updated:now,Events:[]Event{a}});e!=nil{t.Fatal(e)}
 if e=archiveContextDay(db,CalendarContext{Name:"Birthdays",Events:[]Event{b}},now);e!=nil{t.Fatal(e)}
 history,e:=kompassHistory(db);if e!=nil||len(history["2026-12-21"])!=2{t.Fatal(history,e)}
 if e=archiveContextDay(db,CalendarContext{Name:"Birthdays",Events:[]Event{}},now);e!=nil{t.Fatal(e)}
 history,e=kompassHistory(db);if e!=nil||len(history["2026-12-21"])!=1{t.Fatal(history,e)}
}
