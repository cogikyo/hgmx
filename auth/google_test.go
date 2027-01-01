package auth

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"html"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/a-h/templ"
	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/coreos/go-oidc/v3/oidc/oidctest"

	"github.com/cogikyo/hgmx/mail"
	"github.com/cogikyo/hgmx/pg"
)

type fakeClaims struct {
	Sub      string `json:"sub"`
	Email    string `json:"email,omitempty"`
	Verified bool   `json:"email_verified"`
}

type grant struct {
	claims    fakeClaims
	nonce     string
	challenge string
}

type fakeGoogle struct {
	mu     sync.Mutex
	key    *rsa.PrivateKey
	keys   oidctest.Server
	issuer string
	next   fakeClaims
	deny   bool
	codes  map[string]grant
}

func newFakeGoogle() *fakeGoogle {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic(err)
	}
	f := &fakeGoogle{key: key, codes: map[string]grant{}}
	f.keys.PublicKeys = []oidctest.PublicKey{{PublicKey: key.Public(), KeyID: "k", Algorithm: oidc.RS256}}
	return f
}

func (f *fakeGoogle) start(issuer string) {
	f.issuer = issuer
	f.keys.SetIssuer(issuer)
}

func (f *fakeGoogle) as(c fakeClaims) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.next, f.deny = c, c.Sub == ""
}

func (f *fakeGoogle) provider() *provider {
	return newProvider(googleKind, oidc.ProviderConfig{
		IssuerURL:  f.issuer,
		AuthURL:    f.issuer + "/auth",
		TokenURL:   f.issuer + "/token",
		JWKSURL:    f.issuer + "/keys",
		Algorithms: []string{oidc.RS256},
	}, "client", "secret")
}

func (f *fakeGoogle) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	switch r.URL.Path {
	case "/auth":
		q := r.URL.Query()
		back, _ := url.Parse(q.Get("redirect_uri"))
		v := url.Values{"state": {q.Get("state")}}
		if f.deny {
			v.Set("error", "access_denied")
		} else {
			code := rand.Text()
			f.codes[code] = grant{claims: f.next, nonce: q.Get("nonce"), challenge: q.Get("code_challenge")}
			v.Set("code", code)
		}
		back.RawQuery = v.Encode()
		http.Redirect(w, r, back.String(), http.StatusFound)
	case "/token":
		id, secret, ok := r.BasicAuth()
		if !ok {
			id, secret = r.FormValue("client_id"), r.FormValue("client_secret")
		}
		g, found := f.codes[r.FormValue("code")]
		delete(f.codes, r.FormValue("code"))
		sum := sha256.Sum256([]byte(r.FormValue("code_verifier")))
		if id != "client" || secret != "secret" || !found || base64.RawURLEncoding.EncodeToString(sum[:]) != g.challenge {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error":"invalid_grant"}`))
			return
		}
		claims, _ := json.Marshal(map[string]any{
			"iss": f.issuer, "aud": "client", "sub": g.claims.Sub, "nonce": g.nonce,
			"email": g.claims.Email, "email_verified": g.claims.Verified,
			"iat": time.Now().Unix(), "exp": time.Now().Add(time.Hour).Unix(),
		})
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"access_token": "at", "token_type": "Bearer", "expires_in": 3600,
			"id_token": oidctest.SignIDToken(f.key, "k", oidc.RS256, string(claims)),
		})
	default:
		f.keys.ServeHTTP(w, r)
	}
}

type googleRig struct {
	a    *Auth
	mux  *http.ServeMux
	fake *fakeGoogle
}

func withGoogle(t *testing.T, mode Mode) googleRig {
	c := config()
	c.Hosts[0].Mode = mode
	c.Google = &Google{ClientID: "client", ClientSecret: "secret"}
	return googleSite(t, c)
}

func buyerConfig() Config {
	c := config()
	c.Hosts[0].Mode = Open
	c.Hosts[0].Google = &Google{ClientID: "client", ClientSecret: "secret"}
	return c
}

