package server

import (
	"errors"
	"net/http"

	"github.com/SecOps-7/slidekick/internal/authz"
	"github.com/SecOps-7/slidekick/internal/presenting"
	"github.com/SecOps-7/slidekick/internal/store"
)

// presentRoutes: AI-narrated presenting. Whoever may share a deck and use the
// voices (its owner or an admin, with the narrate permission) starts and stops
// an automatic run. Presenting screens report that a line finished playing
// through the ack route, which only needs view access (a cast TV carries the
// deck's view key), as does the status.
func (s *server) presentRoutes(mux *http.ServeMux) {
	if s.opt.Presenter == nil {
		return
	}
	mux.HandleFunc("GET /api/decks/{id}/present", s.viewGate(s.presentStatus))
	mux.HandleFunc("POST /api/decks/{id}/present/ack", s.viewGate(s.presentAck))
	mux.Handle("POST /api/decks/{id}/present", s.require(authz.Drive, true, s.mayNarrate(s.startPresent)))
	mux.Handle("DELETE /api/decks/{id}/present", s.require(authz.Drive, true, s.mayNarrate(s.stopPresent)))
}

// mayNarrate adds the narrate permission to a route that already checked the deck.
func (s *server) mayNarrate(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		d, err := s.deckRef(r.Context(), r.PathValue("id"))
		if err != nil {
			writeErr(w, err)
			return
		}
		if p := authFrom(r.Context()).p; !s.policy().Can(p, authz.Narrate, d) {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": forbiddenMsg(p, authz.Narrate)})
			return
		}
		next(w, r)
	}
}

func (s *server) presentStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, s.opt.Presenter.Status(r.PathValue("id")))
}

func (s *server) presentAck(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Seq       int    `json:"seq"`
		Recording string `json:"recording"` // the recorder's token, when the recorder reports
	}
	if !decode(w, r, &in) {
		return
	}
	if s.opt.Recordings.Paces(r.PathValue("id"), in.Recording) {
		s.opt.Presenter.AckRecorder(r.PathValue("id"), in.Seq)
	} else {
		s.opt.Presenter.Ack(r.PathValue("id"), in.Seq)
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *server) startPresent(w http.ResponseWriter, r *http.Request) {
	var in struct {
		From       int                      `json:"from"`
		To         int                      `json:"to"`
		Provider   string                   `json:"provider"` // voice provider
		Voice      string                   `json:"voice"`
		AIProvider string                   `json:"aiProvider"` // the model that writes the narration
		Model      string                   `json:"model"`
		Script     []presenting.SlideScript `json:"script"`
		Record     bool                     `json:"record"` // record the run as a video (see recordings.go)
	}
	if !decode(w, r, &in) {
		return
	}
	p := authFrom(r.Context()).p
	id := r.PathValue("id")
	d, _ := s.deckRef(r.Context(), id)
	o := presenting.RunOptions{From: in.From, To: in.To, Provider: in.Provider, Voice: in.Voice,
		AIProvider: in.AIProvider, Model: in.Model, Script: in.Script, NoAI: !s.policy().Can(p, authz.UseAI, d)}
	// Recording: the recorder starts first, so the run begins on camera, and
	// then paces the run on its own (presenting.RunOptions.Recorded).
	var rec *store.Recording
	if in.Record {
		if s.opt.Presenter.Status(id).Running {
			writeJSON(w, http.StatusConflict, map[string]string{"error": "a presentation is already running on this deck"})
			return
		}
		var err error
		if rec, err = s.beginRecording(r, id, in.Provider, in.Voice, in.From); err != nil {
			s.writeRecordingErr(w, err)
			return
		}
		o.Recorded = true
	}
	st, err := s.opt.Presenter.Start(id, o, p.Actor())
	if err != nil && rec != nil {
		s.opt.Recordings.Abort(rec.ID, "the presentation didn't start")
	}
	switch {
	case err == nil && rec != nil:
		writeJSON(w, 200, struct {
			presenting.Status
			Recording string `json:"recording"`
		}{st, rec.ID})
	case err == nil:
		writeJSON(w, 200, st)
	case errors.Is(err, presenting.ErrBusy):
		writeJSON(w, http.StatusConflict, map[string]string{"error": "a presentation is already running on this deck"})
	default:
		writeErr(w, err)
	}
}

func (s *server) stopPresent(w http.ResponseWriter, r *http.Request) {
	stopped := s.opt.Presenter.Stop(r.PathValue("id"))
	writeJSON(w, 200, map[string]bool{"stopped": stopped})
}
