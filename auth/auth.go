// Package auth provides passwordless accounts and origin-bound sessions.
// Use one Auth for all hosts that share a database.
// [Host.Allow] gates each host; [Auth.Require] adds route-level checks.
// [Auth.Private] gates every route of a site only its owners use.
//
// # Site wiring
//
// Pass [Schema] to migrate.Run before site schemas, never at server startup.
// Read the site's auth-key through a handle declared from [KeyCredential].
// Its fallback is HGMX_AUTH_KEY; the key needs at least 32 bytes.
// Start queue with mail.NewQueue and pass queue.Close to server.Run's after hooks.
// Keep gorm in store/ by adding Store methods:
//
//	func (s *Store) Auth(q *mail.Queue, c auth.Config) (*auth.Auth, error) {
//		return auth.New(s.db, q, c)
//	}
//	func (s *Store) AuthCommand(ctx context.Context, c auth.Config, args []string, out io.Writer) error {
//		return auth.Command(ctx, s.db, c, args, out)
//	}
//
// In site wiring, st, queue and key are ready and layout is the site's document:
//
//	var a *auth.Auth
//	a, err := st.Auth(queue, auth.Config{
//		Name: "Example", Key: []byte(key),
//		Hosts: []auth.Host{{
//			Origin: "https://example.com", Mode: auth.Open,
//			Layout: func(r *http.Request, t string, b templ.Component) templ.Component {
//				u, _ := a.User(r)
//				return layout(t, u, b)
//			},
//		}},
//	})
//	if err != nil { return err }
//	a.Mount(mux)
//	mux.Handle("GET /members", a.Require(auth.Anyone, members))
//
// Declare a before st.Auth so Layout can read the user when a page is rendered.
// Layout must return the full document, including the body component.
// Mount under server.Site's cross-origin protection, or provide equivalent CSRF checks.
//
// # Modes and operator commands
//
// [Operator], the zero value, accepts only passkeys, CLI sign-in links and, with [Config.Pair], approved pairings.
// [Invite] also accepts emailed codes and links, but only for existing users.
// [Open] creates a user on their first verified code or link and allows account deletion.
// Pass a non-nil mail queue in Invite and Open modes.
//
// Set [Host.Google] on selected Invite or Open hosts for browser sign-in.
// Google can sign in only linked accounts with an email on these hosts.
// For an unlinked account, Google's verified email only prefills the form.
// The visitor signs in by email code, then chooses the Google account to link.
// Cancelling keeps the session. The emailed link signs in without linking.
// Native apps need [App.Google] and get NotFound for an unlinked account here.
//
// Alternatively, [Config.Google] enables browser sign-in on every host.
// With this setting, Open mode can create Google-only accounts.
// Neither setting links accounts by email alone.
// Register Host.Origin + "/auth/google/callback" for each enabled host.
//
// In the site's CLI, call st.AuthCommand(ctx, cfg, args, out).
// See [Command] for host and account selection.
// Use "auth link [--origin URL] <who>" or "auth reset [--origin URL] <who>".
// Both print a secret, one-use sign-in link that expires in 30 minutes.
// Opening it signs the browser in and lands on the add-passkey page.
// Add the passkey within 10 minutes of opening the link.
// After that, an account with no other browser sign-in method must run the link command again.
// Reset affects all hosts sharing this database. Other databases keep their keys.
// It unlinks Google and revokes passkeys, sessions, codes, links and pairings.
//
// Use "auth bind|check|revoke --origin URL <owner-email>" for shared passkeys.
// Bind adds a browser passkey from the same RP ID alongside local keys.
// Revoke removes that copy and ends the owner's sessions in this database.
//
// # Enrollment and pairing
//
// [Config.Enroll] lets one requester, such as a lab site, act for a host's [Host.Owners].
// The site trusts only the requester's Ed25519 key and refuses calls through HGMX_TRUSTED_PROXY.
// A site sets HGMX_ENROLL_ORIGIN and HGMX_ENROLL_PUBLIC_KEY and passes [EnrollFromEnv]'s result.
// The requester calls each site over its LAN address with the [Enroller] from [EnrollerFromEnv].
// While an owner has no passkey for any RP ID, [Enroller.Mint] returns a one-use sign-in link that expires in 2 minutes.
// The link lands on the add-passkey page; each mint logs at Info.
//
// [Config.Pair] signs in a browser that has no passkey, for any owner.
// The sign-in page's pair spot opens [PairDialog], which shows a 4-digit code and a QR code for the requester's /pair page.
// That page shows the code among two decoys; the right one approves the 5-minute grant, and a decoy deletes it.
// The requester gets an [Approver] from [Auth.Approver].
// Pass it to [Enroller.Mint], [Enroller.ShowPair] and [Enroller.ApprovePair].
// On the same site, use [Auth.ShowPair] and [Auth.ApprovePair] instead.
//
// ApprovePair gives the browser up to 30 days from sign-in.
// [Auth.ApprovePairFor] and [Enroller.ApprovePairFor] take 1 minute to 30 days.
// A "Paired · <device>" session never renews or counts as recent.
// It can sign out only itself. It cannot approve pairings or invite guests.
// It cannot edit the account, including the username, email and passkeys.
//
// Use [Auth.Sessions] and [Auth.RevokeSession] to sign out a paired browser.
// [Auth.SessionContext] lets a stream stop at expiry or local sign-out.
// It does not notice deletes by other processes, including the CLI.
// Nor does it notice later refusals by [Host.Allow] or [GuestAccess.Allow].
//
// Whoever holds the requester's key or process can sign in to every site with Pair on.
// Turning Pair off refuses paired sessions until a sweep deletes them.
// Revoke paired sessions before rolling back to a version without timed pairing.
// With Rolling on, old code can revive a pairing up to 30 days after sign-in.
//
// # Session lifetime
//
// [Config.Sessions] sets how long sign-in lasts.
// An owner-only site can stay signed in until it goes 90 days unused:
//
//	Sessions: auth.Sessions{Idle: 90 * 24 * time.Hour, Rolling: true},
//
// Existing sessions renew on their first visit after the site deploys the setting; no one signs in again.
// Turning Rolling off later lets sessions it already renewed run to their last cookie end, still bounded by Idle.
//
// # Usernames and email
//
// Usernames default to email; older accounts get one at their next sign-in.
// A username contains @ only when it equals the user's own email, ignoring case.
// Link and reset accept usernames even for users without an email.
// Email changes need a mail queue and a link sent to the new address.
// The change revokes codes and links for both addresses and notifies the old one.
//
// # Styling and browser support
//
// Auth ships no CSS; package ui's sheet and any site CSS style it through these hooks:
//   - [data-auth]: page roots (signin, code, link, invite, passkey, email, account, continue or forbidden).
//   - [data-ui="field"]: field wrappers, including the delete confirmation.
//   - [data-ui="button"] with data-variant "primary", "secondary" or "danger": action buttons.
//   - [data-ui="note"]: supporting text; [data-auth-problem]: error messages.
//   - [data-auth-list] "passkeys" and "sessions": passkey and session lists.
//   - [data-auth-pair]: the spot and the dialog's new-code button that open [PairDialog].
//   - [data-auth-pair-inline]: on the spot, opens the dialog non-modally so the page stays usable.
//   - [data-auth-pair-dialog]: the dialog, with data-auth-pair-state naming the [PairState] shown.
//   - [data-auth-pair-when]: one section per state; the hidden attribute hides all but the current one.
//   - [data-auth-pair-qr]: the QR code's SVG, with 1×1 rects in [data-auth-pair-finder] and [data-auth-pair-modules] groups.
//   - [data-auth-pair-code]: the code to choose on the requester's page.
//   - auth-pair: a bubbling event from the dialog on open and each state change, with detail.state and detail.code.
//
// The old .auth and .auth-* classes stay on the same elements for one more cycle; new CSS should not target them.
//
// Auth serves passkey.js and pair.js and loads them on the pages that need them.
// The site's CSP must allow script-src 'self' and connect-src 'self'.
// Passkeys need Chrome 129, Safari 18.4 or Firefox 119 or later.
// Older browsers can use email codes in Invite and Open modes.
//
// Once the passkey prompt starts, every refused sign-in gets 401 or RPC Unauthenticated with "Sign-in failed. Try again."
// The cause goes only to the server log, so a visitor cannot tell which passkeys are registered.
// passkey.js shows server text when there is some, and otherwise its own messages.
// A [data-auth-problem] element may word those with data-auth-cancelled, data-auth-unsupported and data-auth-failed.
// passkey.js sets data-auth-problem to "gone" for an HTTP 410 with a JSON "problem" message and "unsupported" for NotSupportedError.
// An empty value means a retry can work.
// After failure, focus returns to the button only if it had focus and no other control took it.
// If the page is still open 3 seconds after a success, passkey.js enables the button again under the same focus rule.
// Pressing it then only repeats the move to data-next.
//
// # Overriding a page
//
// Set Host.Views.Signin to a func(SigninView) templ.Component to replace sign-in.
// Unset Views fields keep the defaults; start from the body in views.templ or invite.templ.
// Views.Invite replaces the guest invitation page of a host with [Host.Guests].
// The default account page shows UTC; to use the site's time zone, have Views.Account return [Account] with that zone.
// Views.AddPage sets AccountView.Add to the Passkey page's URL even with the default Views.Passkey.
// When Add is set, a custom Views.Account should link there with hx-boost="false" as [Account] does.
// Keep the link for older sessions: the page asks for a fresh sign-in, by CLI link if necessary.
// Keep the model's feature and safety guards, such as Codes and KeepLast.
// Keep form methods, actions, field names and hidden next values.
// A link=google query sets [SigninView.Link] and [CodeView.Link] across retries.
// Only the field in the verification POST body starts linking.
// A failed link returns [AccountView.Next] with the original destination.
// Keep data-auth-passkey="login", "register" or "invite" buttons and their data-next.
// Draw a data-auth-pair spot with data-next when SigninView.Pair is set.
// To draw the pairing QR and code in the page, add data-auth-pair-inline and read the dialog's hooks or auth-pair events.
// Keep data-auth-link-token and data-auth-problem hooks.
// Keep autocomplete="username webauthn" on the email input for passkey autofill.
// Sign-out, Google sign-in and linking forms need hx-boost="false" for full-page navigation, also outside these views.
// Return only the body, with no data-auth root or script tag of its own.
// Auth owns the root, script loading and Host.Layout call.
package auth

