package fake

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
)

func StartHTTP(routes map[string]string) (*httptest.Server, string) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, ok := routes[r.Host]
		if !ok {
			http.Error(w, "unknown host", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, body)
	}))
	return srv, strings.TrimPrefix(srv.URL, "http://")
}
