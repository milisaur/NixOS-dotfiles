package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"time"
)

type Checklist struct {
	ID        string `json:"id,omitempty"`
	Text      string `json:"text"`
	Completed bool   `json:"completed"`
}
type TaskOwner struct {
	ID string `json:"id"`
}
type Task struct {
	Challenge TaskOwner   `json:"challenge"`
	Group     TaskOwner   `json:"group"`
	UserID    string      `json:"userId"`
	ID        string      `json:"id"`
	MongoID   string      `json:"_id"`
	Text      string      `json:"text"`
	Notes     string      `json:"notes"`
	Type      string      `json:"type"`
	Tags      []string    `json:"tags"`
	Completed bool        `json:"completed"`
	Checklist []Checklist `json:"checklist"`
}

func (t Task) id() string {
	if t.ID != "" {
		return t.ID
	}
	return t.MongoID
}

type Tag struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
type Stats struct {
	Level int     `json:"lvl"`
	Gold  float64 `json:"gp"`
	HP    float64 `json:"hp"`
}
type User struct {
	Stats Stats `json:"stats"`
}
type statusError struct {
	method string
	status int
}

func (e statusError) Error() string {
	return fmt.Sprintf("Habitica %s returned HTTP %d", e.method, e.status)
}

type Habitica struct {
	base, user, key string
	http            *http.Client
	delay           time.Duration
	last            time.Time
	stopped         bool
}

func (h *Habitica) request(ctx context.Context, method, path string, body any, out any) error {
	if h.stopped {
		return fmt.Errorf("Habitica client stopped after authorization error")
	}
	if wait := h.delay - time.Since(h.last); wait > 0 {
		timer := time.NewTimer(wait)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
		}
	}
	var b io.Reader
	if body != nil {
		raw, e := json.Marshal(body)
		if e != nil {
			return e
		}
		b = bytes.NewReader(raw)
	}
	req, e := http.NewRequestWithContext(ctx, method, h.base+path, b)
	if e != nil {
		return fmt.Errorf("invalid Habitica request")
	}
	req.Header.Set("x-api-user", h.user)
	req.Header.Set("x-api-key", h.key)
	req.Header.Set("x-client", h.user+"-Scriptorium")
	req.Header.Set("Content-Type", "application/json")
	h.last = time.Now()
	res, e := h.http.Do(req)
	if e != nil {
		return fmt.Errorf("Habitica network request failed")
	}
	defer res.Body.Close()
	if res.StatusCode == 401 || res.StatusCode == 403 {
		h.stopped = true
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return statusError{method, res.StatusCode}
	}
	var env struct {
		Success bool            `json:"success"`
		Data    json.RawMessage `json:"data"`
	}
	if e = json.NewDecoder(io.LimitReader(res.Body, 16<<20)).Decode(&env); e != nil || !env.Success || len(env.Data) == 0 {
		return fmt.Errorf("invalid Habitica response")
	}
	if out != nil {
		if e = json.Unmarshal(env.Data, out); e != nil {
			return fmt.Errorf("invalid Habitica data")
		}
	}
	return nil
}
func (h *Habitica) read(ctx context.Context) (User, []Tag, []Task, error) {
	var u User
	var tags []Tag
	var tasks, done []Task
	for _, r := range []struct {
		path string
		out  any
	}{{"/user", &u}, {"/tags", &tags}, {"/tasks/user?type=todos", &tasks}, {"/tasks/user?type=completedTodos", &done}} {
		if e := h.request(ctx, "GET", r.path, nil, r.out); e != nil {
			return u, nil, nil, e
		}
	}
	return u, tags, append(tasks, done...), nil
}
func (h *Habitica) apply(ctx context.Context, a Action) error {
	path := "/tasks/" + url.PathEscape(a.ID)
	var current Task
	err := h.request(ctx, "GET", path, nil, &current)
	switch a.Kind {
	case "create":
		var status statusError
		if !errors.As(err, &status) || status.status != 404 {
			return fmt.Errorf("create blocked: task already exists or lookup failed")
		}
		var created Task
		if err = h.request(ctx, "POST", "/tasks/user", a.Payload, &created); err != nil {
			return err
		}
		if created.id() != a.ID || created.Type != "todo" || created.Notes != a.Payload["notes"] {
			return fmt.Errorf("creation response did not confirm ownership; inspect Habitica")
		}
		if cl, ok := a.Payload["checklist"].([]Checklist); ok {
			return h.verifyChecklist(ctx, path, cl)
		}
		return nil
	case "update", "delete":
		if err != nil {
			return err
		}
		if a.Expected == nil || current.Completed || !reflect.DeepEqual(current, *a.Expected) {
			return fmt.Errorf("task changed since planning; rerun preview")
		}
		if a.Kind == "update" {
			if err = h.request(ctx, "PUT", path, a.Payload, nil); err != nil {
				return err
			}
			if cl, ok := a.Payload["checklist"].([]Checklist); ok {
				return h.verifyChecklist(ctx, path, cl)
			}
			return nil
		}
		return h.request(ctx, "DELETE", path, nil, nil)
	default:
		return fmt.Errorf("unknown action")
	}
}

// Fresh read verifies that the service retained text, completion and existing
// item IDs. Newly created IDs may be assigned by Habitica.
func (h *Habitica) verifyChecklist(ctx context.Context, path string, want []Checklist) error {
	var actual Task
	if e := h.request(ctx, "GET", path, nil, &actual); e != nil {
		return fmt.Errorf("checklist write sent; verification failed: %w", e)
	}
	if len(actual.Checklist) != len(want) {
		return fmt.Errorf("checklist write sent; item count differs, inspect Habitica")
	}
	used := make([]bool, len(actual.Checklist))
	for _, expected := range want {
		match := false
		for i, v := range actual.Checklist {
			if !used[i] && v.Text == expected.Text && v.Completed == expected.Completed && (expected.ID == "" || expected.ID == v.ID) {
				used[i] = true
				match = true
				break
			}
		}
		if !match {
			return fmt.Errorf("checklist write sent; item text, completion or existing ID differs, inspect Habitica")
		}
	}
	return nil
}
func findTag(tags []Tag, name string) (string, error) {
	var id string
	for _, t := range tags {
		if strings.TrimSpace(t.Name) == name {
			if id != "" || t.ID == "" {
				return "", fmt.Errorf("ambiguous tag: %s", name)
			}
			id = t.ID
		}
	}
	if id == "" {
		return "", fmt.Errorf("missing Habitica tag: %s", name)
	}
	return id, nil
}
