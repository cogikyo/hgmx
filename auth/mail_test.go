package auth

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

func TestMailAfterCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	m := (&Auth{name: "Test"}).codeMail(ctx, "op@example.com", "123456", "https://example.com/auth/link")
	if !strings.Contains(m.HTML, "123456") {
		t.Errorf("code mail rendered under a cancelled context has HTML %q, want the code", m.HTML)
	}
}

func TestMailLogOmitsSubject(t *testing.T) {
	var log bytes.Buffer
	defer slog.SetDefault(slog.Default())
	slog.SetDefault(slog.New(slog.NewTextHandler(&log, nil)))
	broken := templ.ComponentFunc(func(context.Context, io.Writer) error { return errors.New("broken") })
	m := message(t.Context(), "code", "op@example.com", "123456 is your Test sign-in code", "Your code is 123456.", broken)
	if m.HTML != "" || m.Text != "Your code is 123456." {
		t.Errorf("message after a render error = %+v, want text only", m)
	}
	if strings.Contains(log.String(), "123456") {
		t.Errorf("log %q carries the sign-in code", log.String())
	}
}
