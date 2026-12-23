package files

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/cogikyo/hgmx/pg"
)

const (
	devPath   = "/_files/"
	immutable = "public, max-age=31536000, immutable"
)

// Private saves files that only [Private.Serve] hands out.
type Private struct{ store }

// Serve answers a GET or HEAD with f's bytes, including ranges and conditional requests.
// It checks no permission, so decide whether this request may see f before calling it.
// Browsers ask again before each reuse; Serve keeps a no-store Cache-Control the caller set, and replaces any other.
// Raster images, audio and video open in the browser, and every other type downloads.
// It panics when storage fails, for the site's recovery to log and answer.
func (p *Private) Serve(w http.ResponseWriter, r *http.Request, f File) {
	p.serve(w, r, f, "private, no-cache")
}

// Public saves files that anyone can read.
type Public struct {
	store
	url string
}

// URL returns f's permanent CDN address, or a path under [Storage.Mount] for a development folder.
// Deleting f does not clear copies that a CDN or browser already holds.
func (p *Public) URL(f File) string { return p.url + f.key() }

// Mount serves a development folder's public files; with S3 it does nothing, because the CDN serves them.
func (s *Storage) Mount(mux *http.ServeMux) {
	public, ok := s.public.(folder)
	if !ok {
		return
	}
	mux.HandleFunc("GET "+devPath+"{key}", func(w http.ResponseWriter, r *http.Request) {
		key := r.PathValue("key")
		name, _, _ := strings.Cut(key, ".")
		id, err := pg.ParseID(name)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		var f File
		err = s.db.WithContext(r.Context()).Take(&f, "id = ?", id).Error
		if err != nil && !errors.Is(err, pg.ErrNotFound) {
			panic(err)
		}
		if err != nil || f.key() != key || !public.has(key) {
			http.NotFound(w, r)
			return
		}
		store{at: public}.serve(w, r, f, immutable)
	})
}

func (s store) serve(w http.ResponseWriter, r *http.Request, f File, cache string) {
	kind, disposition := f.headers()
	h := w.Header()
	h.Set("Content-Type", kind)
	h.Set("Content-Disposition", disposition)
	h.Set("X-Content-Type-Options", "nosniff")
	if !strings.Contains(strings.ToLower(strings.Join(h.Values("Cache-Control"), ",")), "no-store") {
		h.Set("Cache-Control", cache)
	}
	h.Set("ETag", `"`+f.ID.String()+`"`)
	if strings.Contains(r.Header.Get("Range"), ",") {
		// Answer several ranges with the whole file, since each one would cost a storage request.
		r = r.Clone(r.Context())
		r.Header.Del("Range")
	}

	body := &reader{size: f.Size, open: func(offset int64) (io.ReadCloser, error) {
		return s.at.open(r.Context(), f.key(), offset)
	}}
	defer body.close()
	held := &held{ResponseWriter: w}
	http.ServeContent(held, r, "", f.Created, body)
	if body.err != nil && r.Context().Err() == nil {
		panic(fmt.Errorf("files: serve %s: %w", f.key(), body.err))
	}
	held.send()
}

// held delays the status until the first byte, so a storage failure can still answer 500.
type held struct {
	http.ResponseWriter
	status int
}

func (h *held) WriteHeader(status int) { h.status = status }

func (h *held) Write(b []byte) (int, error) {
	h.send()
	return h.ResponseWriter.Write(b)
}

func (h *held) send() {
	if h.status != 0 {
		h.ResponseWriter.WriteHeader(h.status)
		h.status = 0
	}
}

// reader opens storage on its first Read, so an answer without a body costs no request.
// http.ServeContent seeks only before that, and only from the start or the end.
type reader struct {
	open func(offset int64) (io.ReadCloser, error)
	size int64
	at   int64
	body io.ReadCloser
	err  error
}

func (r *reader) Seek(offset int64, whence int) (int64, error) {
	if whence == io.SeekEnd {
		offset += r.size
	}
	r.at = offset
	return offset, nil
}

func (r *reader) Read(p []byte) (n int, err error) {
	if r.body == nil {
		if r.body, r.err = r.open(r.at); r.err != nil {
			return 0, r.err
		}
	}
	n, err = r.body.Read(p)
	r.at += int64(n)
	if err == io.EOF && r.at < r.size {
		err = io.ErrUnexpectedEOF
	}
	if err != io.EOF {
		r.err = err
	}
	return n, err
}

func (r *reader) close() {
	if r.body != nil {
		r.body.Close()
	}
}
