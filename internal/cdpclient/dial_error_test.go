package cdpclient

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/websocket"
)

func TestDialErrorOmitsEndpointCredentials(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "forbidden", http.StatusForbidden)
	}))
	defer srv.Close()

	const secret = "synthetic-endpoint-credential"
	tests := []struct {
		name     string
		endpoint string
		message  string
	}{
		{"invalid", "wss://%zz/" + secret + "?key=" + secret, "check the endpoint"},
		{"forbidden", "ws" + strings.TrimPrefix(srv.URL, "http") + "/" + secret + "?key=" + secret, "HTTP 403"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := Dial(context.Background(), test.endpoint)
			if err == nil || !strings.Contains(err.Error(), test.message) {
				t.Fatalf("expected connection error with %q, got %v", test.message, err)
			}
			if strings.Contains(err.Error(), secret) {
				t.Fatal("connection error contains an endpoint credential")
			}
			if test.name == "forbidden" && !errors.Is(err, websocket.ErrBadHandshake) {
				t.Fatal("connection error did not preserve the handshake cause")
			}
		})
	}
}
