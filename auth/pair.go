package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	mrand "math/rand/v2"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"gorm.io/gorm"
	"rsc.io/qr"

	"github.com/cogikyo/hgmx/clientip"
	"github.com/cogikyo/hgmx/pg"
)

const (
	pairPath       = prefix + "pair"
	pairFinishPath = pairPath + "/finish"
	pairSignedPath = pairPath + "/signed"
	pairCookie     = "__Host-pair"
	pairLife       = 5 * time.Minute

	pairShowVerb       = "pair-show"
	pairApproveVerb    = "pair-approve"
	pairApproveForVerb = "pair-approve-for"

	pairDigits = 4
	livePerIP  = 3
	liveGrants = 1000
	quietZone  = 4
)

var pairCode = regexp.MustCompile(`^[0-9]{4}$`)

var (
	// ErrPairGone means the grant expired, was approved already or never existed.
	ErrPairGone = errors.New("auth: the pairing expired or was already approved")
	// ErrPairCode means the approver picked a decoy, so the site deleted the grant.
	ErrPairCode = errors.New("auth: wrong pairing code; the site cancelled the pairing")
	// ErrPairOff means the site has Pair or Enroll off or an hgmx without pairing.
	ErrPairOff = errors.New("auth: the site does not accept pairing approvals")
	// ErrPairRefused means the site refused the approver or the request.
	ErrPairRefused = errors.New("auth: the site refused the pairing approval")

	errNotCode = errors.New("auth: not a 4-digit pairing code")
)

type grantTable struct {
	ID          pg.ID
	Origin      string             `gorm:"not null"`
	SecretHash  []byte             `gorm:"not null;unique"`
	Code        string             `gorm:"not null"`
	Decoys      pg.JSON[[2]string] `gorm:"not null"`
	Device      string             `gorm:"not null"`
	IP          string             `gorm:"not null"`
	Created     time.Time          `gorm:"not null"`
	Expires     time.Time          `gorm:"not null"`
	UserID      *pg.ID
	SessionLife *time.Duration
}

func (grantTable) TableName() string { return "auth_grants" }

func (g grantTable) life() time.Duration {
	if g.SessionLife == nil {
		return pairedLife
	}
	return min(*g.SessionLife, pairedLife)
}

var deviceNames = []struct{ marker, name string }{
	{"Tesla/", "Tesla"},
	{"iPhone", "iPhone"},
	{"iPad", "iPad"},
	{"Android", "Android"},
	{"CrOS", "ChromeOS"},
	{"Windows", "Windows"},
	{"Macintosh", "Mac"},
	{"Linux", "Linux"},
}

const anyDevice = "Browser"

func deviceName(userAgent string) string {
	for _, d := range deviceNames {
		if strings.Contains(userAgent, d.marker) {
			return d.name
		}
	}
	return anyDevice
}

func knownDevice(name string) bool {
	for _, d := range deviceNames {
		if d.name == name {
			return true
		}
	}
	return name == anyDevice
}

// pairCodes returns the real code and two decoys that differ from it and each other in every digit.
func pairCodes() (string, [2]string) {
	var seed [32]byte
	rand.Read(seed[:])
	r := mrand.New(mrand.NewChaCha8(seed))
	var codes [3][pairDigits]byte
	for i := range pairDigits {
		for j, d := range r.Perm(10)[:3] {
			codes[j][i] = '0' + byte(d)
		}
	}
	return string(codes[0][:]), [2]string{string(codes[1][:]), string(codes[2][:])}
}

func parseGrant(raw string) (pg.ID, bool) {
	id, err := pg.ParseID(raw)
	return id, err == nil && id.String() == raw
}

func setPairCookie(w http.ResponseWriter, value string, life time.Duration) {
	k := cookie(pairCookie, value, life)
	k.SameSite = http.SameSiteStrictMode
	http.SetCookie(w, k)
}

