package auth

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"
	"github.com/go-webauthn/webauthn/webauthn"

	"github.com/cogikyo/hgmx/credential"
	"github.com/cogikyo/hgmx/migrate"
	"github.com/cogikyo/hgmx/pg"
	"github.com/cogikyo/hgmx/pg/pgtest"
	"github.com/cogikyo/hgmx/server"
	"github.com/cogikyo/hgmx/telemetry"
)

func TestEnrollKey(t *testing.T) {
	const lab = "https://lab.example.com"
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"
	t.Setenv("HGMX_ENROLL_ORIGIN", lab)
	seed := make([]byte, ed25519.SeedSize)
	rand.Read(seed)
	pub := ed25519.NewKeyFromSeed(seed).Public().(ed25519.PublicKey)
	enc := base64.RawURLEncoding.EncodeToString(pub)
	identity := make([]byte, ed25519.PublicKeySize)
	identity[0] = 1
	offCurve := make([]byte, ed25519.PublicKeySize)
	offCurve[0] = 2

	for name, tc := range map[string]struct {
		key []byte
		env string
		ok  bool
	}{
		"derived from a seed":  {key: pub, ok: true},
		"base64 trailing bits": {env: enc[:42] + string(alphabet[strings.IndexByte(alphabet, enc[42])^1])},
		"all zero":             {key: make([]byte, ed25519.PublicKeySize)},
		"identity":             {key: identity},
		"off curve":            {key: offCurve},
	} {
		if tc.env == "" {
			tc.env = base64.RawURLEncoding.EncodeToString(tc.key)
		}
		t.Setenv("HGMX_ENROLL_PUBLIC_KEY", tc.env)
		if _, err := EnrollFromEnv(); (err == nil) != tc.ok || err != nil && strings.Contains(err.Error(), tc.env) {
			t.Errorf("%s: EnrollFromEnv = %v, want ok %v without the key", name, err, tc.ok)
		}
		if tc.key == nil {
			continue
		}
		if _, err := (&Enroll{Origin: lab, Key: tc.key}).parse(nil); (err == nil) != tc.ok {
			t.Errorf("%s: parse = %v, want ok %v", name, err, tc.ok)
		}
	}
}

