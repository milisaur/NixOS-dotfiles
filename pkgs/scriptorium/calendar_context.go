package main

import (
 "context"
 "database/sql"
 "encoding/json"
 "errors"
 "fmt"
 "log"
 "os"
 "path/filepath"
 "sort"
 "strings"
 "time"
)

type CalendarContext struct {
 ID string
 Name string
 Sync bool
 Status string
 Updated time.Time
 From string
 Through string
 Events []Event
}
func calendarSources() []CalendarContext {
 return []CalendarContext{
  {ID:"claude",Name:"claude",Sync:true,Status:"not_connected"},
  {ID:"study",Name:"Lernblöcke",Sync:true,Status:"not_connected"},
  {ID:"me",Name:"Me",Status:"not_connected"},
  {ID:"birthdays",Name:"Birthdays",Status:"not_connected"},
  {ID:"mi",Name:"M+I",Status:"not_connected"},
  {ID:"m3b",Name:"M3b",Status:"not_connected"},
  {ID:"routines",Name:"Routinen",Status:"not_connected"},
  {ID:"tasks",Name:"Tasks",Status:"not_connected"},
 }
}
func extraCalendar(c Config,id string)(string,bool,error){
 valid:=false
 for _,s:=range calendarSources(){if s.ID==id && id!="claude"{valid=true}}
 if !valid{return "",false,fmt.Errorf("unknown calendar source")}
 if c.CalendarSourcesDir==""{return "",false,nil}
 b,e:=os.ReadFile(filepath.Join(c.CalendarSourcesDir,id))
 if errors.Is(e,os.ErrNotExist){return "",false,nil}
 if e!=nil || len(b)>8192 || strings.TrimSpace(string(b))==""{return "",false,fmt.Errorf("calendar %s credential unreadable or empty",id)}
 return strings.TrimSpace(string(b)),true,nil
}
func annotateEvents(events []Event, source CalendarContext) []Event{
 for i:=range events{
  events[i].Calendar=source.Name
  if source.ID!="claude"{events[i].Key="calendar:"+source.ID+":"+events[i].Key}
 }
 return events
}
func mergeSyncCalendars(primary,study []Event) []Event{
 for i:=range primary{primary[i].Calendar="claude"}
 study=annotateEvents(study,CalendarContext{ID:"study",Name:"Lernblöcke"})
 for _,s:=range study{
  duplicate:=false
  for _,p:=range primary{
   if strings.EqualFold(strings.TrimSpace(s.Title),strings.TrimSpace(p.Title)) && s.Start.Equal(p.Start) && s.End.Equal(p.End){duplicate=true;break}
  }
  if !duplicate{primary=append(primary,s)}
 }
 sort.SliceStable(primary,func(i,j int)bool{return primary[i].Start.Before(primary[j].Start)})
 return primary
}
func readCalendarContexts(db *sql.DB)([]CalendarContext,error){
 sources:=calendarSources()
 for i,s:=range sources{
  var b []byte
  e:=db.QueryRow("SELECT body FROM calendar_sources WHERE id=?",s.ID).Scan(&b)
  if errors.Is(e,sql.ErrNoRows){continue}
  if e!=nil{return nil,e}
  if e=json.Unmarshal(b,&sources[i]);e!=nil{return nil,e}
 }
 return sources,nil
}
func refreshCalendarContext(c Config,db *sql.DB)error{
 loc,e:=time.LoadLocation("Europe/Berlin");if e!=nil{return e}
 now:=time.Now().In(loc)
 ctx,cancel:=context.WithTimeout(context.Background(),9*time.Minute);defer cancel()
 sources:=calendarSources()
 for i:=range sources{
  s:=&sources[i]
  var raw string;var configured bool;var err error
  if s.ID=="claude"{raw,err=secret(c.CalendarURLFile,"calendar-url");configured=err==nil}else{raw,configured,err=extraCalendar(c,s.ID)}
  s.Updated=time.Now()
  s.From=now.Format("2006-01-02");s.Through=now.AddDate(0,0,7).Format("2006-01-02")
  if err!=nil{s.Status="error"}else if configured{
   b,err:=download(ctx,raw)
   if err==nil{s.Events,err=calendarWindow(strings.NewReader(string(b)),now,loc,nil,8,true)}
   if len(s.Events)>4000{err=fmt.Errorf("calendar event limit exceeded")}
   if err!=nil{s.Status="error";s.Events=nil}else{s.Status="ok";s.Events=annotateEvents(s.Events,*s)}
  }
  if s.Status=="ok"{if err=archiveContextDay(db,*s,now);err!=nil{return err}}
  log.Printf("Calendar source %s: %s (%d events)",s.ID,s.Status,len(s.Events))
  b,err:=json.Marshal(s);if err!=nil{return err}
  if _,err=db.Exec("INSERT INTO calendar_sources(id,body) VALUES(?,?) ON CONFLICT(id) DO UPDATE SET body=excluded.body",s.ID,b);err!=nil{return err}
 }
 return nil
}

func archiveContextDay(db *sql.DB,source CalendarContext,now time.Time)error{
 start:=time.Date(now.Year(),now.Month(),now.Day(),0,0,0,0,now.Location())
 end:=start.AddDate(0,0,1)
 events:=[]Event{}
 for _,event:=range source.Events{if event.Start.Before(end)&&(!event.Start.Before(start)||event.End.After(start)){events=append(events,event)}}
 b,e:=json.Marshal(events);if e!=nil{return e}
 _,e=db.Exec("INSERT INTO calendar_source_history(day,source,body) VALUES(?,?,?) ON CONFLICT(day,source) DO UPDATE SET body=excluded.body",start.Format("2006-01-02"),source.Name,b)
 return e
}
func mergeContextHistory(db *sql.DB,history map[string][]Event)(map[string][]Event,error){
 rows,e:=db.Query("SELECT day,source,body FROM calendar_source_history ORDER BY day DESC,source LIMIT 2928")
 if e!=nil{return nil,e};defer rows.Close()
 for rows.Next(){
  var day,source string;var b []byte;var events []Event
  if e=rows.Scan(&day,&source,&b);e!=nil{return nil,e}
  if e=json.Unmarshal(b,&events);e!=nil{return nil,e}
  // Replace only this source, preserving older sync-only archives and unrelated sources.
  retained:=[]Event{}
  for _,event:=range history[day]{
   name:=event.Calendar;if name==""{name="claude"}
   if name!=source{retained=append(retained,event)}
  }
  history[day]=append(retained,events...)
 }
 if e=rows.Err();e!=nil{return nil,e}
 for day,events:=range history{
  unique:=[]Event{}
  seen:=map[string]bool{}
  // Preserve the most useful source for study recognition.
  sort.SliceStable(events,func(i,j int)bool{return events[i].Calendar=="Lernblöcke"&&events[j].Calendar!="Lernblöcke"})
  for _,event:=range events{
   key:=strings.ToLower(strings.TrimSpace(event.Title))+"|"+event.Start.UTC().Format(time.RFC3339)+"|"+event.End.UTC().Format(time.RFC3339)
   // Older archived fixtures or data without real timestamps still have their original identity.
   if event.Start.IsZero(){key=event.Key}
   if !seen[key]{unique=append(unique,event);seen[key]=true}
  }
  history[day]=unique
 }
 return history,nil
}