import (
	"bytes"
	"cmp"
	"context"
	_ "embed"
	"errors"
	"fmt"
	"net/http"
	"runtime/debug"
	"slices"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/cogikyo/hgmx/mail"
	"github.com/cogikyo/hgmx/pg"
	"github.com/cogikyo/hgmx/static"
)

type Mode int

const (
	// Operator is the default: only passkeys, CLI sign-in links and, with Config.Pair, pairing.
	Operator Mode = iota
	// Invite adds emailed codes and links for existing users that Host.Allow admits.
	Invite
	// Open creates users on code or link sign-in and allows account deletion.
	Open
)

func (m Mode) codes() bool { return m != Operator }

type Config struct {
	// Name is the site name shown by passkey managers and in mail.
	// New passkeys carry it in their account name, as in "Voice · ana@example.com".
	Name string
	// Key is the HMAC key for codes and links, at least 32 bytes.
	Key []byte
	// Google enables browser sign-in on every host instead of [Host.Google].
	Google *Google
	// Hosts must share a registrable domain or use localhost names.
	// A single loopback IP is also allowed; at least one host is required.
	Hosts []Host
	// Erase cleans up site data in auth's locked deletion transaction.
	// A nil hook skips site cleanup; errors roll back cleanup and deletion.
	Erase func(tx *gorm.DB, user pg.ID) error
	// Sessions sets how long sessions on every host last.
	Sessions Sessions
	// Enroll serves POST /auth/enroll to one signed requester; nil turns it off.
	Enroll *Enroll
	// Pair lets a browser without a passkey sign in once an approver confirms its code.
	// It needs every host in Operator mode with Owners.
	// With Enroll set, the requester approves.
	// Without it, only [Auth.ApprovePair] and [Auth.ApprovePairFor] approve.
	Pair bool
}

