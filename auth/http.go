package auth

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/a-h/templ"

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
	a.signinPage(w, r, h, http.StatusOK, next(r.URL.Query().Get("next")), "", "")
}

func toAccount(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, accountPath, http.StatusSeeOther)
}

func toSignin(w http.ResponseWriter, r *http.Request, back string) {
	http.Redirect(w, r, signinPath+"?"+url.Values{"next": {back}}.Encode(), http.StatusSeeOther)
}

func addURL(next string) string {
	return addPath + "?" + url.Values{"next": {next}}.Encode()
}

func (a *Auth) signedIn(w http.ResponseWriter, r *http.Request, h *host, back string) (session, bool) {
	w.Header().Set("Cache-Control", "no-store")
	s, ok := a.session(r, h)
	switch {
	case !ok:
		toSignin(w, r, back)
	case !h.admits(s.user):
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
		toSignin(w, r, accountPath)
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
