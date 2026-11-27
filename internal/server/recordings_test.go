package server_test

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/SecOps-7/slidekick/internal/narration"
	"github.com/SecOps-7/slidekick/internal/presenting"
	"github.com/SecOps-7/slidekick/internal/recording"
	"github.com/SecOps-7/slidekick/internal/secret"
	"github.com/SecOps-7/slidekick/internal/server"
	"github.com/SecOps-7/slidekick/internal/tts"
)

// pageLauncher plays the recorder page: it reports ready over HTTP, like the
// page does, and hands the test the recording's id and token.
type pageLauncher struct {
	base func() string
	got  chan [2]string
}

var recPage = regexp.MustCompile(`record=(rec_[0-9a-f]+).*#rec=([0-9a-f]+)$`)

func (l *pageLauncher) Record(ctx context.Context, path string) error {
	m := recPage.FindStringSubmatch(path)
	l.got <- [2]string{m[1], m[2]}
	go http.Post(l.base()+"/api/recordings/"+m[1]+"/ready", "application/json", strings.NewReader(`{"token":"`+m[2]+`","mime":"video/mp4"}`))
	return nil
}

func post(t *testing.T, u, token, body string) int {
	t.Helper()
	req, _ := http.NewRequest("POST", u, strings.NewReader(body))
	if token != "" {
		req.Header.Set("X-Recording-Token", token)
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	return res.StatusCode
}

func TestRecordings(t *testing.T) {
	m := &presenting.Manager{Slack: 50 * time.Millisecond, Pause: 5 * time.Millisecond}
	l := &pageLauncher{got: make(chan [2]string, 2)}
	var e *accEnv
	e = newAccServerWith(t, "", func(o *server.Options) {
		box, _, _ := secret.Load("", t.TempDir())
		voices := &narration.Service{Store: o.Accounts.Store, Box: box, Engine: func(kind, base, key string) (tts.Engine, error) { return &fakeTTS{}, nil }}
		o.TTS = voices
		o.Presenter = m
		m.Voice = voices
		o.Recordings = &recording.Service{Store: o.Accounts.Store, Dir: filepath.Join(t.TempDir(), "recordings"), Launcher: l, ReadyWait: 3 * time.Second}
	})
	l.base = func() string { return e.ts.URL }
	m.Deps = presenting.SvcDeps{Svc: e.env.Svc}

	admin := e.withAdmin(t)
	owner := e.addUser(t, admin, "edna", "editor")
	other := e.addUser(t, admin, "eddie", "editor")
	view := e.addUser(t, admin, "vera", "viewer")
	admin.do("PUT", "/api/admin/tts/fake", map[string]any{"name": "Test", "kind": "openai-compatible", "baseUrl": "http://127.0.0.1:9/v1", "defaultVoice": "v-1", "voices": []map[string]any{{"id": "v-1", "name": "Aria"}}})
	admin.do("POST", "/api/admin/tts/fake/default", map[string]any{"voice": "v-1"})
	_, out := owner.do("POST", "/api/decks", map[string]any{"title": "Q3 review", "slides": notedSlides("Revenue grew.", "Costs fell.")})
	id := out["deckId"].(string)
	present := "/api/decks/" + id + "/present"

	// The voice picker learns who may record.
	for _, c := range []struct {
		who  *client
		want bool
	}{{owner, true}, {admin, true}, {other, false}} {
		_, v := c.who.do("GET", "/api/decks/"+id+"/voices", nil)
		if rec, _ := v["recording"].(map[string]any); rec == nil || rec["allowed"] != c.want {
			t.Fatalf("recording info for %v: %v", c.want, v["recording"])
		}
	}

	// Only who may record the deck can; never with a browser voice.
	if code, _ := view.do("POST", present, map[string]any{"record": true, "provider": "fake"}); code != 403 {
		t.Fatalf("viewer recording: %d", code)
	}
	if code, out := other.do("POST", present, map[string]any{"record": true, "provider": "fake"}); code != 403 {
		t.Fatalf("another editor recording: %d %v", code, out)
	}
	if code, out := owner.do("POST", present, map[string]any{"record": true, "provider": "browser"}); code != 422 || !strings.Contains(out["error"].(string), "Browser voices") {
		t.Fatalf("browser voice: %d %v", code, out)
	}
	_, link := owner.do("POST", "/api/decks/"+id+"/links", map[string]any{"kind": "present"})
	pu, _ := url.Parse(link["url"].(string))
	pq := "?p=" + url.QueryEscape(pu.Query().Get("p"))
	if code := post(t, e.ts.URL+present+pq, "", `{"record":true,"provider":"fake"}`); code != 403 {
		t.Fatalf("presenter link recording: %d", code)
	}

	// The owner records: the recorder starts first, then the run.
	code, started := owner.do("POST", present, map[string]any{"record": true, "provider": "fake", "voice": "v-1"})
	if code != 200 || started["recording"] == nil || started["running"] != true {
		t.Fatalf("start recording: %d %v", code, started)
	}
	ids := <-l.got
	rid, tok := ids[0], ids[1]
	if started["recording"] != rid {
		t.Fatalf("recording id %v, page got %s", started["recording"], rid)
	}

	// Only the recorder paces the run: another screen's ack is ignored.
	vk := e.env.Svc.ViewKey(context.Background(), id)
	waitSlide := func(want float64, within time.Duration) bool {
		end := time.Now().Add(within)
		for time.Now().Before(end) {
			if _, st := owner.do("GET", present, nil); st["slide"] == want {
				return true
			}
			time.Sleep(20 * time.Millisecond)
		}
		return false
	}
	if !waitSlide(1, 2*time.Second) {
		t.Fatal("the run never showed slide 1")
	}
	anonAck(t, e.ts.URL, id, vk, 1)
	if waitSlide(2, 300*time.Millisecond) {
		t.Fatal("a screen other than the recorder moved the recorded run on")
	}
	if code := post(t, e.ts.URL+present+"/ack?k="+url.QueryEscape(vk), "", `{"seq":1,"recording":"`+tok+`"}`); code != 200 {
		t.Fatalf("recorder ack: %d", code)
	}
	if !waitSlide(2, time.Second) {
		t.Fatal("the recorder's ack didn't move the run on")
	}

	// The page uploads chunks with its token; nobody else can.
	chunk := e.ts.URL + "/api/recordings/" + rid + "/chunk?seq="
	if code := post(t, chunk+"0", "wrong", "x"); code != 403 {
		t.Fatalf("chunk with a wrong token: %d", code)
	}
	for i, part := range []string{"video-part-1;", "video-part-2"} {
		if code := post(t, chunk+string(rune('0'+i)), tok, part); code != 200 {
			t.Fatalf("chunk %d: %d", i, code)
		}
	}
	_, list := owner.do("GET", "/api/recordings", nil)
	if recs := list["recordings"].([]any); len(recs) != 1 || recs[0].(map[string]any)["status"] != "recording" {
		t.Fatalf("list while recording: %v", list)
	}
	if code, _ := owner.do("GET", "/api/recordings/"+rid+"/file", nil); code != 410 {
		t.Fatalf("download while recording: %d", code)
	}
	if code := post(t, e.ts.URL+"/api/recordings/"+rid+"/finish", "", `{"token":"`+tok+`","durationMs":61000}`); code != 200 {
		t.Fatalf("finish: %d", code)
	}
	m.Stop(id)

	// Listed with its deck, date, length and size; downloadable by whoever may view the deck.
	_, list = owner.do("GET", "/api/recordings", nil)
	r := list["recordings"].([]any)[0].(map[string]any)
	if r["status"] != "done" || r["deckTitle"] != "Q3 review" || r["durationMs"] != float64(61000) || r["size"] != float64(25) || r["voice"] != "Test: Aria" || r["canDelete"] != true {
		t.Fatalf("listed: %v", r)
	}
	if list["usedBytes"] != float64(25) || list["limitBytes"] == nil {
		t.Fatalf("usage: %v", list)
	}
	code, hdr, body := view.raw("GET", "/api/recordings/"+rid+"/file", nil)
	if code != 200 || string(body) != "video-part-1;video-part-2" || hdr.Get("Content-Type") != "video/mp4" || !strings.Contains(hdr.Get("Content-Disposition"), "Q3%20review") {
		t.Fatalf("download: %d %v %q", code, hdr, body)
	}
	_, vl := view.do("GET", "/api/recordings", nil)
	if vr := vl["recordings"].([]any); len(vr) != 1 || vr[0].(map[string]any)["canDelete"] != false {
		t.Fatalf("viewer's list: %v", vl)
	}
	if code, _ := view.do("DELETE", "/api/recordings/"+rid, nil); code != 403 {
		t.Fatalf("viewer deleting: %d", code)
	}
	res, _ := http.Get(e.ts.URL + "/api/recordings")
	io.Copy(io.Discard, res.Body)
	res.Body.Close()
	if res.StatusCode != 401 {
		t.Fatalf("anonymous list: %d", res.StatusCode)
	}

	// Deleting the deck keeps its recordings: visible to whoever recorded it and admins.
	if code, _ := owner.do("DELETE", "/api/decks/"+id, nil); code != 200 {
		t.Fatalf("delete deck: %d", code)
	}
	_, ol := owner.do("GET", "/api/recordings", nil)
	if or := ol["recordings"].([]any); len(or) != 1 || or[0].(map[string]any)["deckGone"] != true {
		t.Fatalf("after the deck was deleted: %v", ol)
	}
	_, vl = view.do("GET", "/api/recordings", nil)
	if len(vl["recordings"].([]any)) != 0 {
		t.Fatalf("a viewer still sees a deleted deck's recording: %v", vl)
	}
	_, al := admin.do("GET", "/api/recordings", nil)
	if len(al["recordings"].([]any)) != 1 {
		t.Fatalf("admin's list: %v", al)
	}
	if code, _ := owner.do("DELETE", "/api/recordings/"+rid, nil); code != 200 {
		t.Fatalf("owner deleting: %d", code)
	}
	if code, _ := owner.do("GET", "/api/recordings/"+rid+"/file", nil); code != 404 {
		t.Fatalf("download after delete: %d", code)
	}
}
