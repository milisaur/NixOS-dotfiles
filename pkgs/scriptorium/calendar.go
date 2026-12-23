package main

import (
	"bufio"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/teambition/rrule-go"
)

type Event struct {
	Key, Title, Description string
	Start, End              time.Time
	Quest                   bool
 Calendar string `json:",omitempty"`
 AllDay bool `json:",omitempty"`
}
type prop struct {
	value  string
	params map[string]string
}
type component map[string][]prop

func (c component) p(k string) prop {
	if len(c[k]) > 0 {
		return c[k][0]
	}
	return prop{}
}
func (c component) v(k string) string { return c.p(k).value }
func unescape(s string) string {
	return strings.NewReplacer("\\n", "\n", "\\N", "\n", "\\,", ",", "\\;", ";", "\\\\", "\\").Replace(s)
}
func date(p prop, loc *time.Location) (time.Time, error) {
	if p.params["TZID"] != "" {
		l, e := time.LoadLocation(p.params["TZID"])
		if e != nil {
			return time.Time{}, e
		}
		loc = l
	}
	if strings.HasSuffix(p.value, "Z") {
		return time.Parse("20060102T150405Z", p.value)
	}
	if len(p.value) == 8 {
		return time.ParseInLocation("20060102", p.value, loc)
	}
	return time.ParseInLocation("20060102T150405", p.value, loc)
}
func components(r io.Reader) ([]component, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 4096), 2<<20)
	var lines []string
	for scanner.Scan() {
		s := strings.TrimSuffix(scanner.Text(), "\r")
		if len(s) > 0 && (s[0] == ' ' || s[0] == '\t') {
			if len(lines) == 0 {
				return nil, fmt.Errorf("invalid folded line")
			}
			lines[len(lines)-1] += s[1:]
		} else {
			lines = append(lines, s)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	var out []component
	var c component
	var stack []string
	root := false
	closed := false
	for _, s := range lines {
		if s == "" {
			continue
		}
		name, val, ok := strings.Cut(s, ":")
		if !ok {
			return nil, fmt.Errorf("malformed calendar line")
		}
		if name == "BEGIN" {
			if len(stack) == 0 {
				if root || val != "VCALENDAR" {
					return nil, fmt.Errorf("invalid calendar root")
				}
				root = true
			}
			stack = append(stack, val)
			if val == "VEVENT" && len(stack) == 2 {
				c = component{}
			}
			continue
		}
		if name == "END" {
			if len(stack) == 0 || stack[len(stack)-1] != val {
				return nil, fmt.Errorf("invalid calendar nesting")
			}
			if val == "VEVENT" && len(stack) == 2 {
				out = append(out, c)
				c = nil
			}
			stack = stack[:len(stack)-1]
			if len(stack) == 0 {
				closed = true
			}
			continue
		}
		if len(stack) == 0 {
			return nil, fmt.Errorf("property outside calendar")
		}
		if c == nil || len(stack) != 2 {
			continue
		}
		parts := strings.Split(name, ";")
		k := strings.ToUpper(parts[0])
		p := prop{val, map[string]string{}}
		for _, s := range parts[1:] {
			a, b, ok := strings.Cut(s, "=")
			if !ok {
				return nil, fmt.Errorf("invalid calendar parameter")
			}
			p.params[strings.ToUpper(a)] = strings.Trim(b, "\"")
		}
		c[k] = append(c[k], p)
	}
	if !root || !closed || len(stack) != 0 {
		return nil, fmt.Errorf("incomplete calendar")
	}
	return out, nil
}
func excluded(title string, meals []string) bool {
	s := strings.ToLower(strings.TrimSpace(title))
	if strings.Contains(s, "(optional)") {
		return true
	}
	for _, m := range meals {
		if s == strings.ToLower(strings.TrimSpace(m)) {
			return true
		}
	}
	return false
}
func occurrenceKey(uid string, t time.Time) string { return uid + "|" + t.UTC().Format(time.RFC3339) }
func calendarEvents(r io.Reader, day time.Time, loc *time.Location, meals []string) ([]Event, error) {
	return calendarWindow(r, day, loc, meals, 1, false)
}

func calendarWindow(r io.Reader, day time.Time, loc *time.Location, meals []string, days int, contextOnly bool) ([]Event,error) {
 cs, e := components(r)
	if e != nil {
		return nil, e
	}
	day = day.In(loc)
	start := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, loc)
	end := start.AddDate(0, 0, days)
	overrides := map[string]component{}
	masters := map[string]component{}
	for _, c := range cs {
		uid := c.v("UID")
		if uid == "" {
			return nil, fmt.Errorf("missing UID")
		}
		if p := c.p("RECURRENCE-ID"); p.value != "" {
			if p.params["RANGE"] != "" {
				return nil, fmt.Errorf("unsupported ranged recurrence exception")
			}
			t, e := date(p, loc)
			if e != nil {
				return nil, e
			}
			k := occurrenceKey(uid, t)
			if _, ok := overrides[k]; ok {
				return nil, fmt.Errorf("duplicate override")
			}
			overrides[k] = c
		} else {
			if _, ok := masters[uid]; ok {
				return nil, fmt.Errorf("duplicate master UID")
			}
			masters[uid] = c
		}
	}
	var out []Event
	used := map[string]bool{}
	emit := func(c component, key string, t time.Time, d time.Duration) {
		title := unescape(c.v("SUMMARY"))
		desc := unescape(c.v("DESCRIPTION"))
		allDay := len(c.v("DTSTART")) == 8 || c.p("DTSTART").params["VALUE"] == "DATE"
 finish := t.Add(d)
 if allDay { finish = t.AddDate(0,0,int(d.Round(24*time.Hour)/(24*time.Hour))) }
 if strings.EqualFold(c.v("STATUS"), "CANCELLED") || (!contextOnly && (excluded(title, meals) || t.Before(start) || allDay)) || !t.Before(end) || (contextOnly && t.Before(start) && !finish.After(start)) {
			return
		}
		if title == "" {
			title = "Untitled event"
		}
		out = append(out, Event{Key:key, Title:title, Description:desc, Start:t.In(loc), End:finish.In(loc), Quest:strings.Contains(strings.ToUpper(desc), "QUEST"), AllDay:allDay})
	}
	duration := func(c component, t time.Time) (time.Duration, error) {
		if c.v("DURATION") != "" {
			return 0, fmt.Errorf("DURATION not supported; use DTEND")
		}
		if p := c.p("DTEND"); p.value != "" {
			x, e := date(p, loc)
			if e != nil {
				return 0, e
			}
			d := x.Sub(t)
			if d < 0 {
				return 0, fmt.Errorf("end before start")
			}
			return d, nil
		}
		if contextOnly && len(c.v("DTSTART")) == 8 { return 24*time.Hour,nil }
 return 0, nil
	}
	for uid, c := range masters {
		if strings.EqualFold(c.v("STATUS"), "CANCELLED") {
			continue
		}
		p := c.p("DTSTART")
		if !contextOnly && (p.params["VALUE"] == "DATE" || len(p.value) == 8) {
			continue
		}
		t, e := date(p, loc)
		if e != nil {
			return nil, e
		}
		d, e := duration(c, t)
		if e != nil {
			return nil, e
		}
		if len(c["RRULE"]) > 1 || len(c["EXRULE"]) > 0 {
			return nil, fmt.Errorf("unsupported recurrence rules")
		}
		var ts []time.Time
		if rule := c.v("RRULE"); rule != "" {
			opt, e := rrule.StrToROption(rule)
			if e != nil {
				return nil, e
			}
			opt.Dtstart = t
			if opt.Freq == rrule.SECONDLY || opt.Freq == rrule.MINUTELY {
				return nil, fmt.Errorf("unsupported high-frequency recurrence")
			}
			rr, e := rrule.NewRRule(*opt)
			if e != nil {
				return nil, e
			}
			lower := start
 if contextOnly { lower = start.Add(-d-24*time.Hour) }
 ts = rr.Between(lower, end, true)
		} else {
			ts = []time.Time{t}
		}
		ex := map[string]bool{}
		for _, kind := range []string{"RDATE", "EXDATE"} {
			for _, p := range c[kind] {
				for _, v := range strings.Split(p.value, ",") {
					p.value = v
					x, e := date(p, loc)
					if e != nil {
						return nil, e
					}
					if kind == "EXDATE" {
						ex[occurrenceKey(uid, x)] = true
					} else {
						ts = append(ts, x)
					}
				}
			}
		}
		seen := map[string]bool{}
		for _, x := range ts {
			k := occurrenceKey(uid, x)
			if c.v("RRULE") == "" && len(c["RDATE"]) == 0 {
				k = uid
			}
			if seen[k] {
				continue
			}
			seen[k] = true
			if o, ok := overrides[k]; ok {
				used[k] = true
				if strings.EqualFold(o.v("STATUS"), "CANCELLED") {
					continue
				}
				ot, e := date(o.p("DTSTART"), loc)
				if e != nil {
					return nil, e
				}
				od := d
				if o.v("DTEND") != "" || o.v("DURATION") != "" {
					od, e = duration(o, ot)
					if e != nil {
						return nil, e
					}
				}
				emit(o, k, ot, od)
				continue
			}
			if ex[k] {
				continue
			}
			emit(c, k, x, d)
		}
	}
	for k, c := range overrides {
		if used[k] || strings.EqualFold(c.v("STATUS"), "CANCELLED") {
			continue
		}
		p := c.p("DTSTART")
		if !contextOnly && (len(p.value) == 8 || p.params["VALUE"] == "DATE") {
			continue
		}
		t, e := date(p, loc)
		if e != nil {
			return nil, e
		}
		d, e := duration(c, t)
		if e != nil {
			return nil, e
		}
		emit(c, k, t, d)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Start.Equal(out[j].Start) {
			return out[i].Key < out[j].Key
		}
		return out[i].Start.Before(out[j].Start)
	})
	return out, nil
}
