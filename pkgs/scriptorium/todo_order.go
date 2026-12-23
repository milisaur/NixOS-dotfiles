package main

import (
	"context"
	"fmt"
	"net/url"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"time"
)

var todoClock = regexp.MustCompile(`^\*\*([0-9]{2}:[0-9]{2})–[0-9]{2}:[0-9]{2}\*\* \(Berlin · ([0-9]{4}-[0-9]{2}-[0-9]{2})\)$`)

func todoSortKey(t Task, ns, tag string) string {
	if t.Completed {
		return ""
	}
	for _, line := range strings.Split(t.Notes, "\n") {
		m := todoClock.FindStringSubmatch(strings.TrimSpace(line))
		if m == nil || !owned(t, ns, m[2], tag) {
			continue
		}
		key := m[2] + "T" + m[1]
		if _, err := time.Parse("2006-01-02T15:04", key); err == nil {
			return key
		}
	}
	return ""
}

type todoMove struct {
	ID       string
	Position int
}

// Keep non-owned IDs in their original slots in the final order.
func todoMoves(order []string, keys map[string]string) ([]todoMove, error) {
	seen := map[string]bool{}
	ids := []string{}
	for _, id := range order {
		if id == "" || seen[id] {
			return nil, fmt.Errorf("invalid remote todo order")
		}
		seen[id] = true
		if keys[id] != "" {
			ids = append(ids, id)
		}
	}
	for id := range keys {
		if !seen[id] {
			return nil, fmt.Errorf("owned todo missing from remote order")
		}
	}
	sort.SliceStable(ids, func(i, j int) bool { return keys[ids[i]] < keys[ids[j]] })
	want := append([]string(nil), order...)
	n := 0
	for i, id := range want {
		if keys[id] != "" {
			want[i] = ids[n]
			n++
		}
	}
	cur := append([]string(nil), order...)
	var moves []todoMove
	for i := 0; i < len(cur); {
		if cur[i] == want[i] {
			i++
			continue
		}
		if len(moves) > len(order)*len(order) {
			return nil, fmt.Errorf("todo order planning failed")
		}
		id, pos := want[i], i
		if keys[id] == "" {
			id = cur[i]
			if keys[id] == "" {
				return nil, fmt.Errorf("manual todo order mismatch")
			}
			for j := i + 1; j < len(want); j++ {
				if want[j] == id {
					pos = j
					break
				}
			}
		}
		if pos == i && keys[want[i]] == "" {
			return nil, fmt.Errorf("invalid todo move")
		}
		moves = append(moves, todoMove{id, pos})
		cur = moveTodoID(cur, id, pos)
	}
	return moves, nil
}

func moveTodoID(order []string, id string, pos int) []string {
	out := make([]string, 0, len(order))
	for _, v := range order {
		if v != id {
			out = append(out, v)
		}
	}
	out = append(out, "")
	copy(out[pos+1:], out[pos:])
	out[pos] = id
	return out
}

func (h *Habitica) sortCalendarTodos(ctx context.Context, tasks []Task, ns, tag string) (bool, error) {
	keys := map[string]string{}
	for _, t := range tasks {
		if k := todoSortKey(t, ns, tag); k != "" {
			keys[t.id()] = k
		}
	}
	if len(keys) < 2 {
		return false, nil
	}
	var profile struct {
		TasksOrder struct {
			Todos []string `json:"todos"`
		} `json:"tasksOrder"`
	}
	if err := h.request(ctx, "GET", "/user?userFields=tasksOrder", nil, &profile); err != nil {
		return false, err
	}
	order := profile.TasksOrder.Todos
	moves, err := todoMoves(order, keys)
	if err != nil {
		return false, err
	}
	for _, m := range moves {
		path := "/tasks/" + url.PathEscape(m.ID)
		var current Task
		if err = h.request(ctx, "GET", path, nil, &current); err != nil {
			return false, err
		}
		if current.id() != m.ID || todoSortKey(current, ns, tag) != keys[m.ID] {
			return false, fmt.Errorf("todo changed before reorder")
		}
		expected := moveTodoID(order, m.ID, m.Position)
		var actual []string
		if err = h.request(ctx, "POST", fmt.Sprintf("%s/move/to/%d", path, m.Position), nil, &actual); err != nil {
			return false, err
		}
		if !reflect.DeepEqual(expected, actual) {
			return false, fmt.Errorf("remote todo order changed; rerun sync")
		}
		order = actual
	}
	return len(moves) > 0, nil
}
