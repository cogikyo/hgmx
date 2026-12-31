package auth

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"filippo.io/edwards25519"
	"gorm.io/gorm"

	"github.com/cogikyo/hgmx/clientip"
	"github.com/cogikyo/hgmx/credential"
	"github.com/cogikyo/hgmx/internal/webhost"
	"github.com/cogikyo/hgmx/pg"
)

const (
	enrollPath = prefix + "enroll"
	enrollSkew = time.Minute

	pendingVerb = "pending"
	mintVerb    = "mint"
	nonceSize   = 16

	enrollOriginEnv = "HGMX_ENROLL_ORIGIN"
	enrollPublicEnv = "HGMX_ENROLL_PUBLIC_KEY"
	enrollSitesEnv  = "HGMX_ENROLL_SITES"
)

var linkSecret = regexp.MustCompile(`^[A-Z2-7]{26}$`)

// Enroll lets one requester start first-key setup for a host's keyless [Host.Owners].
// With [Config.Pair], the requester also approves pairings for any owner.
// New requires every host to be Operator with Owners.
type Enroll struct {
	// Origin is the requester's origin, such as https://lab.example.com.
	Origin string
	Key    ed25519.PublicKey
}

// EnrollFromEnv reads HGMX_ENROLL_ORIGIN and HGMX_ENROLL_PUBLIC_KEY, the key as unpadded base64url.
// It returns nil, which turns enrollment off, when both are unset.
func EnrollFromEnv() (*Enroll, error) {
	origin, key := os.Getenv(enrollOriginEnv), os.Getenv(enrollPublicEnv)
	switch {
	case origin == "" && key == "":
		return nil, nil
	case origin == "" || key == "":
		return nil, fmt.Errorf("auth: set both %s and %s, or neither", enrollOriginEnv, enrollPublicEnv)
	}
	pub, err := base64.RawURLEncoding.Strict().DecodeString(key)
	if err != nil {
		return nil, fmt.Errorf("auth: %s must be an Ed25519 public key in canonical unpadded base64url", enrollPublicEnv)
	}
	if err := checkKey(pub); err != nil {
		return nil, fmt.Errorf("auth: %s %w", enrollPublicEnv, err)
	}
	return &Enroll{Origin: origin, Key: pub}, nil
}

func checkKey(pub []byte) error {
	if len(pub) != ed25519.PublicKeySize {
		return errors.New("is not a 32-byte Ed25519 public key")
	}
	p, err := new(edwards25519.Point).SetBytes(pub)
	if err != nil || !bytes.Equal(p.Bytes(), pub) {
		return errors.New("is not a canonical Ed25519 point")
	}
	if new(edwards25519.Point).MultByCofactor(p).Equal(edwards25519.NewIdentityPoint()) == 1 {
		return errors.New("is a small-order Ed25519 point, which accepts forged signatures")
	}
	return nil
}

type enrollment struct {
	origin string
	key    ed25519.PublicKey
	mu     sync.Mutex
	spent  map[string]time.Time
}

func (e *Enroll) parse(hosts map[string]*host) (*enrollment, error) {
	if e == nil {
		return nil, nil
	}
	origin, _, err := webhost.Parse(e.Origin)
	if err != nil {
		return nil, fmt.Errorf("auth: Config.Enroll: %w", err)
	}
	if err := checkKey(e.Key); err != nil {
		return nil, fmt.Errorf("auth: Config.Enroll.Key %w", err)
	}
	if origin, ok := unowned(hosts); ok {
		return nil, fmt.Errorf("auth: Config.Enroll needs every host in Operator mode with Owners; host %s is not", origin)
	}
	return &enrollment{origin: origin, key: bytes.Clone(e.Key), spent: map[string]time.Time{}}, nil
}

type channel struct {
	path string
	tag  string
}

var (
	enrollChannel = channel{path: enrollPath, tag: "hgmx/auth/enroll/v1"}
	pairChannel   = channel{path: pairSignedPath, tag: "hgmx/auth/pair/v1"}
)

func (c channel) fields(verb string) []string {
	fields := []string{"verb", "email"}
	if c == pairChannel {
		fields = append(fields, "grant", "code")
		if verb == pairApproveForVerb {
			fields = append(fields, "life")
		}
	}
	return append(fields, "time", "nonce")
}

