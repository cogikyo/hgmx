package main

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"slices"
	"strings"
	"time"
)

var chromiums = []string{
	"chromium",
	"chromium-browser",
	"google-chrome-stable",
	"google-chrome",
	"/Applications/Chromium.app/Contents/MacOS/Chromium",
	"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
}

func findChromium() (string, error) {
	for _, name := range chromiums {
		if bin, err := exec.LookPath(name); err == nil {
			return bin, nil
		}
	}
	return "", errors.New("no Chromium found; looked for " + strings.Join(chromiums, ", "))
}

func chromiumArgs(profile string) []string {
	return []string{
		"--headless",
		"--remote-debugging-pipe",
		"--user-data-dir=" + profile,
		"--no-first-run",
		"--hide-scrollbars",
		"--blink-settings=primaryHoverType=2,availableHoverTypes=2,primaryPointerType=4,availablePointerTypes=4",
		"--use-mock-keychain",
		"--password-store=basic",
		"about:blank",
	}
}

type browser struct {
	in   *os.File
	msgs chan message
	id   int
}

type message struct {
	ID        int             `json:"id"`
	Method    string          `json:"method"`
	SessionID string          `json:"sessionId"`
	Params    json.RawMessage `json:"params"`
	Result    json.RawMessage `json:"result"`
	Error     *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func newBrowser(in, out *os.File) *browser {
	b := &browser{in: in, msgs: make(chan message)}
	go func() {
		defer close(b.msgs)
		for r := bufio.NewReader(out); ; {
			line, err := r.ReadBytes(0)
			if err != nil {
				return
			}
			var m message
			if json.Unmarshal(bytes.TrimSuffix(line, []byte{0}), &m) == nil {
				b.msgs <- m
			}
		}
	}()
	return b
}

type page struct {
	*browser
	target   string
	session  string
	reached  map[string]bool
	requests map[string]string
	status   int
	thrown   string
}

type object map[string]any

func (b *browser) open(ctx context.Context, s screen) (*page, error) {
	p := &page{browser: b, requests: map[string]string{}}
	var made struct{ TargetID, SessionID string }
	if err := p.call(ctx, "Target.createTarget", object{"url": "about:blank"}, &made); err != nil {
		return nil, err
	}
	p.target = made.TargetID
	if err := p.call(ctx, "Target.attachToTarget", object{"targetId": p.target, "flatten": true}, &made); err != nil {
		return nil, err
	}
	p.session = made.SessionID
	for _, c := range []struct {
		method string
		params object
	}{
		{"Page.enable", nil},
		{"Page.setLifecycleEventsEnabled", object{"enabled": true}},
		{"Network.enable", nil},
		{"Runtime.enable", nil},
		{"Emulation.setDeviceMetricsOverride", object{"width": s.width, "height": s.height, "deviceScaleFactor": s.scale, "mobile": s.phone}},
		{"Emulation.setTouchEmulationEnabled", object{"enabled": s.phone}},
		{"Emulation.setEmulatedMedia", object{"features": []object{{"name": "prefers-reduced-motion", "value": "reduce"}}}},
	} {
		if err := p.call(ctx, c.method, c.params, nil); err != nil {
			return nil, err
		}
	}
	return p, nil
}

func (p *page) close(ctx context.Context) error {
	p.session = ""
	return p.call(ctx, "Target.closeTarget", object{"targetId": p.target}, nil)
}

func (p *page) call(ctx context.Context, method string, params object, result any) error {
	p.id++
	req := object{"id": p.id, "method": method, "params": params}
	if params == nil {
		delete(req, "params")
	}
	if p.session != "" {
		req["sessionId"] = p.session
	}
	data, err := json.Marshal(req)
	if err != nil {
		return err
	}
	if _, err := p.in.Write(append(data, 0)); err != nil {
		return err
	}
	for {
		m, err := p.next(ctx)
		switch {
		case err != nil:
			return err
		case m.ID != p.id:
			continue
		case m.Error != nil:
			return fmt.Errorf("Chromium %s: %s", method, m.Error.Message)
		case result == nil:
			return nil
		}
		return json.Unmarshal(m.Result, result)
	}
}

func (p *page) until(ctx context.Context, done func() bool) error {
	for !done() {
		if _, err := p.next(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (p *page) next(ctx context.Context) (message, error) {
	select {
	case <-ctx.Done():
		return message{}, ctx.Err()
	case m, open := <-p.msgs:
		if !open {
			return m, errors.New("Chromium closed its debugging pipe")
		}
		if m.SessionID != p.session {
			return m, nil
		}
		return m, p.observe(m)
	}
}

func (p *page) observe(m message) error {
	switch m.Method {
	case "Page.lifecycleEvent":
		var e struct{ FrameID, Name string }
		if err := json.Unmarshal(m.Params, &e); err != nil || e.FrameID != p.target {
			return err
		}
		if e.Name == "init" {
			p.reached = map[string]bool{}
			clear(p.requests)
		}
		if p.reached != nil {
			p.reached[e.Name] = true
		}
	case "Network.requestWillBeSent":
		var e struct {
			RequestID, LoaderID, Type string
			Request                   struct{ URL string }
		}
		if err := json.Unmarshal(m.Params, &e); err != nil {
			return err
		}
		// Worker scripts have no loader, and Chromium never tells the page they finished.
		if e.LoaderID != "" && !slices.Contains([]string{"EventSource", "WebSocket", "Media", "Ping"}, e.Type) {
			p.requests[e.RequestID] = e.Request.URL
		}
	case "Network.loadingFinished", "Network.loadingFailed":
		var e struct{ RequestID string }
		if err := json.Unmarshal(m.Params, &e); err != nil {
			return err
		}
		delete(p.requests, e.RequestID)
	case "Network.responseReceived":
		var e struct {
			RequestID, FrameID, Type string
			Response                 struct {
				Status   int
				MimeType string
			}
		}
		if err := json.Unmarshal(m.Params, &e); err != nil {
			return err
		}
		if e.Type == "Document" && e.FrameID == p.target {
			p.status = e.Response.Status
		}
		// A cross-site iframe never reports finishing, and an event stream stays open.
		if e.Type == "Document" || e.Response.MimeType == "text/event-stream" {
			delete(p.requests, e.RequestID)
		}
	case "Runtime.exceptionThrown":
		var e struct{ ExceptionDetails exception }
		if err := json.Unmarshal(m.Params, &e); err != nil {
			return err
		}
		p.thrown = cmp.Or(p.thrown, e.ExceptionDetails.String())
	}
	return nil
}

func (p *page) navigate(ctx context.Context, to string) error {
	p.reached, p.status = nil, 0
	var nav struct{ ErrorText string }
	if err := p.call(ctx, "Page.navigate", object{"url": to}, &nav); err != nil {
		return err
	}
	if nav.ErrorText != "" && p.status < http.StatusBadRequest {
		return errors.New(nav.ErrorText)
	}
	return nil
}

func (p *page) loaded() bool { return p.reached["load"] }

func (p *page) load(ctx context.Context, to string) error {
	if err := p.navigate(ctx, to); err != nil {
		return err
	}
	return p.until(ctx, p.loaded)
}

func (p *page) settle(ctx context.Context, stop func() bool) error {
	idle := func() bool { return p.loaded() && len(p.requests) == 0 }
	for {
		if err := p.until(ctx, func() bool { return idle() || stop() }); err != nil || stop() {
			return err
		}
		quiet, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
		err := p.until(quiet, func() bool { return !idle() || stop() })
		cancel()
		if errors.Is(err, context.DeadlineExceeded) {
			return ctx.Err()
		}
		if err != nil {
			return err
		}
	}
}

func (p *page) eval(ctx context.Context, js string) (string, error) {
	var r struct {
		Result           struct{ Value any }
		ExceptionDetails *exception
	}
	if err := p.call(ctx, "Runtime.evaluate", object{"expression": js, "awaitPromise": true}, &r); err != nil {
		return "", err
	}
	if r.ExceptionDetails != nil {
		return "", errors.New(r.ExceptionDetails.String())
	}
	s, _ := r.Result.Value.(string)
	return s, nil
}

func (p *page) url(ctx context.Context) (*url.URL, error) {
	href, err := p.eval(ctx, "location.href")
	if err != nil {
		return nil, err
	}
	return url.Parse(href)
}

func (p *page) screenshot(ctx context.Context) ([]byte, error) {
	var shot struct{ Data []byte }
	err := p.call(ctx, "Page.captureScreenshot", object{"format": "png"}, &shot)
	return shot.Data, err
}

type frame struct {
	URL                      string
	LineNumber, ColumnNumber int
}

type exception struct {
	Text string
	frame
	Exception struct {
		Description string
		Value       any
	}
	StackTrace struct{ CallFrames []frame }
}

func (e exception) String() string {
	msg, _, _ := strings.Cut(e.Exception.Description, "\n")
	if msg == "" && e.Exception.Value != nil {
		msg = fmt.Sprint(e.Exception.Value)
	}
	at := e.frame
	if len(e.StackTrace.CallFrames) > 0 {
		at = e.StackTrace.CallFrames[0]
	}
	return fmt.Sprintf("%s at %s:%d:%d", cmp.Or(msg, e.Text), cmp.Or(at.URL, "an unknown script"), at.LineNumber+1, at.ColumnNumber+1)
}
