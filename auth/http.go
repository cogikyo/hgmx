package auth

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/a-h/templ"

	"github.com/cogikyo/hgmx/internal/webhost"
	"github.com/cogikyo/hgmx/pg"
	"github.com/cogikyo/hgmx/render"
)

func (a *Auth) page(w http.ResponseWriter, r *http.Request, h *host, status int, title string, body templ.Component) {
	w.Header().Set("Cache-Control", "no-store")
	err := render.HTML(w, r, status, h.layout(r, title, body))
	if err == nil || r.Context().Err() != nil {
		return
	}
	panic(err)
}

func (a *Auth) signin(w http.ResponseWriter, r *http.Request, h *host) {
	if reload(w, r, (&url.URL{Path: signinPath, RawQuery: r.URL.RawQuery}).String()) {
		return
	}
	q := r.URL.Query()
	a.signinPage(w, r, h, http.StatusOK, SigninView{
		Next: next(q.Get("next")), Problem: problemText(q.Get("problem")),
		Link: h.googleNeedsEmail && q.Get("link") == googleKind,
	})
}

func formURL(path, next string, linkGoogle bool, err error) string {
	q := url.Values{"next": {next}}
	if linkGoogle {
		q.Set("link", googleKind)
	}
	if err != nil {
		q.Set("problem", problemName(err))
	}
	return path + "?" + q.Encode()
}

func (h *host) toForm(w http.ResponseWriter, r *http.Request, path, next string, err error) {
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, formURL(path, next, h.googleNeedsEmail && r.FormValue("link") == googleKind, err), http.StatusSeeOther)
}

func toAccount(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, accountPath, http.StatusSeeOther)
}

func toSignin(w http.ResponseWriter, r *http.Request, h *host, back string) {
	read := r.Method == http.MethodGet || r.Method == http.MethodHead
	if r.Header.Get("HX-Request") == "true" && (r.Header.Get("HX-Boosted") != "true" || !read) {
		if page, ok := current(r, h); ok {
			back = page
		}
	}
	to := signinPath + "?" + url.Values{"next": {back}}.Encode()
	if reload(w, r, to) {
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, to, http.StatusSeeOther)
}

func reload(w http.ResponseWriter, r *http.Request, to string) bool {
	if r.Header.Get("HX-Request") != "true" && r.Header.Get("HX-History-Restore-Request") != "true" {
		return false
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("HX-Redirect", to)
	w.WriteHeader(http.StatusNoContent)
	return true
}

func current(r *http.Request, h *host) (string, bool) {
	u, err := url.Parse(r.Header.Get("HX-Current-URL"))
	if err != nil {
		return "", false
	}
	key, _, ok := webhost.Authority(u.Scheme, u.Host)
	p := u.RequestURI()
	if !ok || u.Scheme+"://"+key != h.origin || next(p) != p {
		return "", false
	}
	return p, true
}

func addURL(next string) string {
	return addPath + "?" + url.Values{"next": {next}}.Encode()
}

func (a *Auth) signedIn(w http.ResponseWriter, r *http.Request, h *host, back string) (session, bool) {
	w.Header().Set("Cache-Control", "no-store")
	s, ok := a.session(r, h)
	switch {
	case !ok:
		toSignin(w, r, h, back)
	case !a.allowed(r, h, s.user):
		a.forbid(w, r, h, s.user)
	default:
		a.touch(r, s)
		return s, true
	}
	return s, false
}

func (a *Auth) refused(w http.ResponseWriter, r *http.Request, h *host, s session, err error) bool {
	switch {
	case err == nil:
		return false
	case errors.Is(err, errStale), errors.Is(err, pg.ErrNotFound):
		toSignin(w, r, h, accountPath)
	case errors.Is(err, errDenied):
		a.forbid(w, r, h, s.user)
	default:
		status, text := shown(err)
		a.accountPage(w, r, h, s, status, text)
	}
	return true
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		panic(err)
	}
}

func problem(w http.ResponseWriter, err error) {
	status, text := shown(err)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"problem": text})
}

func next(raw string) string {
	p, _, _ := strings.Cut(raw, "?")
	if _, err := url.Parse(raw); err != nil || !strings.HasPrefix(raw, "/") || strings.Contains(raw, `\`) || strings.Contains(p, "//") {
		return accountPath
	}
	return raw
}