func TestEnrollRefusals(t *testing.T) {
	const lab = "https://lab.example.com"
	pub, key, _ := ed25519.GenerateKey(nil)
	_, stranger, _ := ed25519.GenerateKey(nil)
	t.Setenv("HGMX_ENROLL_ORIGIN", lab)
	t.Setenv("HGMX_ENROLL_PUBLIC_KEY", base64.RawURLEncoding.EncodeToString(pub))
	t.Setenv("HGMX_ENROLL_KEY", base64.RawURLEncoding.EncodeToString(key.Seed()))
	t.Setenv("CREDENTIALS_DIRECTORY", "")

	t.Setenv("PGDATABASE", "pgtest")
	db := pgtest.Open(t)
	if err := migrate.Command(t.Context(), db, []migrate.Track{Track}, []string{"up"}, io.Discard); err != nil {
		t.Fatal(err)
	}
	owners, err := ParseOwners("keyless@example.com, Keyed@example.com")
	if err != nil {
		t.Fatal(err)
	}
	enroll, err := EnrollFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	a, err := New(db, nil, Config{
		Name: "Test", Key: []byte(strings.Repeat("k", 32)), Enroll: enroll,
		Hosts: []Host{{Origin: apex, Owners: owners, Layout: func(_ *http.Request, _ string, body templ.Component) templ.Component { return body }}},
	})
	if err != nil {
		t.Fatal(err)
	}
	u, err := createUser(db, "keyed@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&passkey{ID: []byte("k"), UserID: u.ID, Name: "Passkey 1", Credential: pg.JSON[webauthn.Credential]{V: attested(t, "example.com", "k")}, Created: time.Now()}).Error; err != nil {
		t.Fatal(err)
	}
	site := server.Site{Version: "test", Telemetry: telemetry.Disabled(slog.DiscardHandler), Gate: a.Private().Wrap}.Handler(http.NewServeMux())

	signed := func(k ed25519.PrivateKey, verb, from, to, email string, at time.Time) url.Values {
		nonce := base64.RawURLEncoding.EncodeToString([]byte(rand.Text())[:nonceSize])
		f := url.Values{"verb": {verb}, "email": {email}, "time": {strconv.FormatInt(at.Unix(), 10)}, "nonce": {nonce}}
		f.Set("sig", base64.RawURLEncoding.EncodeToString(ed25519.Sign(k, enrollChannel.message(from, to, f))))
		return f
	}
	post := func(form url.Values, proxied bool) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", enrollPath, strings.NewReader(form.Encode()))
		r.Host = "example.com"
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if proxied {
			r.Header.Set("CF-Connecting-IP", "203.0.113.7")
		}
		w := httptest.NewRecorder()
		site.ServeHTTP(w, r)
		return w
	}

	now := time.Now()
	unsigned := signed(key, mintVerb, lab, apex, "keyless@example.com", now)
	unsigned.Del("sig")
	for name, tc := range map[string]struct {
		form    url.Values
		proxied bool
	}{
		"unsigned":        {form: unsigned},
		"bad signature":   {form: signed(stranger, mintVerb, lab, apex, "keyless@example.com", now)},
		"stale":           {form: signed(key, mintVerb, lab, apex, "keyless@example.com", now.Add(-2*enrollSkew))},
		"other site":      {form: signed(key, mintVerb, lab, admin, "keyless@example.com", now)},
		"other requester": {form: signed(key, mintVerb, "https://evil.example.com", apex, "keyless@example.com", now)},
		"proxied":         {form: signed(key, mintVerb, lab, apex, "keyless@example.com", now), proxied: true},
	} {
		if w := post(tc.form, tc.proxied); w.Code != http.StatusForbidden || w.Body.String() != "forbidden\n" {
			t.Errorf("%s: %d %q, want the uniform 403", name, w.Code, w.Body.String())
		}
	}

	srv := httptest.NewServer(site)
	defer srv.Close()
	moved := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == pairSignedPath {
			status := map[string]int{pairShowVerb: http.StatusSeeOther, pairApproveVerb: http.StatusTemporaryRedirect}[r.FormValue("verb")]
			http.Redirect(w, r, "/ok", status)
			return
		}
		writeJSON(w, Pairing{Site: "Moved", Device: anyDevice, Codes: [3]string{"1111", "2222", "3333"}})
	}))
	defer moved.Close()
	t.Setenv("HGMX_ENROLL_SITES", apex+"="+srv.URL+","+admin+"="+moved.URL)
	var secrets credential.Registry
	e, err := EnrollerFromEnv(lab, secrets.Declare(EnrollCredential, credential.Always, "site"))
	if err != nil {
		t.Fatal(err)
	}
	by, grant := Approver{origin: lab, email: "keyless@example.com"}, pg.NewID().String()
	if _, err := e.ShowPair(t.Context(), by, apex, grant); !errors.Is(err, ErrPairOff) {
		t.Errorf("ShowPair behind the gate with Pair off = %v, want ErrPairOff", err)
	}
	if err := e.ApprovePair(t.Context(), by, apex, grant, "1111"); !errors.Is(err, ErrPairOff) {
		t.Errorf("ApprovePair behind the gate with Pair off = %v, want ErrPairOff", err)
	}
	if _, err := e.ShowPair(t.Context(), by, admin, grant); err == nil || errors.Is(err, ErrPairOff) {
		t.Errorf("ShowPair through another redirect = %v, want a plain error", err)
	}
	if err := e.ApprovePair(t.Context(), by, admin, grant, "1111"); err == nil || errors.Is(err, ErrPairOff) {
		t.Errorf("ApprovePair through another redirect = %v, want a plain error", err)
	}
	for _, email := range []string{"stranger@example.com", "keyed@example.com"} {
		if pending, err := e.Pending(t.Context(), apex, email); err != nil || pending {
			t.Errorf("Pending(%s) = %v, %v; want false", email, pending, err)
		}
		if _, err := e.Mint(t.Context(), Approver{origin: lab, email: email}, apex); !errors.Is(err, ErrNotPending) {
			t.Errorf("Mint(%s) = %v, want ErrNotPending", email, err)
		}
	}
	if pending, err := e.Pending(t.Context(), apex, "keyless@example.com"); err != nil || !pending {
		t.Fatalf("Pending(keyless) = %v, %v; want true", pending, err)
	}
	link, err := e.Mint(t.Context(), Approver{origin: lab, email: "keyless@example.com"}, apex)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.Mint(t.Context(), Approver{origin: lab, email: "keyless@example.com"}, apex); err != nil {
		t.Errorf("second mint in the same second: %v", err)
	}
	token := strings.TrimPrefix(link, apex+"/auth/link#")
	id, _, _ := parseLink(token)
	var c code
	if err := db.Take(&c, "id = ?", id).Error; err != nil || c.Expires.Sub(c.Created) != enrollLife {
		t.Errorf("minted link lives %v (%v), want %v", c.Expires.Sub(c.Created), err, enrollLife)
	}
	if got := follow(t, a, token); got != accepted {
		t.Errorf("minted link: verdict %d, want accepted", got)
	}

	replay := signed(key, mintVerb, lab, apex, "keyless@example.com", now)
	if w := post(replay, false); w.Code != http.StatusOK {
		t.Fatalf("first signed mint: %d %q", w.Code, w.Body.String())
	}
	if w := post(replay, false); w.Code != http.StatusForbidden {
		t.Errorf("replayed mint: %d, want 403", w.Code)
	}
}