func pairSecret(r *http.Request) (string, bool) {
	k, err := r.Cookie(pairCookie)
	if err != nil {
		return "", false
	}
	if b, err := base64.RawURLEncoding.Strict().DecodeString(k.Value); err != nil || len(b) != 32 {
		return "", false
	}
	return k.Value, true
}

func (a *Auth) pairURL(h *host, id pg.ID) string {
	approver := h.origin
	if a.enroll != nil {
		approver = a.enroll.origin
	}
	_, site, _ := strings.Cut(h.origin, "://")
	return approver + "/pair?" + url.Values{"site": {site}, "grant": {id.String()}}.Encode()
}

func (a *Auth) createPair(w http.ResponseWriter, r *http.Request, h *host) {
	w.Header().Set("Cache-Control", "no-store")
	v := PairView{State: PairThrottled, Next: next(r.FormValue("next"))}
	status := http.StatusTooManyRequests
	if ip := clientip.From(r); h.pairs.allow(ip) {
		old, _ := pairSecret(r)
		g, secret, err := a.newGrant(r.Context(), h, client(ip), deviceName(r.UserAgent()), old)
		switch {
		case errors.Is(err, errThrottled):
		case err != nil:
			panic(err)
		default:
			setPairCookie(w, secret, pairLife)
			v.State, v.Code, v.URL, status = PairWaiting, g.Code, a.pairURL(h, g.ID), http.StatusOK
		}
	}
	a.pairDialog(w, r, status, v)
}

// newGrant replaces the browser's old grant and its network's oldest beyond livePerIP.
func (a *Auth) newGrant(ctx context.Context, h *host, ip, device, old string) (grantTable, string, error) {
	db := a.db.WithContext(ctx)
	if err := a.sweep(db); err != nil {
		return grantTable{}, "", err
	}
	secret := token()
	code, decoys := pairCodes()
	now := time.Now()
	g := grantTable{
		ID: pg.NewID(), Origin: h.origin, SecretHash: hash(secret), Code: code, Decoys: pg.JSON[[2]string]{V: decoys},
		Device: device, IP: ip, Created: now, Expires: now.Add(pairLife),
	}
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := lock(tx, "pair:"+ip); err != nil {
			return err
		}
		if old != "" {
			if err := tx.Exec("DELETE FROM auth_grants WHERE secret_hash = ? AND origin = ?", hash(old), h.origin).Error; err != nil {
				return err
			}
		}
		err := tx.Exec("DELETE FROM auth_grants WHERE id IN (SELECT id FROM auth_grants WHERE origin = ? AND ip = ? AND expires > ? ORDER BY created DESC, id DESC OFFSET ?)",
			h.origin, ip, now, livePerIP-1).Error
		if err != nil {
			return err
		}
		var live int64
		if err := tx.Raw("SELECT count(*) FROM auth_grants WHERE expires > ?", now).Scan(&live).Error; err != nil {
			return err
		}
		if live >= liveGrants {
			return errThrottled
		}
		return tx.Create(&g).Error
	})
	return g, secret, err
}

type pairStatus struct {
	State PairState `json:"state"`
}