// Sessions sets session lifetime; the zero value ends a session after 30 days unused or 90 days after sign-in.
type Sessions struct {
	// Idle ends a session unused this long, measured to the hour; zero means 30 days.
	// New and Command require at least 24 hours, at most 400 days, and at most 90 days without Rolling.
	Idle time.Duration
	// Rolling drops the 90-day end; Require and the Account page renew the cookie as the session is used.
	Rolling bool
}

func (s Sessions) idle() time.Duration { return cmp.Or(s.Idle, idleLife) }

func (s Sessions) check() error {
	switch idle := s.idle(); {
	case idle < 24*time.Hour:
		return errors.New("auth: Config.Sessions.Idle must be at least a day")
	case idle > cookieCap:
		return errors.New("auth: Config.Sessions.Idle must be at most 400 days, the longest browsers keep a cookie")
	case idle > sessionLife && !s.Rolling:
		return errors.New("auth: Config.Sessions.Idle over 90 days needs Rolling")
	}
	return nil
}

func (s Sessions) alive(now time.Time) clause.Expr {
	if s.Rolling {
		return gorm.Expr("seen > ?", now.Add(-s.idle()))
	}
	return gorm.Expr("seen > ? AND expires > ?", now.Add(-s.idle()), now)
}

func (s Sessions) end(created, seen, expires time.Time, paired bool) time.Time {
	if paired {
		return slices.MinFunc([]time.Time{created.Add(pairedLife), expires, seen.Add(s.idle())}, time.Time.Compare)
	}
	if s.Rolling {
		return seen.Add(s.idle())
	}
	return expires
}

