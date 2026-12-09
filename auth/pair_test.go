package auth

import (
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/cogikyo/hgmx/credential"
	"github.com/cogikyo/hgmx/migrate"
	"github.com/cogikyo/hgmx/pg"
	"github.com/cogikyo/hgmx/pg/pgtest"
)

func TestPairing(t *testing.T) {
	const lab = "https://lab.example.com"
	pub, key, _ := ed25519.GenerateKey(nil)
	t.Setenv("HGMX_ENROLL_KEY", b64(key.Seed()))
	t.Setenv("CREDENTIALS_DIRECTORY", "")
	t.Setenv("PGDATABASE", "pgtest")
	db := pgtest.Open(t)
	if err := migrate.Command(t.Context(), db, []migrate.Track{Track}, []string{"up"}, io.Discard); err != nil {
		t.Fatal(err)
	}
	owners, err := ParseOwners("owner@example.com")
	if err != nil {
		t.Fatal(err)
	}
	a, err := New(db, nil, Config{
		Name: "Test", Key: []byte(strings.Repeat("k", 32)), Pair: true, Enroll: &Enroll{Origin: lab, Key: pub},
		Sessions: Sessions{Idle: 90 * day, Rolling: true},
		Hosts:    []Host{{Origin: apex, Owners: owners, Layout: func(_ *http.Request, _ string, body templ.Component) templ.Component { return body }}},
	})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	a.Mount(mux)
	by := Approver{origin: apex, email: "owner@example.com"}

	serve := func(method, path string, cookie *http.Cookie) *http.Response {
		r := httptest.NewRequest(method, apex+path, nil)
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w.Result()
	}
	cookie := func(res *http.Response, name string) *http.Cookie {
		for _, k := range res.Cookies() {
			if k.Name == name && k.MaxAge >= 0 {
				return k
			}
		}
		return nil
	}
	begin := func() (*http.Cookie, grantTable) {
		t.Helper()
		k := cookie(serve("POST", pairPath, nil), pairCookie)
		if k == nil {
			t.Fatal("POST /auth/pair set no pair cookie")
		}
		var g grantTable
		if err := db.Take(&g, "secret_hash = ?", hash(k.Value)).Error; err != nil {
			t.Fatal(err)
		}
		return k, g
	}
	poll := func(k *http.Cookie) PairState {
		res := serve("GET", pairPath, k)
		var s pairStatus
		if res.StatusCode != http.StatusOK || json.NewDecoder(res.Body).Decode(&s) != nil {
			return ""
		}
		return s.State
	}
	refused := func(name string, res *http.Response) {
		t.Helper()
		if res.StatusCode < 400 || cookie(res, sessionCookie) != nil {
			t.Errorf("%s: finish answered %d with session cookie %v, want a refusal", name, res.StatusCode, cookie(res, sessionCookie))
		}
	}
	expire := func(g grantTable) {
		t.Helper()
		if err := db.Exec("UPDATE auth_grants SET expires = ? WHERE id = ?", time.Now().Add(-time.Second), g.ID).Error; err != nil {
			t.Fatal(err)
		}
	}

	for name, k := range map[string]*http.Cookie{"no pair cookie": nil, "malformed pair cookie": {Name: pairCookie, Value: "x"}} {
		if res := serve("GET", pairPath, k); res.StatusCode != http.StatusForbidden {
			t.Errorf("%s: poll answered %d, want 403", name, res.StatusCode)
		}
		refused(name, serve("POST", pairFinishPath, k))
	}

	k, g := begin()
	if got := poll(k); got != PairWaiting {
		t.Fatalf("new grant polls %q, want waiting", got)
	}
	if err := a.ApprovePair(t.Context(), by, g.ID.String(), g.Code); err != nil {
		t.Fatal(err)
	}
	if got := poll(k); got != PairApproved {
		t.Fatalf("approved grant polls %q, want approved", got)
	}
	res := serve("POST", pairFinishPath, k)
	session := cookie(res, sessionCookie)
	if res.StatusCode != http.StatusSeeOther || session == nil {
		t.Fatalf("finish answered %d with session cookie %v, want 303 and a session", res.StatusCode, session)
	}
	refused("second finish", serve("POST", pairFinishPath, k))
	s, err := a.lookup(db, caller{host: at(a, apex), token: session.Value})
	if err != nil || !s.paired || s.recent() {
		t.Errorf("paired session: paired %v, recent %v, err %v; want paired and never recent", s.paired, s.recent(), err)
	}
	r := httptest.NewRequest("GET", apex+"/", nil)
	r.AddCookie(session)
	if _, ok := a.Approver(r); ok {
		t.Error("a paired session became an approver")
	}
	a.pair = false
	if _, err := a.lookup(db, caller{host: at(a, apex), token: session.Value}); !errors.Is(err, pg.ErrNotFound) {
		t.Errorf("paired session with Pair off: lookup err %v, want ErrNotFound", err)
	}
	a.pair = true
	if session.MaxAge != int((30*day).Seconds()) || s.expires.Sub(s.created) != 30*day {
		t.Errorf("paired cookie MaxAge %d, stored lifetime %s; want 30 days", session.MaxAge, s.expires.Sub(s.created))
	}
	aged(t, a, session, 29*day, time.Hour)
	if res := gated(t, a, session, ""); !served(res) || renewed(res) != nil {
		t.Error("29-day-old paired session should sign in without renewing")
	}
	aged(t, a, session, 30*day+time.Second, time.Hour)
	if res := gated(t, a, session, ""); res.StatusCode != http.StatusSeeOther {
		t.Errorf("paired session older than 30 days: got %d, want redirect to sign-in", res.StatusCode)
	}

	_, g = begin()
	if err := a.ApprovePair(t.Context(), by, g.ID.String(), g.Decoys.V[0]); !errors.Is(err, ErrPairCode) {
		t.Errorf("decoy: %v, want ErrPairCode", err)
	}
	if err := a.ApprovePair(t.Context(), by, g.ID.String(), g.Code); !errors.Is(err, ErrPairGone) {
		t.Errorf("right code after a decoy: %v, want ErrPairGone", err)
	}

	_, g = begin()
	expire(g)
	if err := a.ApprovePair(t.Context(), by, g.ID.String(), g.Code); !errors.Is(err, ErrPairGone) {
		t.Errorf("expired grant: %v, want ErrPairGone", err)
	}
	k, g = begin()
	if err := a.ApprovePair(t.Context(), by, g.ID.String(), g.Code); err != nil {
		t.Fatal(err)
	}
	expire(g)
	refused("expired approved grant", serve("POST", pairFinishPath, k))

	sent := make(chan string, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		sent <- string(body)
		r.Body = io.NopCloser(strings.NewReader(string(body)))
		mux.ServeHTTP(w, r)
	}))
	defer srv.Close()
	t.Setenv("HGMX_ENROLL_SITES", apex+"="+srv.URL)
	var secrets credential.Registry
	e, err := EnrollerFromEnv(lab, secrets.Declare(EnrollCredential, credential.Always, "site"))
	if err != nil {
		t.Fatal(err)
	}
	k, g = begin()
	if err := e.ApprovePair(t.Context(), Approver{origin: lab, email: "owner@example.com"}, apex, g.ID.String(), g.Code); err != nil {
		t.Fatal(err)
	}
	if got := poll(k); got != PairApproved {
		t.Fatalf("signed approval polls %q, want approved", got)
	}
	replay := httptest.NewRequest("POST", apex+pairSignedPath, strings.NewReader(<-sent))
	replay.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, replay)
	if w.Code != http.StatusForbidden {
		t.Errorf("replayed pair-approve answered %d, want 403", w.Code)
	}

	h := at(a, apex)
	for h.polls.allow("192.0.2.1") {
	}
	for h.pairs.allow("192.0.2.1") {
	}
	res = serve("POST", pairFinishPath, k)
	if session := cookie(res, sessionCookie); res.StatusCode != http.StatusSeeOther || session == nil {
		t.Errorf("finish with the poll budget spent answered %d with session cookie %v, want 303 and a session", res.StatusCode, session)
	}
}
