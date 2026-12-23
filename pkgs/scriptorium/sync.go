package main

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"html"
	"reflect"
	"regexp"
	"sort"
	"strings"
)

type Action struct {
	Kind, ID, Title string
	Payload         map[string]any `json:"payload,omitempty"`
	Expected        *Task          `json:"-"`
	Changes         []string       `json:"changes,omitempty"`
}

var namespacePattern = regexp.MustCompile("^[a-zA-Z0-9_-]{8,64}$")
var hashPattern = regexp.MustCompile("^[0-9a-f]{64}$")

func hashKey(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }
func taskID(namespace, day, keyhash string) string {
	b := sha256.Sum256([]byte("scriptorium/v1/" + namespace + "/" + day + "/" + keyhash))
	b[6] = (b[6] & 15) | 80
	b[8] = (b[8] & 63) | 128
	s := hex.EncodeToString(b[:16])
	return s[:8] + "-" + s[8:12] + "-" + s[12:16] + "-" + s[16:20] + "-" + s[20:]
}
func marker(ns, day, h string) string { return "[Scriptorium:v1:" + ns + ":" + day + ":" + h + "]" }
func contains(xs []string, x string) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}

// Keep legacy UUID generation unchanged. v2 stores the same full 256-bit key hash
// in base64url; instance and day are proved by recomputing the existing UUID.
func compactMarker(day, h string) string {
	raw, _ := hex.DecodeString(h)
	return "[S2:" + strings.ReplaceAll(day, "-", "") + ":" + base64.RawURLEncoding.EncodeToString(raw) + "]"
}
func markerHash(notes, ns, day string) string {
	lines := strings.Split(strings.TrimSpace(notes), "\n")
	first, last := strings.TrimSuffix(lines[0], "\r"), strings.TrimSuffix(lines[len(lines)-1], "\r")
	prefix := "[Scriptorium:v1:" + ns + ":" + day + ":"
	if strings.HasPrefix(first, prefix) && strings.HasSuffix(first, "]") {
		h := strings.TrimSuffix(strings.TrimPrefix(first, prefix), "]")
		if hashPattern.MatchString(h) {
			return h
		}
	}
	compactPrefix := "[S2:" + strings.ReplaceAll(day, "-", "") + ":"
	if strings.HasPrefix(last, compactPrefix) && strings.HasSuffix(last, "]") {
		encoded := strings.TrimSuffix(strings.TrimPrefix(last, compactPrefix), "]")
		b, err := base64.RawURLEncoding.DecodeString(encoded)
		if err == nil && len(b) == 32 && base64.RawURLEncoding.EncodeToString(b) == encoded {
			return hex.EncodeToString(b)
		}
	}
	return ""
}
func owned(t Task, ns, day, tag string) bool {
	h := markerHash(t.Notes, ns, day)
	return h != "" && taskID(ns, day, h) == t.id() && t.Type == "todo" && t.Group.ID == "" && t.Challenge.ID == "" && contains(t.Tags, tag)
}

var htmlBreak = regexp.MustCompile("(?i)<br\\s*/?>|</(?:div|p|li)\\s*>|<(?:div|p|ul|ol)\\s*>|</(?:ul|ol)\\s*>")
var htmlList = regexp.MustCompile("(?i)<li\\s*>")
var htmlFormatting = regexp.MustCompile("(?i)</?(?:b|strong|i|em|u)\\s*>")
var checkboxLine = regexp.MustCompile(`^(?:(?:[-*+•]|[0-9]+[.)])\s+)?\[([ xX])\]\s+(.+)$`)
var bulletLine = regexp.MustCompile(`^(?:[-*+•]|[0-9]+[.)])\s+(.+)$`)

