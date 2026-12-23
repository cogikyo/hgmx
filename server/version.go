package server

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
)

const versionHeader = "HGMX-Version"

// VersionConfig returns hx-config:inherited JSON for use with [PageVersion].
// Put it on the body so subsequent htmx requests send this version.
func VersionConfig(version string) string {
	b, _ := json.Marshal(map[string]map[string]string{"headers": {versionHeader: version}})
	return string(b)
}

// PageVersion pairs with [VersionConfig] to reload pages from older builds.
// A GET or HEAD with a different HGMX-Version gets 204 and HX-Redirect.
// A boosted request or a history restore reloads its own address.
// Any other htmx request reloads the page in HX-Current-URL, or its own address if that is unusable.
// Requests without the header and all other methods pass through.
func PageVersion(version string, h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := r.Header.Get(versionHeader)
		read := r.Method == http.MethodGet || r.Method == http.MethodHead
		if !read || got == "" || got == version {
			h.ServeHTTP(w, r)
			return
		}
		target := r.URL.RequestURI()
		if r.Header.Get("HX-Request") == "true" && r.Header.Get("HX-Boosted") != "true" {
			u, err := url.Parse(r.Header.Get("HX-Current-URL"))
			if err == nil && strings.HasPrefix(u.Path, "/") && !strings.HasPrefix(u.RequestURI(), "//") {
				target = u.RequestURI()
			}
		}
		if strings.HasPrefix(target, "//") {
			target = "/"
		}
		w.Header().Set("HX-Redirect", target)
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusNoContent)
	})
}
