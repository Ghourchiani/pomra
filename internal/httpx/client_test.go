package httpx

import (
	"net"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestUnixSocketClient(t *testing.T) {
	dir := t.TempDir()
	sock := filepath.Join(dir, "pomra.sock")
	ln, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	defer os.Remove(sock)
	go http.Serve(ln, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))

	cli, err := New(Options{UnixSocket: sock, Timeout: 2 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	res, err := cli.Get("http://unix/healthz")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("status %d", res.StatusCode)
	}
}