func descriptionParts(desc string) (string, []Checklist) {
	desc = strings.ReplaceAll(strings.ReplaceAll(desc, "\r\n", "\n"), "\r", "\n")
	// Google rich-text exports commonly use these simple line and list tags.
	// Leave unknown markup untouched rather than silently discard text.
	desc = htmlList.ReplaceAllString(desc, "\n- ")
	desc = htmlBreak.ReplaceAllString(desc, "\n")
	desc = htmlFormatting.ReplaceAllString(desc, "")
	desc = html.UnescapeString(desc)
	var prose []string
	var items []Checklist
	inFence := false
	for _, line := range strings.Split(desc, "\n") {
		s := strings.TrimSpace(line)
		if strings.HasPrefix(s, "```") || strings.HasPrefix(s, "~~~") {
			inFence = !inFence
			prose = append(prose, line)
			continue
		}
		if !inFence {
			if m := checkboxLine.FindStringSubmatch(s); m != nil && strings.TrimSpace(m[2]) != "" {
				items = append(items, Checklist{Text: strings.TrimSpace(m[2]), Completed: strings.EqualFold(m[1], "x")})
				continue
			}
			if m := bulletLine.FindStringSubmatch(s); m != nil && strings.TrimSpace(m[1]) != "" {
				items = append(items, Checklist{Text: strings.TrimSpace(m[1])})
				continue
			}
		}
		prose = append(prose, line)
	}
	return strings.TrimSpace(strings.Join(prose, "\n")), items
}
func notesFor(e Event, mark string) string {
	prose, _ := descriptionParts(e.Description)
	line := "**" + e.Start.Format("15:04") + "–" + e.End.Format("15:04") + "** (Berlin · " + e.Start.Format("2006-01-02") + ")"
	if prose != "" {
		line += "\n\n" + prose
	}
	return line + "\n\n" + mark
}
func checklistFor(desc string, old []Checklist) []Checklist {
	_, items := descriptionParts(desc)
	result := append([]Checklist{}, old...)
	for _, item := range items {
		exists := false
		for _, c := range result {
			if strings.TrimSpace(c.Text) == item.Text {
				exists = true
				break
			}
		}
		if !exists {
			result = append(result, item)
		}
	}
	return result
}
// If a calendar entry switches between feeds, its occurrence key may change.
// A matching, previously owned slot is ambiguous: stop before creating another
// task instead of silently adopting, deleting or duplicating the old one.
func sameOwnedSlot(e Event, t Task, ns, day, tag string) bool {
 if !owned(t,ns,day,tag) || !strings.EqualFold(strings.TrimSpace(e.Title),strings.TrimSpace(t.Text)) {return false}
 clock := "**"+e.Start.Format("15:04")+"–"+e.End.Format("15:04")+"** (Berlin"
 for _,line:=range strings.Split(t.Notes,"\n"){
  line=strings.TrimSpace(line)
  if line==clock+")" || line==clock+" · "+day+")" {return true}
 }
 return false
}

func plan(events []Event, tasks []Task, ns, day, calendarTag, questTag string, deleteStale bool) ([]Action, error) {
	if !namespacePattern.MatchString(ns) || calendarTag == "" || questTag == "" || calendarTag == questTag {
		return nil, fmt.Errorf("invalid ownership configuration")
	}
	byID := map[string]Task{}
	for _, t := range tasks {
		if t.id() == "" {
			return nil, fmt.Errorf("task without id")
		}
		if _, ok := byID[t.id()]; ok {
			return nil, fmt.Errorf("duplicate remote task id")
		}
		byID[t.id()] = t
	}
	wanted := map[string]bool{}
 for _,e:=range events{
  id:=taskID(ns,day,hashKey(e.Key))
  if wanted[id]{return nil,fmt.Errorf("duplicate event identity")}
  wanted[id]=true
 }
 actions := []Action{}
	for _, e := range events {
		h := hashKey(e.Key)
		id := taskID(ns, day, h)
		mark := compactMarker(day, h)
		t, exists := byID[id]
  if !exists {
   for _,other:=range tasks{
    if !wanted[other.id()] && sameOwnedSlot(e,other,ns,day,calendarTag){
     return nil,fmt.Errorf("ambiguous owned calendar slot for %q; inspect possible source change before creating a duplicate",e.Title)
    }
   }
  }
		for _, other := range tasks {
			if markerHash(other.Notes, ns, day) == h && other.id() != id {
				return nil, fmt.Errorf("ownership marker has unexpected task ID; inspect Habitica")
			}
		}
		if exists && !owned(t, ns, day, calendarTag) {
			return nil, fmt.Errorf("ownership mismatch; refusing all changes")
		}
		if exists && t.Completed {
			continue
		}
		tags := []string{calendarTag}
		if exists {
			tags = append([]string{}, t.Tags...)
		}
		if e.Quest && !contains(tags, questTag) {
			tags = append(tags, questTag)
		}
		if !e.Quest {
			filtered := []string{}
			for _, tag := range tags {
				if tag != questTag {
					filtered = append(filtered, tag)
				}
			}
			tags = filtered
		}
		notes := notesFor(e, mark)
		cl := checklistFor(e.Description, t.Checklist)
		payload := map[string]any{"text": e.Title, "notes": notes, "tags": tags}
		if !exists {
			payload["type"] = "todo"
			payload["_id"] = id
			if len(cl) > 0 {
				payload["checklist"] = cl
			}
			actions = append(actions, newAction("create", id, e.Title, payload, nil))
			continue
		}
		if len(cl) != len(t.Checklist) {
			payload["checklist"] = cl
		}
		if t.Text != e.Title || t.Notes != notes || !reflect.DeepEqual(t.Tags, tags) || len(cl) != len(t.Checklist) {
			actions = append(actions, newAction("update", id, e.Title, payload, &t))
		}
	}
	stale := []Action{}
	if deleteStale {
		for _, t := range tasks {
			if !t.Completed && !wanted[t.id()] && owned(t, ns, day, calendarTag) {
				stale = append(stale, newAction("delete", t.id(), t.Text, nil, &t))
			}
		}
	}
	if len(stale) > 0 && len(events) == 0 {
		return nil, fmt.Errorf("empty calendar result: stale deletion blocked; inspect tasks manually")
	}
	if len(stale) > 5 {
		return nil, fmt.Errorf("more than five stale tasks: deletion blocked")
	}
	sort.Slice(stale, func(i, j int) bool { return stale[i].ID < stale[j].ID })
	return append(actions, stale...), nil
}
