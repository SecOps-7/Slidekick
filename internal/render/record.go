package render

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
)

// Record opens path (a page of this server) in a headless browser of its own
// that may capture its own tab and play audio without a click: the page
// records itself (see internal/recording). The browser closes when ctx ends.
//
// Screenshots share one muted browser; a recording needs different switches
// (tab capture, sound, software rendering so captured frames exist), so it
// gets its own process. Its traffic goes through the same egress filter.
func (r *Renderer) Record(ctx context.Context, path string) error {
	if !r.Available() {
		return ErrUnavailable
	}
	r.mu.Lock()
	if r.proxy == nil {
		u, err := url.Parse(r.base)
		if err != nil {
			r.mu.Unlock()
			return err
		}
		p, err := startProxy(u.Host)
		if err != nil {
			r.mu.Unlock()
			return fmt.Errorf("start egress proxy: %w", err)
		}
		r.proxy = p
	}
	proxy := r.proxy.addr()
	r.mu.Unlock()

	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.ExecPath(r.exe),
		chromedp.Flag("proxy-server", "http://"+proxy),
		chromedp.Flag("proxy-bypass-list", "<-loopback>"),
		chromedp.Flag("disable-background-networking", true),
		chromedp.Flag("force-webrtc-ip-handling-policy", "disable_non_proxied_udp"),
		chromedp.NoSandbox, // containers run without user namespaces
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.Flag("hide-scrollbars", true),
		// Tab capture needs frames, which headless Chromium only produces with
		// a (software) GPU; the page records itself without asking anyone.
		chromedp.Flag("disable-gpu", false),
		chromedp.Flag("use-angle", "swiftshader"),
		chromedp.Flag("enable-unsafe-swiftshader", true),
		chromedp.Flag("auto-accept-this-tab-capture", true),
		chromedp.Flag("autoplay-policy", "no-user-gesture-required"),
		chromedp.Flag("mute-audio", false),
		// Headless tab capture takes the top 1920x1080 of a window this size
		// (some of its height is invisible browser UI); the page is laid out
		// at exactly 1920x1080 below, so the capture is the slide, edge to edge.
		chromedp.WindowSize(1920, 1280),
	)
	alloc, cancelAlloc := chromedp.NewExecAllocator(ctx, opts...)
	tab, cancelTab := chromedp.NewContext(alloc)
	size := chromedp.EmulateViewport(1920, 1080)
	// The recorder page's own reports ([recorder] lines), warnings and errors
	// go to the server log: nobody watches this browser.
	chromedp.Listen(tab, func(ev any) {
		switch e := ev.(type) {
		case *runtime.EventConsoleAPICalled:
			var parts []string
			for _, a := range e.Args {
				if a.Value != nil {
					parts = append(parts, strings.Trim(string(a.Value), `"`))
				} else if a.Description != "" {
					parts = append(parts, a.Description)
				}
			}
			msg := strings.Join(parts, " ")
			if e.Type == runtime.ConsoleAPICalledTypeError || e.Type == runtime.ConsoleAPICalledTypeWarning || strings.HasPrefix(msg, "[recorder]") {
				r.log.Info("recording: page", "level", string(e.Type), "msg", msg)
			}
		case *runtime.EventExceptionThrown:
			if d := e.ExceptionDetails; d != nil {
				msg := d.Text
				if d.Exception != nil && d.Exception.Description != "" {
					msg = d.Exception.Description
				}
				r.log.Warn("recording: page error", "msg", msg)
			}
		}
	})
	if err := chromedp.Do(tab, size, chromedp.Navigate(r.base+path)); err != nil {
		cancelTab()
		cancelAlloc()
		return fmt.Errorf("open the recorder page: %w", err)
	}
	r.log.Info("recording: recorder opened")
	go func() {
		<-ctx.Done()
		cancelTab()
		cancelAlloc()
	}()
	return nil
}