func googleSite(t *testing.T, cfg Config) googleRig {
	t.Helper()
	q := mail.NewQueue(&outbox{}, 64, slog.New(slog.DiscardHandler))
	t.Cleanup(func() { q.Close(context.Background()) })
	a, err := New(setup(t).db, q, cfg)
	if err != nil {
		t.Fatal(err)
	}
	fake := newFakeGoogle()
	srv := httptest.NewServer(fake)
	t.Cleanup(srv.Close)
	fake.start(srv.URL)
	if at(a, apex).google == nil {
		t.Fatal("New did not enable browser Google")
	}
	at(a, apex).google = fake.provider()
	mux := http.NewServeMux()
	a.Mount(mux)
	return googleRig{a: a, mux: mux, fake: fake}
}

var refresh = regexp.MustCompile(`href="([^"]+)"`)

func (g googleRig) begin(t *testing.T, path string, cookies ...*http.Cookie) (string, *http.Cookie) {
	t.Helper()
	w := g.request("POST", path, url.Values{"next": {"/members"}}, cookies...)
	if renewed(w.Result()) != nil {
		t.Fatal("Google start set a session cookie")
	}
	return g.chooser(t, w)
}

func (g googleRig) request(method, path string, form url.Values, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for _, c := range cookies {
		r.AddCookie(c)
	}
	w := httptest.NewRecorder()
	g.mux.ServeHTTP(w, r)
	return w
}

func (g googleRig) chooser(t *testing.T, w *httptest.ResponseRecorder) (string, *http.Cookie) {
	t.Helper()
	m := refresh.FindStringSubmatch(w.Body.String())
	if w.Code != http.StatusOK || m == nil || !strings.HasPrefix(m[1], g.fake.issuer+"/auth?") {
		t.Fatalf("expected fake Google chooser: %d %s", w.Code, w.Body)
	}
	for _, c := range w.Result().Cookies() {
		if c.Name == flowCookie {
			return html.UnescapeString(m[1]), c
		}
	}
	t.Fatal("no flow cookie")
	return "", nil
}

func (g googleRig) finish(t *testing.T, to string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Get(to)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	return g.request("GET", res.Header.Get("Location"), nil, cookies...)
}

func (g googleRig) signin(t *testing.T, c fakeClaims) *httptest.ResponseRecorder {
	g.fake.as(c)
	to, flow := g.begin(t, "/auth/google")
	return g.finish(t, to, flow)
}

func (g googleRig) link(t *testing.T, session *http.Cookie, c fakeClaims) *httptest.ResponseRecorder {
	g.fake.as(c)
	to, flow := g.begin(t, "/auth/account/google", session)
	return g.finish(t, to, flow, session)
}

func (g googleRig) session(t *testing.T, user pg.ID) *http.Cookie {
	token, err := startSession(g.a.db, caller{host: at(g.a, apex)}, user)
	if err != nil {
		t.Fatal(err)
	}
	return &http.Cookie{Name: sessionCookie, Value: token}
}

