package routes

import "net/http"

func New(h http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/nested/", http.StripPrefix("/nested", h))
	return mux
}