func (s Sessions) renewal() time.Duration { return max(s.idle(), sessionLife) }

// User is an account shared by all configured hosts.
type User struct {
	ID       pg.ID
	Email    string // Mailbox-verified or operator-supplied address; "" if none.
	Username string
	Created  time.Time
}

type Auth struct {
	db         *gorm.DB
	mail       *mail.Queue
	name       string
	key        []byte
	hosts      map[string]*host
	rp         string
	wa         *webauthn.WebAuthn
	assets     *static.Server
	script     string
	pairScript string
	library    string
	tokens     *oidc.Provider
	apps       map[string]*app
	links      []association
	erasure    func(tx *gorm.DB, user pg.ID) error
	lifetime   Sessions
	streams    streams
	enroll     *enrollment
	pair       bool
	guests     *GuestAccess
}

const (
	prefix       = "/auth/"
	signinPath   = prefix + "signin"
	codePath     = prefix + "code"
	verifyPath   = codePath + "/verify"
	accountPath  = prefix + "account"
	addPath      = accountPath + "/passkeys/new"
	confirmPath  = prefix + "email"
	assetsPath   = prefix + "static/"
	recent       = 10 * time.Minute
	ceremonyLife = 5 * time.Minute
	codeLife     = 10 * time.Minute
	linkLife     = 30 * time.Minute
	enrollLife   = 2 * time.Minute
	retention    = 25 * time.Hour
	idleLife     = 30 * 24 * time.Hour
	sessionLife  = 90 * 24 * time.Hour
	pairedLife   = 30 * 24 * time.Hour
	seenEvery    = time.Hour
	cookieCap    = 400 * 24 * time.Hour
)

