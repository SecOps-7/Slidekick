// Package recording records AI-voiced presentations as video files under the
// data directory.
//
// A recording is made by a page, not by the server: a headless browser
// (Launcher) opens the deck in cast mode with a recording token, captures its
// own tab with the narration audio mixed in, and uploads the video in short
// chunks while the run plays. The server appends the chunks to one file, so a
// recording cut short (a crash, a restart, the storage cap) keeps everything
// uploaded so far and is marked partial instead of being lost.
package recording

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/SecOps-7/slidekick/internal/store"
)

// Launcher opens a page of this server (a path such as /d/...) in a headless
// browser that may record its own tab, and keeps it open until ctx ends.
type Launcher interface {
	Record(ctx context.Context, path string) error
}

var (
	ErrUnavailable = errors.New("recording needs Chromium, which this server doesn't have")
	ErrFull        = errors.New("the recordings storage is full: delete some recordings first")
	ErrBusy        = errors.New("this deck is already being recorded")
	ErrTooMany     = errors.New("too many presentations are being recorded at once; try again when one ends")
	ErrToken       = errors.New("not this recording's token")
	ErrNotReady    = errors.New("the recorder didn't start; try again")
	ErrEnded       = errors.New("this recording has ended")
	ErrSequence    = errors.New("chunk out of order")
)

// MaxChunk bounds one uploaded piece of video (the page sends a few seconds at a time).
const MaxChunk = 32 << 20

// Service keeps the recordings: their files in Dir and their rows in Store.
type Service struct {
	Store       *store.Store
	Dir         string        // where the video files go, under the data directory
	MaxBytes    int64         // all recordings together; 0 means no limit
	MaxDuration time.Duration // one recording; 0 means 2 hours
	MaxActive   int           // recordings at the same time; 0 means 2
	Launcher    Launcher      // nil: recording is unavailable
	Log         *slog.Logger
	// ReadyWait is how long Begin waits for the page to start recording; 0 means 45 seconds.
	ReadyWait time.Duration
	// Stall ends a recording whose page stopped sending chunks; 0 means 45 seconds.
	Stall time.Duration

	mu     sync.Mutex
	active map[string]*session
}

type session struct {
	rec     *store.Recording
	token   string
	f       *os.File
	next    int // the chunk sequence number expected next
	ready   chan struct{}
	last    time.Time
	started time.Time
	stop    context.CancelFunc // closes the browser
	ended   bool
}

// Available reports whether recordings can be made here.
func (s *Service) Available() bool { return s != nil && s.Launcher != nil }

func (s *Service) maxDuration() time.Duration {
	if s.MaxDuration > 0 {
		return s.MaxDuration
	}
	return 2 * time.Hour
}

func (s *Service) path(r *store.Recording) string {
	ext := ".mp4"
	if strings.Contains(r.MIME, "webm") {
		ext = ".webm"
	}
	return filepath.Join(s.Dir, r.ID+ext)
}

