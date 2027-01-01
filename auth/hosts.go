package auth

import (
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"slices"
	"time"

	"github.com/a-h/templ"
	"github.com/cogikyo/hgmx/internal/webhost"
)

// Host shares accounts and passkeys, but binds sessions to its origin.
type Host struct {
	// Origin is the public HTTPS origin; HTTP is allowed only on loopback hosts.
	Origin string
	Mode   Mode
	// Allow gates sign-in, CLI links, account changes, User and Require.
	// On an Invite host it also decides which users are emailed codes.
	// A nil Allow admits every user unless Owners is set.
	Allow func(User) bool
	// Owners admits these emails and reserves owner operations for them.
	// Set Owners or Allow, not both; [Config.Enroll] and [Config.Pair] need Owners.
	Owners Owners
	// Guests adds passkey-only accounts on a single Operator host with Owners.
	// It rules out mail, Google and native apps.
	Guests *GuestAccess
	// Google enables browser Google sign-in on this host alone.
	// Accounts need a confirmed email to sign in with Google.
	// Use Invite or Open mode and leave [Config.Google] unset.
	Google *Google
	// Layout wraps auth's page root in a full document; required by New.
	Layout func(r *http.Request, title string, body templ.Component) templ.Component
	Views  Views
	Apps   []App // Native clients bound to this host's API origin.
}

// Origin normalises raw the way [New] reads [Host.Origin].
func Origin(raw string) (string, error) {
	origin, _, err := webhost.Parse(raw)
	return origin, err
}

// Owners lists the emails a private host admits; build it with [ParseOwners].
type Owners struct{ emails []string }

// ParseOwners reads a comma list of owner emails, such as a site's -owners flag.
// It normalises each like [User.Email] and needs at least one.
func ParseOwners(list string) (Owners, error) {
	emails, err := ParseEmails(list)
	if err != nil {
		return Owners{}, err
	}
	if len(emails) == 0 {
		return Owners{}, errors.New("auth: owners needs at least one email")
	}
	return Owners{emails}, nil
}

func (o Owners) has(email string) bool { return email != "" && slices.Contains(o.emails, email) }

type host struct {
	origin           string
	mode             Mode
	allow            func(User) bool
	owners           Owners
	google           *provider
	googleNeedsEmail bool
	layout           func(*http.Request, string, templ.Component) templ.Component
	views            Views
	sends            *limiter
	verifies         *limiter
	begins           *limiter
	pairs            *limiter
	polls            *limiter
}

func (h *host) admits(u User) bool { return h.allow == nil || h.allow(u) }

// Owner checks only configured owner emails for [Auth.Require].
func (a *Auth) Owner(r *http.Request, u User) bool {
	h, ok := a.host(r)
	return ok && h.owners.has(u.Email)
}

func unowned(hosts map[string]*host) (string, bool) {
	for _, h := range hosts {
		if h.mode != Operator || len(h.owners.emails) == 0 {
			return h.origin, true
		}
	}
	return "", false
}

func parseHosts(hs []Host) (map[string]*host, string, error) {
	if len(hs) == 0 {
		return nil, "", errors.New("auth: Config.Hosts needs at least one host")
	}
	hosts := make(map[string]*host, len(hs))
	var rp string
	for _, h := range hs {
		origin, name, err := webhost.Parse(h.Origin)
		if err != nil {
			return nil, "", err
		}
		if h.Mode < Operator || h.Mode > Open {
			return nil, "", fmt.Errorf("auth: host %s: Mode must be Operator, Invite or Open", origin)
		}
		if hosts[origin] != nil {
			return nil, "", fmt.Errorf("auth: host %s is listed twice", origin)
		}
		if _, err := netip.ParseAddr(name); err == nil && len(hs) > 1 {
			return nil, "", fmt.Errorf("auth: IP host %s must be the only host", origin)
		}
		site, err := webhost.Registrable(name, len(hs) == 1)
		if err != nil {
			return nil, "", fmt.Errorf("auth: host %s: %w", origin, err)
		}
		if rp != "" && site != rp {
			return nil, "", fmt.Errorf("auth: host %s is not on %s", origin, rp)
		}
		rp = site
		allow := h.Allow
		if owners := h.Owners; len(owners.emails) > 0 {
			if allow != nil {
				return nil, "", fmt.Errorf("auth: host %s sets both Owners and Allow", origin)
			}
			allow = func(u User) bool { return owners.has(u.Email) }
		}
		hosts[origin] = &host{
			origin:   origin,
			mode:     h.Mode,
			allow:    allow,
			owners:   h.Owners,
			layout:   h.Layout,
			views:    h.Views.withDefaults(),
			sends:    newLimiter(20, time.Hour),
			verifies: newLimiter(20, time.Hour),
			begins:   newLimiter(30, 10*time.Minute),
			pairs:    newLimiter(10, 10*time.Minute),
			polls:    newLimiter(90, time.Minute),
		}
	}
	return hosts, rp, nil
}

func (a *Auth) host(r *http.Request) (*host, bool) {
	for _, scheme := range [...]string{"https", "http"} {
		if key, _, ok := webhost.Authority(scheme, r.Host); ok {
			if h, ok := a.hosts[scheme+"://"+key]; ok {
				return h, true
			}
		}
	}
	return nil, false
}

func misdirected(w http.ResponseWriter) {
	http.Error(w, "unknown host", http.StatusMisdirectedRequest)
}
