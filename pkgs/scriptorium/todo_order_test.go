package main

import (
	"reflect"
	"testing"
)

func TestTodoMoves(t *testing.T) {
	keys := map[string]string{"a": "08:00", "b": "12:00", "c": "18:00"}
	order := []string{"c", "manual1", "b", "manual2", "a"}
	moves, e := todoMoves(order, keys)
	if e != nil {
		t.Fatal(e)
	}
	for _, m := range moves {
		if keys[m.ID] == "" {
			t.Fatal("manual move")
		}
		order = moveTodoID(order, m.ID, m.Position)
	}
	want := []string{"a", "manual1", "b", "manual2", "c"}
	if !reflect.DeepEqual(order, want) {
		t.Fatal(order)
	}
	moves, e = todoMoves(order, keys)
	if e != nil || len(moves) != 0 {
		t.Fatal(moves, e)
	}
}
func TestTodoMovesMissing(t *testing.T) {
	if _, e := todoMoves([]string{"a"}, map[string]string{"b": "08:00"}); e == nil {
		t.Fatal("missing ID accepted")
	}
}
func TestTodoSortKey(t *testing.T) {
	ns, day, tag := "test-instance", "2026-12-23", "calendar"
	hash := hashKey("event")
	task := Task{ID: taskID(ns, day, hash), Type: "todo", Tags: []string{tag}, Notes: "**08:00–09:00** (Berlin · " + day + ")\n\n" + compactMarker(day, hash)}
	if todoSortKey(task, ns, tag) != day+"T08:00" {
		t.Fatal("owned key missing")
	}
	task.Completed = true
	if todoSortKey(task, ns, tag) != "" {
		t.Fatal("completed task included")
	}
	task.Completed = false
	task.ID = "manual"
	if todoSortKey(task, ns, tag) != "" {
		t.Fatal("manual task included")
	}
}