func (g googleRig) owner(t *testing.T, subject string) pg.ID {
	id, _, err := owner(g.a.db, googleKind, subject)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func (g googleRig) user(t *testing.T, cookie *http.Cookie) User {
	t.Helper()
	if cookie == nil {
		t.Fatal("no session cookie at response status")
	}
	r := httptest.NewRequest("GET", apex, nil)
	r.AddCookie(cookie)
	u, ok := g.a.User(r)
	if !ok {
		t.Fatal("session cookie did not sign in")
	}
	return u
}

const checkout = "/checkout?item=2&size=L"

func (g googleRig) confirm(t *testing.T, email string, cookies ...*http.Cookie) (string, *http.Cookie, *http.Cookie) {
	t.Helper()
	addCode(t, g.a, email, "123456")
	w := g.request("POST", verifyPath, url.Values{"email": {email}, "code": {"123456"}, "link": {"google"}, "next": {checkout}}, cookies...)
	to, flow := g.chooser(t, w)
	if !strings.Contains(to, "prompt=select_account") {
		t.Fatal("link skipped account selection")
	}
	session := renewed(w.Result())
	if u := g.user(t, session); u.Email != email {
		t.Fatalf("code signed in %q instead of %q", u.Email, email)
	}
	return to, flow, session
}

func TestGoogleThenEmail(t *testing.T) {
	const email = "buyer@example.com"
	g := googleSite(t, buyerConfig())
	jar, _ := cookiejar.New(nil)
	site, _ := url.Parse(apex)
	for _, verified := range []bool{true, false} {
		g.fake.as(fakeClaims{Sub: "first", Email: email, Verified: verified})
		w := g.request("POST", "/auth/google", url.Values{"next": {checkout}})
		to, flow := g.chooser(t, w)
		w = g.finish(t, to, append(jar.Cookies(site), flow)...)
		landing, err := url.Parse(w.Header().Get("Location"))
		if err != nil || w.Code != 303 || renewed(w.Result()) != nil || landing.Path != signinPath ||
			len(landing.Query()) != 2 || landing.Query().Get("link") != "google" || landing.Query().Get("next") != checkout {
			t.Fatalf("expected reloadable sign-in after callback, got %d %v", w.Code, w.Header())
		}
		jar.SetCookies(site, w.Result().Cookies())
		for range 2 {
			page := g.request("GET", landing.String(), nil, jar.Cookies(site)...)
			body := page.Body.String()
			if page.Code != 200 || renewed(page.Result()) != nil || !strings.Contains(body, `name="link" value="google"`) ||
				!strings.Contains(body, html.EscapeString(checkout)) || strings.Contains(body, email) != verified {
				t.Fatalf("landing (verified %t): %d %s", verified, page.Code, body)
			}
			jar.SetCookies(site, page.Result().Cookies())
		}
		if strings.Contains(g.request("GET", signinPath, nil, jar.Cookies(site)...).Body.String(), email) {
			t.Fatal("ordinary sign-in prefilled a Google address")
		}
	}
	var n int64
	if err := g.a.db.Table("auth_users").Count(&n).Error; err != nil || n != 0 {
		t.Fatalf("users before email: %d, %v", n, err)
	}
	to, flow, session := g.confirm(t, email)
	buyer := g.user(t, session)
	chosen := fakeClaims{Sub: "chosen"}
	g.fake.as(chosen)
	w := g.finish(t, to, flow, session)
	if w.Code != 303 || w.Header().Get("Location") != checkout || renewed(w.Result()) != nil ||
		g.owner(t, chosen.Sub) != buyer.ID || g.owner(t, "first") != (pg.ID{}) {
		t.Fatalf("link: %d %s %s", w.Code, w.Header().Get("Location"), w.Body)
	}
	w = g.signin(t, chosen)
	if w.Code != 303 || w.Header().Get("Location") != "/members" || g.user(t, renewed(w.Result())).ID != buyer.ID {
		t.Fatalf("returning Google sign-in: %d %s", w.Code, w.Body)
	}
	addCode(t, g.a, email, "654321")
	w = g.request("POST", verifyPath, url.Values{"email": {email}, "code": {"654321"}})
	if g.user(t, renewed(w.Result())).ID != buyer.ID {
		t.Fatal("returning email sign-in changed buyers")
	}
}

func TestGoogleCodeRetry(t *testing.T) {
	g := googleSite(t, buyerConfig())
	form := url.Values{"email": {"buyer@example.com"}, "next": {checkout}, "link": {"google"}}
	var cookies []*http.Cookie
	for _, action := range []string{codePath, codePath, verifyPath} {
		if action == verifyPath {
			addCode(t, g.a, form.Get("email"), "123456")
			form.Set("code", "000000")
		}
		w := g.request("POST", action, form, cookies...)
		if cookies == nil {
			cookies = w.Result().Cookies()
		}
		to, err := url.Parse(w.Header().Get("Location"))
		if err != nil || w.Code != 303 || renewed(w.Result()) != nil || to.Path != codePath ||
			to.Query().Get("next") != checkout || to.Query().Get("link") != "google" {
			t.Fatalf("after %s: %d %v", action, w.Code, w.Header())
		}
		page := g.request("GET", to.String(), nil, cookies...)
		body := page.Body.String()
		if page.Code != 200 || strings.Count(body, `name="link" value="google"`) != 2 || strings.Count(body, `hx-boost="false"`) != 2 {
			t.Fatalf("verify and resend lost link choice: %s", body)
		}
		back := refresh.FindStringSubmatch(body)
		if back == nil || !strings.Contains(g.request("GET", html.UnescapeString(back[1]), nil).Body.String(), `name="link" value="google"`) {
			t.Fatal("changing email lost link choice")
		}
	}
}

func TestGoogleNeedsPostedChoice(t *testing.T) {
	const email = "existing@example.com"
	g := googleSite(t, buyerConfig())
	var buyer User
	for _, path := range []string{verifyPath, verifyPath + "?link=google", "/auth/link"} {
		ticket := addCode(t, g.a, email, "123456")
		form := url.Values{"email": {email}, "code": {"123456"}, "next": {checkout}}
		if path == "/auth/link" {
			form.Set("token", ticket)
			form.Set("link", "google")
		}
		w := g.request("POST", path, form)
		u := g.user(t, renewed(w.Result()))
		if w.Code != 303 || w.Header().Get("Location") != checkout ||
			u.Email != email || buyer.Email != "" && buyer.ID != u.ID {
			t.Fatalf("%s: %d %v, user %+v", path, w.Code, w.Header(), u)
		}
		buyer = u
	}
	google := fakeClaims{Sub: "new", Email: email, Verified: true}
	if w := g.signin(t, google); w.Code != 303 || renewed(w.Result()) != nil || g.owner(t, google.Sub) != (pg.ID{}) {
		t.Fatal("a matching Google email must still need a code")
	}
	old, err := createUser(g.a.db, "previous@example.com")
	if err != nil {
		t.Fatal(err)
	}
	to, flow, session := g.confirm(t, email, g.session(t, old.ID))
	w := g.finish(t, to, flow, session)
	if w.Code != 303 || g.owner(t, google.Sub) != buyer.ID || g.user(t, session).ID != buyer.ID {
		t.Fatalf("link to existing email: %d %s", w.Code, w.Body)
	}
}

func TestGoogleLinkFailureKeepsSession(t *testing.T) {
	var page AccountView
	c := buyerConfig()
	c.Hosts[0].Views.Account = func(v AccountView) templ.Component {
		page = v
		return Account(v, time.UTC)
	}
	g := googleSite(t, c)
	u, err := createUser(g.a.db, "a@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if w := g.link(t, g.session(t, u.ID), fakeClaims{Sub: "taken"}); w.Code != 303 || w.Header().Get("Location") != accountPath {
		t.Fatalf("account link: %d %s", w.Code, w.Body)
	}
	for _, tc := range []struct {
		email, sub string
		status     int
	}{
		{"b@example.com", "taken", 409},
		{u.Email, "different", 409},
		{"b@example.com", "", 400},
	} {
		page = AccountView{}
		to, flow, session := g.confirm(t, tc.email)
		g.fake.as(fakeClaims{Sub: tc.sub})
		w := g.finish(t, to, flow, session)
		if w.Code != tc.status || page.Next != checkout || page.Problem == "" || renewed(w.Result()) != nil ||
			!strings.Contains(w.Body.String(), `href="`+html.EscapeString(checkout)+`"`) ||
			g.user(t, session).Email != tc.email || g.owner(t, "taken") != u.ID || g.owner(t, "different") != (pg.ID{}) {
			t.Fatalf("%s / %q: %d next %q problem %q", tc.email, tc.sub, w.Code, page.Next, page.Problem)
		}
	}
	to, flow, _ := g.confirm(t, u.Email)
	w := g.finish(t, to, flow)
	if w.Code != 303 || w.Header().Get("Location") != signinPath+"?next="+url.QueryEscape(checkout) {
		t.Fatalf("signed out in the chooser: %d %s", w.Code, w.Header().Get("Location"))
	}
}

func TestGoogleStaysOnHost(t *testing.T) {
	g := googleSite(t, buyerConfig())
	u, err := createUser(g.a.db, "a@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if err := addIdentity(g.a.db, u.ID, googleKind, "linked"); err != nil {
		t.Fatal(err)
	}
	session := signedIn(t, g.a, admin, u.ID)
	for _, route := range []string{"POST /auth/google", "GET /auth/google/callback", "POST /auth/account/google", "POST /auth/account/google/remove"} {
		method, path, _ := strings.Cut(route, " ")
		if w := g.request(method, admin+path, nil, session); w.Code != 404 {
			t.Errorf("admin %s: %d", route, w.Code)
		}
	}
	for _, path := range []string{signinPath + "?link=google", accountPath} {
		w := g.request("GET", admin+path, nil, session)
		if w.Code != 200 || strings.Contains(strings.ToLower(w.Body.String()), "google") {
			t.Errorf("admin %s: %d %s", path, w.Code, w.Body)
		}
	}
	if n, err := g.a.methods(g.a.db, at(g.a, admin), u); err != nil || n != 0 {
		t.Fatalf("admin methods: %d, %v", n, err)
	}
}

func TestGoogleRequiresEmail(t *testing.T) {
	g := googleSite(t, buyerConfig())
	u, err := createNamed(g.a.db, "no-email")
	if err != nil {
		t.Fatal(err)
	}
	id := fakeClaims{Sub: "no-email"}
	if w := g.link(t, g.session(t, u.ID), id); w.Code != 403 || g.owner(t, id.Sub) != (pg.ID{}) {
		t.Fatal("linked to an account without email")
	}
	if err := addIdentity(g.a.db, u.ID, googleKind, id.Sub); err != nil {
		t.Fatal(err)
	}
	if w := g.signin(t, id); w.Code != 403 || renewed(w.Result()) != nil {
		t.Fatal("signed in to an account without email")
	}
	if n, err := g.a.methods(g.a.db, at(g.a, apex), u); err != nil || n != 0 {
		t.Fatalf("methods without email: %d, %v", n, err)
	}
}

func TestHostGoogleConfig(t *testing.T) {
	for name, edit := range map[string]func(*Config){
		"client":   func(c *Config) { c.Hosts[0].Google.ClientID = "" },
		"secret":   func(c *Config) { c.Hosts[0].Google.ClientSecret = "" },
		"both":     func(c *Config) { c.Google = c.Hosts[0].Google },
		"operator": func(c *Config) { c.Hosts[0].Mode = Operator },
	} {
		c := buyerConfig()
		edit(&c)
		if _, err := New(nil, &mail.Queue{}, c); err == nil {
			t.Errorf("accepted %s", name)
		}
	}
	if _, err := New(nil, nil, buyerConfig()); err == nil {
		t.Error("accepted without a mail queue")
	}
}

func TestGoogleOpen(t *testing.T) {
	g := withGoogle(t, Open)
	if w := g.request("GET", admin+signinPath, nil); !strings.Contains(w.Body.String(), `action="/auth/google"`) {
		t.Fatal("Config.Google did not enable Google on the other host")
	}
	if _, err := createUser(g.a.db, "taken@example.com"); err != nil {
		t.Fatal(err)
	}

	w := g.signin(t, fakeClaims{Sub: "s1", Email: "taken@example.com", Verified: true})
	if w.Code != http.StatusConflict || g.owner(t, "s1") != (pg.ID{}) {
		t.Fatalf("email match: %d, owner %v", w.Code, g.owner(t, "s1"))
	}

	for _, sub := range []string{"s2", "s3"} {
		w := g.signin(t, fakeClaims{Sub: sub, Email: "new.person@gmail.com", Verified: true})
		if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/members" {
			t.Fatalf("%s: %d %s", sub, w.Code, w.Body)
		}
	}
	var users []User
	if err := g.a.db.Raw("SELECT u.id, coalesce(u.email, '') AS email, u.username FROM auth_users u JOIN auth_identities i ON i.user_id = u.id ORDER BY i.subject").Scan(&users).Error; err != nil {
		t.Fatal(err)
	}
	if len(users) != 2 || users[0].Email != "" || users[1].Email != "" || users[0].Username != "new.person" || !strings.HasPrefix(users[1].Username, "new.person-") {
		t.Fatalf("google users: %+v", users)
	}
}

