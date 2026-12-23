package files

import (
	"cmp"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"
)

type bucket struct {
	root   string // root is https://host/bucket/prefix, without a trailing slash.
	region string
	keyID  string
	secret string
	public bool
	client *http.Client
}

func client(ca string) (*http.Client, error) {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.ResponseHeaderTimeout = time.Minute
	t.DisableCompression = true
	if ca != "" {
		pem, err := os.ReadFile(ca)
		if err != nil {
			return nil, err
		}
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(pem) {
			return nil, fmt.Errorf("%s holds no PEM certificates", ca)
		}
		t.TLSClientConfig = &tls.Config{RootCAs: pool}
	}
	return &http.Client{
		Transport: t,
		// Following a redirect would send the signature to another address.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}, nil
}

func (b bucket) put(ctx context.Context, f File, body io.Reader) error {
	if f.Size == 0 {
		body = http.NoBody // A zero ContentLength with any other body means unknown.
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, b.root+"/"+f.key(), body)
	if err != nil {
		return err
	}
	req.ContentLength = f.Size
	req.Header.Set("If-None-Match", "*")
	if b.public {
		kind, disposition := f.headers()
		req.Header.Set("Content-Type", kind)
		req.Header.Set("Content-Disposition", disposition)
		req.Header.Set("Cache-Control", immutable)
	}
	res, err := b.do(req, f.SHA256, http.StatusOK)
	if err != nil {
		return err
	}
	return res.Body.Close()
}

func (b bucket) open(ctx context.Context, key string, offset int64) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, b.root+"/"+key, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Range", "bytes="+strconv.FormatInt(offset, 10)+"-")
	res, err := b.do(req, empty[:], http.StatusPartialContent)
	if err != nil {
		return nil, err
	}
	return res.Body, nil
}

func (b bucket) remove(ctx context.Context, key string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, b.root+"/"+key, nil)
	if err != nil {
		return err
	}
	res, err := b.do(req, empty[:], http.StatusNoContent)
	if err != nil {
		return err
	}
	return res.Body.Close()
}

// do keeps the storage URL and the reply's text out of its errors, because a reply can repeat the signed request.
func (b bucket) do(req *http.Request, sum []byte, want int) (*http.Response, error) {
	b.sign(req, hex.EncodeToString(sum))
	key := path.Base(req.URL.Path)
	res, err := b.client.Do(req)
	if err != nil {
		if at, ok := errors.AsType[*url.Error](err); ok {
			err = at.Err
		}
		return nil, fmt.Errorf("%s %s: %w", req.Method, key, err)
	}
	if res.StatusCode == want {
		return res, nil
	}
	defer res.Body.Close()
	var reply struct{ Code string }
	xml.NewDecoder(io.LimitReader(res.Body, 4096)).Decode(&reply) // A reply from a proxy may not be XML.
	return nil, fmt.Errorf("%s %s: %d %s", req.Method, key, res.StatusCode, cmp.Or(reply.Code, http.StatusText(res.StatusCode)))
}

var empty = sha256.Sum256(nil)

// sign adds an AWS Signature Version 4 for a URL that needs no escaping and has no query.
func (b bucket) sign(req *http.Request, digest string) {
	date := time.Now().UTC().Format("20060102T150405Z")
	req.Header.Set("X-Amz-Content-Sha256", digest)
	req.Header.Set("X-Amz-Date", date)

	lines := []string{"host:" + req.URL.Host}
	for name, values := range req.Header {
		lines = append(lines, strings.ToLower(name)+":"+values[0])
	}
	slices.Sort(lines)
	names := make([]string, len(lines))
	for i, line := range lines {
		names[i], _, _ = strings.Cut(line, ":")
	}
	signed := strings.Join(names, ";")
	request := sha256.Sum256([]byte(strings.Join([]string{
		req.Method, req.URL.Path, "", strings.Join(lines, "\n"), "", signed, digest,
	}, "\n")))

	key := []byte("AWS4" + b.secret)
	for _, part := range []string{date[:8], b.region, "s3", "aws4_request"} {
		key = mac(key, part)
	}
	scope := date[:8] + "/" + b.region + "/s3/aws4_request"
	signature := mac(key, "AWS4-HMAC-SHA256\n"+date+"\n"+scope+"\n"+hex.EncodeToString(request[:]))
	req.Header.Set("Authorization", fmt.Sprintf("AWS4-HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%x", b.keyID, scope, signed, signature))
}

func mac(key []byte, s string) []byte {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(s))
	return m.Sum(nil)
}
