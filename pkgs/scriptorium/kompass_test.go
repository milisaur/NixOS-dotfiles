package main

import (
 "bytes"
 "database/sql"
 "encoding/json"
 "errors"
 "net/http"
 "net/http/httptest"
 "path/filepath"
 "strings"
 "testing"
 "time"
)

func kompassTestDB(t *testing.T)*sql.DB{
 t.Helper();db,e:=openDB(filepath.Join(t.TempDir(),"data.db"));if e!=nil{t.Fatal(e)};t.Cleanup(func(){db.Close()});return db
}
func TestKompassAdditiveMigrationAndCAS(t *testing.T){
 // Build a literal v0.1.1 database, then open it through the new version.
 path:=filepath.Join(t.TempDir(),"legacy.db");legacy,e:=sql.Open("sqlite3",path);if e!=nil{t.Fatal(e)}
 _,e=legacy.Exec(`CREATE TABLE snapshot (id INTEGER PRIMARY KEY CHECK(id=1), body BLOB NOT NULL); INSERT INTO snapshot VALUES(1,'{"Date":"2026-12-19","Message":"original snapshot"}');`);if e!=nil{t.Fatal(e)};legacy.Close()
 db,e:=openDB(path);if e!=nil{t.Fatal(e)};defer db.Close()
 snapshot,e:=read(db);if e!=nil||snapshot.Message!="original snapshot"{t.Fatal("snapshot was not preserved",e)}
 v,e:=kompassRead(db);if e!=nil||v.Revision!=0{t.Fatal(v,e)}
 v.State.Days["2026-12-20"]=json.RawMessage(`{"confirmed":false,"items":[],"history":[],"tomorrow":"open notes"}`)
 rev,e:=kompassWrite(db,v);if rev!=1||e!=nil{t.Fatal(rev,e)}
 if _,e=kompassWrite(db,v);!errors.Is(e,kompassConflict){t.Fatal("stale insert permitted",e)}
 v,e=kompassRead(db);if e!=nil||v.Revision!=1||!strings.Contains(string(v.State.Days["2026-12-20"]),"open notes"){t.Fatal(v,e)}
 rev,e=kompassWrite(db,v);if rev!=2||e!=nil{t.Fatal(rev,e)}
 if _,e=kompassWrite(db,v);!errors.Is(e,kompassConflict){t.Fatal("stale update permitted",e)}
 snapshot,e=read(db);if e!=nil||snapshot.Message!="original snapshot"{t.Fatal("Kompass write touched snapshot",e)}
 db.Close();db,e=openDB(path);if e!=nil{t.Fatal(e)};defer db.Close();v,e=kompassRead(db);if e!=nil||v.Revision!=2{t.Fatal("not persisted",v,e)}
}
func TestKompassAPIProtectionAndPersistence(t *testing.T){
 db:=kompassTestDB(t);handler:=webHandler(db)
 get:=httptest.NewRecorder();handler.ServeHTTP(get,httptest.NewRequest("GET","/kompass/api",nil));if get.Code!=200{t.Fatal(get.Code,get.Body.String())}
 if len(get.Result().Cookies())!=1{t.Fatal("missing CSRF cookie")};cookie:=get.Result().Cookies()[0];if !cookie.HttpOnly||cookie.SameSite!=http.SameSiteStrictMode{t.Fatal("insecure cookie")}
 var res kompassResponse;if e:=json.Unmarshal(get.Body.Bytes(),&res);e!=nil{t.Fatal(e)};if res.CSRF!=cookie.Value||!kompassDate(res.Date){t.Fatal("bad API response")}
 body,_:=json.Marshal(kompassEnvelope{0,kompassEmpty()})
 post:=func(token string,cross bool,b []byte)*httptest.ResponseRecorder{r:=httptest.NewRequest("POST","/kompass/api",bytes.NewReader(b));r.Header.Set("Content-Type","application/json");r.AddCookie(cookie);if token!=""{r.Header.Set("X-Scriptorium-CSRF",token)};if cross{r.Header.Set("Sec-Fetch-Site","cross-site")};w:=httptest.NewRecorder();handler.ServeHTTP(w,r);return w}
 if w:=post("",false,body);w.Code!=403{t.Fatal("missing token accepted",w.Code)}
 if w:=post(res.CSRF,true,body);w.Code!=403{t.Fatal("cross site accepted",w.Code)}
 if w:=post(res.CSRF,false,[]byte(`{"revision":0,"state":null}`));w.Code!=400{t.Fatal("bad state accepted",w.Code)}
 if w:=post(res.CSRF,false,append(append([]byte{},body...),[]byte(`{"extra":true}`)...));w.Code!=400{t.Fatal("trailing json accepted",w.Code)}
 if w:=post(res.CSRF,false,body);w.Code!=200{t.Fatal(w.Code,w.Body.String())}
 if w:=post(res.CSRF,false,body);w.Code!=409{t.Fatal("stale revision accepted",w.Code)}
 html:=httptest.NewRecorder();handler.ServeHTTP(html,httptest.NewRequest("GET","/kompass",nil));if html.Code!=200||!strings.Contains(html.Body.String(),"kompass-core.js")||html.Header().Get("Cache-Control")!="no-store"{t.Fatal("app route not served safely")}
 w:=httptest.NewRecorder();handler.ServeHTTP(w,httptest.NewRequest("GET","/static/kompass.js",nil));if w.Code!=200||!strings.Contains(w.Body.String(),"/kompass/api"){t.Fatal("app JS not embedded")}
}
func TestKompassHistoryDoesNotArchiveDemoOrOverwriteNewer(t *testing.T){
 db:=kompassTestDB(t);s:=Snapshot{Date:"2026-12-21",Updated:time.Date(2026,12,21,10,0,0,0,time.UTC),Events:[]Event{{Key:"a",Title:"New"}},Message:"Preview"};if e:=save(db,s);e!=nil{t.Fatal(e)}
 older:=s;older.Updated=s.Updated.Add(-time.Hour);older.Events=[]Event{{Key:"b",Title:"Old"}};if e:=kompassArchive(db,older);e!=nil{t.Fatal(e)}
 demo:=s;demo.Date="2026-12-22";demo.Message="DEMO DATA example";if e:=kompassArchive(db,demo);e!=nil{t.Fatal(e)}
 h,e:=kompassHistory(db);if e!=nil||len(h)!=1||len(h[s.Date])!=1||h[s.Date][0].Title!="New"{t.Fatal(h,e)}
}
func TestKompassInvalidLocalRecords(t *testing.T){
 s:=kompassEmpty();s.Days["bad-date"]=json.RawMessage(`{}`);if kompassValidate(s)==nil{t.Fatal("bad date accepted")}
 s=kompassEmpty();s.Records=append(s.Records,json.RawMessage(`{"id":"a","title":"broken","type":"unknown","status":"active"}`));if kompassValidate(s)==nil{t.Fatal("unknown notebook type accepted")}
 s=kompassEmpty();s.Days["2026-12-21"]=json.RawMessage(`{"confirmed":true,"energy":"low","load":"light","history":[],"items":[{"id":"a","title":"Math","kind":"study","source":"local","status":"moved","note":""}]}`);if kompassValidate(s)==nil{t.Fatal("move without destination accepted")}
}