func TestGoogleLinkConflict(t *testing.T) {
	g := withGoogle(t, Invite)
	a, err := createUser(g.a.db, "a@example.com")
	if err != nil {
		t.Fatal(err)
	}
	b, err := createUser(g.a.db, "b@example.com")
	if err != nil {
		t.Fatal(err)
	}

	if w := g.signin(t, fakeClaims{Sub: "s1"}); w.Code != http.StatusForbidden {
		t.Fatalf("unknown identity: %d", w.Code)
	}
	if w := g.link(t, g.session(t, a.ID), fakeClaims{Sub: "s1"}); w.Code != http.StatusSeeOther {
		t.Fatalf("link a: %d %s", w.Code, w.Body)
	}
	if w := g.link(t, g.session(t, b.ID), fakeClaims{Sub: "s1"}); w.Code != http.StatusConflict {
		t.Fatalf("link b: %d", w.Code)
	}
	if g.owner(t, "s1") != a.ID {
		t.Fatal("identity moved")
	}
	if w := g.signin(t, fakeClaims{Sub: "s1"}); w.Code != http.StatusSeeOther {
		t.Fatalf("linked sign-in: %d", w.Code)
	}
}

func TestResetKillsLink(t *testing.T) {
	const email = "a@example.com"
	g := withGoogle(t, Invite)
	u, err := createUser(g.a.db, email)
	if err != nil {
		t.Fatal(err)
	}
	if w := g.link(t, g.session(t, u.ID), fakeClaims{Sub: "s1"}); w.Code != http.StatusSeeOther {
		t.Fatalf("link: %d", w.Code)
	}

	session := g.session(t, u.ID)
	g.fake.as(fakeClaims{Sub: "s2"})
	to, flow := g.begin(t, "/auth/account/google", session)
	if _, _, err := issueLink(t.Context(), g.a.db, g.a.key, at(g.a, apex), email, nil, resetLink); err != nil {
		t.Fatal(err)
	}
	g.finish(t, to, flow, session)

	var n int64
	if err := g.a.db.Table("auth_identities").Count(&n).Error; err != nil || n != 0 {
		t.Fatalf("identities after reset: %d %v", n, err)
	}
}

