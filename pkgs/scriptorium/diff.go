package main

import (
	"fmt"
	"reflect"
	"strings"
)

func newAction(kind, id, title string, payload map[string]any, expected *Task) Action {
	a := Action{Kind: kind, ID: id, Title: title, Payload: payload, Expected: expected}
	if kind == "delete" {
		a.Changes = []string{"Remove stale, unfinished owned task."}
		return a
	}
	if expected == nil {
		a.Changes = append(a.Changes, fmt.Sprintf("Title: %q", title))
		if n, ok := payload["notes"].(string); ok {
			a.Changes = append(a.Changes, fmt.Sprintf("Notes: %q", displayNotes(n)))
		}
		if tags, ok := payload["tags"].([]string); ok {
			a.Changes = append(a.Changes, fmt.Sprintf("Tags: %s", strings.Join(tags, ", ")))
		}
	} else {
		if v, ok := payload["text"].(string); ok && v != expected.Text {
			a.Changes = append(a.Changes, fmt.Sprintf("Title: %q → %q", expected.Text, v))
		}
		if v, ok := payload["notes"].(string); ok && v != expected.Notes {
			old, next := displayNotes(expected.Notes), displayNotes(v)
			if old != next {
				a.Changes = append(a.Changes, fmt.Sprintf("Notes: %q → %q", old, next))
			}
			a.Changes = append(a.Changes, "Rewrite managed note format/ownership marker.")
		}
		if v, ok := payload["tags"].([]string); ok && !reflect.DeepEqual(v, expected.Tags) {
			a.Changes = append(a.Changes, fmt.Sprintf("Tags: %s → %s", strings.Join(expected.Tags, ", "), strings.Join(v, ", ")))
		}
	}
	if cl, ok := payload["checklist"].([]Checklist); ok {
		var old []Checklist
		if expected != nil {
			old = expected.Checklist
		}
		for i, item := range cl {
			status := "unchecked"
			if item.Completed {
				status = "checked"
			}
			if i >= len(old) {
				a.Changes = append(a.Changes, fmt.Sprintf("Checklist + %q (%s)", item.Text, status))
			}
			if i < len(old) && item.Completed != old[i].Completed {
				a.Changes = append(a.Changes, fmt.Sprintf("Checklist %q → %s", item.Text, status))
			}
		}
	}
	return a
}
func displayNotes(notes string) string {
	lines := strings.Split(notes, "\n")
	if len(lines) > 0 && strings.HasPrefix(lines[0], "[Scriptorium:v1:") {
		lines = lines[1:]
	}
	if len(lines) > 0 && strings.HasPrefix(lines[len(lines)-1], "[S2:") {
		lines = lines[:len(lines)-1]
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}
