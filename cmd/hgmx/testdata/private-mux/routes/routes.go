package routes

import "net/http"

var raw = http.NewServeMux()

func New(h http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/nested/", http.StripPrefix("/nested", h))
	//hgmx:ignore private/mux reverse proxy strips its mount prefix
	mux.Handle("/proxy/", http.StripPrefix("/proxy", h))
	mux.Handle("/leaf/", http.StripPrefix("/leaf", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})))
	mux.Handle("/sub/", http.StripPrefix("/sub", raw))
	return mux
}