//go:embed passkey.js
var passkeyJS []byte

//go:embed pair.js
var pairJS []byte

// Anyone adds no route-level restriction to Require.
func Anyone(*http.Request, User) bool { return true }

// New checks c and prepares handlers; it does not migrate the database.
// A nil db serves signed-out requests only, for package private.
// Both [Host.Google] and [Config.Google] require ClientID and ClientSecret.
// A nil q is allowed only when every host is Operator and disables mail notices.
// The caller owns q and must close it on shutdown.
func New(db *gorm.DB, q *mail.Queue, c Config) (*Auth, error) {
	hosts, rp, err := c.check()
	if err != nil {
		return nil, err
	}
	if c.Hosts[0].Guests != nil && q != nil {
		return nil, errors.New("auth: Guests requires a nil mail queue")
	}
	origins := make([]string, 0, len(hosts))
	for _, h := range hosts {
		if h.layout == nil {
			return nil, fmt.Errorf("auth: host %s needs a Layout", h.origin)
		}
		if h.mode.codes() && q == nil {
			return nil, fmt.Errorf("auth: host %s: Invite and Open modes need a mail queue", h.origin)
		}
		origins = append(origins, h.origin)
	}
	slices.Sort(origins)
	wa, err := webauthn.New(webauthnConfig(rp, c.Name, origins))
	if err != nil {
		return nil, err
	}
	apps, err := parseApps(c.Hosts, hosts, rp)
	if err != nil {
		return nil, err
	}
	enroll, err := c.Enroll.parse(hosts)
	if err != nil {
		return nil, err
	}
	if origin, ok := unowned(hosts); ok && c.Pair {
		return nil, fmt.Errorf("auth: Config.Pair needs every host in Operator mode with Owners; host %s is not", origin)
	}
	assets := static.Map(assetsPath, map[string][]byte{"passkey.js": passkeyJS, "pair.js": pairJS})
	script, _ := assets.URL("passkey.js")
	pairScript, _ := assets.URL("pair.js")
	var shared *provider
	if c.Google != nil {
		shared = newProvider(googleKind, googleIssuer, c.Google.ClientID, c.Google.ClientSecret)
	}
	var tokens *oidc.Provider
	var nativeGoogle bool
	for _, cfg := range c.Hosts {
		origin, _ := Origin(cfg.Origin)
		h := hosts[origin]
		h.google = shared
		if g := cfg.Google; g != nil {
			h.google = newProvider(googleKind, googleIssuer, g.ClientID, g.ClientSecret)
			h.googleNeedsEmail = true
		}
		if h.google != nil {
			tokens = h.google.keys
		}
		nativeGoogle = nativeGoogle || slices.ContainsFunc(cfg.Apps, func(p App) bool { return len(p.Google) > 0 })
	}
	if tokens == nil && nativeGoogle {
		_, tokens = discover(googleIssuer)
	}
	a := &Auth{
		db:         db,
		mail:       q,
		name:       c.Name,
		key:        bytes.Clone(c.Key),
		hosts:      hosts,
		rp:         rp,
		wa:         wa,
		assets:     assets,
		script:     script,
		pairScript: pairScript,
		library:    library(),
		tokens:     tokens,
		apps:       apps,
		links:      associations(c.Hosts),
		erasure:    c.Erase,
		lifetime:   c.Sessions,
		enroll:     enroll,
		pair:       c.Pair,
	}
	if g := c.Hosts[0].Guests; g != nil {
		a.guests = new(*g)
	}
	if err := a.verifiers(c.Name); err != nil {
		return nil, err
	}
	return a, nil
}

func webauthnConfig(rp, name string, origins []string) *webauthn.Config {
	return &webauthn.Config{
		RPID:                  rp,
		RPDisplayName:         name,
		RPOrigins:             origins,
		AttestationPreference: protocol.PreferNoAttestation,
		AuthenticatorSelection: protocol.AuthenticatorSelection{
			ResidentKey:        protocol.ResidentKeyRequirementRequired,
			RequireResidentKey: protocol.ResidentKeyRequired(),
			UserVerification:   protocol.VerificationRequired,
		},
	}
}

