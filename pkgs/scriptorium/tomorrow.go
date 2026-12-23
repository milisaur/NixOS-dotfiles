package main

import (
 "database/sql"
 "encoding/json"
 "errors"
 "fmt"
 "time"
)

// Both the evening and morning runs use the exact same calendar day and
// ownership namespace. AddDate, not 24*time.Hour, respects Berlin DST.
func syncTarget(now time.Time, loc *time.Location, tomorrow bool) time.Time {
 local := now.In(loc)
 target := time.Date(local.Year(),local.Month(),local.Day(),0,0,0,0,loc)
 if tomorrow { target=target.AddDate(0,0,1) }
 return target
}

func validateTomorrowMode(command string, tomorrow, deleteStale, migration bool) error {
 if !tomorrow {return nil}
 if command!="sync"||migration{return fmt.Errorf("-tomorrow is only valid for sync, never migration")}
 if deleteStale{return fmt.Errorf("-tomorrow cannot be combined with -delete-stale")}
 return nil
}

// Fail closed before making any Habitica changes if an imported event does
// not belong to the requested civil day. Do not mix future IDs with today.
func validateTargetEvents(events []Event, day string, loc *time.Location) error {
 for _,e:=range events{
  if e.Key==""||e.AllDay||e.Start.IsZero()||e.Start.In(loc).Format("2006-01-02")!=day{
   return fmt.Errorf("calendar event outside sync target or missing identity; refusing writes")
  }
 }
 return nil
}

// Additive one-row table. Older releases can still use their original
// snapshot and all existing notebook/archive tables unchanged.
func initTomorrowSnapshot(db *sql.DB) error {
 _,err:=db.Exec("CREATE TABLE IF NOT EXISTS tomorrow_snapshot (id INTEGER PRIMARY KEY CHECK(id=1), body BLOB NOT NULL)")
 return err
}
func saveSyncSnapshot(db *sql.DB,s Snapshot,tomorrow bool)error{
 if !tomorrow{return save(db,s)}
 b,err:=json.Marshal(s);if err!=nil{return err}
 // Deliberately do not archive prospective events as a day already observed.
 _,err=db.Exec("INSERT INTO tomorrow_snapshot(id,body) VALUES(1,?) ON CONFLICT(id) DO UPDATE SET body=excluded.body",b)
 return err
}
func currentTomorrowSnapshot(db *sql.DB,now time.Time,loc *time.Location)(*Snapshot,bool){
 var b []byte
 err:=db.QueryRow("SELECT body FROM tomorrow_snapshot WHERE id=1").Scan(&b)
 if errors.Is(err,sql.ErrNoRows){return nil,false}
 if err!=nil{return nil,true}
 var s Snapshot
 if err=json.Unmarshal(b,&s);err!=nil{return nil,true}
 // After midnight the old preparation is not a current Tomorrow snapshot.
 // It also never becomes the Today snapshot implicitly.
 if s.Date!=syncTarget(now,loc,true).Format("2006-01-02"){return nil,false}
 if s.Updated.IsZero()||now.Sub(s.Updated)>24*time.Hour||now.Sub(s.Updated)< -5*time.Minute{return nil,false}
 return &s,false
}