// Usage is the space all recordings take, and the cap (0: none).
func (s *Service) Usage(ctx context.Context) (used, limit int64, err error) {
	rs, err := s.Store.Recordings(ctx)
	if err != nil {
		return 0, 0, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, r := range rs {
		if a, ok := s.active[r.ID]; ok {
			used += a.rec.Size // an active recording's row lags behind its file
			continue
		}
		used += r.Size
	}
	return used, s.MaxBytes, nil
}

func token() string {
	b := make([]byte, 24)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// Start describes a recording to begin.
type Start struct {
	DeckID, DeckTitle, UserID, Username, Voice string
	// Page returns the path the recorder opens for this recording and token.
	Page func(id, token string) string
}

// Begin creates a recording, opens the recorder page and waits until it is
// recording. Then the presentation can start.
func (s *Service) Begin(ctx context.Context, in Start) (*store.Recording, error) {
	if !s.Available() {
		return nil, ErrUnavailable
	}
	if used, limit, err := s.Usage(ctx); err != nil {
		return nil, err
	} else if limit > 0 && used >= limit {
		return nil, ErrFull
	}
	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		return nil, err
	}
	rec := &store.Recording{ID: "rec_" + token()[:20], DeckID: in.DeckID, DeckTitle: in.DeckTitle, UserID: in.UserID, Username: in.Username,
		Voice: in.Voice, Status: store.RecordingActive, MIME: "video/mp4", CreatedAt: time.Now()}
	sess := &session{rec: rec, token: token(), ready: make(chan struct{}), started: time.Now(), last: time.Now()}

	s.mu.Lock()
	if s.active == nil {
		s.active = map[string]*session{}
	}
	maxActive := s.MaxActive
	if maxActive == 0 {
		maxActive = 2
	}
	for _, a := range s.active {
		if a.rec.DeckID == in.DeckID {
			s.mu.Unlock()
			return nil, ErrBusy
		}
	}
	if len(s.active) >= maxActive {
		s.mu.Unlock()
		return nil, ErrTooMany
	}
	s.active[rec.ID] = sess
	s.mu.Unlock()

	if err := s.Store.SaveRecording(ctx, rec); err != nil {
		s.drop(rec.ID)
		return nil, err
	}
	bctx, stop := context.WithCancel(context.Background())
	sess.stop = stop
	if err := s.Launcher.Record(bctx, in.Page(rec.ID, sess.token)); err != nil {
		s.end(sess, store.RecordingFailed, "the recorder didn't start: "+err.Error())
		return nil, fmt.Errorf("start the recorder: %w", err)
	}
	wait := s.ReadyWait
	if wait == 0 {
		wait = 45 * time.Second
	}
	t := time.NewTimer(wait)
	defer t.Stop()
	select {
	case <-sess.ready:
	case <-t.C:
		s.end(sess, store.RecordingFailed, "the recorder didn't start recording")
		return nil, ErrNotReady
	case <-ctx.Done():
		s.end(sess, store.RecordingFailed, "cancelled before it started")
		return nil, ctx.Err()
	}
	go s.watch(sess)
	r := *rec
	return &r, nil
}

func (s *Service) drop(id string) {
	s.mu.Lock()
	delete(s.active, id)
	s.mu.Unlock()
}

// session finds an active recording and checks its token.
func (s *Service) session(id, tok string) (*session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, ok := s.active[id]
	if !ok {
		return nil, ErrEnded
	}
	if subtle.ConstantTimeCompare([]byte(tok), []byte(sess.token)) != 1 {
		return nil, ErrToken
	}
	return sess, nil
}

// Paces reports whether tok is the token of the recording now made of deckID:
// that page's reports of a line heard are the ones the run waits for.
func (s *Service) Paces(deckID, tok string) bool {
	if s == nil || tok == "" {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, a := range s.active {
		if a.rec.DeckID == deckID && subtle.ConstantTimeCompare([]byte(tok), []byte(a.token)) == 1 {
			return true
		}
	}
	return false
}

// Ready is the page saying it is recording, in mime (video/mp4 or video/webm).
// It returns how long the recording may run.
func (s *Service) Ready(id, tok, mime string) (time.Duration, error) {
	sess, err := s.session(id, tok)
	if err != nil {
		return 0, err
	}
	mime = strings.ToLower(strings.TrimSpace(strings.SplitN(mime, ";", 2)[0]))
	if mime != "video/mp4" && mime != "video/webm" {
		return 0, fmt.Errorf("unsupported recording format %q", mime)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if sess.f != nil {
		return s.maxDuration(), nil // said twice
	}
	sess.rec.MIME = mime
	f, err := os.OpenFile(s.path(sess.rec), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return 0, err
	}
	sess.f = f
	sess.last = time.Now()
	close(sess.ready)
	return s.maxDuration(), nil
}

// Chunk appends the next piece of video. Pieces come in order, numbered from
// zero; a repeated piece (a retried upload) is ignored. ErrFull means the
// storage cap was reached: the recording is kept as partial and the page
// should stop.
func (s *Service) Chunk(ctx context.Context, id, tok string, seq int, body io.Reader) error {
	sess, err := s.session(id, tok)
	if err != nil {
		return err
	}
	data, err := io.ReadAll(io.LimitReader(body, MaxChunk+1))
	if err != nil {
		return err
	}
	if len(data) > MaxChunk {
		return fmt.Errorf("a chunk is larger than %d MB", MaxChunk>>20)
	}
	s.mu.Lock()
	if sess.ended || sess.f == nil {
		s.mu.Unlock()
		return ErrEnded
	}
	if seq < sess.next {
		s.mu.Unlock()
		return nil
	}
	if seq != sess.next {
		s.mu.Unlock()
		return ErrSequence
	}
	s.mu.Unlock()
	if used, limit, err := s.Usage(ctx); err == nil && limit > 0 && used+int64(len(data)) > limit {
		s.end(sess, store.RecordingPartial, "stopped at the recordings storage cap")
		return ErrFull
	}
	s.mu.Lock()
	if sess.ended {
		s.mu.Unlock()
		return ErrEnded
	}
	if _, err := sess.f.Write(data); err != nil {
		s.mu.Unlock()
		return err
	}
	sess.rec.Size += int64(len(data))
	sess.rec.DurationMs = time.Since(sess.started).Milliseconds()
	sess.next++
	sess.last = time.Now()
	// The row keeps up, so a recording a crash cuts short still shows its
	// length and size. Saved under the lock: end can't be overtaken by it.
	row := *sess.rec
	err = s.Store.SaveRecording(ctx, &row)
	s.mu.Unlock()
	return err
}

// Finish is the page saying the recording is complete (the run ended or was
// stopped). partial marks a recording the page itself had to cut short.
func (s *Service) Finish(id, tok string, durationMs int64, partial bool, note string) (*store.Recording, error) {
	sess, err := s.session(id, tok)
	if err != nil {
		return nil, err
	}
	if durationMs > 0 {
		s.mu.Lock()
		sess.rec.DurationMs = durationMs
		s.mu.Unlock()
	}
	status := store.RecordingDone
	if partial {
		status = store.RecordingPartial
	}
	if len(note) > 200 {
		note = note[:200]
	}
	return s.end(sess, status, note), nil
}

// Abort ends an active recording from the server side, keeping what it has.
func (s *Service) Abort(id, note string) {
	s.mu.Lock()
	sess := s.active[id]
	s.mu.Unlock()
	if sess != nil {
		s.end(sess, store.RecordingPartial, note)
	}
}

// end closes the file and the browser and saves the final row. A recording
// with no video at all is marked failed and its empty file removed.
func (s *Service) end(sess *session, status, note string) *store.Recording {
	s.mu.Lock()
	if sess.ended {
		r := *sess.rec
		s.mu.Unlock()
		return &r
	}
	sess.ended = true
	delete(s.active, sess.rec.ID)
	if sess.f != nil {
		sess.f.Close()
	}
	if sess.rec.DurationMs == 0 {
		sess.rec.DurationMs = time.Since(sess.started).Milliseconds()
	}
	if sess.rec.Size == 0 {
		status = store.RecordingFailed
		if sess.f != nil {
			os.Remove(s.path(sess.rec))
		}
	}
	sess.rec.Status, sess.rec.Note, sess.rec.FinishedAt = status, note, time.Now()
	r := *sess.rec
	s.mu.Unlock()
	if sess.stop != nil {
		sess.stop()
	}
	if err := s.Store.SaveRecording(context.Background(), &r); err != nil && s.Log != nil {
		s.Log.Error("recording: save", "id", r.ID, "err", err)
	}
	if s.Log != nil {
		s.Log.Info("recording ended", "id", r.ID, "deck", r.DeckID, "status", r.Status, "bytes", r.Size, "ms", r.DurationMs)
	}
	return &r
}

// watch ends a recording whose page went quiet (it sends a chunk every few
// seconds) or that ran past the longest allowed, keeping what it recorded.
func (s *Service) watch(sess *session) {
	stall := s.Stall
	if stall == 0 {
		stall = 45 * time.Second
	}
	tick := time.NewTicker(min(stall/3, 5*time.Second))
	defer tick.Stop()
	for range tick.C {
		s.mu.Lock()
		ended, last := sess.ended, sess.last
		s.mu.Unlock()
		switch {
		case ended:
			return
		case time.Since(last) > stall:
			s.end(sess, store.RecordingPartial, "the recorder stopped responding")
			return
		case time.Since(sess.started) > s.maxDuration()+time.Minute:
			s.end(sess, store.RecordingPartial, "stopped at the longest recording allowed")
			return
		}
	}
}

// Recover marks recordings left active by a server that stopped (a restart
// or a crash) as partial, or failed when they hold nothing.
func (s *Service) Recover(ctx context.Context) error {
	rs, err := s.Store.Recordings(ctx)
	if err != nil {
		return err
	}
	for _, r := range rs {
		if r.Status != store.RecordingActive {
			continue
		}
		r.Status, r.Note, r.FinishedAt = store.RecordingPartial, "interrupted when the server stopped", time.Now()
		if fi, err := os.Stat(s.path(r)); err == nil && fi.Size() > 0 {
			r.Size = fi.Size()
		} else {
			r.Status, r.Size = store.RecordingFailed, 0
			os.Remove(s.path(r))
		}
		if err := s.Store.SaveRecording(ctx, r); err != nil {
			return err
		}
	}
	return nil
}

// Open returns a finished recording's file for download.
func (s *Service) Open(ctx context.Context, id string) (*os.File, *store.Recording, error) {
	r, err := s.Store.GetRecording(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	if r.Status == store.RecordingActive {
		return nil, nil, fmt.Errorf("%w: it is still being recorded", ErrEnded)
	}
	if r.Status == store.RecordingFailed {
		return nil, nil, store.ErrNotFound // nothing was recorded
	}
	f, err := os.Open(s.path(r))
	if err != nil {
		return nil, nil, store.ErrNotFound
	}
	return f, r, nil
}

// Delete removes a recording and its file, ending it first if active.
func (s *Service) Delete(ctx context.Context, id string) error {
	s.Abort(id, "deleted while recording")
	r, err := s.Store.GetRecording(ctx, id)
	if err != nil {
		return err
	}
	if err := os.Remove(s.path(r)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return s.Store.DeleteRecording(ctx, id)
}

// Active reports the recording being made of deckID, if any.
func (s *Service) Active(deckID string) *store.Recording {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, a := range s.active {
		if a.rec.DeckID == deckID {
			r := *a.rec
			return &r
		}
	}
	return nil
}