func (c Config) check() (map[string]*host, string, error) {
	if c.Name == "" {
		return nil, "", errors.New("auth: Config.Name is required")
	}
	if len(c.Key) < 32 {
		return nil, "", errors.New("auth: Config.Key must be at least 32 bytes")
	}
	if c.Google != nil && (c.Google.ClientID == "" || c.Google.ClientSecret == "") {
		return nil, "", errors.New("auth: Config.Google needs a ClientID and ClientSecret")
	}
	if err := c.Sessions.check(); err != nil {
		return nil, "", err
	}
	for _, h := range c.Hosts {
		if g := h.Guests; g != nil {
			switch {
			case len(c.Hosts) != 1 || h.Mode != Operator || len(h.Owners.emails) == 0 || h.Allow != nil:
				return nil, "", errors.New("auth: Guests needs one Operator host with Owners and no Allow")
			case c.Google != nil || h.Google != nil || len(h.Apps) != 0:
				return nil, "", errors.New("auth: Guests cannot use Google or native apps")
			case g.Pending == nil || g.Activate == nil || g.Allow == nil || next(g.Next) != g.Next:
				return nil, "", errors.New("auth: Guests needs Pending, Activate, Allow and a local Next path")
			}
		}
		if g := h.Google; g != nil {
			switch {
			case c.Google != nil:
				return nil, "", errors.New("auth: set either Host.Google or Config.Google, not both")
			case g.ClientID == "" || g.ClientSecret == "":
				return nil, "", fmt.Errorf("auth: host %s: Google needs a ClientID and ClientSecret", h.Origin)
			case !h.Mode.codes():
				return nil, "", fmt.Errorf("auth: host %s: Google needs Invite or Open mode", h.Origin)
			}
		}
	}
	return parseHosts(c.Hosts)
}

func library() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	for _, d := range info.Deps {
		if d.Path == "github.com/go-webauthn/webauthn" {
			if d.Replace != nil {
				return d.Replace.Path + "@" + d.Replace.Version
			}
			return d.Version
		}
	}
	return ""
}