func (a *Auth) pollPair(w http.ResponseWriter, r *http.Request, h *host) {
	w.Header().Set("Cache-Control", "no-store")
	secret, ok := pairSecret(r)
	if !ok {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if !h.polls.allow(clientip.From(r)) {
		problem(w, errThrottled)
		return
	}
	var row struct{ Approved bool }
	res := a.db.WithContext(r.Context()).Raw("SELECT user_id IS NOT NULL AS approved FROM auth_grants WHERE secret_hash = ? AND origin = ? AND expires > ?",
		hash(secret), h.origin, time.Now()).Scan(&row)
	if res.Error != nil {
		panic(res.Error)
	}
	s := pairStatus{PairWaiting}
	switch {
	case res.RowsAffected == 0:
		s.State = PairExpired
	case row.Approved:
		s.State = PairApproved
	}
	writeJSON(w, s)
}

func (a *Auth) finishPair(w http.ResponseWriter, r *http.Request, h *host) {
	w.Header().Set("Cache-Control", "no-store")
	to := next(r.FormValue("next"))
	refuse := func(err error) {
		status, text := shown(err)
		a.signinPage(w, r, h, status, SigninView{Next: to, Problem: text})
	}
	secret, ok := pairSecret(r)
	if !ok {
		refuse(ErrPairGone)
		return
	}
	v, g, err := a.redeemPair(r.Context(), r, h, secret)
	if err != nil {
		panic(err)
	}
	switch v.verdict {
	case accepted:
	case denied:
		a.forbid(w, r, h, v.user)
		return
	default:
		refuse(ErrPairGone)
		return
	}
	slog.InfoContext(r.Context(), "auth: pairing redeemed", "origin", h.origin, "email", v.user.Email, "user", v.user.ID, "device", g.Device)
	setPairCookie(w, "", -time.Second)
	remember(w, v.token, g.life())
	http.Redirect(w, r, to, http.StatusSeeOther)
}

func (a *Auth) redeemPair(ctx context.Context, r *http.Request, h *host, secret string) (verified, grantTable, error) {
	v := verified{verdict: stale}
	db := a.db.WithContext(ctx)
	var g struct {
		UserID pg.ID
		Email  string
	}
	res := db.Raw(`SELECT g.user_id, coalesce(u.email, '') AS email FROM auth_grants g JOIN auth_users u ON u.id = g.user_id
WHERE g.secret_hash = ? AND g.origin = ? AND g.expires > ?`, hash(secret), h.origin, time.Now()).Scan(&g)
	if res.Error != nil || res.RowsAffected == 0 {
		return v, grantTable{}, res.Error
	}
	var grant grantTable
	err := a.loginTx(ctx, browser(r, h), func(tx *gorm.DB, c caller) error {
		if err := lock(tx, g.Email); err != nil {
			return err
		}
		u, err := hold(tx, g.UserID)
		if err != nil {
			return err
		}
		res := tx.Raw("DELETE FROM auth_grants WHERE secret_hash = ? AND origin = ? AND user_id = ? AND expires > ? RETURNING device, session_life",
			hash(secret), h.origin, u.ID, time.Now()).Scan(&grant)
		if res.Error != nil || res.RowsAffected == 0 {
			return res.Error
		}
		c.paired = &grant
		v, err = admit(tx, c, u)
		return err
	})
	if errors.Is(err, pg.ErrNotFound) {
		return verified{verdict: stale}, grantTable{}, nil
	}
	return v, grant, admitted(err)
}

// approve sets the grant's user when code is the real one and deletes the grant on a decoy.
func (a *Auth) approve(ctx context.Context, h *host, email string, id pg.ID, code, by string, life *time.Duration) error {
	if !h.owners.has(email) {
		return errDenied
	}
	var u User
	var device string
	var wrong bool
	err := a.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lock(tx, email); err != nil {
			return err
		}
		now := time.Now()
		res := tx.Exec("DELETE FROM auth_grants WHERE id = ? AND origin = ? AND code <> ? AND user_id IS NULL AND expires > ?", id, h.origin, code, now)
		if res.Error != nil || res.RowsAffected == 1 {
			wrong = res.Error == nil
			return res.Error
		}
		var err error
		u, err = findUser(tx, email)
		if errors.Is(err, pg.ErrNotFound) {
			u, err = createUser(tx, email)
		}
		if err == nil {
			u, err = hold(tx, u.ID)
		}
		if err != nil {
			return err
		}
		if !h.admits(u) {
			return errDenied
		}
		var row struct{ Device string }
		res = tx.Raw("UPDATE auth_grants SET user_id = ?, session_life = ? WHERE id = ? AND origin = ? AND code = ? AND user_id IS NULL AND expires > ? RETURNING device",
			u.ID, life, id, h.origin, code, now).Scan(&row)
		if res.Error == nil && res.RowsAffected == 0 {
			return ErrPairGone
		}
		device = row.Device
		return res.Error
	})
	switch {
	case err != nil:
		slog.InfoContext(ctx, "auth: pairing approval refused", "cause", err, "origin", h.origin, "grant", id, "email", email, "by", by)
		return err
	case wrong:
		slog.InfoContext(ctx, "auth: pairing cancelled by a wrong code", "origin", h.origin, "grant", id, "email", email, "by", by)
		return ErrPairCode
	}
	slog.InfoContext(ctx, "auth: pairing approved", "origin", h.origin, "grant", id, "email", email, "user", u.ID, "device", device, "by", by)
	return nil
}