func TestResetGoogleOnly(t *testing.T) {
	g := withGoogle(t, Open)
	for _, sub := range []string{"s1", "s2"} {
		if w := g.signin(t, fakeClaims{Sub: sub, Email: sub + "@gmail.com", Verified: true}); w.Code != http.StatusSeeOther {
			t.Fatalf("%s: %d", sub, w.Code)
		}
	}
	command := func(verb, who string) string {
		var out strings.Builder
		if err := Command(t.Context(), g.a.db, config(), []string{verb, "--origin", apex, who}, &out); err != nil {
			t.Fatal(err)
		}
		token, _, _ := strings.Cut(strings.SplitN(out.String(), "#", 2)[1], "\n")
		return token
	}
	other := command("link", "s2")
	token := command("reset", "s1")

	var n int64
	if err := g.a.db.Raw("SELECT (SELECT count(*) FROM auth_identities WHERE subject = 's1') + (SELECT count(*) FROM auth_sessions WHERE user_id = ?)", g.owner(t, "s1")).Scan(&n).Error; err != nil || n != 0 {
		t.Fatalf("after reset: %d %v", n, err)
	}
	v, _, err := g.a.redeem(t.Context(), httptest.NewRequest("POST", "/auth/link", nil), at(g.a, apex), token)
	if err != nil || v.verdict != accepted || v.user.Username != "s1" || v.user.Email != "" {
		t.Fatalf("reset link: %v %+v", err, v)
	}
	if follow(t, g.a, token) != stale {
		t.Fatal("reset link reused")
	}
	if follow(t, g.a, other) != accepted {
		t.Fatal("another email-less user's link was revoked")
	}
}
