package recording_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/SecOps-7/slidekick/internal/recording"
	"github.com/SecOps-7/slidekick/internal/store"
	"github.com/SecOps-7/slidekick/internal/testenv"
)

// launcher plays the recorder page: it reads the id and token from the page
// path and says it's ready (unless told not to).
type launcher struct {
	svc    *recording.Service
	silent bool
	got    chan [2]string
}

var pageRe = regexp.MustCompile(`record=(rec_[0-9a-f]+).*#rec=([0-9a-f]+)$`)

func (l *launcher) Record(ctx context.Context, path string) error {
	m := pageRe.FindStringSubmatch(path)
	if m == nil {
		return errors.New("bad page path " + path)
	}
	l.got <- [2]string{m[1], m[2]}
	if !l.silent {
		go l.svc.Ready(m[1], m[2], "video/mp4;codecs=avc1,opus")
	}
	return nil
}

func newService(t *testing.T) (*recording.Service, *launcher) {
	t.Helper()
	env := testenv.New(t)
	s := &recording.Service{Store: env.Store, Dir: filepath.Join(t.TempDir(), "recordings"), ReadyWait: 2 * time.Second, Stall: 300 * time.Millisecond}
	l := &launcher{svc: s, got: make(chan [2]string, 4)}
	s.Launcher = l
	return s, l
}

func page(id, tok string) string { return "/d/deck1/present?cast=1&record=" + id + "#rec=" + tok }

func TestRecordingLifecycle(t *testing.T) {
	s, l := newService(t)
	ctx := context.Background()
	rec, err := s.Begin(ctx, recording.Start{DeckID: "deck1", DeckTitle: "Q3 review", UserID: "u1", Username: "edna", Voice: "Test: Aria", Page: page})
	if err != nil {
		t.Fatal(err)
	}
	ids := <-l.got
	id, tok := ids[0], ids[1]
	if rec.ID != id || rec.Status != store.RecordingActive {
		t.Fatalf("begin: %+v", rec)
	}
	if _, err := s.Begin(ctx, recording.Start{DeckID: "deck1", Page: page}); !errors.Is(err, recording.ErrBusy) {
		t.Fatalf("a second recording of the same deck: %v", err)
	}
	if !s.Paces("deck1", tok) || s.Paces("deck1", "nope") || s.Paces("deck2", tok) {
		t.Fatal("Paces")
	}

	// Chunks append in order; a repeat is ignored, a gap or a wrong token refused.
	for i, part := range []string{"aaa", "bbb"} {
		if err := s.Chunk(ctx, id, tok, i, strings.NewReader(part)); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Chunk(ctx, id, tok, 1, strings.NewReader("bbb")); err != nil {
		t.Fatalf("repeated chunk: %v", err)
	}
	if err := s.Chunk(ctx, id, tok, 5, strings.NewReader("x")); !errors.Is(err, recording.ErrSequence) {
		t.Fatalf("gap: %v", err)
	}
	if err := s.Chunk(ctx, id, "wrong", 2, strings.NewReader("x")); !errors.Is(err, recording.ErrToken) {
		t.Fatalf("wrong token: %v", err)
	}
	if _, _, err := s.Open(ctx, id); err == nil {
		t.Fatal("downloadable while still recording")
	}

	done, err := s.Finish(id, tok, 4200, false, "")
	if err != nil || done.Status != store.RecordingDone || done.Size != 6 || done.DurationMs != 4200 {
		t.Fatalf("finish: %+v %v", done, err)
	}
	if err := s.Chunk(ctx, id, tok, 2, strings.NewReader("late")); !errors.Is(err, recording.ErrEnded) {
		t.Fatalf("chunk after finish: %v", err)
	}
	f, got, err := s.Open(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var b bytes.Buffer
	b.ReadFrom(f)
	if b.String() != "aaabbb" || got.DeckTitle != "Q3 review" || got.Voice != "Test: Aria" || got.Username != "edna" {
		t.Fatalf("saved: %q %+v", b.String(), got)
	}
	if fi, _ := os.Stat(filepath.Join(s.Dir, id+".mp4")); fi == nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("file mode: %v", fi)
	}
	if used, _, _ := s.Usage(ctx); used != 6 {
		t.Fatalf("usage %d", used)
	}

	if err := s.Delete(ctx, id); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(s.Dir, id+".mp4")); !os.IsNotExist(err) {
		t.Fatalf("file left after delete: %v", err)
	}
}

