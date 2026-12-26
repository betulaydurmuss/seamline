package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"

	"github.com/betulaydurmuss/seamline/internal/check"
	"github.com/betulaydurmuss/seamline/internal/diff"
	"github.com/betulaydurmuss/seamline/internal/merge"
	"github.com/betulaydurmuss/seamline/internal/resolve"
	"github.com/betulaydurmuss/seamline/internal/session"
	"github.com/betulaydurmuss/seamline/internal/text"
)

const maxBody = 4 << 20

// body reads the body of a request.
func body(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(v); err != nil {
		code := http.StatusBadRequest
		if tooLarge := new(http.MaxBytesError); errors.As(err, &tooLarge) {
			code = http.StatusRequestEntityTooLarge
		}
		writeError(w, code, "the request cannot be read")
		return false
	}
	return true
}

// answer writes a value, or what went wrong.
func answer(w http.ResponseWriter, v any, err error) {
	switch {
	case errors.Is(err, session.ErrNoFile):
		writeError(w, http.StatusNotFound, err.Error())
	case err != nil:
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	default:
		writeJSON(w, http.StatusOK, v)
	}
}

func (s *Server) meta(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"version": s.opt.Version, "rules": resolve.Rules(), "checks": check.Notes(), "algorithms": diff.Algorithms})
}

func (s *Server) session(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.opt.Session.Overview())
}

func (s *Server) file(w http.ResponseWriter, r *http.Request) {
	v, err := s.opt.Session.View(r.URL.Query().Get("path"))
	answer(w, v, err)
}

func (s *Server) result(w http.ResponseWriter, r *http.Request) {
	t, open, err := s.opt.Session.Result(r.URL.Query().Get("path"))
	answer(w, map[string]any{"lines": append([]string{}, t.Lines...), "text": t.String(), "open": open}, err)
}

func (s *Server) log(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.opt.Session.Log())
}

func (s *Server) pick(w http.ResponseWriter, r *http.Request) {
	var q struct {
		Path  string `json:"path"`
		Chunk int    `json:"chunk"`
		session.Pick
	}
	if !body(w, r, &q) {
		return
	}
	if err := s.opt.Session.Pick(q.Path, q.Chunk, q.Pick); err != nil {
		answer(w, nil, err)
		return
	}
	v, err := s.opt.Session.View(q.Path)
	answer(w, v, err)
}

func (s *Server) diff(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	opt := diff.Options{Algorithm: q.Get("algorithm"), Space: q.Get("space")}
	if opt.Algorithm == "" {
		opt.Algorithm = diff.Histogram
	}
	context, err := strconv.Atoi(q.Get("context"))
	if err != nil || context < 0 {
		context = 3
	}
	if err := errors.Join(diff.CheckAlgorithm(opt.Algorithm), diff.CheckSpace(opt.Space)); err != nil {
		answer(w, nil, err)
		return
	}
	rows, moves, err := s.opt.Session.Compare(q.Get("path"), q.Get("from"), q.Get("to"), opt, context)
	answer(w, map[string]any{"rows": rows, "moves": moves}, err)
}

func (s *Server) auto(w http.ResponseWriter, r *http.Request) {
	var q struct{ Path, Level string }
	if !body(w, r, &q) {
		return
	}
	level, err := resolve.ParseLevel(q.Level)
	if err != nil {
		answer(w, nil, err)
		return
	}
	n, err := s.opt.Session.Auto(q.Path, level)
	answer(w, map[string]int{"settled": n}, err)
}

func (s *Server) undo(w http.ResponseWriter, _ *http.Request) {
	answer(w, struct{}{}, s.opt.Session.Undo())
}

func (s *Server) redo(w http.ResponseWriter, _ *http.Request) {
	answer(w, struct{}{}, s.opt.Session.Redo())
}

// save writes one file or, without a path, all that are settled.
func (s *Server) save(w http.ResponseWriter, r *http.Request) {
	var q struct{ Path string }
	if !body(w, r, &q) {
		return
	}
	n, err := 1, error(nil)
	if q.Path == "" {
		n, err = s.opt.Session.SaveAll()
	} else {
		err = s.opt.Session.Save(q.Path)
	}
	if err == nil {
		s.opt.Log.Info("saved", "files", n, "path", q.Path)
	}
	answer(w, map[string]int{"saved": n}, err)
}

// paste adds a file to the session: three versions, or one text with
// conflicts in it.
func (s *Server) paste(w http.ResponseWriter, r *http.Request) {
	var q struct{ Name, Base, Ours, Theirs, Marked string }
	if !body(w, r, &q) {
		return
	}
	if q.Name == "" {
		q.Name = "pasted.txt"
	}
	f := &session.File{Path: q.Name, Note: "pasted"}
	if q.Marked != "" {
		m, _, err := merge.Parse(text.Of(q.Marked), 0)
		if err != nil {
			answer(w, nil, err)
			return
		}
		f.Merge = m
	} else {
		if slices.ContainsFunc([]string{q.Base, q.Ours, q.Theirs}, func(s string) bool { _, err := text.Read([]byte(s)); return err != nil }) {
			answer(w, nil, text.ErrBinary)
			return
		}
		f.Merge = merge.Three(text.Of(q.Base), text.Of(q.Ours), text.Of(q.Theirs), "")
	}
	answer(w, map[string]string{"path": q.Name}, s.opt.Session.Add(f))
}
