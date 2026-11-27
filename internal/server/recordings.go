package server

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/SecOps-7/slidekick/internal/authz"
	"github.com/SecOps-7/slidekick/internal/narration"
	"github.com/SecOps-7/slidekick/internal/recording"
	"github.com/SecOps-7/slidekick/internal/store"
)

// recordingRoutes: recordings of AI-voiced presentations.
//
// People who may record a deck (its owner or an admin; see authz.Record) tick
// Record in the voice picker, and startPresent begins one before the run. The
// Recordings page lists them for signed-in people: a recording follows its
// deck's access (who may view the deck may watch it), and one whose deck was
// deleted stays visible to admins and to whoever made it. Deleting takes the
// deck's delete right, or being an admin or the one who recorded it.
//
// The recorder page (a headless browser, internal/render) has no session: it
// proves itself with the recording's token on ready, chunk and finish.
func (s *server) recordingRoutes(mux *http.ServeMux) {
	if s.opt.Recordings == nil {
		return
	}
	mux.Handle("GET /api/recordings", s.require(authz.ListDecks, false, s.listRecordings))
	mux.Handle("GET /api/recordings/{rid}/file", s.require(authz.ListDecks, false, s.recordingFile))
	mux.Handle("DELETE /api/recordings/{rid}", s.require(authz.ListDecks, false, s.deleteRecording))
	mux.HandleFunc("POST /api/recordings/{rid}/ready", s.recorderReady)
	mux.HandleFunc("POST /api/recordings/{rid}/chunk", s.recorderChunk)
	mux.HandleFunc("POST /api/recordings/{rid}/finish", s.recorderFinish)
}

// recordable says whether the caller may record deck id with provider ("" =
// the narration default), and why not.
func (s *server) recordable(r *http.Request, id, provider string) (ok bool, why string) {
	rs := s.opt.Recordings
	if !rs.Available() {
		return false, "Recording needs Chromium on the server, which this build doesn't have."
	}
	p := authFrom(r.Context()).p
	d, err := s.deckRef(r.Context(), id)
	if err != nil || !s.policy().Can(p, authz.Record, d) || (p.Kind != authz.KindUser && p.Kind != authz.KindServer && p.Kind != authz.KindOpen) {
		return false, "Only the deck's owner or an admin can record it."
	}
	if s.browserVoice(r, provider) {
		return false, "Browser voices can't be recorded: each browser speaks them itself, so the server never has the sound. Pick a voice from a provider to record."
	}
	if used, limit, err := rs.Usage(r.Context()); err == nil && limit > 0 && used >= limit {
		return false, "The recordings storage is full. Delete some recordings first."
	}
	return true, ""
}

// browserVoice reports whether provider ("" = the default) is the browser's own voices.
func (s *server) browserVoice(r *http.Request, provider string) bool {
	if s.opt.TTS == nil {
		return true
	}
	if provider == "" {
		provider = s.opt.TTS.Default(r.Context()).Provider
	}
	return provider == narration.BrowserID
}

// voiceLabel names the voice a recording speaks with, as the picker shows it.
func (s *server) voiceLabel(r *http.Request, provider, voice string) string {
	if s.opt.TTS == nil {
		return ""
	}
	ps, d, err := s.opt.TTS.Providers(r.Context())
	if err != nil {
		return ""
	}
	if provider == "" {
		provider = d.Provider
		if voice == "" {
			voice = d.Voice
		}
	}
	for _, p := range ps {
		if p.ID != provider {
			continue
		}
		if voice == "" {
			voice = p.DefaultVoice
		}
		for _, v := range p.Voices {
			if v.ID == voice {
				return p.Name + ": " + v.Name
			}
		}
		if voice == "" {
			return p.Name
		}
		return p.Name + ": " + voice
	}
	return provider
}