func (c channel) message(from, to string, f url.Values) []byte {
	verb := f.Get("verb")
	parts := []string{c.tag, verb, from, to}
	for _, k := range c.fields(verb)[1:] {
		parts = append(parts, f.Get(k))
	}
	return []byte(strings.Join(parts, "\x00"))
}

func fresh(now, signed time.Time) bool {
	d := now.Sub(signed)
	return -enrollSkew <= d && d <= enrollSkew
}

type pendingReply struct {
	Pending bool `json:"pending"`
}

type mintReply struct {
	Link string `json:"link"`
}

func (a *Auth) enrollRequest(w http.ResponseWriter, r *http.Request, h *host) {
	w.Header().Set("Cache-Control", "no-store")
	ctx := r.Context()
	if !clientip.Direct(r) {
		slog.DebugContext(ctx, "auth: enrollment refused", "cause", "arrived through a proxy")
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	verb, email, err := a.enroll.check(w, r, h)
	if err != nil {
		slog.InfoContext(ctx, "auth: enrollment refused", "cause", err)
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if verb == pendingVerb {
		pending, err := a.pending(ctx, h, email)
		if err != nil {
			panic(err)
		}
		writeJSON(w, pendingReply{pending})
		return
	}
	token, u, err := issueLink(ctx, a.db, a.key, h, email, nil, enrollLink)
	switch {
	case errors.Is(err, errDenied), errors.Is(err, errKeyed):
		slog.InfoContext(ctx, "auth: enrollment refused", "cause", err, "email", email)
		http.Error(w, "not pending", http.StatusConflict)
		return
	case err != nil:
		panic(err)
	}
	slog.InfoContext(ctx, "auth: enrollment link issued", "origin", h.origin, "email", email, "user", u.ID, "by", a.enroll.origin)
	writeJSON(w, mintReply{h.origin + "/auth/link#" + token})
}

func (e *enrollment) check(w http.ResponseWriter, r *http.Request, h *host) (verb, email string, err error) {
	f, msg, signed, err := e.read(w, r, h, enrollChannel)
	if err != nil {
		return "", "", err
	}
	verb, email = f.Get("verb"), f.Get("email")
	if verb != pendingVerb && verb != mintVerb {
		return "", "", fmt.Errorf("unknown verb %q", verb)
	}
	if verb == mintVerb && !e.first(msg, signed) {
		return "", "", errors.New("replayed or stale mint")
	}
	return verb, email, nil
}

// read takes exactly one value per signed field and checks the email, nonce, time and signature.
func (e *enrollment) read(w http.ResponseWriter, r *http.Request, h *host, c channel) (url.Values, []byte, time.Time, error) {
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	if err := r.ParseForm(); err != nil {
		return nil, nil, time.Time{}, fmt.Errorf("unreadable form: %w", err)
	}
	f := r.PostForm
	for _, k := range append(c.fields(f.Get("verb")), "sig") {
		if len(f[k]) != 1 {
			return nil, nil, time.Time{}, fmt.Errorf("needs exactly one %s", k)
		}
	}
	if email, ok := parseEmail(f.Get("email")); !ok || email != f.Get("email") {
		return nil, nil, time.Time{}, errors.New("malformed email")
	}
	if b, err := base64.RawURLEncoding.Strict().DecodeString(f.Get("nonce")); err != nil || len(b) != nonceSize {
		return nil, nil, time.Time{}, errors.New("malformed nonce")
	}
	unix, err := strconv.ParseInt(f.Get("time"), 10, 64)
	if err != nil {
		return nil, nil, time.Time{}, errors.New("malformed time")
	}
	signed := time.Unix(unix, 0)
	if !fresh(time.Now(), signed) {
		return nil, nil, time.Time{}, errors.New("signed outside the one-minute window")
	}
	msg := c.message(e.origin, h.origin, f)
	sig, err := base64.RawURLEncoding.Strict().DecodeString(f.Get("sig"))
	if err != nil || !ed25519.Verify(e.key, msg, sig) {
		return nil, nil, time.Time{}, errors.New("bad signature")
	}
	return f, msg, signed, nil
}

// first records msg and reports whether it is fresh and unseen.
// It prunes at twice the window, so a pruned message stays stale through a one-minute clock step.
func (e *enrollment) first(msg []byte, signed time.Time) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	now := time.Now()
	for k, t := range e.spent {
		if now.Sub(t) > 2*enrollSkew {
			delete(e.spent, k)
		}
	}
	if _, ok := e.spent[string(msg)]; ok || !fresh(now, signed) {
		return false
	}
	e.spent[string(msg)] = signed
	return true
}

func (a *Auth) pending(ctx context.Context, h *host, email string) (bool, error) {
	if !h.owners.has(email) {
		return false, nil
	}
	db := a.db.WithContext(ctx)
	u, err := findUser(db, email)
	if errors.Is(err, pg.ErrNotFound) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	return keyless(db, u.ID)
}

// keyless reports whether user has no passkey row at all.
// A key for another RP ID, listed under Other passkeys, still counts, though linkOnly ignores it.
func keyless(db *gorm.DB, user pg.ID) (bool, error) {
	var keyed bool
	err := db.Raw("SELECT EXISTS (SELECT 1 FROM auth_passkeys WHERE user_id = ?)", user).Scan(&keyed).Error
	return !keyed, err
}

// ErrNotPending means the email is not an owner or has a passkey for some RP ID, so the site minted no link.
var ErrNotPending = errors.New("auth: not a keyless owner of the site")

// Enroller asks sibling sites to start first-key setup for their keyless owners and to approve pairings.
type Enroller struct {
	origin string
	key    ed25519.PrivateKey
	sites  map[string]*url.URL
	client *http.Client
}

// EnrollerFromEnv reads HGMX_ENROLL_SITES, a comma list of site-origin=LAN-base-URL pairs.
// It returns nil when the list is unset, without reading seed.
// Otherwise seed must be declared from [EnrollCredential] and hold a 32-byte Ed25519 seed in unpadded base64url.
// Origin is the requester's own origin, which sites expect in HGMX_ENROLL_ORIGIN.
// It must equal the requester's Host.Origin, since [Enroller.Mint] and pairing accept only that host's [Approver].
func EnrollerFromEnv(origin string, seed credential.Handle) (*Enroller, error) {
	list := os.Getenv(enrollSitesEnv)
	if strings.TrimSpace(list) == "" {
		return nil, nil
	}
	sites, err := parseSites(list)
	if err != nil {
		return nil, err
	}
	from, _, err := webhost.Parse(origin)
	if err != nil {
		return nil, err
	}
	if seed.Name() != EnrollCredential.Name {
		return nil, fmt.Errorf("auth: EnrollerFromEnv needs the %s credential, not %s", EnrollCredential.Name, seed.Name())
	}
	raw, err := seed.Read()
	if err != nil {
		return nil, err
	}
	b, err := base64.RawURLEncoding.Strict().DecodeString(raw)
	if err != nil || len(b) != ed25519.SeedSize {
		return nil, fmt.Errorf("auth: %s must be a 32-byte Ed25519 seed in unpadded base64url", EnrollCredential.Name)
	}
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.Proxy = nil
	return &Enroller{
		origin: from,
		key:    ed25519.NewKeyFromSeed(b),
		sites:  sites,
		client: &http.Client{
			Transport:     t,
			Timeout:       10 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}, nil
}

func parseSites(list string) (map[string]*url.URL, error) {
	sites := map[string]*url.URL{}
	for pair := range strings.SplitSeq(list, ",") {
		if pair = strings.TrimSpace(pair); pair == "" {
			continue
		}
		raw, base, ok := strings.Cut(pair, "=")
		if !ok {
			return nil, fmt.Errorf("auth: %s entry %q needs origin=base", enrollSitesEnv, pair)
		}
		origin, _, err := webhost.Parse(raw)
		if err != nil {
			return nil, fmt.Errorf("auth: %s: %w", enrollSitesEnv, err)
		}
		u, err := url.Parse(base)
		if err != nil || u.Scheme != "http" && u.Scheme != "https" || u.Host == "" || u.User != nil || strings.TrimSuffix(u.Path, "/") != "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
			return nil, fmt.Errorf("auth: %s: %q must be an http:// or https:// base URL without a path", enrollSitesEnv, base)
		}
		if sites[origin] != nil {
			return nil, fmt.Errorf("auth: %s lists %s twice", enrollSitesEnv, origin)
		}
		sites[origin] = u
	}
	if len(sites) == 0 {
		return nil, fmt.Errorf("auth: %s lists no sites", enrollSitesEnv)
	}
	return sites, nil
}

// Sites returns the configured site origins, sorted.
func (e *Enroller) Sites() []string { return slices.Sorted(maps.Keys(e.sites)) }

// Pending reports whether email is an owner of site with no passkey for any RP ID.
func (e *Enroller) Pending(ctx context.Context, site, email string) (bool, error) {
	var reply pendingReply
	_, _, err := e.call(ctx, enrollChannel, site, url.Values{"verb": {pendingVerb}, "email": {email}}, &reply)
	return reply.Pending, err
}

// Mint asks site for a one-use sign-in link for by's email that expires in 2 minutes.
// Opening the link signs in and lands on the add-passkey page.
// It returns [ErrNotPending] unless by is an owner of site with no passkey for any RP ID.
func (e *Enroller) Mint(ctx context.Context, by Approver, site string) (string, error) {
	if err := e.vouch(by); err != nil {
		return "", err
	}
	var reply mintReply
	origin, status, err := e.call(ctx, enrollChannel, site, url.Values{"verb": {mintVerb}, "email": {by.email}}, &reply)
	if status == http.StatusConflict {
		return "", ErrNotPending
	}
	if err != nil {
		return "", err
	}
	token, ok := strings.CutPrefix(reply.Link, origin+"/auth/link#")
	id, secret, _ := strings.Cut(token, ".")
	if parsed, err := pg.ParseID(id); !ok || err != nil || parsed.String() != id || !linkSecret.MatchString(secret) {
		return "", fmt.Errorf("auth: %s answered with a malformed link", origin)
	}
	return reply.Link, nil
}

// call signs and posts form to site; any answer but 200 returns its status with an error.
func (e *Enroller) call(ctx context.Context, c channel, site string, form url.Values, into any) (string, int, error) {
	origin, _, err := webhost.Parse(site)
	if err != nil {
		return "", 0, err
	}
	if origin == e.origin {
		return "", 0, fmt.Errorf("auth: %s is the requester itself", origin)
	}
	base, ok := e.sites[origin]
	if !ok {
		return "", 0, fmt.Errorf("auth: %s is not in %s", origin, enrollSitesEnv)
	}
	addr, ok := parseEmail(form.Get("email"))
	if !ok {
		return "", 0, fmt.Errorf("auth: %q is not an email address", form.Get("email"))
	}
	nonce := make([]byte, nonceSize)
	rand.Read(nonce)
	form.Set("email", addr)
	form.Set("time", strconv.FormatInt(time.Now().Unix(), 10))
	form.Set("nonce", base64.RawURLEncoding.EncodeToString(nonce))
	form.Set("sig", base64.RawURLEncoding.EncodeToString(ed25519.Sign(e.key, c.message(e.origin, origin, form))))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base.JoinPath(c.path).String(), strings.NewReader(form.Encode()))
	if err != nil {
		return "", 0, err
	}
	_, req.Host, _ = strings.Cut(origin, "://")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := e.client.Do(req)
	if err != nil {
		return "", 0, err
	}
	defer res.Body.Close()
	verb := form.Get("verb")
	switch {
	case signinRedirect(res):
		return origin, res.StatusCode, fmt.Errorf("auth: %s refused %s: %s: %w", origin, verb, res.Status, errGated)
	case res.StatusCode != http.StatusOK:
		return origin, res.StatusCode, fmt.Errorf("auth: %s refused %s: %s", origin, verb, res.Status)
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 4<<10)).Decode(into); err != nil {
		return origin, res.StatusCode, fmt.Errorf("auth: %s answered %s unreadably: %w", origin, verb, err)
	}
	return origin, res.StatusCode, nil
}

var errGated = errors.New("auth: the site's private gate sent the call to sign-in")

func signinRedirect(res *http.Response) bool {
	if res.StatusCode != http.StatusSeeOther {
		return false
	}
	loc, err := url.Parse(res.Header.Get("Location"))
	return err == nil && loc.Scheme == "" && loc.Host == "" && loc.Path == signinPath
}
