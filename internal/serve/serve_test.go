package serve

import (
	"io"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestConnectionAcceptedDuringShutdown(t *testing.T) {
	var server http.Server
	closePendingOnShutdown(&server)
	// Shutdown starts callbacks asynchronously. Seeing the first EOF
	// proves the callback ran before the late StateNew notification.
	for i := range 2 {
		c, peer := net.Pipe()
		defer c.Close()
		defer peer.Close()
		if err := peer.SetReadDeadline(time.Now().Add(3 * time.Second)); err != nil {
			t.Fatal(err)
		}
		server.ConnState(c, http.StateNew)
		if i == 0 {
			if err := server.Shutdown(t.Context()); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := peer.Read(make([]byte, 1)); err != io.EOF {
			t.Fatalf("connection %d: got %v, want EOF", i, err)
		}
	}
}
