package auth

import (
	"net/http"
	"time"

	"github.com/a-h/templ"

	"github.com/cogikyo/hgmx/render"
)

// Views replaces page bodies per host; nil fields use [DefaultViews].
type Views struct {
	Signin    func(SigninView) templ.Component
	Code      func(CodeView) templ.Component
	Link      func(LinkView) templ.Component
	Passkey   func(PasskeyView) templ.Component // Where a CLI sign-in link lands.
	Invite    func(InviteView) templ.Component
	Email     func(LinkView) templ.Component
	Account   func(AccountView) templ.Component
	Continue  func(ContinueView) templ.Component
	Forbidden func(ForbiddenView) templ.Component
	AddPage   bool // Account links to the Passkey page instead of adding a passkey in place.
}

// DefaultViews returns page bodies without roots, scripts or layouts.
func DefaultViews() Views {
	return Views{
		Signin:    signinBody,
		Code:      codeBody,
		Link:      linkBody,
		Passkey:   passkeyBody,
		Invite:    inviteBody,
		Email:     emailBody,
		Account:   func(v AccountView) templ.Component { return Account(v, time.UTC) },
		Continue:  continueBody,
		Forbidden: forbiddenBody,
	}
}

func (v Views) withDefaults() Views {
	d := DefaultViews()
	return Views{
		Signin:    or(v.Signin, d.Signin),
		Code:      or(v.Code, d.Code),
		Link:      or(v.Link, d.Link),
		Passkey:   or(v.Passkey, d.Passkey),
		Invite:    or(v.Invite, d.Invite),
		Email:     or(v.Email, d.Email),
		Account:   or(v.Account, d.Account),
		Continue:  or(v.Continue, d.Continue),
		Forbidden: or(v.Forbidden, d.Forbidden),
		AddPage:   v.AddPage,
	}
}

func or[V any](view, fallback func(V) templ.Component) func(V) templ.Component {
	if view == nil {
		return fallback
	}
	return view
}

type SigninView struct {
	Next     string
	Codes    bool
	Email    string
	SignedIn string // Display name, not a user ID.
	Google   bool
	Link     bool // Post link=google and say the user will choose a Google account to link.
	Pair     bool // Draw a data-auth-pair spot.
	Problem  string
}

// PairState is a [PairDialog] state; the dialog's script moves it from waiting to approved or expired.
type PairState string

const (
	PairWaiting   PairState = "waiting"
	PairApproved  PairState = "approved"
	PairExpired   PairState = "expired"
	PairThrottled PairState = "throttled"
)

type PairView struct {
	State PairState
	Code  string // The code the approver must choose.
	URL   string // The approver's page, drawn as the QR code; empty when throttled.
	Next  string
}

type CodeView struct {
	Email   string
	Next    string
	Open    bool
	Link    bool // Post link=google and label the button “Sign in and link Google”.
	Problem string
}

// LinkView serves both sign-in links and email confirmation.
type LinkView struct {
	Next    string
	Problem string
}

// PasskeyView is the page that offers to add a passkey after a CLI sign-in link.
type PasskeyView struct {
	Next     string
	Recent   bool // Signed in within the last 10 minutes, not by pairing.
	LinkOnly bool // Only a new CLI sign-in link can sign this browser in again; false while Recent.
}

type InviteView struct {
	Next string
}

type PasskeyRow struct {
	ID      string
	Name    string
	Created time.Time
	Used    *time.Time
}

type SessionRow struct {
	ID      string
	Device  string
	Created time.Time // Sign-in time, not last activity.
	Seen    time.Time
	Current bool
	Paired  bool      // Signed in by pairing.
	Expires time.Time // A rolling session's idle deadline can move.
}

type AccountView struct {
	Name       string
	Username   string
	Email      string
	Mail       bool
	Next       string
	Add        string
	Passkeys   []PasskeyRow // Usable with the current RP ID.
	Older      []PasskeyRow // Remove-only keys unusable with this RP ID.
	Sessions   []SessionRow // Browser and app sessions here, current included.
	Paired     bool         // The current session can sign out only itself.
	Recent     bool         // Signed in within the last 10 minutes, not by pairing.
	KeepLast   bool         // The sole sign-in method is a passkey.
	Google     bool
	Linked     bool
	KeepGoogle bool // Google is the sole sign-in method.
	LinkOnly   bool // Only a new CLI sign-in link can sign this browser in again.
	Delete     bool
	Problem    string
	Notice     string
}

type ContinueView struct {
	URL string
}

type ForbiddenView struct {
	Name string // Display name of the refused user.
}

func (a *Auth) signinPage(w http.ResponseWriter, r *http.Request, h *host, status int, v SigninView) {
	v.Codes = h.mode.codes()
	v.Google = h.google != nil
	if v.Link {
		v.Email, _ = codeEmail(r)
	}
	if s, ok := a.session(r, h); ok && a.allowed(r, h, s.user) {
		a.touch(r, s)
		v.SignedIn = s.user.name()
	}
	v.Pair = a.pair && v.SignedIn == ""
	scripts := []string{a.script}
	if v.Pair {
		scripts = append(scripts, a.pairScript)
	}
	a.page(w, r, h, status, "Sign in", root("signin", h.views.Signin(v), scripts...))
}

func (a *Auth) pairDialog(w http.ResponseWriter, r *http.Request, status int, v PairView) {
	err := render.HTML(w, r, status, PairDialog(v))
	if err == nil || r.Context().Err() != nil {
		return
	}
	panic(err)
}

func (a *Auth) codePage(w http.ResponseWriter, r *http.Request, h *host, v CodeView) {
	a.page(w, r, h, http.StatusOK, "Enter your code", root("code", h.views.Code(v)))
}

func (a *Auth) linkPage(w http.ResponseWriter, r *http.Request, h *host, status int, next, problem string) {
	a.page(w, r, h, status, "Sign in", root("link", h.views.Link(LinkView{Next: next, Problem: problem}), a.script))
}

func (a *Auth) passkeyPage(w http.ResponseWriter, r *http.Request, h *host, v PasskeyView) {
	a.page(w, r, h, http.StatusOK, "Add a passkey", root("passkey", h.views.Passkey(v), a.script))
}

func (a *Auth) emailPage(w http.ResponseWriter, r *http.Request, h *host, status int, problem string) {
	a.page(w, r, h, status, "Confirm email", root("email", h.views.Email(LinkView{Problem: problem}), a.script))
}

func (a *Auth) continuePage(w http.ResponseWriter, r *http.Request, h *host, to string) {
	a.page(w, r, h, http.StatusOK, "Continue to Google", continueRoot(to, h.views.Continue(ContinueView{URL: to})))
}

func (a *Auth) forbid(w http.ResponseWriter, r *http.Request, h *host, u User) {
	a.page(w, r, h, http.StatusForbidden, "Not allowed", root("forbidden", h.views.Forbidden(ForbiddenView{Name: u.name()})))
}

func date(t time.Time, zone *time.Location) string {
	t = t.In(zone)
	if t.Year() == time.Now().In(zone).Year() {
		return t.Format("2 Jan")
	}
	return t.Format("2 Jan 2006")
}

func sessionDate(t time.Time, zone *time.Location) string {
	return date(t, zone) + t.In(zone).Format(", 15:04 MST")
}

func used(t *time.Time, zone *time.Location) string {
	if t == nil {
		return "Not used yet"
	}
	return "Used " + date(*t, zone)
}
