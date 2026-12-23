package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"reflect"
	"strings"
)

type MigrationOptions struct{ Legacy, Target, Confirm string }

func personalTodo(t Task, user, calendarTag string) bool {
	return t.id() != "" && t.UserID == user && user != "" && t.Type == "todo" && t.Group.ID == "" && t.Challenge.ID == "" && contains(t.Tags, calendarTag)
}
func hasManagedMarker(notes string) bool {
	lower := strings.ToLower(notes)
	return strings.Contains(lower, "[scriptorium:") || strings.Contains(lower, "[s2:")
}
func currentTarget(t Task, ev []Event, ns, day, calendarTag string) bool {
	if !owned(t, ns, day, calendarTag) || t.Completed {
		return false
	}
	for _, e := range ev {
		if taskID(ns, day, hashKey(e.Key)) == t.id() {
			return true
		}
	}
	return false
}

// Migrate only checklist information, never delete or mutate a legacy task.
// Existing item IDs and completed=true states are retained. Matching is exact
// after trimming whitespace; ambiguous duplicate labels are rejected.
func mergeLegacyChecklist(target, source []Checklist) ([]Checklist, error) {
	result := append([]Checklist{}, target...)
	seen := map[string]int{}
	for i, item := range result {
		k := strings.TrimSpace(item.Text)
		if k == "" {
			return nil, fmt.Errorf("blank target checklist item")
		}
		if _, ok := seen[k]; ok {
			return nil, fmt.Errorf("ambiguous duplicate target checklist labels")
		}
		seen[k] = i
	}
	sourceSeen := map[string]bool{}
	for _, item := range source {
		k := strings.TrimSpace(item.Text)
		if k == "" || sourceSeen[k] {
			return nil, fmt.Errorf("blank or ambiguous legacy checklist label")
		}
		sourceSeen[k] = true
		if i, ok := seen[k]; ok {
			result[i].Completed = result[i].Completed || item.Completed
			continue
		}
		// IDs belong to the old task, so never copy them to the new one.
		seen[k] = len(result)
		result = append(result, Checklist{Text: item.Text, Completed: item.Completed})
	}
	return result, nil
}
func migrationPlan(tasks []Task, ev []Event, ns, day, user, cal string, opt MigrationOptions) (Action, string, Task, error) {
	var empty Action
	if opt.Legacy == "" || opt.Target == "" || opt.Legacy == opt.Target {
		return empty, "", Task{}, fmt.Errorf("provide two distinct exact task IDs")
	}
	var source, target Task
	countS, countT := 0, 0
	for _, t := range tasks {
		if t.id() == opt.Legacy {
			source = t
			countS++
		}
		if t.id() == opt.Target {
			target = t
			countT++
		}
	}
	if countS != 1 || countT != 1 {
		return empty, "", Task{}, fmt.Errorf("source or target not found uniquely; run migration listing again")
	}
	if !personalTodo(source, user, cal) || hasManagedMarker(source.Notes) {
		return empty, "", Task{}, fmt.Errorf("source must be a personal Calendar-tagged legacy to-do without any Scriptorium marker")
	}
	if !personalTodo(target, user, cal) || !currentTarget(target, ev, ns, day, cal) {
		return empty, "", Task{}, fmt.Errorf("target must be an unfinished owned to-do for a current calendar event")
	}
	merged, e := mergeLegacyChecklist(target.Checklist, source.Checklist)
	if e != nil {
		return empty, "", Task{}, e
	}
	if reflect.DeepEqual(merged, append([]Checklist{}, target.Checklist...)) {
		return empty, "", source, nil
	}
	action := newAction("update", target.id(), target.Text, map[string]any{"checklist": merged}, &target)
	// The token binds the exact preview to the source, target, account, day,
	// installation, event and desired checklist. Any change requires a new preview.
	var event Event
	for _, e := range ev {
		if taskID(ns, day, hashKey(e.Key)) == target.id() {
			event = e
			break
		}
	}
	raw, e := json.Marshal(struct {
		Source, Target         Task
		Account, Instance, Day string
		Event                  Event
		Checklist              []Checklist
	}{source, target, user, ns, day, event, merged})
	if e != nil {
		return empty, "", Task{}, e
	}
	return action, hashKey(string(raw)), source, nil
}
func printMigrationCandidates(tasks []Task, ev []Event, ns, day, user, cal string) {
	log.Print("Legacy candidates (Calendar-tagged, personal, not marked as managed; verify manually):")
	for _, t := range tasks {
		if personalTodo(t, user, cal) && !hasManagedMarker(t.Notes) {
			log.Printf("  %s %q (%d checklist items; task completed=%t)", t.id(), t.Text, len(t.Checklist), t.Completed)
		}
	}
	log.Print("Eligible targets (current owned unfinished tasks):")
	for _, t := range tasks {
		if personalTodo(t, user, cal) && currentTarget(t, ev, ns, day, cal) {
			log.Printf("  %s %q (%d checklist items)", t.id(), t.Text, len(t.Checklist))
		}
	}
	log.Print("No changes. Select a pair with migrate -legacy ID -target ID.")
}
func runMigration(ctx context.Context, h *Habitica, tasks []Task, ev []Event, ns, day, user, cal string, opt MigrationOptions, apply bool) error {
	if opt.Legacy == "" && opt.Target == "" && !apply && opt.Confirm == "" {
		printMigrationCandidates(tasks, ev, ns, day, user, cal)
		return nil
	}
	action, token, source, e := migrationPlan(tasks, ev, ns, day, user, cal, opt)
	if e != nil {
		return e
	}
	if action.Kind == "" {
		log.Print("No checklist changes needed. The legacy task remains untouched.")
		return nil
	}
	log.Printf("Legacy task (will NOT be modified or deleted): %q (%s)", source.Text, source.id())
	log.Printf("Legacy notes for identification: %q", source.Notes)
	log.Printf("Target: %q (%s)", action.Title, action.ID)
	log.Printf("Target notes for identification: %q", displayNotes(action.Expected.Notes))
	for _, line := range action.Changes {
		log.Print("  " + line)
	}
	if !apply {
		log.Printf("Preview only. To confirm this exact migration, rerun with -apply -confirm %s", token)
		return nil
	}
	if opt.Confirm != token {
		return fmt.Errorf("migration confirmation missing or stale; rerun preview")
	}
	var latest Task
	if e = h.request(ctx, "GET", "/tasks/"+url.PathEscape(source.id()), nil, &latest); e != nil {
		return e
	}
	if !reflect.DeepEqual(latest, source) {
		return fmt.Errorf("legacy source changed since planning; rerun preview")
	}
	if e = h.apply(ctx, action); e != nil {
		return e
	}
	log.Print("Checklist migration verified. The legacy task remains untouched. Inspect both tasks before manually removing the legacy task if desired.")
	return nil
}
