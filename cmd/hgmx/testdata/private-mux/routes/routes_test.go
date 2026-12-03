package routes

import (
	"net/http"
	"testing"
)

func TestRoutes(t *testing.T) {
	mux := http.NewServeMux()
	mux.Handle("/a/", http.StripPrefix("/a", http.NotFoundHandler()))
}