// A recorder that goes quiet keeps what it sent, marked partial.
func TestRecordingStalledIsPartial(t *testing.T) {
	s, l := newService(t)
	ctx := context.Background()
	if _, err := s.Begin(ctx, recording.Start{DeckID: "deck1", DeckTitle: "T", Page: page}); err != nil {
		t.Fatal(err)
	}
	ids := <-l.got
	s.Chunk(ctx, ids[0], ids[1], 0, strings.NewReader("kept"))
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if r, _ := s.Store.GetRecording(ctx, ids[0]); r != nil && r.Status != store.RecordingActive {
			if r.Status != store.RecordingPartial || r.Size != 4 || !strings.Contains(r.Note, "stopped responding") {
				t.Fatalf("stalled: %+v", r)
			}
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("a stalled recording stayed active")
}

// At the storage cap a recording stops, keeps what fits, and new ones are refused.
func TestRecordingStorageCap(t *testing.T) {
	s, l := newService(t)
	s.MaxBytes = 10
	ctx := context.Background()
	if _, err := s.Begin(ctx, recording.Start{DeckID: "deck1", DeckTitle: "T", Page: page}); err != nil {
		t.Fatal(err)
	}
	ids := <-l.got
	if err := s.Chunk(ctx, ids[0], ids[1], 0, strings.NewReader("12345678")); err != nil {
		t.Fatal(err)
	}
	if err := s.Chunk(ctx, ids[0], ids[1], 1, strings.NewReader("too much")); !errors.Is(err, recording.ErrFull) {
		t.Fatalf("over the cap: %v", err)
	}
	r, _ := s.Store.GetRecording(ctx, ids[0])
	if r.Status != store.RecordingPartial || r.Size != 8 || !strings.Contains(r.Note, "storage cap") {
		t.Fatalf("capped: %+v", r)
	}
	s.MaxBytes = 8
	if _, err := s.Begin(ctx, recording.Start{DeckID: "deck2", DeckTitle: "T", Page: page}); !errors.Is(err, recording.ErrFull) {
		t.Fatalf("begin when full: %v", err)
	}
}

// A recorder that never starts fails cleanly; one left active by a server
// that stopped is marked partial (or failed when empty) on the next start.
func TestRecordingNotReadyAndRecover(t *testing.T) {
	s, l := newService(t)
	l.silent = true
	s.ReadyWait = 200 * time.Millisecond
	ctx := context.Background()
	if _, err := s.Begin(ctx, recording.Start{DeckID: "deck1", DeckTitle: "T", Page: page}); !errors.Is(err, recording.ErrNotReady) {
		t.Fatalf("never ready: %v", err)
	}
	<-l.got
	rs, _ := s.Store.Recordings(ctx)
	if len(rs) != 1 || rs[0].Status != store.RecordingFailed {
		t.Fatalf("after not ready: %+v", rs[0])
	}

	// Rows a stopped server left behind.
	os.MkdirAll(s.Dir, 0o700)
	os.WriteFile(filepath.Join(s.Dir, "rec_withdata.mp4"), []byte("video"), 0o600)
	os.WriteFile(filepath.Join(s.Dir, "rec_empty.mp4"), nil, 0o600)
	for _, id := range []string{"rec_withdata", "rec_empty"} {
		s.Store.SaveRecording(ctx, &store.Recording{ID: id, DeckID: "deck1", DeckTitle: "T", Status: store.RecordingActive, MIME: "video/mp4"})
	}
	if err := s.Recover(ctx); err != nil {
		t.Fatal(err)
	}
	a, _ := s.Store.GetRecording(ctx, "rec_withdata")
	b, _ := s.Store.GetRecording(ctx, "rec_empty")
	if a.Status != store.RecordingPartial || a.Size != 5 || b.Status != store.RecordingFailed {
		t.Fatalf("recover: %+v %+v", a, b)
	}
	if _, _, err := s.Open(ctx, "rec_empty"); err == nil {
		t.Fatal("a failed recording is downloadable")
	}
}
