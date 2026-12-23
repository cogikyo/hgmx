// Package files stores uploaded files: bytes in S3 or a development folder, and facts in Postgres.
//
// [Open] reads one of two sets of settings:
//   - HGMX_FILES_DIR names a folder, for development.
//   - HGMX_FILES_ENDPOINT is an https S3 endpoint, used with the [KeyIDCredential] and [SecretCredential] handles.
//     HGMX_FILES_REGION defaults to us-east-1, and HGMX_FILES_CA names a PEM file for a private CA.
//     HGMX_FILES_PRIVATE and HGMX_FILES_PUBLIC each name a bucket/prefix, in two different buckets; set one or both.
//     HGMX_FILES_PUBLIC_URL is the CDN address of the public prefix.
//
// The key needs GetObject, PutObject and DeleteObject under each prefix, and never lists a bucket.
// Give each database its own prefixes, because a copied database's sweep would delete the original's files.
package files

import (
	"cmp"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"uuid"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/cogikyo/hgmx/credential"
	"github.com/cogikyo/hgmx/pg"
)

// ErrTooLarge means an upload passed its store's limit, tested with errors.Is; answer it with a 413.
var ErrTooLarge = errors.New("files: upload is over the limit")

const (
	maxPut     = 5 << 30        // S3 and R2 refuse a larger single PUT.
	putTimeout = 12 * time.Hour // Ends well before the upload's files_due row is due.
	sweepEvery = time.Hour
)

// Storage holds the open backends and sweeps unused bytes in the background.
type Storage struct {
	db      *gorm.DB
	private place
	public  place
	url     string
	cancel  context.CancelFunc
	done    chan struct{}
}

type place interface {
	put(ctx context.Context, f File, body io.Reader) error
	open(ctx context.Context, key string, offset int64) (io.ReadCloser, error)
	remove(ctx context.Context, key string) error
}