// beginRecording starts recording deck id for the run about to start.
func (s *server) beginRecording(r *http.Request, id, provider, voice string, from int) (*store.Recording, error) {
	if ok, why := s.recordable(r, id, provider); !ok {
		if strings.HasPrefix(why, "Only") {
			return nil, fmt.Errorf("%w: %s", authz.ErrForbidden, why)
		}
		return nil, errors.New(why)
	}
	d, _, _, err := s.svc.Get(r.Context(), id)
	if err != nil {
		return nil, err
	}
	a := authFrom(r.Context())
	in := recording.Start{DeckID: id, DeckTitle: d.Title, UserID: a.p.UserID, Voice: s.voiceLabel(r, provider, voice)}
	if a.user != nil {
		in.Username = a.user.Username
	}
	key := ""
	if k := s.svc.ViewKey(r.Context(), id); k != "" {
		key = "&k=" + url.QueryEscape(k)
	}
	if from > 1 {
		key += "&from=" + strconv.Itoa(from) // the recorder opens on the slide the run starts from
	}
	// The token travels in the fragment, so it never appears in a request line or log.
	in.Page = func(rid, tok string) string {
		return "/d/" + url.PathEscape(id) + "/present?cast=1&record=" + rid + key + "#rec=" + tok
	}
	return s.opt.Recordings.Begin(r.Context(), in)
}

func (s *server) writeRecordingErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, authz.ErrForbidden):
		writeJSON(w, http.StatusForbidden, map[string]string{"error": strings.TrimPrefix(err.Error(), "forbidden: ")})
	case errors.Is(err, recording.ErrToken):
		writeJSON(w, http.StatusForbidden, map[string]string{"error": err.Error()})
	case errors.Is(err, recording.ErrBusy), errors.Is(err, recording.ErrTooMany), errors.Is(err, recording.ErrSequence):
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
	case errors.Is(err, recording.ErrFull):
		writeJSON(w, http.StatusInsufficientStorage, map[string]string{"error": err.Error()})
	case errors.Is(err, recording.ErrEnded):
		writeJSON(w, http.StatusGone, map[string]string{"error": err.Error()})
	case errors.Is(err, recording.ErrUnavailable), errors.Is(err, recording.ErrNotReady):
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": err.Error()})
	case errors.Is(err, store.ErrNotFound):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "no such recording"})
	default:
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
	}
}

// recordingOut is a recording as the Recordings page sees it.
type recordingOut struct {
	*store.Recording
	DeckGone  bool `json:"deckGone,omitempty"`
	CanDelete bool `json:"canDelete"`
}

// recordingAccess says whether the caller may see (and delete) a recording:
// its deck's view right, or for a deleted deck, being an admin or the one
// who recorded it.
func (s *server) recordingAccess(r *http.Request, rec *store.Recording) (see, del, gone bool) {
	p := authFrom(r.Context()).p
	if p.Kind == authz.KindDeck || p.Kind == authz.KindPresenter || !p.Authenticated() {
		return false, false, false
	}
	mine := p.Kind == authz.KindUser && p.UserID != "" && p.UserID == rec.UserID
	admin := s.policy().Can(p, authz.ManageSettings, nil)
	d, err := s.deckRef(r.Context(), rec.DeckID)
	if err != nil {
		return admin || mine, admin || mine, true
	}
	see = s.policy().Can(p, authz.View, d)
	return see, see && (mine || admin || s.policy().Can(p, authz.Delete, d)), false
}

