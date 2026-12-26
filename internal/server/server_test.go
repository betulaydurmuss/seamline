package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/betulaydurmuss/seamline/internal/merge"
	"github.com/betulaydurmuss/seamline/internal/session"
	"github.com/betulaydurmuss/seamline/internal/text"
)

func start(opt Options) *Server {
	m := merge.Three(text.Of("a\nw = 1\nh = 1\n"), text.Of("a\nw = 2\nh = 1\n"), text.Of("a\nw = 1\nh = 2\n"), "")
	opt.Session = session.New("test", session.Names{Base: "base", Ours: "main", Theirs: "topic"}, []*session.File{{Path: "size.txt", Merge: m}})
	return New(opt)
}

// send sends a request; an empty body makes it a GET.
func send(t *testing.T, s http.Handler, path, body string, change func(*http.Request)) (int, string) {
	t.Helper()
	method := http.MethodGet
	if body != "" {
		method = http.MethodPost
	}
	r := httptest.NewRequest(method, "http://127.0.0.1:8777"+path, strings.NewReader(body))
	if change != nil {
		change(r)
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	return w.Code, w.Body.String()
}

func answers(t *testing.T, s http.Handler, path, body string, code int, want ...string) {
	t.Helper()
	got, text := send(t, s, path, body, nil)
	if got != code {
		t.Errorf("%s %s: %d %.300s", path, body, got, text)
	}
	for _, w := range want {
		if !strings.Contains(text, w) {
			t.Errorf("%s %s: no %s in %.900s", path, body, w, text)
		}
	}
}

func TestRead(t *testing.T) {
	s := start(Options{Version: "v1"})
	answers(t, s, "/api/meta", "", 200, `"version":"v1"`, "SL101", "SL301", "histogram")
	answers(t, s, "/api/session", "", 200, `"title":"test"`, `"seam":"c"`, `"open":1`)
	answers(t, s, "/api/file?path=size.txt", "", 200, `"kind":"conflict"`, `"level":"likely"`)
	answers(t, s, "/api/file?path=none", "", 404, "no such file")
	answers(t, s, "/api/result?path=size.txt", "", 200, `"open":1`, "\\u003c main")
	answers(t, s, "/healthz", "", 200, "ok")
	answers(t, s, "/", "", 200, "seamline")
}

func TestPick(t *testing.T) {
	s := start(Options{})
	answers(t, s, "/api/pick", `{"path":"size.txt","chunk":1,"take":"rule","rule":"SL112"}`, 200, `"open":0`, `"result":["w = 2","h = 2"]`)
	answers(t, s, "/api/log", "", 200, `"rule":"SL112"`)
	answers(t, s, "/api/pick", `{"path":"size.txt","chunk":0,"take":"ours"}`, 422, "nothing to decide")
	answers(t, s, "/api/pick", `{`, 400, "cannot be read")
	answers(t, s, "/api/pick", `{"path":"`+strings.Repeat("a", maxBody)+`"}`, 413)
}

func TestDiff(t *testing.T) {
	s := start(Options{})
	answers(t, s, "/api/diff?path=size.txt&from=base&to=ours&context=1", "", 200, `"rows":[{"a":1`, `"changed":true`, `"moves":[]`)
	answers(t, s, "/api/diff?path=size.txt&from=base&to=ours&algorithm=x", "", 422, "algorithm")
	answers(t, s, "/api/diff?path=size.txt&from=x&to=ours", "", 422, "no version")
}

func TestAuto(t *testing.T) {
	s := start(Options{})
	answers(t, s, "/api/auto", `{"level":"sure"}`, 200, `"settled":0`)
	answers(t, s, "/api/auto", `{"level":"likely"}`, 200, `"settled":1`)
	answers(t, s, "/api/auto", `{"level":"x"}`, 422, "level")
	answers(t, s, "/api/undo", `{}`, 200)
	answers(t, s, "/api/undo", `{}`, 422, "nothing to undo")
	answers(t, s, "/api/redo", `{}`, 200)
	answers(t, s, "/api/redo", `{}`, 422, "nothing to redo")
}

func TestSave(t *testing.T) {
	s := start(Options{})
	answers(t, s, "/api/save", `{"path":"size.txt"}`, 422, "no place to write")
	answers(t, s, "/api/save", `{}`, 200, `"saved":0`)
}

func TestPaste(t *testing.T) {
	s := start(Options{})
	answers(t, s, "/api/paste", `{"base":"a","ours":"b","theirs":"c"}`, 200, `"path":"pasted.txt"`)
	answers(t, s, "/api/file?path=pasted.txt", "", 200, `"seam":"c"`)
	answers(t, s, "/api/paste", `{"name":"x","marked":"<<<<<<< o\na\n=======\nb\n>>>>>>> t\n"}`, 200, `"path":"x"`)
	answers(t, s, "/api/file?path=x", "", 200, `"blind":true`)
	answers(t, s, "/api/paste", `{"marked":"<<<<<<< o\n"}`, 422, "never closed")
	answers(t, s, "/api/paste", `{"base":"\u0000"}`, 422, "not text")
}

func TestGuard(t *testing.T) {
	open, locked := start(Options{}), start(Options{Token: "secret"})
	for _, x := range []struct {
		name   string
		s      http.Handler
		code   int
		change func(*http.Request)
	}{
		{"loopback", open, 200, nil},
		{"other name", open, 403, func(r *http.Request) { r.Host = "panel.example.com" }},
		{"other site", open, 403, func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") }},
		{"no token", locked, 401, nil},
		{"wrong token", locked, 401, func(r *http.Request) { r.Header.Set("Authorization", "Bearer nope") }},
		{"token", locked, 200, func(r *http.Request) { r.Header.Set("Authorization", "Bearer secret"); r.Host = "panel.example.com" }},
	} {
		if code, body := send(t, x.s, "/api/pick", `{"path":"size.txt","chunk":1,"take":"ours"}`, x.change); code != x.code || !json.Valid([]byte(body)) {
			t.Errorf("%s: %d %s", x.name, code, body)
		}
	}
	if code, _ := send(t, locked, "/api/meta?token=secret", "", nil); code != 200 {
		t.Error("the token in the address")
	}
}

func TestHeaders(t *testing.T) {
	w := httptest.NewRecorder()
	start(Options{}).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", http.NoBody))
	if h := w.Header(); !strings.Contains(h.Get("Content-Security-Policy"), "default-src 'self'") || h.Get("X-Frame-Options") != "DENY" {
		t.Errorf("%v", h)
	}
}