// Pairing is what an approver sees before choosing a code.
type Pairing struct {
	Site    string    `json:"site"` // The site's Config.Name.
	Device  string    `json:"device"`
	Codes   [3]string `json:"codes"` // Sorted; one matches the code the waiting browser shows.
	Expires time.Time `json:"expires"`
}

func (p Pairing) valid() bool {
	ok := p.Site != "" && len(p.Site) <= 256 && utf8.ValidString(p.Site) && knownDevice(p.Device)
	for i, c := range p.Codes {
		ok = ok && pairCode.MatchString(c) && (i == 0 || p.Codes[i-1] < c)
	}
	return ok
}

func (a *Auth) pairing(ctx context.Context, h *host, email string, id pg.ID) (Pairing, error) {
	if !h.owners.has(email) {
		return Pairing{}, errDenied
	}
	var g struct {
		Code    string
		Decoys  pg.JSON[[2]string]
		Device  string
		Expires time.Time
	}
	res := a.db.WithContext(ctx).Raw("SELECT code, decoys, device, expires FROM auth_grants WHERE id = ? AND origin = ? AND user_id IS NULL AND expires > ?",
		id, h.origin, time.Now()).Scan(&g)
	switch {
	case res.Error != nil:
		return Pairing{}, res.Error
	case res.RowsAffected == 0:
		return Pairing{}, ErrPairGone
	}
	codes := [3]string{g.Code, g.Decoys.V[0], g.Decoys.V[1]}
	slices.Sort(codes[:])
	return Pairing{Site: a.name, Device: g.Device, Codes: codes, Expires: g.Expires}, nil
}

type pairCall struct {
	verb, email, code string
	grant             pg.ID
	life              *time.Duration
}

func (e *enrollment) pairCheck(w http.ResponseWriter, r *http.Request, h *host) (pairCall, error) {
	f, msg, signed, err := e.read(w, r, h, pairChannel)
	if err != nil {
		return pairCall{}, err
	}
	c := pairCall{verb: f.Get("verb"), email: f.Get("email"), code: f.Get("code")}
	var ok bool
	c.grant, ok = parseGrant(f.Get("grant"))
	switch {
	case c.verb != pairShowVerb && c.verb != pairApproveVerb && c.verb != pairApproveForVerb:
		return c, fmt.Errorf("unknown verb %q", c.verb)
	case !ok:
		return c, errors.New("malformed grant")
	case c.verb == pairShowVerb && c.code != "":
		return c, errors.New("pair-show carries a code")
	case c.verb == pairShowVerb:
		return c, nil
	case !pairCode.MatchString(c.code):
		return c, errors.New("malformed code")
	}
	if c.verb == pairApproveForVerb {
		raw := f.Get("life")
		seconds, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || strconv.FormatInt(seconds, 10) != raw || seconds < int64(time.Minute/time.Second) || seconds > int64(pairedLife/time.Second) {
			return c, errors.New("invalid session lifetime")
		}
		c.life = new(time.Duration(seconds) * time.Second)
	}
	if !e.first(msg, signed) {
		return c, errors.New("replayed or stale pair-approve")
	}
	return c, nil
}