func (s *server) listRecordings(w http.ResponseWriter, r *http.Request) {
	rs, err := s.opt.Recordings.Store.Recordings(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	out := []recordingOut{}
	for _, rec := range rs {
		if see, del, gone := s.recordingAccess(r, rec); see {
			if live := s.opt.Recordings.Active(rec.DeckID); live != nil && live.ID == rec.ID {
				rec.Size = live.Size // still growing
			}
			out = append(out, recordingOut{rec, gone, del})
		}
	}
	used, limit, _ := s.opt.Recordings.Usage(r.Context())
	writeJSON(w, 200, map[string]any{"recordings": out, "usedBytes": used, "limitBytes": limit, "available": s.opt.Recordings.Available()})
}

// downloadName is the file name a recording downloads as: the deck title and
// when it was recorded.
func downloadName(rec *store.Recording, ext string) string {
	title := strings.Map(func(r rune) rune {
		if strings.ContainsRune(`/\:*?"<>|`, r) || r < 32 {
			return '-'
		}
		return r
	}, strings.TrimSpace(rec.DeckTitle))
	if title == "" {
		title = "Presentation"
	}
	if r := []rune(title); len(r) > 80 {
		title = string(r[:80])
	}
	return title + " " + rec.CreatedAt.Local().Format("2006-01-02 1504") + ext
}

func (s *server) recordingFile(w http.ResponseWriter, r *http.Request) {
	f, rec, err := s.opt.Recordings.Open(r.Context(), r.PathValue("rid"))
	if err != nil {
		s.writeRecordingErr(w, err)
		return
	}
	defer f.Close()
	if see, _, _ := s.recordingAccess(r, rec); !see {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "no such recording"})
		return
	}
	ext := ".mp4"
	if strings.Contains(rec.MIME, "webm") {
		ext = ".webm"
	}
	h := w.Header()
	h.Set("Content-Type", rec.MIME)
	h.Set("Cache-Control", "private, no-store")
	h.Set("Content-Disposition", "attachment; filename*=UTF-8''"+url.PathEscape(downloadName(rec, ext)))
	http.ServeContent(w, r, "", rec.FinishedAt, f)
}

func (s *server) deleteRecording(w http.ResponseWriter, r *http.Request) {
	rec, err := s.opt.Recordings.Store.GetRecording(r.Context(), r.PathValue("rid"))
	if err != nil {
		s.writeRecordingErr(w, err)
		return
	}
	see, del, _ := s.recordingAccess(r, rec)
	if !see {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "no such recording"})
		return
	}
	if !del {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "only the deck's owner, an admin or whoever recorded it can delete this recording"})
		return
	}
	if err := s.opt.Recordings.Delete(r.Context(), rec.ID); err != nil {
		s.writeRecordingErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// ---- the recorder page ----

func (s *server) recorderReady(w http.ResponseWriter, r *http.Request) {
	var in struct{ Token, Mime string }
	if !decode(w, r, &in) {
		return
	}
	max, err := s.opt.Recordings.Ready(r.PathValue("rid"), in.Token, in.Mime)
	if err != nil {
		s.writeRecordingErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "maxMs": max.Milliseconds(), "chunkMs": 2000})
}

func (s *server) recorderChunk(w http.ResponseWriter, r *http.Request) {
	seq, err := strconv.Atoi(r.URL.Query().Get("seq"))
	if err != nil || seq < 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "seq must be a chunk number from 0"})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, recording.MaxChunk+1)
	if err := s.opt.Recordings.Chunk(r.Context(), r.PathValue("rid"), r.Header.Get("X-Recording-Token"), seq, r.Body); err != nil {
		s.writeRecordingErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *server) recorderFinish(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Token      string
		DurationMs int64
		Partial    bool
		Note       string
	}
	if !decode(w, r, &in) {
		return
	}
	rec, err := s.opt.Recordings.Finish(r.PathValue("rid"), in.Token, in.DurationMs, in.Partial, in.Note)
	if err != nil {
		s.writeRecordingErr(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "status": rec.Status, "size": rec.Size})
}

// recordingNow tells the voice picker whether this caller may record this
// deck at all, and if not, why. The voice itself the picker checks per choice.
func (s *server) recordingNow(r *http.Request, id string) map[string]any {
	if s.opt.Recordings == nil {
		return map[string]any{"allowed": false, "reason": "Recording isn't set up on this server."}
	}
	ok, why := s.recordable(r, id, "")
	if !ok && strings.HasPrefix(why, "Browser voices") {
		ok, why = true, ""
	}
	return map[string]any{"allowed": ok, "reason": why}
}