// Open reads HGMX_FILES_* settings and starts the sweep, without contacting storage.
// It reads the credentials only for an S3 endpoint.
// A nil log uses slog.Default.
func Open(db *gorm.DB, keyID, secret credential.Handle, log *slog.Logger) (*Storage, error) {
	s := &Storage{db: db, done: make(chan struct{})}
	dir, endpoint := os.Getenv("HGMX_FILES_DIR"), os.Getenv("HGMX_FILES_ENDPOINT")
	switch {
	case (dir == "") == (endpoint == ""):
		return nil, errors.New("files: set exactly one of HGMX_FILES_ENDPOINT and HGMX_FILES_DIR, which is for development")
	case dir != "":
		s.private, s.public, s.url = folder(filepath.Join(dir, "private")), folder(filepath.Join(dir, "public")), devPath
	default:
		if err := s.buckets(endpoint, keyID, secret); err != nil {
			return nil, fmt.Errorf("files: %w", err)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	go s.run(ctx, cmp.Or(log, slog.Default()))
	return s, nil
}

var location = regexp.MustCompile(`^[A-Za-z0-9._-]+(/[A-Za-z0-9._-]+)+$`)

// locate returns "" for an unset setting, and refuses "." and ".." because they could lead to another bucket.
func locate(setting string) (string, error) {
	at := os.Getenv(setting)
	if at != "" && (!location.MatchString(at) || path.Clean("/"+at) != "/"+at) {
		return "", fmt.Errorf("%s %q: want bucket/prefix, with only letters, digits, dots, dashes and underscores, and no . or .. part", setting, at)
	}
	return at, nil
}

func (s *Storage) buckets(endpoint string, keyID, secret credential.Handle) error {
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "https" || u.Host == "" || *u != (url.URL{Scheme: u.Scheme, Host: u.Host}) {
		return errors.New("HGMX_FILES_ENDPOINT: want https://host[:port]")
	}
	b := bucket{region: cmp.Or(os.Getenv("HGMX_FILES_REGION"), "us-east-1")}
	var idErr, secretErr error
	b.keyID, idErr = keyID.Read()
	b.secret, secretErr = secret.Read()
	if err := errors.Join(idErr, secretErr); err != nil {
		return err
	}
	if b.client, err = client(os.Getenv("HGMX_FILES_CA")); err != nil {
		return fmt.Errorf("HGMX_FILES_CA: %w", err)
	}
	private, privateErr := locate("HGMX_FILES_PRIVATE")
	public, publicErr := locate("HGMX_FILES_PUBLIC")
	if err := errors.Join(privateErr, publicErr); err != nil {
		return err
	}
	cdn := os.Getenv("HGMX_FILES_PUBLIC_URL")
	privateBucket, _, _ := strings.Cut(private, "/")
	publicBucket, _, _ := strings.Cut(public, "/")
	switch {
	case private == "" && public == "":
		return errors.New("set HGMX_FILES_PRIVATE, HGMX_FILES_PUBLIC or both")
	case privateBucket == publicBucket:
		return errors.New("HGMX_FILES_PRIVATE and HGMX_FILES_PUBLIC name the same bucket, so private files would be public")
	case (public == "") != (cdn == ""):
		return errors.New("set both HGMX_FILES_PUBLIC and HGMX_FILES_PUBLIC_URL, or neither")
	}
	if private != "" {
		b.root = endpoint + "/" + private
		s.private = b
	}
	if public != "" {
		u, err := url.Parse(cdn)
		if err != nil || u.Scheme != "https" || u.Host == "" || *u != (url.URL{Scheme: u.Scheme, Host: u.Host, Path: u.Path}) {
			return errors.New("HGMX_FILES_PUBLIC_URL: want https://host[/path], without a user name, password or query")
		}
		b.root, b.public = endpoint+"/"+public, true
		s.public, s.url = b, u.JoinPath("/").String()
	}
	return nil
}

// Private returns a store for files of up to limit bytes, at most 5 GiB.
func (s *Storage) Private(limit int64) (*Private, error) {
	st, err := s.store(s.private, "HGMX_FILES_PRIVATE", limit)
	return &Private{st}, err
}

// Public returns a store for files of up to limit bytes, at most 5 GiB.
func (s *Storage) Public(limit int64) (*Public, error) {
	st, err := s.store(s.public, "HGMX_FILES_PUBLIC", limit)
	return &Public{st, s.url}, err
}

func (s *Storage) store(at place, setting string, limit int64) (store, error) {
	switch {
	case at == nil:
		return store{}, errors.New("files: " + setting + " is unset")
	case limit < 1 || limit > maxPut:
		return store{}, fmt.Errorf("files: limit of %d bytes: want 1 to %d", limit, int64(maxPut))
	}
	return store{db: s.db, at: at, limit: limit}, nil
}

type store struct {
	db    *gorm.DB
	at    place
	limit int64
}

// Upload saves the form file in field, or fails with [http.ErrMissingFile].
// Call it before reading any other form value, so that the limit covers the whole request.
// For a form with several files, wrap r.Body in [http.MaxBytesReader] and give Save each part of r.MultipartReader.
func (s store) Upload(w http.ResponseWriter, r *http.Request, field string) (File, error) {
	r.Body = http.MaxBytesReader(w, r.Body, s.limit+1<<20) // Leave 1 MiB for the form's other fields.
	body, head, err := r.FormFile(field)
	// net/http misses the form's temporary files when middleware has copied the request, as telemetry does.
	if form := r.MultipartForm; form != nil {
		context.AfterFunc(r.Context(), func() { form.RemoveAll() })
	}
	if err != nil {
		return File{}, unread(err)
	}
	defer body.Close()
	if head.Size > s.limit {
		return File{}, ErrTooLarge
	}
	return s.save(r.Context(), head.Filename, body)
}

// Save stores body's bytes and returns the File to insert in the app's own transaction.
// It first copies body to a temporary file, and stops with [ErrTooLarge] once it passes the limit.
// Bytes whose File is not inserted within a day are removed.
func (s store) Save(ctx context.Context, name string, body io.Reader) (File, error) {
	tmp, err := os.CreateTemp("", "hgmx-files-*")
	if err != nil {
		return File{}, fmt.Errorf("files: %w", err)
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	n, err := io.Copy(tmp, io.LimitReader(body, s.limit+1))
	switch {
	case err != nil:
		return File{}, unread(err)
	case n > s.limit:
		return File{}, ErrTooLarge
	}
	return s.save(ctx, name, tmp)
}

// unread also reports a request body that http.MaxBytesReader cut off as too large.
func unread(err error) error {
	if _, over := errors.AsType[*http.MaxBytesError](err); over {
		return ErrTooLarge
	}
	return fmt.Errorf("files: %w", err)
}

func (s store) save(ctx context.Context, name string, body io.ReadSeeker) (File, error) {
	f, err := describe(name, body)
	if err != nil {
		return File{}, fmt.Errorf("files: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, putTimeout)
	defer cancel()
	// Commit the key first, so a sweep finds the bytes whatever happens next.
	if err := s.db.WithContext(ctx).Create(&due{ID: f.ID, Type: f.Type}).Error; err != nil {
		return File{}, err
	}
	if err := s.at.put(ctx, f, body); err != nil {
		return File{}, fmt.Errorf("files: %w", err)
	}
	return f, nil
}

func describe(name string, body io.ReadSeeker) (File, error) {
	if _, err := body.Seek(0, io.SeekStart); err != nil {
		return File{}, err
	}
	head := make([]byte, 512)
	n, err := io.ReadFull(body, head)
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return File{}, err
	}
	sum := sha256.New()
	sum.Write(head[:n])
	rest, err := io.Copy(sum, body)
	if err != nil {
		return File{}, err
	}
	if _, err := body.Seek(0, io.SeekStart); err != nil {
		return File{}, err
	}
	return File{
		ID:      pg.ID{UUID: uuid.NewV4()}, // A V7 ID would show the upload time in a public address.
		Name:    clean(name),
		Type:    detect(head[:n]),
		Size:    int64(n) + rest,
		SHA256:  sum.Sum(nil),
		Created: time.Now().UTC(),
	}, nil
}

// Close stops the sweep; pass it to [github.com/cogikyo/hgmx/server.Run] before the hook that closes db.
func (s *Storage) Close(ctx context.Context) error {
	s.cancel()
	select {
	case <-s.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *Storage) run(ctx context.Context, log *slog.Logger) {
	defer close(s.done)
	tick := time.NewTicker(sweepEvery)
	defer tick.Stop()
	for {
		if err := s.sweep(ctx); err != nil && ctx.Err() == nil {
			log.ErrorContext(ctx, "files: sweep stopped; it retries within the hour", "err", err)
		}
		select {
		case <-tick.C:
		case <-ctx.Done():
			return
		}
	}
}

func (s *Storage) sweep(ctx context.Context) error {
	for {
		n, err := s.batch(ctx)
		if n == 0 || err != nil {
			return err
		}
	}
}

// batch keeps its rows locked while it removes their bytes, so concurrent sweeps skip them.
func (s *Storage) batch(ctx context.Context) (n int, err error) {
	var failed error
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var rows []due
		err := tx.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
			Where("due <= now() AND NOT EXISTS (SELECT FROM files WHERE files.id = files_due.id)").
			Order("due").Limit(100).Find(&rows).Error
		if err != nil {
			return err
		}
		for _, d := range rows {
			if failed = s.remove(ctx, File{ID: d.ID, Type: d.Type}.key()); failed != nil {
				break
			}
			n++
		}
		if n == 0 {
			return nil
		}
		rows = rows[:n]
		return tx.Delete(&rows).Error
	})
	return n, errors.Join(err, failed)
}

// remove tries both places because files_due does not say which one holds the key.
func (s *Storage) remove(ctx context.Context, key string) error {
	for _, at := range []place{s.private, s.public} {
		if at == nil {
			continue
		}
		if err := at.remove(ctx, key); err != nil {
			return err
		}
	}
	return nil
}