// Mount registers the /auth/ pages and endpoints on mux.
// With apps configured, it also serves associations on the RP host.
func (a *Auth) Mount(mux *http.ServeMux) {
	handle := func(pattern string, serve func(http.ResponseWriter, *http.Request, *host)) {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			h, ok := a.host(r)
			if !ok {
				misdirected(w)
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
			serve(w, r, h)
		})
	}
	mux.Handle("GET "+assetsPath, a.assets)
	handle("GET "+signinPath, a.signin)
	handle("GET "+codePath, a.showCode)
	handle("POST "+codePath, a.sendCode)
	handle("GET "+verifyPath, a.showCode)
	handle("POST "+verifyPath, a.verifyCode)
	handle("POST /auth/passkey/begin", a.loginBegin)
	handle("POST /auth/passkey/finish", a.loginFinish)
	handle("GET /auth/link", a.showLink)
	handle("POST /auth/link", a.redeemLink)
	if a.guests != nil {
		handle("GET "+invitePath, a.showInvite)
		handle("POST "+invitePath+"/begin", a.inviteBegin)
		handle("POST "+invitePath+"/finish", a.inviteFinish)
	}
	handle("POST /auth/signout", a.signout)
	handle("GET "+accountPath, a.account)
	handle("GET "+accountPath+"/{rest...}", func(w http.ResponseWriter, r *http.Request, _ *host) { toAccount(w, r) })
	handle("GET "+addPath, a.addPage)
	handle("POST /auth/account/passkeys/begin", a.addBegin)
	handle("POST /auth/account/passkeys/finish", a.addFinish)
	handle("POST /auth/account/passkeys/{id}/rename", a.rename)
	handle("POST /auth/account/passkeys/{id}/remove", a.remove)
	handle("POST /auth/account/signout-others", a.signoutOthers)
	handle("POST /auth/account/sessions/{id}/revoke", a.revokeSession)
	handle("POST /auth/account/username", a.setUsername)
	handle("POST /auth/account/delete", a.deleteAccount)
	if a.mail != nil {
		handle("POST /auth/account/email", a.changeEmail)
		handle("GET "+confirmPath, a.showConfirm)
		handle("POST "+confirmPath, a.confirmEmail)
	}
	if a.enroll != nil {
		handle("POST "+enrollPath, a.enrollRequest)
	}
	if a.pair {
		handle("POST "+pairPath, a.createPair)
		handle("GET "+pairPath, a.pollPair)
		handle("POST "+pairFinishPath, a.finishPair)
		if a.enroll != nil {
			handle("POST "+pairSignedPath, a.pairRequest)
		}
	}
	if len(a.apps) > 0 {
		a.mountAssociations(mux)
	}
	if a.hasBrowserGoogle() {
		google := func(pattern string, serve func(http.ResponseWriter, *http.Request, *host)) {
			handle(pattern, func(w http.ResponseWriter, r *http.Request, h *host) {
				if h.google == nil {
					http.NotFound(w, r)
					return
				}
				serve(w, r, h)
			})
		}
		google("POST /auth/google", a.googleSignin)
		google("GET "+googleCallback, a.googleCallback)
		google("POST /auth/account/google", a.googleLink)
		google("POST /auth/account/google/remove", a.googleUnlink)
	}
}

func (a *Auth) hasBrowserGoogle() bool {
	for _, h := range a.hosts {
		if h.google != nil {
			return true
		}
	}
	return false
}

type sessionKey struct{}

type cached struct {
	host    *host
	session session
}

// Require serves handler to signed-in users that allow accepts; others sign in or get 403.
// Pass Anyone to add no route-level restriction; Host.Allow still applies.
// Responses stay out of shared caches.
// Require drops CDN-Cache-Control, Cloudflare-CDN-Cache-Control and Surrogate-Control.
// Refusals, [Sessions.Rolling] renewals and responses without a handler Cache-Control send no-store.
// Otherwise Require drops public, s-maxage and private="…" from the handler's Cache-Control.
// It adds private unless no-store remains.
// Require copies the r.Pattern that handler sets back to the caller's request for telemetry.
func (a *Auth) Require(allow func(*http.Request, User) bool, handler http.Handler) http.Handler {
	if allow == nil {
		panic("auth: Require needs an allow check; use auth.Anyone for any signed-in user")
	}
	return http.HandlerFunc(func(rw http.ResponseWriter, outer *http.Request) {
		w := &unshared{ResponseWriter: rw}
		defer w.seal()
		r := outer
		defer func() { outer.Pattern = r.Pattern }()
		h, ok := a.host(r)
		if !ok {
			w.Header().Set("Cache-Control", "no-store")
			misdirected(w)
			return
		}
		s, ok := a.session(r, h)
		if !ok {
			toSignin(w, r, h, r.URL.RequestURI())
			return
		}
		r = r.WithContext(context.WithValue(r.Context(), sessionKey{}, cached{h, s}))
		if !a.allowed(r, h, s.user) || !allow(r, s.user) {
			a.forbid(w, r, h, s.user)
			return
		}
		if t := a.touch(r, s); t.seen != s.seen {
			r = r.WithContext(context.WithValue(r.Context(), sessionKey{}, cached{h, t}))
		}
		w.renewed = a.renew(w, r, s)
		handler.ServeHTTP(w, r)
	})
}

// User returns the signed-in user, reusing Require's lookup when present.
func (a *Auth) User(r *http.Request) (User, bool) {
	s, ok := a.viewer(r)
	return s.user, ok
}