func (a *Auth) pairRequest(w http.ResponseWriter, r *http.Request, h *host) {
	w.Header().Set("Cache-Control", "no-store")
	ctx := r.Context()
	if !clientip.Direct(r) {
		slog.DebugContext(ctx, "auth: pairing request refused", "cause", "arrived through a proxy")
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	c, err := a.enroll.pairCheck(w, r, h)
	if err != nil {
		slog.InfoContext(ctx, "auth: pairing request refused", "cause", err)
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	var reply any = struct{}{}
	if c.verb == pairShowVerb {
		reply, err = a.pairing(ctx, h, c.email, c.grant)
	} else {
		err = a.approve(ctx, h, c.email, c.grant, c.code, a.enroll.origin, c.life)
	}
	switch {
	case errors.Is(err, errDenied):
		slog.InfoContext(ctx, "auth: pairing request refused", "cause", err, "email", c.email)
		http.Error(w, "forbidden", http.StatusForbidden)
	case errors.Is(err, ErrPairGone):
		http.Error(w, "gone", http.StatusGone)
	case errors.Is(err, ErrPairCode):
		http.Error(w, "wrong code", http.StatusConflict)
	case err != nil:
		panic(err)
	default:
		writeJSON(w, reply)
	}
}

// Approver is a requester-site user who may act for an owner; only [Auth.Approver] makes one.
type Approver struct{ origin, email string }

// Approver returns r's signed-in user as an approver, unless pairing started the session.
func (a *Auth) Approver(r *http.Request) (Approver, bool) {
	h, ok := a.host(r)
	if !ok {
		return Approver{}, false
	}
	s, ok := a.session(r, h)
	if !ok || s.paired || s.user.Email == "" || !h.admits(s.user) {
		return Approver{}, false
	}
	return Approver{origin: h.origin, email: s.user.Email}, true
}

// ShowPair returns a grant waiting on by's own site, for the site that approves its own pairings.
func (a *Auth) ShowPair(ctx context.Context, by Approver, grant string) (Pairing, error) {
	h, id, err := a.own(by, grant)
	if err != nil {
		return Pairing{}, err
	}
	return a.pairing(ctx, h, by.email, id)
}

// ApprovePair approves a grant on by's own site in process when code is the browser's code.
// It returns [ErrPairCode] after deleting the grant when code is a decoy, and [ErrPairGone] when the grant is not waiting.
func (a *Auth) ApprovePair(ctx context.Context, by Approver, grant, code string) error {
	return a.approvePair(ctx, by, grant, code, nil)
}

func pairDuration(life time.Duration) (*time.Duration, error) {
	if life < time.Minute || life > pairedLife {
		return nil, errors.New("auth: paired sessions must last between 1 minute and 30 days")
	}
	return new(life.Truncate(time.Second)), nil
}

// ApprovePairFor is [Auth.ApprovePair] with a limit of 1 minute to 30 days.
// The limit rounds down to whole seconds and starts at sign-in.
func (a *Auth) ApprovePairFor(ctx context.Context, by Approver, grant, code string, life time.Duration) error {
	d, err := pairDuration(life)
	if err != nil {
		return err
	}
	return a.approvePair(ctx, by, grant, code, d)
}

func (a *Auth) approvePair(ctx context.Context, by Approver, grant, code string, life *time.Duration) error {
	h, id, err := a.own(by, grant)
	if err != nil {
		return err
	}
	if !pairCode.MatchString(code) {
		return errNotCode
	}
	return a.approve(ctx, h, by.email, id, code, "self", life)
}

func (a *Auth) own(by Approver, grant string) (*host, pg.ID, error) {
	h := a.hosts[by.origin]
	id, ok := parseGrant(grant)
	switch {
	case !a.pair:
		return nil, id, errors.New("auth: Config.Pair is off")
	case h == nil || by.email == "":
		return nil, id, errors.New("auth: the approver is not from this Auth")
	case !ok:
		return nil, id, ErrPairGone
	}
	return h, id, nil
}

// ShowPair asks site for the grant waiting on it.
// It returns [ErrPairGone] when the grant is not waiting.
// The site can also answer with [ErrPairOff] or [ErrPairRefused].
func (e *Enroller) ShowPair(ctx context.Context, by Approver, site, grant string) (Pairing, error) {
	if err := e.vouch(by); err != nil {
		return Pairing{}, err
	}
	if _, ok := parseGrant(grant); !ok {
		return Pairing{}, ErrPairGone
	}
	var p Pairing
	origin, status, err := e.call(ctx, pairChannel, site, url.Values{"verb": {pairShowVerb}, "email": {by.email}, "grant": {grant}, "code": {""}}, &p)
	switch {
	case status == http.StatusGone:
		return Pairing{}, ErrPairGone
	case status == http.StatusNotFound, errors.Is(err, errGated):
		return Pairing{}, ErrPairOff
	case status == http.StatusForbidden:
		return Pairing{}, ErrPairRefused
	case err != nil:
		return Pairing{}, err
	case !p.valid():
		return Pairing{}, fmt.Errorf("auth: %s answered with a malformed pairing", origin)
	}
	return p, nil
}

// ApprovePair asks site to approve the grant when code is the browser's code.
// It returns [ErrPairCode] when code was a decoy, and [ErrPairGone] when the grant is not waiting.
// The site can also answer with [ErrPairOff] or [ErrPairRefused].
func (e *Enroller) ApprovePair(ctx context.Context, by Approver, site, grant, code string) error {
	return e.approvePair(ctx, by, site, grant, code, nil)
}

// ApprovePairFor is [Enroller.ApprovePair] with a limit of 1 minute to 30 days.
// The limit rounds down to whole seconds and starts at sign-in.
// A site with pairing but no timed approvals returns [ErrPairRefused].
func (e *Enroller) ApprovePairFor(ctx context.Context, by Approver, site, grant, code string, life time.Duration) error {
	d, err := pairDuration(life)
	if err != nil {
		return err
	}
	return e.approvePair(ctx, by, site, grant, code, d)
}

func (e *Enroller) approvePair(ctx context.Context, by Approver, site, grant, code string, life *time.Duration) error {
	if err := e.vouch(by); err != nil {
		return err
	}
	if _, ok := parseGrant(grant); !ok {
		return ErrPairGone
	}
	if !pairCode.MatchString(code) {
		return errNotCode
	}
	form := url.Values{"verb": {pairApproveVerb}, "email": {by.email}, "grant": {grant}, "code": {code}}
	if life != nil {
		form.Set("verb", pairApproveForVerb)
		form.Set("life", strconv.FormatInt(int64(*life/time.Second), 10))
	}
	_, status, err := e.call(ctx, pairChannel, site, form, &struct{}{})
	switch status {
	case http.StatusGone:
		return ErrPairGone
	case http.StatusConflict:
		return ErrPairCode
	case http.StatusNotFound:
		return ErrPairOff
	case http.StatusForbidden:
		return ErrPairRefused
	}
	if errors.Is(err, errGated) {
		return ErrPairOff
	}
	return err
}

func (e *Enroller) vouch(by Approver) error {
	if by.email == "" || by.origin != e.origin {
		return errors.New("auth: the approver is not signed in on the requester")
	}
	return nil
}

type qrCell struct{ X, Y string }

type qrCode struct {
	box     string
	finders [3][]qrCell
	modules []qrCell
}

func encodeQR(text string) (qrCode, bool) {
	c, err := qr.Encode(text, qr.M)
	if err != nil {
		return qrCode{}, false
	}
	n := c.Size
	side := n + 2*quietZone
	q := qrCode{box: fmt.Sprintf("-%d -%d %d %d", quietZone, quietZone, side, side)}
	for y := range n {
		for x := range n {
			if !c.Black(x, y) {
				continue
			}
			cell := qrCell{strconv.Itoa(x), strconv.Itoa(y)}
			switch {
			case x < 7 && y < 7:
				q.finders[0] = append(q.finders[0], cell)
			case x >= n-7 && y < 7:
				q.finders[1] = append(q.finders[1], cell)
			case x < 7 && y >= n-7:
				q.finders[2] = append(q.finders[2], cell)
			default:
				q.modules = append(q.modules, cell)
			}
		}
	}
	return q, true
}
